"""Inspect a Linux installation and stage signed, matched component generations.
Use the install, verify, update and repair entry points for operator commands.
Managed service changes require explicit selection of a role and checkpoint.
"""
import argparse
import base64
import contextlib
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import stat
import subprocess
import sys
import tempfile

try:
    from scripts import linux_manifest
except ImportError:
    import linux_manifest


def directory(path):
    if not path.is_absolute() or path.resolve() != path:
        raise ValueError('Use a canonical absolute installation path')
    if path.exists():
        info = path.lstat()
        if not stat.S_ISDIR(info.st_mode) or info.st_uid != os.geteuid() or info.st_mode & 0o077:
            raise ValueError('Installation directory must be private and owner-controlled')


def metadata(path):
    info = path.lstat()
    if not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid() or info.st_size > 65536:
        raise ValueError('Invalid installation metadata')
    value = json.loads(path.read_bytes())
    if not isinstance(value,dict):
        raise ValueError('Invalid installation metadata')
    return value


def select_root(explicit):
    if explicit is not None:
        return explicit
    custom = os.getenv('APPARAT_RUNTIME_DIR')
    if custom:
        return Path(custom)
    base = Path(os.getenv('XDG_DATA_HOME') or Path.home()/'.local/share')/'apparat'
    choices = []
    for name in ('node','apparat','apparatd'):
        candidate = base/name
        directory(candidate)
        if candidate.is_dir() and any(candidate.iterdir()):
            choices.append(candidate)
    if len(choices)>1:
        raise ValueError('Multiple node roots. Select one explicitly. Never merge identities.')
    return choices[0] if choices else base/'node'


def inspect_root(root):
    directory(root)
    if not root.exists() or not any(root.iterdir()):
        return dict(state='fresh')
    identity = root/'identity'
    data = root/'data'
    directory(identity)
    directory(data)
    mode = 'password'
    if (identity/'active.json').exists():
        active = metadata(identity/'active.json')
        selected = active.get('Directory')
        if not isinstance(selected,str) or not selected.startswith('pair-') or '/' in selected:
            raise ValueError('Invalid selected identity directory')
        mode = active.get('Mode')
        if mode not in ('system','password','plain') or mode=='system' and not active.get('Reference'):
            raise ValueError('Unrecognized device key protection')
        identity = identity/selected
        directory(identity)
    key = (identity/'device.key.json').lstat()
    if not stat.S_ISREG(key.st_mode) or key.st_uid!=os.geteuid() or key.st_mode & 0o077 or not key.st_size:
        raise ValueError('Unsafe or missing private key')
    manifest = metadata(identity/'device.manifest.json')
    public = manifest.get('public_key')
    if not isinstance(public,str):
        raise ValueError('Missing public key')
    raw = base64.b64decode(public,validate=True)
    pin = base64.urlsafe_b64encode(hashlib.sha256(raw).digest()).decode().rstrip('=')
    if len(raw)!=32 or pin!=manifest.get('fingerprint') or manifest.get('kind')!='device' or manifest.get('revoked_at'):
        raise ValueError('Invalid or revoked public identity')
    database = (data/'apparat.db').lstat()
    if not stat.S_ISREG(database.st_mode) or not database.st_size or database.st_uid!=os.geteuid():
        raise ValueError('Unsafe or empty node database')
    return dict(state='existing',protection=mode,fingerprint=pin,database_bytes=database.st_size,
                private_key_proof='pending',database_integrity='pending',network='not probed')


def offline_integrity(root):
    """Hold the same exclusive Linux lock as the runtime throughout inspection."""
    try:
        from scripts.node_recovery import stopped
    except ImportError:
        from node_recovery import stopped
    with stopped(root):
        return check_database(root)


