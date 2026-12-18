"""Authenticate synthetic paired releases with disposable external keys.
Never sign the fixture with the real operator key or use installed packages.
"""
import base64
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

from scripts import linux_manifest as catalog


class SignedLinuxTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        key = self.root/'key'
        pub = self.root/'public'
        subprocess.run(['openssl','genpkey','-algorithm','ED25519','-out',key],check=True)
        subprocess.run(['openssl','pkey','-in',key,'-pubout','-out',pub],check=True)
        patcher = patch.multiple(catalog,PRIVATE=key,PUBLIC=pub)
        patcher.start()
        self.addCleanup(patcher.stop)
        self.rows = []
        for name in catalog.NAMES:
            output = f'releases/{name}/latest'
            path = self.root/output
            path.parent.mkdir(parents=True)
            path.write_bytes(name.encode())
            self.rows.append(dict(name=name,version='0.2.1',state='passed',output=output,
                                  sha256=catalog.file_record(path)['sha256']))

    def test_paired_catalog(self):
        blob = catalog.make_catalog(self.root,self.rows)
        body = catalog.decode(blob)
        self.assertEqual(set(body['files']),catalog.NAMES)
        with self.assertRaises(ValueError):
            catalog.decode(blob,'0.2.2')
        with patch.object(catalog.time,'time',return_value=body['expires']),self.assertRaises(ValueError):
            catalog.decode(blob)
        envelope = json.loads(blob)
        envelope['body'] = base64.b64encode(b'{}').decode()
        with self.assertRaises(ValueError):
            catalog.decode(json.dumps(envelope))

    def test_reject_incomplete_and_modified_artifacts(self):
        with self.assertRaises(ValueError):
            catalog.make_catalog(self.root,self.rows[:-1])
        row = self.rows[0]
        row['version']='0.2.2'
        with self.assertRaises(ValueError):
            catalog.make_catalog(self.root,self.rows)
        row['version']='0.2.1'
        (self.root/row['output']).write_bytes(b'changed')
        with self.assertRaises(ValueError):
            catalog.make_catalog(self.root,self.rows)

    def test_permissions_and_untrusted_signer(self):
        catalog.PRIVATE.chmod(0o644)
        with self.assertRaises(ValueError):
            catalog.make_catalog(self.root,self.rows)
        catalog.PRIVATE.chmod(0o600)
        with patch.object(catalog,'PUBLIC',catalog.ROOT/'internal/adapters/selfupdate/linux-public.pem'):
            with self.assertRaises(ValueError):
                catalog.make_catalog(self.root,self.rows)

    def test_stage_repeat_and_tamper(self):
        from scripts import node_lifecycle
        bundle = self.root/catalog.CATALOG
        bundle.write_bytes(catalog.make_catalog(self.root,self.rows))
        home = self.root/'components'
        for gui in (True,False):
            preview = node_lifecycle.stage(home,self.root,'0.2.1',gui,True)
            self.assertEqual(preview['stage'],'planned')
            self.assertFalse((home/preview['generation']).exists())
            staged = node_lifecycle.stage(home,self.root,'0.2.1',gui,False)
            self.assertEqual(staged['stage'],'verified')
            self.assertFalse(staged['activated'])
            path = home/staged['generation']
            self.assertEqual((path/'apparat').exists(),gui)
            again = node_lifecycle.stage(home,self.root,'0.2.1',gui,False)
            self.assertEqual(again['stage'],'already verified')
            (path/'apparatd').write_bytes(b'tamper')
            with self.assertRaises(ValueError):
                node_lifecycle.stage(home,self.root,'0.2.1',gui,False)

    def test_preflight_refuses_ambiguous_or_broken_roots(self):
        from scripts import node_lifecycle
        app = self.root/'apparat'
        first,second = app/'apparat',app/'apparatd'
        for root in (first,second):
            root.mkdir(parents=True,mode=0o700)
            (root/'legacy').write_text('fixture')
        with patch.dict('os.environ',{'XDG_DATA_HOME':str(self.root),'APPARAT_RUNTIME_DIR':''}):
            with self.assertRaises(ValueError):
                node_lifecycle.select_root(None)
        with self.assertRaises(OSError):
            node_lifecycle.inspect_root(first)
        alias = app/'alias'
        alias.symlink_to(first)
        with self.assertRaises(ValueError):
            node_lifecycle.inspect_root(alias)
        missing = app/'missing'
        self.assertEqual(node_lifecycle.inspect_root(missing)['state'],'fresh')
        self.assertFalse(missing.exists())

    def test_failed_stage_preserves_previous_generation(self):
        from scripts import node_lifecycle
        bundle = self.root/catalog.CATALOG
        bundle.write_bytes(catalog.make_catalog(self.root,self.rows))
        home = self.root/'binaries'
        previous = node_lifecycle.stage(home,self.root,'0.2.1',False,False)
        with patch.object(node_lifecycle.shutil,'copyfileobj',side_effect=OSError('interruption')):
            with self.assertRaises(OSError):
                node_lifecycle.stage(home,self.root,'0.2.1',True,False)
        self.assertFalse(list(home.glob('.stage-*')))
        self.assertFalse((home/'0.2.1-desktop').exists())
        self.assertEqual(node_lifecycle.verify_generation(home/previous['generation'],'0.2.1')['version'],'0.2.1')

    def test_offline_read_cannot_ignore_wal_or_owner(self):
        import fcntl
        import sqlite3
        from scripts import node_lifecycle
        data = self.root/'data'
        data.mkdir(mode=0o700)
        path = data/'apparat.db'
        db = sqlite3.connect(path)
        db.execute('CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)')
        db.executemany('INSERT INTO schema_migrations VALUES (?)',[(i,) for i in range(1,44)])
        db.commit()
        db.close()
        before = path.read_bytes()
        with (self.root/'.node.lock').open('xb') as owner:
            fcntl.flock(owner,fcntl.LOCK_EX)
            with self.assertRaisesRegex(ValueError,'active'):
                node_lifecycle.offline_integrity(self.root)
        self.assertEqual(node_lifecycle.offline_integrity(self.root)['schema'],43)
        self.assertEqual(path.read_bytes(),before)
        self.assertEqual(list(data.iterdir()),[path])
        wal = data/'apparat.db-wal'
        wal.write_bytes(b'pending')
        with self.assertRaisesRegex(ValueError,'recovery'):
            node_lifecycle.offline_integrity(self.root)
        wal.unlink()
        db = sqlite3.connect(path)
        db.execute('DELETE FROM schema_migrations WHERE version=20')
        db.commit()
        db.close()
        with self.assertRaisesRegex(ValueError,'history'):
            node_lifecycle.offline_integrity(self.root)
        path.write_bytes(b'invalid')
        with self.assertRaisesRegex(ValueError,'SQLite'):
            node_lifecycle.offline_integrity(self.root)

    def recovery_node(self):
        import hashlib
        import sqlite3
        root = self.root/'node'
        identity = root/'identity'
        data = root/'data'
        root.mkdir(mode=0o700)
        data.mkdir(mode=0o700)
        identity.mkdir(mode=0o700)
        (root/'.node.lock').touch(mode=0o600)
        public = bytes(range(32))
        pin = base64.urlsafe_b64encode(hashlib.sha256(public).digest()).decode().rstrip('=')
        (identity/'device.manifest.json').write_text(json.dumps(dict(
            kind='device',public_key=base64.b64encode(public).decode(),fingerprint=pin)))
        key = identity/'device.key.json'
        key.write_bytes(b'opaque disposable fixture')
        key.chmod(0o600)
        db = sqlite3.connect(data/'apparat.db')
        db.execute('CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)')
        db.executemany('INSERT INTO schema_migrations VALUES (?)',[(i,) for i in range(1,44)])
        db.commit()
        db.close()
        (root/'client-v1.json').write_bytes(b'ephemeral')
        (root/'artifacts').mkdir()
        (root/'artifacts'/'receipt').write_bytes(b'committed work')
        return root

    def test_offline_recovery(self):
        from scripts import node_recovery as r
        node = self.recovery_node()
        saved = self.root/'saved'
        restore = self.root/'offline'
        before = r.members(node)
        self.assertEqual(r.snapshot(node,saved,True)['state'],'planned')
        self.assertFalse(saved.exists())
        digest = r.snapshot(node,saved)['inventory_sha256']
        self.assertFalse((saved/'node/client-v1.json').exists())
        self.assertEqual(r.members(node),before)
        with self.assertRaises(ValueError):
            r.rehearse(saved,restore,'0'*64)
        self.assertFalse(restore.exists())
        self.assertFalse(r.rehearse(saved,restore,digest)['activated'])
        self.assertEqual(r.members(restore),before)
        self.assertEqual((restore/'identity/device.key.json').stat().st_mode&0o777,0o600)
        with self.assertRaises(ValueError):
            r.rehearse(saved,restore,digest)
        (saved/'node/artifacts/receipt').write_bytes(b'damaged')
        with self.assertRaises(ValueError):
            r.rehearse(saved,self.root/'broken',digest)
        self.assertEqual(r.members(node),before)

    def test_recovery_interruption_and_link(self):
        from scripts import node_recovery as r
        node = self.recovery_node()
        saved = self.root/'saved'
        before = r.members(node)
        with patch.object(r.shutil,'copyfileobj',side_effect=KeyboardInterrupt):
            with self.assertRaises(KeyboardInterrupt):
                r.snapshot(node,saved)
        self.assertFalse(saved.exists())
        self.assertFalse(list(self.root.glob('.checkpoint-*')))
        self.assertEqual(r.members(node),before)
        (node/'artifacts'/'link').symlink_to(node/'identity/device.key.json')
        with self.assertRaises(ValueError):
            r.snapshot(node,saved)
        self.assertFalse(saved.exists())

    def test_paired_offline_activation(self):
        from scripts import node_activation as activation,node_lifecycle as lifecycle
        node = self.recovery_node()
        home = self.root/'generations'
        (self.root/catalog.CATALOG).write_bytes(catalog.make_catalog(self.root,self.rows))
        stage = lifecycle.stage(home,self.root,'0.2.1',False,False)
        first = activation.activate(home,node,stage['generation'],self.root/'base','0.2.1')
        self.assertEqual(first['state'],'offline-verified')
        self.assertFalse((home/'current/apparat').exists())
        stage = lifecycle.stage(home,self.root,'0.2.1',True,False)
        before = activation.recovery.members(node)
        second = activation.activate(home,node,stage['generation'],self.root/'add-gui','0.2.1')
        self.assertEqual(second['running_health'],'pending')
        self.assertTrue((home/'current/apparat').exists())
        self.assertEqual(before,activation.recovery.members(node))
        self.assertEqual(activation.activate(home,node,stage['generation'],self.root/'repeat','0.2.1')['state'],'already selected')
        with self.assertRaises(ValueError):
            activation.activate(home,node,'0.2.1-headless',self.root/'drop','0.2.1')

    def test_resume_offline_selection(self):
        from scripts import node_activation as a,node_lifecycle as lifecycle
        node = self.recovery_node()
        (self.root/catalog.CATALOG).write_bytes(catalog.make_catalog(self.root,self.rows))
        for phase in ('before-switch','after-switch','after-receipt','changed-root'):
            home = self.root/phase
            saved = self.root/(phase+'-backup')
            target = lifecycle.stage(home,self.root,'0.2.1',True,False)['generation']
            publish = a.publish_pointer
            write = a.write_state
            def interrupt(home,target):
                if phase!='before-switch':
                    publish(home,target)
                raise KeyboardInterrupt
            def interrupted_receipt(home,name,row):
                write(home,name,row)
                if name=='accepted.json':
                    raise KeyboardInterrupt
            mutation = patch.object(a,'publish_pointer',interrupt)
            if phase=='after-receipt':
                mutation = patch.object(a,'write_state',interrupted_receipt)
            with mutation,self.assertRaises(KeyboardInterrupt):
                a.activate(home,node,target,saved,'0.2.1')
            pending = a.report(home,node)
            self.assertTrue(pending['resume'])
            with self.assertRaises(ValueError):
                a.activate(home,node,target,saved,'0.2.1','wrong')
            if phase=='changed-root':
                (node/'artifacts'/'receipt').write_bytes(b'newer job')
                with self.assertRaisesRegex(ValueError,'changed'):
                    a.activate(home,node,target,saved,'0.2.1',pending['resume'])
                self.assertEqual((node/'artifacts'/'receipt').read_bytes(),b'newer job')
                continue
            a.activate(home,node,target,saved,'0.2.1',pending['resume'])
            self.assertEqual(a.report(home,node)['selected'],target)
            self.assertIsNone(a.report(home,node)['resume'])

    def test_catalog_expiry_after_activation(self):
        from scripts import node_activation as a,node_lifecycle as lifecycle,node_service as svc
        node = self.recovery_node()
        home = self.root/'home'
        blob = catalog.make_catalog(self.root,self.rows)
        (self.root/catalog.CATALOG).write_bytes(blob)
        target = lifecycle.stage(home,self.root,'0.2.1',True,False)['generation']
        a.activate(home,node,target,self.root/'saved','0.2.1')
        with patch.object(catalog.time,'time',return_value=catalog.decode(blob)['expires']+1):
            self.assertEqual(svc.installed(home,node)['version'],'0.2.1')
            with self.assertRaises(ValueError):
                lifecycle.stage(home,self.root,'0.2.1',True,False)
            (home/target/'manifest.json').write_bytes(blob+b' ')
            with self.assertRaises(ValueError):
                svc.installed(home,node)

    def test_managed_service_boundaries(self):
        from scripts import node_activation as a,node_lifecycle as lifecycle,node_service as svc
        node = self.recovery_node()
        home = self.root/'app home'
        units = self.root/'units'
        (self.root/catalog.CATALOG).write_bytes(catalog.make_catalog(self.root,self.rows))
        target = lifecycle.stage(home,self.root,'0.2.1',True,False)['generation']
        a.activate(home,node,target,self.root/'saved','0.2.1')
        before = a.recovery.members(node)
        path = units/svc.UNIT
        calls = []
        def manager(*args,**kwargs):
            calls.append(args)
            output = ''
            status = 0
            if 'apparatd.service' in args:
                output='not-found'
            elif 'MainPID' in str(args):
                output='123'
            elif args[0]=='show':
                output='LoadState=not-found'
                if path.exists():
                    output='LoadState=loaded\nFragmentPath='+str(path)+'\nDropInPaths='
            elif args[0]=='is-active' and ('disable','--now',svc.UNIT) in calls:
                status=3
            return subprocess.CompletedProcess(args,status,output,'')
        with patch.object(svc,'manager',manager),patch.object(svc,'status',return_value=dict(DeviceKey='unlocked',Transit='transit_disabled')):
            svc.service(home,node,'relay','install',units,True)
            self.assertFalse(units.exists())
            self.assertFalse(calls)
            result = svc.service(home,node,'relay','install',units)
            self.assertTrue(result['running'])
            self.assertIn('--desktop-service',path.read_text())
            self.assertIn('ConditionPathExists=!',path.read_text())
            self.assertNotIn('linger',str(calls))
            with self.assertRaises(ValueError):
                svc.service(home,node,'worker','remove',units)
            original=path.read_bytes()
            path.write_bytes(original+b'# manual change')
            with self.assertRaises(ValueError):
                svc.service(home,node,'relay','remove',units)
            self.assertTrue(path.exists())
            path.write_bytes(original)
            svc.service(home,node,'relay','remove',units)
            self.assertFalse(path.exists())
            self.assertEqual(before,a.recovery.members(node))
            self.assertTrue((home/'current/apparatd').is_file())
        for unsafe in ('bad%f','bad$HOME','bad\nExecStart=payload'):
            with self.assertRaises(ValueError):
                svc.render(self.root/unsafe,node,'relay')

    def test_managed_upgrade(self):
        from scripts import node_upgrade as u
        node = self.recovery_node()
        home = self.root/'app'
        backup = self.root/'new'
        def stage(version):
            rows = [dict(row,version=version) for row in self.rows]
            (self.root/catalog.CATALOG).write_bytes(catalog.make_catalog(self.root,rows))
            return u.lifecycle.stage(home,self.root,version,True,False)['generation']
        first = stage('0.2.1')
        u.activation.activate(home,node,first,self.root/'old','0.2.1')
        target = stage('0.2.2')
        def apply(allow=True):
            return u.apply(home,node,'relay',target,backup,'0.2.1',allow)
        with (patch.object(u.service,'match_unit',return_value=True),patch.object(u.service,'owner'),
              patch.object(u.service,'manager') as manager,patch.object(u,'drain') as drain,
              patch.object(u,'health',return_value='transit_listening') as health,patch.object(u.time,'sleep')):
            with self.assertRaises(ValueError):
                apply(False)
            drain.assert_not_called()
            with patch.object(u.activation.recovery,'snapshot',side_effect=OSError):
                with self.assertRaises(OSError):
                    apply()
            manager.assert_called_once_with('start',u.service.UNIT)
            self.assertEqual(u.activation.current(home),first)
            manager.reset_mock()
            health.side_effect = ['transit_listening','transit_disabled']
            with self.assertRaises(ValueError):
                apply()
            self.assertEqual(u.activation.current(home),target)
            self.assertTrue((backup/'inventory.json').exists())
            self.assertFalse((home/'health.json').exists())
            self.assertEqual(drain.call_count,2)

    def test_managed_health(self):
        from scripts import node_upgrade as u
        status = dict(PID=12,Role='relay',Version='0.2.1',DeviceKey='unlocked',
                      PersonalUnlocked=False,Transit='transit_listening')
        self.assertEqual(u.validate(status,'relay','12','0.2.1'),'transit_listening')
        for change in (dict(PID=13),dict(Role='worker'),dict(Version='0.2.2'),dict(DeviceKey='missing'),
                       dict(PersonalUnlocked=True),dict(Transit='transit_partial')):
            with self.assertRaises(ValueError):
                u.validate({**status,**change},'relay','12','0.2.1')
