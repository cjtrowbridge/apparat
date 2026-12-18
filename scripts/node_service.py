"""Manage an Apparat-owned Linux user service without changing OS boot policy.
Refuse existing foreign units, changed identities and unfinished transactions.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import time

try:
    from scripts import node_activation as activation,node_lifecycle as lifecycle
except ImportError:
    import node_activation as activation
    import node_lifecycle as lifecycle

UNIT = 'apparat-node.service'


def argument(value):
    text = str(value)
    if any(ord(c)<32 or c in '"\\$%' for c in text):
        raise ValueError('Unsupported character in service path')
    return '"'+text+'"'


def render(home,root,role):
    if role not in ('relay','worker'):
        raise ValueError('Choose an explicit service role')
    binary = argument(home/'current'/'apparatd')
    flags = ' --desktop-service' if role=='relay' else ' --managed-worker'
    return f'''# Apparat managed node v1
[Unit]
Description=Apparat local node ({role})
After=network.target
StartLimitIntervalSec=90
StartLimitBurst=5
ConditionPathExists=!{home}/transaction.json

[Service]
Type=exec
ExecStart={binary}{flags} --runtime-dir {argument(root)}
UMask=0077
Restart=on-failure
RestartSec=5
TimeoutStopSec=60
KillMode=control-group

[Install]
WantedBy=default.target
'''


def manager(*args,check=True):
    return subprocess.run(['systemctl','--user',*args],capture_output=True,text=True,
                          stdin=subprocess.DEVNULL,timeout=75,check=check)


def installed(home,root):
    accepted,pending,target = activation.inspect(home,root)
    if pending or not accepted or not target:
        raise ValueError('Finish the offline selection before service integration')
    info = lifecycle.verify_generation(home/target,accepted['version'],accepted_digest=accepted.get('catalog_sha256'))
    node = lifecycle.inspect_root(root)
    if (accepted['version']!=info['version'] or accepted['gui']!=info['gui'] or
            accepted['fingerprint']!=node.get('fingerprint')):
        raise ValueError('Installation does not match the accepted generation')
    return info


def match_unit(path,body):
    try:
        info = path.lstat()
    except FileNotFoundError:
        return False
    if (not stat.S_ISREG(info.st_mode) or info.st_uid!=os.geteuid() or info.st_nlink!=1 or
            info.st_mode & 0o022 or info.st_size>16384 or path.read_bytes()!=body):
        raise ValueError('A conflicting unit or configuration requires independent review')
    return True


def owner(path,required):
    result = manager('show',UNIT,'--property=FragmentPath,DropInPaths,LoadState',check=False)
    values = dict(line.split('=',1) for line in result.stdout.splitlines() if '=' in line)
    if values.get('LoadState')=='not-found' and not required:
        return
    if (result.returncode or values.get('LoadState')!='loaded' or values.get('DropInPaths')
            or values.get('FragmentPath')!=str(path)):
        raise ValueError('Unexpected service origin, override or unavailable user manager')


def unit_directory():
    return Path(os.getenv('XDG_CONFIG_HOME') or Path.home()/'.config')/'systemd/user'


def status(home,root,role,version):
    deadline = time.monotonic()+35
    exe = home/'current/apparatd'
    while time.monotonic()<deadline:
        pid = manager('show',UNIT,'--property=MainPID','--value').stdout.strip()
        if pid.isdigit() and int(pid)>0:
            if not os.path.samefile('/proc/'+pid+'/exe',exe):
                raise ValueError('Unexpected service executable')
            probe = subprocess.run([exe,'desktop-status','--runtime-dir',root],capture_output=True,timeout=6)
            if probe.returncode==0:
                data = json.loads(probe.stdout)
                if (not isinstance(data,dict) or data.get('PID')!=int(pid) or
                        data.get('Role')!=role or data.get('Version')!=version):
                    raise ValueError('Status belongs to another owner, role or release')
                if data.get('Transit') not in ('device_ready','initializing','checking_transit_grants'):
                    return data
        time.sleep(.25)
    raise ValueError('Service did not reach authenticated readiness')


def service(home,root,role,operation,units,dry=False):
    lifecycle.directory(home)
    lifecycle.directory(root)
    if home==root or home in root.parents or root in home.parents:
        raise ValueError('Use independent runtime and release locations')
    if not units.is_absolute() or units.resolve()!=units:
        raise ValueError('Expected a canonical user unit directory')
    path = units/UNIT
    body = render(home,root,role).encode()
    exists = match_unit(path,body)
    result = dict(role=role,operation=operation,unit=UNIT,installed=exists,
                  unit_sha256=hashlib.sha256(body).hexdigest(),data='retained')
    if operation in ('install','start','verify'):
        result.update(installed(home,root))
        if role=='worker' and lifecycle.inspect_root(root)['protection']!='plain':
            raise ValueError('Worker adoption requires existing unattended worker key protection')
    if dry:
        return dict(result,planned=True)
    with lifecycle.exclusive(home,readonly=operation=='verify'):
        exists = match_unit(path,body)
        if operation in ('install','start','verify'):
            result.update(installed(home,root))
        if operation=='install' and not exists:
            owner(path,False)
            legacy = manager('show','apparatd.service','--property=LoadState','--value',check=False)
            if legacy.stdout.strip()!='not-found':
                raise ValueError('Existing worker integration or unavailable user manager')
            units.mkdir(mode=0o700,parents=True,exist_ok=True)
            info = units.stat()
            if info.st_uid!=os.geteuid() or info.st_mode & 0o022:
                raise ValueError('Unsafe unit directory')
            lifecycle.store(path,body)
            path.chmod(0o600)
            lifecycle.sync_directory(units)
            exists = True
        if not exists:
            if operation=='remove':
                return dict(result,installed=False)
            raise ValueError('No matching managed unit')
        if operation=='install':
            manager('daemon-reload')
        owner(path,True)
        if operation in ('install','start'):
            if operation=='install':
                manager('enable',UNIT)
            manager('start',UNIT)
        elif operation=='stop':
            manager('stop',UNIT)
        elif operation=='remove':
            manager('disable','--now',UNIT)
            if manager('is-active','--quiet',UNIT,check=False).returncode!=3 or not match_unit(path,body):
                raise ValueError('Cannot prove the owned service has stopped')
            path.unlink()
            lifecycle.sync_directory(units)
            manager('daemon-reload')
            return dict(result,installed=False,running=False)
        active = manager('is-active','--quiet',UNIT,check=False).returncode==0
        if operation=='stop' and active:
            raise ValueError('Service has not stopped')
        if operation!='stop' and not active:
            raise ValueError('Service did not become active')
        if active:
            current = status(home,root,role,result['version'])
            ready = current.get('DeviceKey')=='unlocked' and current.get('Transit') in ('transit_disabled','transit_listening')
            result.update(ready=ready,transit=current.get('Transit'),device_key=current.get('DeviceKey'))
            if not ready and operation=='verify':
                raise ValueError('Service active but degraded. Check device unlock and interface availability.')
        return dict(result,installed=True,running=active,route='not tested')


def main(default=None):
    parser = argparse.ArgumentParser(description='Manage only the Apparat-owned Linux user unit. Retain all credentials, packages and node state.')
    if not default:
        parser.add_argument('operation',choices=('install','start','stop','verify','remove'))
    parser.add_argument('--role',required=True,choices=('relay','worker'))
    parser.add_argument('--home',type=Path,required=True)
    parser.add_argument('--runtime-dir',type=Path,required=True)
    parser.add_argument('--dry-run',action='store_true')
    args = parser.parse_args()
    try:
        lifecycle.architecture()
        units = unit_directory()
        action = default or args.operation
        print('Checking ownership for '+action,file=sys.stderr,flush=True)
        print(json.dumps(service(args.home,args.runtime_dir,args.role,action,units,args.dry_run)))
        return 0
    except KeyboardInterrupt:
        print('Interrupted. Verify service state before resuming.',file=sys.stderr)
        return 130
    except (KeyError,TypeError,ValueError,OSError,subprocess.SubprocessError) as error:
        print(str(error) if type(error) is ValueError else 'Check the user manager, installed programs and unit permissions.',file=sys.stderr)
        return 1


if __name__=='__main__':
    sys.exit(main())
