"""Create and rehearse clean Linux node snapshots under exclusive ownership.
Never write to a source node, unlock its keys or launch an isolated restore.
"""
import argparse
import contextlib
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import sys
import tempfile

try:
    from scripts import node_lifecycle as lifecycle
except ImportError:
    import node_lifecycle as lifecycle


@contextlib.contextmanager
def stopped(root):
    import fcntl
    lifecycle.directory(root)
    path = root/'.node.lock'
    fd = os.open(path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
    try:
        info = os.fstat(fd)
        if not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid() or info.st_nlink != 1:
            raise ValueError('Unsafe ownership lock')
        try:
            fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except BlockingIOError:
            raise ValueError('Node active. Offline verification requires a stopped owner.') from None
        if not os.path.samestat(info,path.lstat()):
            raise ValueError('Node ownership changed')
        yield
    finally:
        os.close(fd)


def members(root,preview=False):
    files = {}
    device = root.stat().st_dev
    def fail(error):
        raise error
    for folder,dirs,names in os.walk(root,onerror=fail):
        parent = Path(folder)
        if parent == root:
            dirs[:] = [d for d in dirs if d not in ('cache','logs')]
        for name in dirs+names:
            path = parent/name
            if parent==root and (name in ('.node.lock','last_run.log','client-v1.json') or name.startswith('.client-')):
                if name in dirs:
                    raise ValueError('Unexpected directory in ephemeral state')
                continue
            info = path.lstat()
            if stat.S_ISSOCK(info.st_mode):
                continue
            if info.st_dev!=device or info.st_uid!=os.geteuid() or info.st_mode & 0o7000:
                raise ValueError('Snapshot includes an external volume or unsupported ownership')
            key = str(path.relative_to(root))
            if stat.S_ISDIR(info.st_mode):
                files[key] = dict(directory=True)
            elif stat.S_ISREG(info.st_mode) and info.st_nlink==1:
                item = dict(size=info.st_size,executable=bool(info.st_mode & 0o100))
                if not preview:
                    fd = os.open(path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
                    with os.fdopen(fd,'rb') as stream:
                        if not os.path.samestat(info,os.fstat(stream.fileno())):
                            raise ValueError('Snapshot source changed')
                        item['sha256'] = hashlib.file_digest(stream,'sha256').hexdigest()
                files[key] = item
            else:
                raise ValueError('Snapshot requires single-owner ordinary files and directories')
    return files


def copy_tree(source,dest,files):
    dest.mkdir(mode=0o700)
    for key,item in sorted(files.items()):
        path = dest/key
        if item.get('directory'):
            path.mkdir(mode=0o700)
            continue
        fd = os.open(source/key,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
        with os.fdopen(fd,'rb') as src,path.open('xb') as out:
            if not stat.S_ISREG(os.fstat(src.fileno()).st_mode):
                raise ValueError('Snapshot source changed')
            os.fchmod(out.fileno(),0o700 if item['executable'] else 0o600)
            shutil.copyfileobj(src,out)
            out.flush()
            os.fsync(out.fileno())
    lifecycle.store(dest/'.node.lock',b'')
    for folder,_,_ in os.walk(dest,topdown=False):
        lifecycle.sync_directory(Path(folder))
    if members(dest)!=files:
        raise ValueError('Snapshot content mismatch')


def evidence(root):
    node = lifecycle.inspect_root(root)
    if node.get('state')!='existing':
        raise ValueError('Expected an existing installation')
    return dict(format=1,fingerprint=node['fingerprint'],protection=node['protection'],
                database=lifecycle.check_database(root),files=members(root))


def prepare(root,target):
    lifecycle.directory(target.parent)
    lifecycle.directory(target)
    if target.exists() or root==target or root in target.parents or target in root.parents:
        raise ValueError('Choose a new location outside the installation')
    if not target.parent.is_dir():
        raise ValueError('Create a private parent directory for recovery first')


def snapshot(root,target,dry=False):
    prepare(root,target)
    with stopped(root):
        print('Checking stopped database and recovery volume',file=sys.stderr,flush=True)
        files = members(root,preview=True)
        size = sum(row.get('size',0) for row in files.values())
        if shutil.disk_usage(target.parent).free < size+len(files)*8192+1048576:
            raise ValueError('Insufficient space on recovery volume')
        if dry:
            lifecycle.check_database(root)
            return dict(state='planned',bytes=size)
        manifest = evidence(root)
        print('Copying and independently verifying offline state',file=sys.stderr,flush=True)
        with tempfile.TemporaryDirectory(dir=target.parent,prefix='.checkpoint-') as tmp:
            pending = Path(tmp)/'snapshot'
            pending.mkdir(mode=0o700)
            copy_tree(root,pending/'node',manifest['files'])
            if evidence(pending/'node')!=manifest or evidence(root)!=manifest:
                raise ValueError('Installation changed while taking snapshot')
            data = json.dumps(manifest,sort_keys=True).encode()
            lifecycle.store(pending/'inventory.json',data)
            lifecycle.sync_directory(pending)
            if target.exists():
                raise ValueError('Destination already in use')
            pending.rename(target)
            lifecycle.sync_directory(target.parent)
        return dict(state='verified',bytes=size,inventory_sha256=hashlib.sha256(data).hexdigest())


def rehearse(source,target,digest,dry=False):
    lifecycle.directory(source)
    prepare(source,target)
    path = source/'inventory.json'
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 128*1024*1024:
        raise ValueError('Unsafe recovery manifest')
    raw = path.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=digest:
        raise ValueError('Recovery checksum differs from independent receipt')
    root = source/'node'
    with stopped(root):
        manifest = evidence(root)
        if manifest!=json.loads(raw):
            raise ValueError('Damaged recovery state')
        if dry:
            return dict(state='verified')
        print('Rehearsing recovery into a new offline directory',file=sys.stderr,flush=True)
        with tempfile.TemporaryDirectory(dir=target.parent,prefix='.restore-') as tmp:
            pending = Path(tmp)/'offline'
            copy_tree(root,pending,manifest['files'])
            if evidence(pending)!=manifest:
                raise ValueError('Restored node failed validation')
            if target.exists():
                raise ValueError('Destination already in use')
            pending.rename(target)
            lifecycle.sync_directory(target.parent)
    return dict(state='rehearsed',activated=False,credential_access='not tested')


def main():
    parser = argparse.ArgumentParser(description='Checkpoint a stopped Linux node or verify recovery without activating it.')
    parser.add_argument('operation',choices=('checkpoint','rehearse'))
    parser.add_argument('--source',type=Path,required=True)
    parser.add_argument('--destination',type=Path,required=True,help='New directory under a private parent')
    parser.add_argument('--inventory-sha256',help='Independent receipt required to rehearse')
    parser.add_argument('--dry-run',action='store_true')
    args = parser.parse_args()
    try:
        lifecycle.architecture()
        if args.operation=='checkpoint':
            if args.inventory_sha256:
                parser.error('A checkpoint creates its own inventory digest')
            result = snapshot(args.source,args.destination,args.dry_run)
        else:
            if not args.inventory_sha256:
                parser.error('Recovery requires an independent inventory digest')
            result = rehearse(args.source,args.destination,args.inventory_sha256,args.dry_run)
        print(json.dumps(result))
        return 0
    except KeyboardInterrupt:
        print('Interrupted. Check the destination before retrying.',file=sys.stderr)
        return 130
    except (ValueError,OSError) as error:
        print(str(error) if type(error) is ValueError else 'Recovery failed. Check private paths and storage.',file=sys.stderr)
        return 1


if __name__=='__main__':
    sys.exit(main())
