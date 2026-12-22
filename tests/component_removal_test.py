"""Exercise component removal only on disposable offline Linux installations.
Use synthetic signatures, systemd unit contents and a stopped SQLite fixture.
"""
import unittest
from unittest.mock import patch
from scripts import node_lifecycle as lifecycle, node_activation as activation, uninstall
from scripts import linux_manifest as catalog
if __package__:
    from . import linux_manifest_test as fixtures
else:
    import linux_manifest_test as fixtures


class Components(unittest.TestCase):
    def setUp(self):
        fixture = fixtures.SignedLinuxTests()
        self.addCleanup(fixture.doCleanups)
        fixture.setUp()
        self.base = fixture.root
        self.node = fixture.recovery_node()
        self.home = self.base/'generations'
        self.backup = self.base/'backup'
        (self.base/catalog.CATALOG).write_bytes(catalog.make_catalog(self.base,fixture.rows))
        self.desktop = self.stage(True)
        activation.activate(self.home,self.node,self.desktop,self.base/'first','0.2.1')
        self.before = activation.recovery.evidence(self.node)

    def stage(self,gui):
        return lifecycle.stage(self.home,self.base,'0.2.1',gui,False)['generation']

    def remove(self,**kwargs):
        return uninstall.gui_only(self.home,self.node,self.backup,**kwargs)

    def test_offline_selection(self):
        with self.assertRaisesRegex(ValueError,"Stage the matching"):
            self.remove()
        target = self.stage(False)
        with self.assertRaises(ValueError):
            activation.activate(self.home,self.node,target,self.backup,'0.2.1')
        self.assertEqual(self.remove(dry=True)['state'],'planned')
        self.assertFalse(self.backup.exists())
        self.assertEqual(activation.current(self.home),self.desktop)
        with activation.recovery.stopped(self.node),self.assertRaises(ValueError):
            self.remove()
        self.assertEqual(self.remove()['state'],'offline-verified')
        self.assertFalse((self.home/'current/apparat').exists())
        self.assertTrue((self.home/'current/apparatd').exists())
        self.assertEqual(self.remove()['state'],'already headless')
        activation.activate(self.home,self.node,self.desktop,self.base/'again','0.2.1')
        self.assertTrue((self.home/'current/apparat').exists())
        self.assertEqual(self.before,activation.recovery.evidence(self.node))

    def test_resume(self):
        target = self.stage(False)
        publish = activation.publish_pointer
        def interrupt(*args):
            publish(*args)
            raise KeyboardInterrupt
        with patch.object(activation,'publish_pointer',interrupt),self.assertRaises(KeyboardInterrupt):
            self.remove()
        token = activation.report(self.home,self.node)['resume']
        with self.assertRaises(ValueError):
            self.remove(resume='wrong')
        with self.assertRaises(ValueError):
            activation.activate(self.home,self.node,target,self.backup,'0.2.1',token)
        self.assertEqual(self.remove(resume=token)['state'],'offline-verified')
        self.assertEqual(self.before,activation.recovery.evidence(self.node))

    def test_foreign_file(self):
        target = self.stage(False)
        other = self.home/target/'unmanaged'
        other.write_bytes(b'foreign')
        with self.assertRaises(ValueError):
            self.remove()
        self.assertEqual(other.read_bytes(),b'foreign')
        self.assertEqual(activation.current(self.home),self.desktop)
        self.assertFalse(self.backup.exists())

    def offline(self):
        import subprocess
        manager = patch.object(uninstall.service,'manager',return_value=subprocess.CompletedProcess(
            [],0,'LoadState=not-found\nActiveState=inactive\n',''))
        directory = patch.object(uninstall.service,'unit_directory',return_value=self.base/'units')
        self.addCleanup(manager.stop)
        self.addCleanup(directory.stop)
        directory.start()
        return manager.start()

    def test_retention(self):
        manager = self.offline()
        remove = uninstall.node_removal.remove
        preview = remove(self.home,self.node)
        self.assertTrue(all(str(self.home)+'/' in path for path in preview['paths']))
        with self.assertRaises(ValueError):
            remove(self.home,self.node,confirm='cancelled')
        self.assertTrue((self.home/'current/apparat').exists())
        manager.return_value.stdout='LoadState=loaded\nActiveState=active\n'
        with self.assertRaises(ValueError):
            remove(self.home,self.node,confirm=preview['confirmation'])
        manager.return_value.stdout='LoadState=not-found\nActiveState=inactive\n'
        remove(self.home,self.node,confirm=preview['confirmation'])
        self.assertFalse((self.home/'current').is_symlink())
        self.assertFalse((self.home/self.desktop).exists())
        self.assertEqual(self.before,activation.recovery.evidence(self.node))
        target = self.stage(True)
        activation.activate(self.home,self.node,target,self.backup,'0.2.1')
        self.assertTrue((self.home/'current/apparat').is_file())
        self.assertEqual(self.before,activation.recovery.evidence(self.node))

    def test_purge(self):
        self.offline()
        project = self.node/'data/repos/my-project'
        project.mkdir(parents=True)
        extras = [project/'work',self.base/'provider',self.base/'account',self.base/'unrelated.service']
        for item in extras:
            item.write_bytes(b'retained')
        snapshot = activation.recovery.snapshot(self.node,self.backup)
        receipt = snapshot['inventory_sha256']
        remove = uninstall.node_removal.remove
        args = (self.home,self.node,self.backup,receipt)
        with self.assertRaises(ValueError):
            remove(*args[:-1],'wrong')
        preview = remove(*args)
        self.assertTrue((self.node/'data/apparat.db').exists())
        with self.assertRaises(ValueError):
            remove(*args,confirm='cancelled')
        self.assertEqual(activation.current(self.home),self.desktop)
        with activation.recovery.stopped(self.node),self.assertRaises(ValueError):
            remove(*args,confirm=preview['confirmation'])
        saved = self.backup/'node/artifacts/receipt'
        saved.write_bytes(b'tampered')
        with self.assertRaises(ValueError):
            remove(*args,confirm=preview['confirmation'])
        saved.write_bytes(b'committed work')
        remove(*args,confirm=preview['confirmation'])
        self.assertFalse((self.node/'data/apparat.db').exists())
        self.assertFalse((self.node/'identity/device.key.json').exists())
        self.assertTrue((self.backup/'node/identity/device.key.json').exists())
        for item in extras:
            self.assertEqual(item.read_bytes(),b'retained')

    def test_stale_plan(self):
        self.offline()
        remove = uninstall.node_removal.remove
        preview = remove(self.home,self.node)
        (self.node/'artifacts/receipt').write_bytes(b'new work')
        with self.assertRaisesRegex(ValueError,'preview changed'):
            remove(self.home,self.node,confirm=preview['confirmation'])
        self.assertTrue((self.home/'current/apparat').exists())

    def test_interrupted_purge(self):
        from pathlib import Path
        self.offline()
        remove = uninstall.node_removal.remove
        receipt = activation.recovery.snapshot(self.node,self.backup)['inventory_sha256']
        args = (self.home,self.node,self.backup,receipt)
        preview = remove(*args)
        unlink = Path.unlink
        def interrupt(path,*args,**kwargs):
            unlink(path,*args,**kwargs)
            if path==self.node/'data/apparat.db':
                raise KeyboardInterrupt
        with patch.object(Path,'unlink',interrupt),self.assertRaises(KeyboardInterrupt):
            remove(*args,confirm=preview['confirmation'])
        self.assertFalse((self.node/'data/apparat.db').exists())
        self.assertFalse((self.home/'current').is_symlink())
        with self.assertRaises(ValueError):
            remove(*args,confirm=preview['confirmation'])
        restored = self.base/'offline'
        activation.recovery.rehearse(self.backup,restored,receipt)
        self.assertEqual(self.before,activation.recovery.evidence(restored))
        self.home = self.base/'repaired'
        target = self.stage(True)
        activation.activate(self.home,restored,target,self.base/'verified','0.2.1')
        self.assertTrue(uninstall.service.installed(self.home,restored)['gui'])
        self.assertEqual(self.before,activation.recovery.evidence(restored))

    def test_credential_substitution(self):
        self.offline()
        receipt = activation.recovery.snapshot(self.node,self.backup)['inventory_sha256']
        args = (self.home,self.node,self.backup,receipt)
        remove = uninstall.node_removal.remove
        preview = remove(*args)
        key = self.node/'identity/device.key.json'
        outside = self.base/'other-account'
        key.rename(outside)
        key.symlink_to(outside)
        with self.assertRaises(ValueError):
            remove(*args,confirm=preview['confirmation'])
        self.assertEqual(activation.current(self.home),self.desktop)
        self.assertTrue(outside.exists())
