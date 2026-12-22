"""Remove a Linux service, detach the GUI or preview offline removal.
Package removal and scoped purge require separate confirmation.
"""
import argparse
import json
from pathlib import Path
import subprocess
import sys

if __name__=='__main__':
    sys.dont_write_bytecode = True

try:
    from scripts import node_service as service, node_removal
except ImportError:
    import node_service as service
    import node_removal

activation = service.activation
lifecycle = service.lifecycle


def gui_only(home,root,backup,resume=None,dry=False):
    for first,second in ((home,root),(home,backup),(root,backup)):
        if first==second or first in second.parents or second in first.parents:
            raise ValueError('Keep recovery, software and data locations separate')
    lifecycle.directory(backup)
    with lifecycle.exclusive(home,readonly=True):
        accepted,pending,pointer = activation.inspect(home,root)
        if not accepted:
            raise ValueError('Expected an accepted desktop installation')
        if pending:
            if not pending.get('remove_gui') or pending['id']!=resume:
                raise ValueError('Inspect the interrupted selection and resume by ID')
        elif resume:
            raise ValueError('No matching GUI removal transaction')
        version = accepted['version']
        target = version+'-headless'
        lifecycle.linux_manifest.version(version)
        expected = version+('-desktop' if accepted['gui'] else '-headless')
        if accepted['target']!=expected:
            raise ValueError('Unexpected active generation')
        current = lifecycle.verify_generation(home/expected,version)
        if any(accepted.get(key)!=value for key,value in current.items()):
            raise ValueError('Active component mismatch')
        if accepted['fingerprint']!=lifecycle.inspect_root(root).get('fingerprint'):
            raise ValueError('Installed node identity changed')
        result = dict(gui=False,service='unchanged',runtime=str(root),generation=target,
                      retained=str(home/(version+'-desktop')),checkpoint=str(backup))
        if not pending and not current['gui']:
            return dict(state='already headless',generation=target,service='unchanged',runtime=str(root))
        if not (home/target).exists():
            raise ValueError("Stage the matching signed headless generation first")
        candidate = lifecycle.verify_generation(home/target,version)
        if candidate!=dict(current,gui=False):
            raise ValueError('Stage a matching signed headless generation first')
        if dry:
            if pending:
                raise ValueError('Use the activation report for an interrupted transaction')
            activation.recovery.snapshot(root,backup,dry=True)
            return dict(result,state='planned',previous=pointer)
        result.update(activation.select_locked(home,root,target,backup,version,resume,remove_gui=True))
        return result


def main():
    parser = argparse.ArgumentParser(allow_abbrev=False,description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--role',choices=('relay','worker'),help='Stop and remove only the matching user service')
    mode.add_argument('--gui-only',action='store_true',help='Select a staged same-version headless generation with the node stopped')
    mode.add_argument('--remove-packages',action='store_true',help='Remove signed packages while retaining node data')
    mode.add_argument('--purge-node',action='store_true',help='Remove packages and listed database and local credentials with an existing verified checkpoint')
    parser.add_argument('--confirm',help='Exact confirmation digest from a reviewed removal preview')
    parser.add_argument('--receipt',help='Independent inventory SHA-256 from node_recovery.py')
    parser.add_argument('--home',required=True,type=Path)
    parser.add_argument('--runtime-dir',required=True,type=Path)
    parser.add_argument('--checkpoint',type=Path,help='New GUI checkpoint or existing purge backup')
    parser.add_argument('--resume',help='Interrupted GUI removal transaction ID')
    parser.add_argument('--dry-run',action='store_true',help='Check without changing files or the service')
    args = parser.parse_args()
    removal = args.remove_packages or args.purge_node
    if not removal and (args.confirm is not None or args.receipt is not None):
        parser.error('Confirmation and receipt require offline removal')
    if args.role:
        if args.checkpoint or args.resume is not None:
            parser.error('Service removal does not accept checkpoint or resume')
        return service.main('remove')
    if args.gui_only and not args.checkpoint:
        parser.error('GUI removal needs --checkpoint')
    if removal and (args.resume is not None or args.confirm is not None and args.dry_run):
        parser.error('Use a separate removal preview and confirmation')
    if args.purge_node and not (args.checkpoint and args.receipt):
        parser.error('Purge requires --checkpoint and --receipt')
    if args.remove_packages and (args.checkpoint or args.receipt is not None):
        parser.error('Package removal retains data. Omit checkpoint and receipt.')
    try:
        lifecycle.architecture()
        if removal:
            result = node_removal.remove(args.home,args.runtime_dir,args.checkpoint,args.receipt,args.confirm)
        else:
            result = gui_only(args.home,args.runtime_dir,args.checkpoint,args.resume,args.dry_run)
        print(json.dumps(result))
        return 0
    except KeyboardInterrupt:
        print('Interrupted. Inspect the release home, node and backup before recovery.',file=sys.stderr)
        return 130
    except (KeyError,TypeError,ValueError,OSError,subprocess.SubprocessError) as error:
        print(str(error) if type(error) is ValueError else
              'Inspect the release home, stopped node, user manager, checkpoint and remaining paths.',file=sys.stderr)
        return 1


if __name__=='__main__':
    sys.exit(main())