def check_database(root):
    import sqlite3
    try:
        data = root/'data'
        directory(data)
        database = data/'apparat.db'
        info = database.lstat()
        if not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid() or info.st_nlink != 1:
            raise ValueError('Unsafe node database')
        for suffix in ('-wal','-journal'):
            try:
                sidecar = (data/(database.name+suffix)).lstat()
            except FileNotFoundError:
                continue
            if not stat.S_ISREG(sidecar.st_mode) or sidecar.st_size:
                raise ValueError('Pending SQLite recovery. Use the original runtime to close cleanly.')
        uri = database.as_uri()+'?mode=ro&immutable=1'
        with contextlib.closing(sqlite3.connect(uri,uri=True)) as db:
            db.execute('PRAGMA trusted_schema=OFF')
            db.execute('PRAGMA query_only=ON')
            if db.execute('PRAGMA integrity_check(1)').fetchone() != ('ok',):
                raise ValueError('Database integrity check failed')
            if db.execute('PRAGMA foreign_key_check').fetchone():
                raise ValueError('Database reference check failed')
            if db.execute("SELECT type FROM sqlite_master WHERE name='schema_migrations'").fetchone() != ('table',):
                raise ValueError('Missing migration table')
            versions = db.execute('SELECT version FROM schema_migrations ORDER BY version LIMIT 44')
            if [v for v, in versions] != list(range(1,44)):
                raise ValueError('Expected complete schema 43 migration history')
            return dict(integrity='ok',schema=43,foreign_keys='ok')
    except sqlite3.Error:
        raise ValueError('Could not validate offline SQLite database') from None


def architecture():
    arch = {'x86_64':'amd64','aarch64':'arm64'}.get(platform.machine())
    if platform.system()!='Linux' or not arch:
        raise ValueError('Requires Linux amd64 or arm64')
    return arch


