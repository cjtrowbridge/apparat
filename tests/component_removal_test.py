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
