"""Check fresh installation boundaries without touching an operator node.
The optional rehearsal runs only candidates from a held canonical build.
"""
import base64
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time
import unittest
from unittest.mock import patch

from scripts import linux_manifest as catalog, node_activation as activation
from scripts import node_first_run as setup, node_lifecycle as lifecycle, node_service


class FirstRunTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix='fr-')
        self.addCleanup(temp.cleanup)
        self.base = Path(temp.name)
        self.home = self.base/'software'
        self.node = self.base/'node'
        self.config = self.base/'setup.json'
        self.request = dict(format=1,role='worker',hostname='fixture',
                            owner=base64.urlsafe_b64encode(hashlib.sha256(b'disposable').digest()).decode().rstrip('='),
                            protection='unattended',interfaces=[])
        self.config.write_text(json.dumps(self.request))
        self.config.chmod(0o600)

    def test_config_and_dry_run(self):
        request = setup.configuration(self.config)
        self.assertEqual(request,self.request)
        result = setup.initialize(self.home,self.node,'0.2.1-headless','0.2.1',request,True)
        self.assertEqual(result['state'],'planned')
        self.assertFalse(self.node.exists())
        self.assertFalse(self.home.exists())
        for change in (dict(format=True),dict(owner='short'),dict(interfaces=['*']),
                       dict(protection=''),dict(password='forbidden'),dict(role='unknown')):
            self.config.write_text(json.dumps({**request,**change}))
            with self.assertRaises(ValueError):
                setup.configuration(self.config)
        self.config.write_text(json.dumps(dict(format=1,role='relay')))
        relay = setup.configuration(self.config)
        with self.assertRaises(ValueError):
            setup.initialize(self.home,self.node,'0.2.1-headless','0.2.1',relay,True)

    def test_provider_first_run(self):
        spec=dict(mode='existing',port=35123)
        self.config.write_text(json.dumps(dict(self.request,provider=spec)))
        request=setup.configuration(self.config)
        result=setup.initialize(self.home,self.node,'0.2.1-headless','0.2.1',request,True)
        self.assertEqual(result['provider']['port'],35123)
        self.assertFalse(self.home.exists())
        for provider in (None,dict(mode='existing',port=0),dict(mode='docker-nvidia',port=11434,image='latest')):
            self.config.write_text(json.dumps(dict(self.request,provider=provider)))
            with self.assertRaises(ValueError):
                setup.configuration(self.config)

    def test_existing_root_and_foreign_receipt(self):
        self.node.mkdir(mode=0o700)
        with self.assertRaises(ValueError):
            setup.initialize(self.home,self.node,'0.2.1-headless','0.2.1',self.request,True)
        self.home.mkdir(mode=0o700)
        activation.write_state(self.home,'first-run.json',dict(installation='other'))
        with self.assertRaises(ValueError):
            setup.initialize(self.home,self.base/'new','0.2.1-headless','0.2.1',self.request,True)

    def worker(self,expected):
        exe = self.home/'current/apparatd'
        env = dict(os.environ,HOME=str(self.base),APPARAT_RUNTIME_DIR=str(self.node))
        with subprocess.Popen([exe,'--managed-worker','--runtime-dir',self.node],env=env,
                              stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL) as owner:
            try:
                for _ in range(120):
                    if owner.poll() is not None:
                        self.fail('worker failed to stay active')
                    if (self.node/'client-v1.json').is_file():
                        result = subprocess.check_output([exe,'desktop-status','--runtime-dir',self.node],env=env,timeout=6)
                        status = json.loads(result)
                        if status['Transit']=='transit_disabled':
                            break
                    time.sleep(.1)
                else:
                    self.fail('worker readiness timeout')
                self.assertFalse(status['PersonalUnlocked'])
                self.assertEqual(status['DeviceKey'],'unlocked')
                self.assertEqual(lifecycle.inspect_root(self.node)['fingerprint'],expected)
                with self.assertRaises(ValueError):
                    lifecycle.offline_integrity(self.node)
                self.assertEqual(status['PID'],owner.pid)
                self.assertEqual(status['Role'],'worker')
                subprocess.run([exe,'prepare-upgrade','--runtime-dir',self.node],env=env,check=True,timeout=65)
                owner.wait(timeout=30)
            finally:
                owner.terminate()
                owner.wait(timeout=30)
        self.assertEqual(owner.returncode,0)
        self.assertFalse((self.node/'client-v1.json').exists())

    def add_gui(self,target):
        # Only the systemd manager and unreleased version are simulated.
        from scripts import node_upgrade as upgrade
        config = self.base/'config'
        unit = config/'systemd/user'/node_service.UNIT
        unit.parent.mkdir(parents=True)
        unit.write_text(node_service.render(self.home,self.node,'worker'))
        unit.chmod(0o600)
        processes = []
        def start():
            exe = self.home/'current/apparatd'
            processes.append(subprocess.Popen([exe,'--managed-worker','--runtime-dir',self.node],
                                                stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL))
        def manager(*args,**kwargs):
            output = ''
            if args[0]=='start':
                start()
            elif 'MainPID' in str(args):
                output = str(processes[-1].pid)
            elif 'ActiveState' in str(args):
                self.assertEqual(processes[-1].wait(timeout=35),0)
                output = 'ActiveState=inactive\nResult=success'
            elif 'FragmentPath' in str(args):
                output = 'LoadState=loaded\nFragmentPath='+str(unit)+'\nDropInPaths='
            else:
                self.fail('unexpected service request')
            return subprocess.CompletedProcess(args,0,output,'')
        status = node_service.status
        actual = Path('internal/domain/release.txt').read_text().strip()
        def held_status(home,root,role,version):
            self.assertEqual(version,'0.2.1')
            verified = status(home,root,role,actual)
            return dict(verified,Version=version)
        with (patch.dict(os.environ,HOME=str(self.base),XDG_CONFIG_HOME=str(config),
                         APPARAT_RUNTIME_DIR=str(self.node)),patch.object(node_service,'manager',manager),
              patch.object(node_service,'status',held_status)):
            try:
                start()
                result = upgrade.apply(self.home,self.node,'worker',target,self.base/'add-gui','0.2.1',False)
                self.assertEqual(result['running_health'],'local checks passed')
                self.assertEqual(len(processes),2)
                self.assertNotEqual(processes[0].pid,processes[1].pid)
                self.assertTrue((self.home/'health.json').is_file())
            finally:
                for process in processes:
                    if process.poll() is None:
                        process.terminate()
                    process.wait(timeout=30)

    def adopt_published(self):
        import shlex
        from scripts import node_recovery as recovery
        exe = Path('releases/linux')/lifecycle.architecture()/'apparatd/latest'
        published = json.loads(Path('releases/verified.json').read_text())
        row = next(row for row in published['targets'] if row['output']==str(exe))
        self.assertEqual(row['version'],'0.1.181')
        self.assertEqual(catalog.file_record(exe)['sha256'],row['sha256'])
        self.node = self.base/'legacy'
        self.home = self.base/'adopted'
        env = dict(os.environ,HOME=str(self.base),APPARAT_RUNTIME_DIR=str(self.node),
                   XDG_CONFIG_HOME=str(self.base),XDG_DATA_HOME=str(self.base))
        def run(*args,stdin=None):
            subprocess.run(args,input=stdin,env=env,check=True,timeout=30,stdout=subprocess.DEVNULL)
        run(exe,'--smoke-test','--runtime-dir',self.node)
        command = shlex.join([str(exe),'identity-setup','--generate-if-missing','--runtime-dir',str(self.node)])
        run('script','-qec',command,'/dev/null',stdin=b'legacy-fixture\n')
        run(exe,'network-setup','none')
        before = recovery.evidence(self.node)
        stage = lifecycle.stage(self.home,self.base,'0.2.1',False,False)
        backup = self.base/'legacy-checkpoint'
        result = activation.activate(self.home,self.node,stage['generation'],backup,'0.2.1')
        self.assertEqual(before,recovery.evidence(self.node))
        copy = self.base/'offline-restore'
        recovery.rehearse(backup,copy,result['inventory_sha256'])
        self.assertEqual(before,recovery.evidence(copy))
        self.worker(before['fingerprint'])
        self.assertEqual(lifecycle.offline_integrity(self.node)['schema'],43)
        self.assertEqual(before['protection'],lifecycle.inspect_root(self.node)['protection'])
        after = recovery.members(self.node)
        preserved = {name:meta for name,meta in before['files'].items() if name.startswith('identity/')}
        self.assertTrue(any(key.endswith('device.key.json') for key in preserved))
        for name,meta in preserved.items():
            self.assertEqual(after.get(name),meta)
        self.assertEqual(after.get('identity/hostname'),before['files'].get('identity/hostname'))
        print('Published worker adoption, offline restore and continuity passed')

    def rehearse(self,run):
        report = json.loads((run/'report.json').read_text())
        self.assertTrue(report['local_checks_passed'])
        self.assertFalse(report['accepted'])
        self.assertEqual(report['edition'],'migration-rehearsal')
        rows = []
        for row in report['targets']:
            if row['name'] not in catalog.NAMES:
                continue
            name = row['name']
            dest = self.base/'releases'/name/'latest'
            dest.parent.mkdir(parents=True,exist_ok=True)
            shutil.copyfile(run/'candidates'/name/'latest',dest)
            # Synthetic version metadata exercises the offline transaction only.
            rows.append(dict(row,version='0.2.1'))
        key = self.base/'private'
        public = self.base/'public'
        subprocess.run(['openssl','genpkey','-algorithm','ED25519','-out',key],check=True)
        subprocess.run(['openssl','pkey','-in',key,'-pubout','-out',public],check=True)
        import http.server
        import threading
        class Provider(http.server.BaseHTTPRequestHandler):
            def log_message(self,*args):
                pass

            def do_GET(self):
                endpoints={'/api/version':dict(version='fixture'),'/api/tags':dict(models=[]),'/api/ps':dict(models=[])}
                self.send_response(200 if self.path in endpoints else 404)
                self.end_headers()
                self.wfile.write(json.dumps(endpoints.get(self.path,{})).encode())

        provider=http.server.HTTPServer(('127.0.0.1',0),Provider)
        self.addCleanup(provider.server_close)
        thread=threading.Thread(target=provider.serve_forever,daemon=True)
        thread.start()
        self.addCleanup(thread.join)
        self.addCleanup(provider.shutdown)
        spec=dict(mode='existing',port=provider.server_port)
        self.config.write_text(json.dumps(dict(self.request,provider=spec)))
        with patch.multiple(catalog,PRIVATE=key,PUBLIC=public):
            (self.base/catalog.CATALOG).write_bytes(catalog.make_catalog(self.base,rows))
            args = ['install.py','--config',str(self.config),'--runtime-dir',str(self.node),
                    '--headless','--non-interactive','--bundle',str(self.base),'--home',str(self.home),
                    '--activate-offline',str(self.base/'recovery')]
            with patch('sys.argv',args):
                self.assertEqual(lifecycle.command('install'),0)
                before = lifecycle.inspect_root(self.node)['fingerprint']
                self.assertEqual(lifecycle.command('install'),0)
            self.worker(before)
            stage = lifecycle.stage(self.home,self.base,'0.2.1',True,False)
            self.add_gui(stage['generation'])
            self.assertTrue(node_service.installed(self.home,self.node)['gui'])
            self.worker(before)
            self.assertEqual(lifecycle.offline_integrity(self.node)['schema'],43)
            self.adopt_published()


if __name__=='__main__':
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('run',type=Path,help='Locally trusted, held build run directory')
    args = parser.parse_args()
    case = FirstRunTest()
    case.setUp()
    try:
        case.rehearse(args.run)
    finally:
        case.doCleanups()