def sync_directory(path):
    fd = os.open(path,os.O_DIRECTORY|os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def store(path,data):
    with path.open('xb') as stream:
        stream.write(data)
        stream.flush()
        os.fsync(stream.fileno())


def verify_generation(path,minimum,*,accepted_digest=None):
    directory(path)
    catalog = path/'manifest.json'
    if catalog.is_symlink() or not catalog.is_file():
        raise ValueError('Unsafe generation manifest')
    with catalog.open('rb') as stream:
        blob = stream.read(32769)
        release = linux_manifest.decode(blob,minimum,accepted_digest=accepted_digest)
    names = {p.name for p in path.iterdir()}
    if names not in ({'apparatd','manifest.json'},{'apparat','apparatd','manifest.json'}):
        raise ValueError('Unexpected installation components')
    for name in names-{'manifest.json'}:
        record = release['files'][f'linux/{architecture()}/{name}']
        binary = path/name
        info = binary.lstat()
        if info.st_uid!=os.geteuid() or info.st_mode & 0o7077 or info.st_nlink!=1:
            raise ValueError('Unsafe installed program')
        if not os.access(binary,os.X_OK) or linux_manifest.file_record(binary)!=record:
            raise ValueError('Installed component integrity failure')
    return dict(version=release['version'],gui='apparat' in names,catalog_sha256=hashlib.sha256(blob).hexdigest())


@contextlib.contextmanager
def exclusive(home,readonly=False):
    import fcntl
    directory(home)
    if not readonly:
        home.mkdir(mode=0o700,parents=True,exist_ok=True)
    flags = os.O_RDONLY if readonly else os.O_CREAT|os.O_RDWR
    fd = os.open(home/'lifecycle.lock',flags|os.O_NOFOLLOW|os.O_NONBLOCK,0o600)
    try:
        info = os.fstat(fd)
        if not stat.S_ISREG(info.st_mode) or info.st_nlink!=1 or info.st_uid!=os.geteuid() or info.st_mode & 0o077:
            raise ValueError('Unsafe lifecycle lock')
        fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        yield
    finally:
        os.close(fd)


def stage(home,bundle,minimum,gui,dry_run):
    arch = architecture()
    directory(home)
    with (bundle/linux_manifest.CATALOG).open('rb') as stream:
        blob = stream.read(32769)
    release = linux_manifest.decode(blob,minimum)
    programs = ['apparatd','apparat'] if gui else ['apparatd']
    required = 0
    inputs = {}
    for program in programs:
        name = f'linux/{arch}/{program}'
        source = bundle/'releases'/name/'latest'
        expected = release['files'][name]
        if linux_manifest.file_record(source)!=expected:
            raise ValueError('Release component differs from signed catalog')
        required += expected['size']
        inputs[program] = source
    parent = next(item for item in [home,*home.parents] if item.exists())
    version = release['version']
    generation = version+('-desktop' if gui else '-headless')
    target = home/generation
    info = dict(generation=generation,required_bytes=required,activated=False)
    if target.exists():
        existing = verify_generation(target,minimum)
        if existing!=dict(version=version,gui=gui,catalog_sha256=hashlib.sha256(blob).hexdigest()) or (target/'manifest.json').read_bytes()!=blob:
            raise ValueError('Existing generation conflict')
        return dict(info,stage='already verified')
    if shutil.disk_usage(parent).free<required+len(blob)+1048576:
        raise ValueError('Insufficient space on component volume')
    if dry_run:
        return dict(info,stage='planned')
    with exclusive(home):
        scratch = Path(tempfile.mkdtemp(prefix='.stage-',dir=home))
        try:
            store(scratch/'manifest.json',blob)
            for program,source in inputs.items():
                binary = scratch/program
                with source.open('rb') as src,binary.open('xb') as dest:
                    shutil.copyfileobj(src,dest)
                    os.fchmod(dest.fileno(),0o700)
                    dest.flush()
                    os.fsync(dest.fileno())
            verify_generation(scratch,minimum)
            sync_directory(scratch)
            scratch.rename(target)
            sync_directory(home)
        finally:
            if scratch.exists():
                shutil.rmtree(scratch)
    return dict(info,stage='verified')


def command(operation):
    parser = argparse.ArgumentParser(description=f'{operation.title()} Apparat Linux installation metadata and signed components. Offline selection requires a stopped schema 43 node and a separate recovery destination. Use managed update only for an installed user service.')
    parser.add_argument('--runtime-dir',type=Path,help='Explicit existing node root or fresh destination')
    parser.add_argument('--home',type=Path,default=Path.home()/'.local/share/apparat/releases',help='Private component directory outside the node root')
    parser.add_argument('--json',action='store_true',help='Emit a redacted machine-readable report')
    parser.add_argument('--dry-run',action='store_true',help='Inspect only, without staging components')
    parser.add_argument('--minimum',default='0.2.1',help='Minimum permitted component version')
    if operation in ('verify','install','repair'):
        parser.add_argument('--service',choices=('relay','worker'),help='Verify the matching user service, or explicitly enable and start it after offline selection')
    if operation=='verify':
        parser.add_argument('--offline-database',action='store_true',help='Require a cleanly stopped node and validate SQLite without recovery or writes')
        parser.add_argument('--generation',type=Path,help='Also authenticate this staged generation')
    else:
        parser.add_argument('--bundle',required=True,type=Path,help='Local root of signed release package')
        choice=parser.add_mutually_exclusive_group(required=True)
        choice.add_argument('--gui',action='store_true',help='Include the GUI and daemon')
        choice.add_argument('--headless',action='store_true',help='Daemon only')
        parser.add_argument('--activate-offline',type=Path,metavar='CHECKPOINT',help='Select matched components for a stopped schema 43 node after verifying a new checkpoint')
        parser.add_argument('--resume',help='Resume an interrupted offline selection by transaction ID')
    if operation=='update':
        parser.add_argument('--apply-managed',choices=('relay','worker'),help='Drain and restart the specified managed unit after local validation')
        parser.add_argument('--checkpoint',type=Path,help='New private backup destination for a managed update')
        parser.add_argument('--allow-transit-outage',action='store_true',help='Accept temporary loss of routes through this node during managed restart')
    if operation=='install':
        parser.add_argument('--config',type=Path,help='Explicit version 1 first-run JSON for a new absolute --runtime-dir')
        parser.add_argument('--non-interactive',action='store_true',help='Refuse interactive desktop setup')
    args = parser.parse_args()
    if getattr(args,'resume',None) and not args.activate_offline:
        parser.error('--resume requires --activate-offline and the original checkpoint')
    managed=getattr(args,'apply_managed',None)
    if operation=='update' and (bool(managed)!=bool(args.checkpoint) or managed and args.activate_offline or args.allow_transit_outage and not managed):
        parser.error('Use --apply-managed with --checkpoint separately from --activate-offline')
    role=getattr(args,'service',None)
    if role and operation!='verify' and not args.activate_offline:
        parser.error('--service requires --activate-offline during installation or repair')
    if role and getattr(args,'offline_database',False):
        parser.error('Verify the running service and the stopped database separately')
    report = dict(operation=operation)
    try:
        print('Inspecting installation metadata',file=sys.stderr,flush=True)
        architecture()
        root = select_root(args.runtime_dir)
        request = None
        if getattr(args,'config',None):
            try:
                from scripts import node_first_run
            except ImportError:
                import node_first_run
            request = node_first_run.configuration(args.config)
            if role and request['role']!=role:
                raise ValueError('Service role does not match setup request')
            if args.runtime_dir is None or (request['role']=='relay' and (args.non_interactive or not args.gui)):
                raise ValueError('Fresh setup requires an explicit root. Relay setup requires an interactive GUI.')
            report['node']=dict(state='first run')
        else:
            report['node']=inspect_root(root)
        minimum=args.minimum
        try:
            from scripts import node_activation
        except ImportError:
            import node_activation
        selection = node_activation.report(args.home,root)
        report['selection']=selection
        if selection['installed']:
            minimum=max(minimum,selection['installed'],key=linux_manifest.version)
        if operation=='verify':
            if args.offline_database:
                if report['node']['state']!='existing':
                    raise ValueError('No existing node to inspect')
                report['node']['database_integrity']=offline_integrity(root)
            if args.generation:
                accepted,pending,target = node_activation.inspect(args.home,root)
                pin = None
                if accepted and not pending and target and args.generation==args.home/target:
                    pin = accepted.get('catalog_sha256')
                report['components']=verify_generation(args.generation,minimum,accepted_digest=pin)
        else:
            if root==args.home or root in args.home.parents or args.home in root.parents:
                raise ValueError('Keep versioned binaries separate from node state')
            if operation!='install' and report['node']['state']!='existing':
                raise ValueError('No existing node to maintain')
            if args.activate_offline and not request and report['node']['state']!='existing':
                raise ValueError('Offline adoption requires a configured node')
            print('Checking signed package and component volume',file=sys.stderr,flush=True)
            report['components']=stage(args.home,args.bundle,minimum,args.gui,args.dry_run)
            if request:
                report['setup']=node_first_run.initialize(args.home,root,report['components']['generation'],
                                                          minimum,request,args.dry_run)
                if not args.dry_run:
                    report['node']=inspect_root(root)
            if managed:
                try:
                    from scripts import node_upgrade
                except ImportError:
                    import node_upgrade
                report['activation']=node_upgrade.apply(args.home,root,managed,report['components']['generation'],
                                                       args.checkpoint,minimum,args.allow_transit_outage,args.dry_run)
                report['selection']=node_activation.report(args.home,root)
                report['components']['activated']=not args.dry_run
            if args.activate_offline:
                if args.dry_run:
                    if not args.resume and not request:
                        try:
                            from scripts import node_recovery
                        except ImportError:
                            import node_recovery
                        report['checkpoint']=node_recovery.snapshot(root,args.activate_offline,True)
                else:
                    report['activation']=node_activation.activate(args.home,root,report['components']['generation'],
                                                                 args.activate_offline,minimum,args.resume)
                    report['selection']=node_activation.report(args.home,root)
                    report['components']['activated']=True
        if role:
            try:
                from scripts import node_service
            except ImportError:
                import node_service
            action='verify' if operation=='verify' else 'install'
            if args.dry_run and action=='install':
                node_service.render(args.home,root,role)
                report['service']=dict(role=role,operation=action,planned=True,manager='not probed')
            else:
                report['service']=node_service.service(args.home,root,role,action,node_service.unit_directory(),args.dry_run)
    except (ValueError,OSError,KeyError,TypeError,subprocess.SubprocessError) as error:
        report['error']=str(error) if type(error) is ValueError else 'Inspection or staging failed. Check paths, permissions, dependencies and installation state.'
    print(json.dumps(report,indent=None if args.json else 2))
    return int('error' in report)


def run(operation):
    try:
        return command(operation)
    except KeyboardInterrupt:
        print('Interrupted. Check staged components before resuming.',file=sys.stderr)
        return 130


if __name__ == '__main__':
    raise SystemExit(run('verify'))
