"""Switch verified same-schema Linux releases under the stopped node lock.
Only explicit lifecycle requests may change the current generation pointer.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import sys
import tempfile
import uuid

try:
    from scripts import node_lifecycle as lifecycle, node_recovery as recovery
except ImportError:
    import node_lifecycle as lifecycle
    import node_recovery as recovery


def write_state(home,name,record):
    fd,temp = tempfile.mkstemp(dir=home,prefix='.receipt-')
    try:
        with os.fdopen(fd,'wb') as stream:
            stream.write(json.dumps(record,sort_keys=True).encode())
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(temp,home/name)
        lifecycle.sync_directory(home)
    finally:
        Path(temp).unlink(missing_ok=True)


def state(home,name):
    path = home/name
    try:
        info = path.lstat()
    except FileNotFoundError:
        return None
    if info.st_mode & 0o077 or info.st_nlink!=1:
        raise ValueError('Unsafe installation receipt')
    return lifecycle.metadata(path)


def current(home):
    path = home/'current'
    if path.is_symlink():
        target = os.readlink(path)
        if target in ('.','..') or '/' in target:
            raise ValueError('Invalid release pointer')
        return target
    if path.exists():
        raise ValueError('Unexpected object in place of release pointer')
    return None


def inspect(home,root):
    lifecycle.directory(home)
    accepted = state(home,'accepted.json')
    pending = state(home,'transaction.json')
    pointer = current(home)
    for row in (accepted,pending):
        if row is None:
            continue
        if row.get('format')!=1 or row.get('installation')!=installation(root):
            raise ValueError('Another installation owns this release home')
    if pending is not None:
        if pointer not in (pending['previous'],pending['target']):
            raise ValueError('Interrupted transaction has an unexpected release pointer')
    elif pointer!=(accepted['target'] if accepted else None):
        raise ValueError('Unrecognized active generation')
    return accepted,pending,pointer


def installation(root):
    return hashlib.sha256(os.fsencode(root)).hexdigest()


def publish_pointer(home,target):
    temp = home/('.activate-'+uuid.uuid4().hex)
    temp.symlink_to(target)
    try:
        os.replace(temp,home/'current')
        lifecycle.sync_directory(home)
    finally:
        temp.unlink(missing_ok=True)


def digest(manifest):
    return hashlib.sha256(json.dumps(manifest,sort_keys=True).encode()).hexdigest()


def activate(home,root,target,backup,minimum,resume=None):
    if not target or '/' in target or target in ('.','..'):
        raise ValueError('Expected a generation name within this release home')
    for first,second in ((home,root),(root,backup),(home,backup)):
        if first==second or first in second.parents or second in first.parents:
            raise ValueError('Keep recovery, software and data locations separate')
    lifecycle.directory(home)
    with lifecycle.exclusive(home):
        return select_locked(home,root,target,backup,minimum,resume)


def select_locked(home,root,target,backup,minimum,resume=None,*,remove_gui=False):
    accepted,pending,pointer = inspect(home,root)
    if pending is not None:
        if bool(pending.get('remove_gui'))!=remove_gui:
            raise ValueError('Resume with the original component selection')
        if pending['id']!=resume or pending['target']!=target:
            raise ValueError('Interrupted update. Inspect the transaction and resume by ID.')
    elif resume:
        raise ValueError('No matching pending transaction')
    floor = minimum
    if accepted:
        versions = lifecycle.linux_manifest.version
        floor = max(minimum,accepted['version'],key=versions)
    release = lifecycle.verify_generation(home/target,floor)
    if pending and pending.get('catalog_sha256')!=release['catalog_sha256']:
        raise ValueError('Pending transaction catalog changed')
    if accepted and accepted['version']==release['version'] and accepted.get('catalog_sha256')!=release['catalog_sha256']:
        raise ValueError('Same version has a different catalog')
    expected = release['version']+('-desktop' if release['gui'] else '-headless')
    if target!=expected:
        raise ValueError('Generation name does not match the signed release')
    if remove_gui:
        if not accepted or release['gui'] or release['version']!=accepted['version']:
            raise ValueError('GUI removal requires the matching signed headless generation')
    elif accepted and accepted['gui'] and not release['gui']:
        raise ValueError('Removing the GUI requires explicit component removal')
    if accepted and pointer==target and pending is None:
        if accepted['fingerprint']!=lifecycle.inspect_root(root).get('fingerprint'):
            raise ValueError('Installed node identity changed')
        return dict(state='already selected',version=release['version'])
    if pending is None:
        saved = recovery.snapshot(root,backup)
        checkpoint = saved['inventory_sha256']
    else:
        checkpoint = pending['checkpoint']
    print('Checking offline generation and independent recovery copy',file=sys.stderr,flush=True)
    lifecycle.directory(backup)
    with recovery.stopped(root), recovery.stopped(backup/'node'):
        original = recovery.evidence(root)
        if digest(original)!=checkpoint or recovery.evidence(backup/'node')!=original:
            raise ValueError('State changed since checkpoint. Keep both generations for manual reconciliation.')
        inventory = backup/'inventory.json'
        if lifecycle.linux_manifest.file_record(inventory)['sha256']!=checkpoint:
            raise ValueError('Checkpoint inventory changed')
        if accepted and original['fingerprint']!=accepted['fingerprint']:
            raise ValueError('Installed identity changed')
        if pending is None:
            pending = dict(format=1,id=uuid.uuid4().hex,installation=installation(root),root=str(root),
                           previous=pointer,target=target,checkpoint=checkpoint,phase='prepared',
                           fingerprint=original['fingerprint'],**release)
            if remove_gui:
                pending['remove_gui'] = True
            write_state(home,'transaction.json',pending)
        if pointer!=target:
            publish_pointer(home,target)
        pending['phase']='selected'
        write_state(home,'transaction.json',pending)
        if current(home)!=target or lifecycle.verify_generation(home/target,floor)!=release:
            raise ValueError('Selected generation failed verification')
        pending['phase']='offline-verified'
        write_state(home,'accepted.json',pending)
        (home/'transaction.json').unlink()
        lifecycle.sync_directory(home)
        return dict(state=pending['phase'],transaction=pending['id'],version=release['version'],
                    inventory_sha256=checkpoint,running_health='pending')


def report(home,root):
    accepted,pending,pointer = inspect(home,root)
    return dict(selected=pointer,installed=accepted['version'] if accepted else None,
                resume=pending['id'] if pending else None,phase=pending['phase'] if pending else None)


def main():
    parser = argparse.ArgumentParser(description='Inspect a local Linux generation selection and pending transaction.')
    parser.add_argument('--home',type=Path,required=True)
    parser.add_argument('--runtime-dir',type=Path,required=True)
    args = parser.parse_args()
    try:
        print(json.dumps(report(args.home,args.runtime_dir)))
        return 0
    except (KeyError,ValueError,OSError):
        print('Cannot validate installation state',file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        return 130


if __name__=='__main__':
    sys.exit(main())
