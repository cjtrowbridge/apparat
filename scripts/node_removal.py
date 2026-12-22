"""Preview and confirm a narrowly scoped offline Linux removal.
Called by uninstall.py with the lifecycle and stopped-owner locks.
Never recurse through user data, remove units or contact a cluster.
"""
import contextlib
import hashlib
import os
import re
import stat

try:
    from scripts import node_service as service
except ImportError:
    import node_service as service

activation = service.activation
lifecycle = service.lifecycle
recovery = activation.recovery


def disconnected():
    for unit in (service.UNIT,'apparatd.service'):
        if os.path.lexists(service.unit_directory()/unit):
            raise ValueError('Remove service integration separately first')
        status = service.manager('show',unit,'--property=LoadState,ActiveState',check=False)
        values = dict(line.split('=',1) for line in status.stdout.splitlines() if '=' in line)
        if status.returncode or values!={'LoadState':'not-found','ActiveState':'inactive'}:
            raise ValueError('Cannot prove absent service and inactive user unit')


def packages(home,root):
    accepted,pending,target = activation.inspect(home,root)
    if pending or not accepted:
        raise ValueError('Expected a completed activation')
    version = accepted['version']
    lifecycle.linux_manifest.version(version)
    if target!=version+('-desktop' if accepted['gui'] else '-headless'):
        raise ValueError('Unexpected selected generation')
    service.installed(home,root)
    paths = [home/'current']
    for directory in sorted(home.iterdir()):
        match = re.fullmatch(r'(\d+\.\d+\.\d+)-(desktop|headless)',directory.name)
        if not match:
            continue
        if match[1]!=version:
            raise ValueError('Preserve other versions for independent rollback review')
        release = lifecycle.verify_generation(directory,version,accepted_digest=accepted['catalog_sha256'])
        if release['version']!=version or release['gui']!=(match[2]=='desktop'):
            raise ValueError('Unexpected generation contents')
        paths.extend(sorted(directory.iterdir()))
        paths.append(directory)
    paths.append(home/'accepted.json')
    return paths


def private_files(root,manifest):
    names = {'data/apparat.db','data/apparat.db-shm','data/apparat.db-wal',
             'identity/active.json','identity/hostname','user-identity/user.json',
             'user-identity/unlock.ref'}
    identity = 'identity/'
    if 'identity/active.json' in manifest['files']:
        selected = lifecycle.metadata(root/'identity/active.json')['Directory']
        if not re.fullmatch(r'pair-[a-zA-Z0-9_-]+',selected):
            raise ValueError('Invalid credential generation')
        identity += selected+'/'
    names.update(identity+name for name in ('device.key.json','device.manifest.json'))
    return [root/name for name in sorted(names.intersection(manifest['files']))]


def pin(path,home):
    lifecycle.directory(path.parent)
    if not os.access(path.parent,os.W_OK|os.X_OK):
        raise ValueError('All removal paths must have writable private parent directories')
    info = path.lstat()
    if info.st_uid!=os.geteuid():
        raise ValueError('Unexpected removal path owner')
    if path==home/'current':
        if not stat.S_ISLNK(info.st_mode):
            raise ValueError('Unexpected release pointer')
        digest = os.readlink(path)
    elif stat.S_ISDIR(info.st_mode) and path.parent==home:
        lifecycle.directory(path)
        digest = 'directory'
    elif stat.S_ISREG(info.st_mode) and info.st_nlink==1:
        digest = lifecycle.linux_manifest.file_record(path)['sha256']
    else:
        raise ValueError('Unexpected removal path type or links')
    return (info.st_dev,info.st_ino,info.st_mode,digest)


def remove(home,root,backup=None,receipt=None,confirm=None):
    places = [home,root]
    if backup is not None:
        places.append(backup)
    for i,path in enumerate(places):
        lifecycle.directory(path)
        if any(other==path or path in other.parents or other in path.parents for other in places[:i]):
            raise ValueError('Use separate installation, data and backup locations')
    disconnected()
    with contextlib.ExitStack() as stack:
        stack.enter_context(lifecycle.exclusive(home,readonly=True))
        stack.enter_context(recovery.stopped(root))
        paths = packages(home,root)
        manifest = recovery.evidence(root)
        digest = activation.digest(manifest)
        if backup is not None:
            stack.enter_context(recovery.stopped(backup/'node'))
            catalog = backup/'inventory.json'
            if (receipt!=digest or lifecycle.linux_manifest.file_record(catalog)['sha256']!=receipt
                    or recovery.evidence(backup/'node')!=manifest):
                raise ValueError('Require a verified matching backup and its independent receipt')
            paths.extend(private_files(root,manifest))
        checks = [pin(path,home) for path in paths]
        report = dict(operation='purge-node' if backup else 'remove-packages',
                      runtime=str(root),backup=str(backup) if backup else None,
                      paths=list(map(str,paths)),retained='All unlisted paths including projects and provider data')
        token = activation.digest(dict(report=report,checks=checks,inventory=digest))
        if confirm is None:
            return dict(report,state='preview',confirmation=token)
        if confirm!=token:
            raise ValueError('Removal preview changed. Review a fresh preview.')
        disconnected()
        for path,expected in zip(paths,checks):
            if pin(path,home)!=expected:
                raise ValueError('Path changed during removal. Inspect the remaining files.')
            if stat.S_ISDIR(expected[2]):
                path.rmdir()
            else:
                path.unlink()
            lifecycle.sync_directory(path.parent)
        return dict(report,state='removed')


if __name__=='__main__':
    import argparse
    parser = argparse.ArgumentParser(description=__doc__,
                                    epilog='Use python3 scripts/uninstall.py --help for the offline removal commands.')
    parser.parse_args()
    parser.print_help()
