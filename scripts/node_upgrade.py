"""Coordinate an explicit single-node service upgrade under the lifecycle lock.
The old process exits voluntarily. Never force a busy daemon to stop or copy
a stale database over a new one. Use update.py --help for operator options.
"""
import subprocess
import sys
import time

try:
    from scripts import node_service as service
except ImportError:
    import node_service as service

activation = service.activation
lifecycle = service.lifecycle


def validate(status,role,pid,version):
    if (status.get('PID')!=int(pid) or status.get('Role')!=role or status.get('Version')!=version
            or status.get('PersonalUnlocked') is not False):
        raise ValueError('Unexpected process, role, version or open personal session')
    if status.get('DeviceKey')!='unlocked' or status.get('Transit') not in ('transit_disabled','transit_listening'):
        raise ValueError('Wait for device unlock and healthy listeners before updating')
    return status['Transit']


def health(home,root,role,version):
    data = service.status(home,root,role,version)
    return validate(data,role,data['PID'],version)


def drain(home,root):
    print('Waiting for a voluntary daemon exit',file=sys.stderr,flush=True)
    cmd = [home/'current/apparatd','prepare-upgrade','--runtime-dir',root]
    result = subprocess.run(cmd,stdin=subprocess.DEVNULL,timeout=65)
    if result.returncode:
        raise ValueError('Drain not acknowledged. Check attached clients, active work, service state and peer health.')
    for _ in range(240):
        state = service.manager('show',service.UNIT,'--property=ActiveState,Result')
        values = dict(line.split('=',1) for line in state.stdout.splitlines() if '=' in line)
        if values.get('ActiveState')=='inactive' and values.get('Result')=='success':
            return
        time.sleep(.25)
    raise ValueError('Clean daemon exit unconfirmed. Inspect the service before retrying.')


def apply(home,root,role,target,backup,minimum,allow_outage,dry=False):
    units = service.unit_directory()
    path = units/service.UNIT
    body = service.render(home,root,role).encode()
    lifecycle.directory(home)
    if not home.exists() or '/' in target or target in ('','.','..'):
        raise ValueError('Expected a managed installation and a signed generation')
    activation.recovery.prepare(root,backup)
    if home==backup or home in backup.parents or backup in home.parents:
        raise ValueError('Use a checkpoint outside the component directory')
    if not service.match_unit(path,body):
        raise ValueError('Matching managed user service required')
    service.owner(path,True)
    if dry:
        old = service.installed(home,root)
        return dict(state='planned',previous=old['version'],target=target,drain='not attempted')
    with lifecycle.exclusive(home):
        old = service.installed(home,root)
        previous = activation.current(home)
        minimum = max(minimum,old['version'],key=lifecycle.linux_manifest.version)
        candidate = lifecycle.verify_generation(home/target,minimum)
        if (old['gui'] and not candidate['gui'] or
                old['version']==candidate['version'] and old['catalog_sha256']!=candidate['catalog_sha256']):
            raise ValueError('Refusing component removal or conflicting release')
        before = health(home,root,role,old['version'])
        if target==previous:
            return dict(state='already running',version=old['version'],transit=before)
        if before!='transit_disabled' and not allow_outage:
            raise ValueError('Schedule alternate transit or explicitly allow a brief outage')
        def start():
            if not service.match_unit(path,body):
                raise ValueError('Managed unit changed during upgrade')
            service.owner(path,True)
            service.installed(home,root)
            service.manager('start',service.UNIT)
        drain(home,root)
        try:
            report = activation.select_locked(home,root,target,backup,minimum)
        except BaseException:
            if activation.current(home)==previous and not (home/'transaction.json').exists():
                start()
            raise
        start()
        for _ in range(2):
            after = health(home,root,role,candidate['version'])
            if after!=before:
                raise ValueError('Transit changed during upgrade. Inspect the selected generation and retain both copies.')
            time.sleep(.5)
        service.installed(home,root)
        report.update(running_health='local checks passed',transit=after,route='not tested')
        activation.write_state(home,'health.json',report)
        return report


if __name__=='__main__':
    import argparse
    argparse.ArgumentParser(description=__doc__).parse_args()
    sys.exit('Use update.py --help')
