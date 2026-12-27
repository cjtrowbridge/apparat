"""Exercise Linux discovery without altering host interfaces.
Use a mocked Avahi bus and selected link state, plus real loopback negative controls.
"""
import contextlib
import io
import json
import os
import socket
import sys
import unittest
from pathlib import Path
from unittest.mock import Mock, patch
from types import SimpleNamespace

source = Path(__file__).resolve().parents[1] / "internal/adapters/discovery/networks.py"
discovery = SimpleNamespace(socket=socket, os=os, json=json, TYPE="_apparat._tcp", avahi=None)
exec(source.read_text(), vars(discovery))


class BrowserTest(unittest.TestCase):
    def test_avahi_capacity_and_goodbye(self):
        signals = {}
        browser = Mock()
        browser.connect_to_signal.side_effect = lambda key, callback: signals.update({key: callback})
        bus = Mock()
        bus.get_object.return_value = browser
        modules = {"dbus.mainloop.glib": Mock(), "gi.repository": Mock()}
        output = io.StringIO()
        with patch.object(discovery, "multicast_active", return_value=True), patch.dict(sys.modules, modules), patch.object(discovery, "avahi", return_value=(bus, Mock())), \
             patch.object(socket, "if_nametoindex", return_value=7), contextlib.redirect_stdout(output):
            discovery.browse("fixture")

            def emit(name, proto=0, add=True, index=7, flags=0):
                signals["ItemNew" if add else "ItemRemove"](index, proto, name, discovery.TYPE, "local", flags)
                return json.loads(output.getvalue().splitlines()[-1])

            for i in range(128):
                emit("host" + str(i))
            self.assertEqual(len(emit("host1")), 128)
            self.assertEqual(len(emit("host2", flags=8)), 128)
            self.assertEqual(len(emit("host129")), 128)
            self.assertEqual(len(emit("host1", add=False)), 127)
            self.assertEqual(len(emit("bad host")), 127)
            self.assertEqual(len(emit("wrongnet", index=8)), 127)
            self.assertEqual(len(emit("HOST2", proto=1)), 127)
            self.assertEqual(len(emit("host2", add=False)), 127)
            self.assertEqual(len(emit("host2", proto=1, add=False)), 126)

    def test_multicast_loss(self):
        for idle in (True, False):
            signals = {}
            browser = Mock()
            browser.connect_to_signal.side_effect = lambda key, fn: signals.update({key: fn})
            bus = Mock()
            bus.get_object.return_value = browser
            gi = Mock()
            modules = {"dbus.mainloop.glib": Mock(), "gi.repository": gi}
            with patch.dict(sys.modules, modules), patch.object(discovery, "avahi", return_value=(bus, Mock())), \
                 patch.object(socket, "if_nametoindex", return_value=7), contextlib.redirect_stdout(io.StringIO()) as out, \
                 patch.object(discovery, "multicast_active") as active:
                active.return_value = False
                discovery.browse("fixture")
                bus.get_object.assert_not_called()
                active.return_value = True
                discovery.browse("fixture")
                signals["ItemNew"](7, 0, "first", discovery.TYPE, "local", 0)
                self.assertEqual(json.loads(out.getvalue().splitlines()[-1]), ["first"])
                active.return_value = False
                if idle:
                    self.assertFalse(gi.GLib.timeout_add_seconds.call_args.args[1]())
                else:
                    signals["ItemNew"](7, 0, "late", discovery.TYPE, "local", 0)
                self.assertEqual(json.loads(out.getvalue().splitlines()[-1]), [])
                active.return_value = True
                signals["ItemNew"](7, 0, "stale", discovery.TYPE, "local", 0)
                self.assertEqual(json.loads(out.getvalue().splitlines()[-1]), [])
                gi.GLib.MainLoop.return_value.quit.assert_called_once()

    @unittest.skipUnless(sys.platform.startswith("linux"), "Linux interface flags")
    def test_network_index(self):
        self.assertFalse(discovery.multicast_active("lo", socket.if_nametoindex("lo") + 1))
        self.assertFalse(discovery.multicast_active("missing-fixture", 1))
