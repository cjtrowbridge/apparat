"""Exercise the embedded Linux responder on a disposable loopback-only grant.
Verify the response status, media type and withdrawal without using a LAN.
"""
import contextlib
import io
import http.client
import importlib.util
import json
import queue
import socket
import sqlite3
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

source = Path(__file__).resolve().parents[1] / "internal/adapters/discovery/linux.py"
spec = importlib.util.spec_from_file_location("linux_discovery", source)
discovery = importlib.util.module_from_spec(spec)
spec.loader.exec_module(discovery)
exec(source.with_name("networks.py").read_text(), discovery.__dict__)


@unittest.skipUnless(hasattr(socket, "SO_BINDTODEVICE"), "Linux device binding required")
class BootstrapTest(unittest.TestCase):
    def test_withdrawal_before_child_start(self):
        rule = "lo/loopback/local/127.0.0.1"
        with contextlib.closing(sqlite3.connect(":memory:")) as db:
            db.execute("create table local_runtime(key text primary key, value text, rev integer)")
            discovery.save(db, [rule], forward=[rule])
            for mesh in (True, False):
                discovery.save(db, [rule] if mesh else [], forward=[])
                with self.subTest(mesh=mesh), patch.object(discovery, "profiles", return_value={rule: ("lo", "127.0.0.1")}), \
                     patch.object(discovery.http.server.ThreadingHTTPServer, "server_bind") as bind, \
                     patch.object(discovery.http.server.ThreadingHTTPServer, "server_activate") as activate:
                    discovery.serve(db, rule, headless=True, mesh=mesh)
                    bind.assert_not_called()
                    activate.assert_not_called()

    def test_withdrawal_between_bind_and_listen(self):
        rule = "lo/loopback/local/127.0.0.1"
        with contextlib.closing(sqlite3.connect(":memory:")) as db:
            db.execute("create table local_runtime(key text primary key, value text, rev integer)")
            discovery.save(db, [rule])
            base = discovery.http.server.ThreadingHTTPServer
            with patch.object(discovery, "profiles", return_value={rule: ("lo", "127.0.0.1")}), \
                 patch.object(base, "server_bind", side_effect=lambda: discovery.save(db, [])) as bind, \
                 patch.object(base, "server_activate") as activate:
                discovery.serve(db, rule)
                bind.assert_called_once()
                activate.assert_not_called()

    def test_replaced_grant_before_listen(self):
        rule = "lo/loopback/local/127.0.0.1"
        with contextlib.closing(sqlite3.connect(":memory:")) as db:
            db.execute("create table local_runtime(key text primary key, value text, rev integer)")
            discovery.save(db,[rule],forward=[rule])
            base = discovery.http.server.ThreadingHTTPServer
            def replace_grant():
                discovery.save(db,[rule])
                discovery.save(db,[rule],forward=[rule])
            with patch.object(discovery,"profiles",return_value={rule:("lo","127.0.0.1")}), \
                 patch.object(base,"server_bind",side_effect=replace_grant), \
                 patch.object(base,"server_activate") as activate:
                initial = discovery.listener_ids(db)
                discovery.serve(db,rule,headless=True,mesh=True)
                activate.assert_not_called()
                current = discovery.listener_ids(db)
                self.assertEqual(initial["in:"+rule],current["in:"+rule])
                self.assertNotEqual(initial["mesh:"+rule],current["mesh:"+rule])

    def test_scoped_responder_and_revocation(self):
        rule = "lo/loopback/local/127.0.0.1"
        ready = queue.Queue()
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        db = sqlite3.connect(Path(directory.name) / "node.sqlite", check_same_thread=False)
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key, value text, rev integer)")
        db.execute("create table project_entries(kind text, body text)")
        self.assertEqual(discovery.grants(db), [])
        discovery.save(db, [rule])
        base = discovery.http.server.ThreadingHTTPServer

        class ObservedServer(base):
            def server_activate(self):
                super().server_activate()
                ready.put(self.server_port)

        with patch.object(discovery, "profiles", return_value={rule: ("lo", "127.0.0.1")}), \
             patch.object(discovery.http.server, "ThreadingHTTPServer", ObservedServer), contextlib.redirect_stdout(io.StringIO()) as signals:
            worker = threading.Thread(target=discovery.serve, args=(db, rule, True), daemon=True)
            worker.start()
            try:
                port = ready.get(timeout=4)
                for method, path, status in (("GET", "/v1", 401), ("GET", "/v1/services", 404),
                                            ("GET", "/v1/health", 404), ("GET", "/v1/projects", 404),
                                            ("POST", "/v1", 405)):
                    client = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
                    try:
                        client.request(method, path)
                        response = client.getresponse()
                        self.assertEqual(response.status, status)
                        self.assertEqual(response.getheader("Content-Type"), "application/json")
                        self.assertEqual(response.getheader("Cache-Control"), "no-store")
                        self.assertEqual(response.getheader("WWW-Authenticate"), "Bearer" if status == 401 else None)
                        code, message = {
                            401: ("authentication_required", "Authentication is needed to use the API."),
                            404: ("not_found", "Resource not found."),
                            405: ("request_rejected", "Request rejected."),
                        }[status]
                        self.assertEqual(json.load(response), {"error": {"code": code, "message": message}})
                    finally:
                        client.close()
            finally:
                discovery.save(db, [rule], False)
                worker.join(4)
            self.assertEqual(signals.getvalue(), "A")
            self.assertFalse(worker.is_alive())
            with self.assertRaises(ConnectionRefusedError):
                socket.create_connection(("127.0.0.1", port), timeout=2)


class PublicationTest(unittest.TestCase):
    def test_claimed_worker_only_answers_exact_service_lookups(self):
        spec = importlib.util.spec_from_file_location("publication", source.with_name("publish.py"))
        publication = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(publication)
        server = Mock()
        server.GetHostNameFqdn.return_value = "worker.local"
        group = Mock()
        with patch.dict(sys.modules, dbus=Mock(ByteArray=bytes)):
            publication.publish_endpoint(group, server, 7, "worker", 1234, False)
            group.AddService.assert_called_once()
            group.reset_mock()
            publication.publish_endpoint(group, server, 7, "worker", 1234, True)
            group.AddService.assert_not_called()
            records = [call.args for call in group.AddRecord.call_args_list]
            self.assertEqual([r[5] for r in records], [33, 16])
            self.assertEqual(records[0][7], b"\0\0\0\0\x04\xd2\x06worker\x05local\0")
            group.Commit.assert_called_once()


class FirstStartTest(unittest.TestCase):
    lan = "ens18/profile/router/192.168.1.130"
    overlay = "tailscale0/tailnet/id/100.64.0.1"

    def run_supervisor(self, db, snapshots, *options):
        with patch.object(discovery, "profiles", side_effect=snapshots), \
             patch.object(discovery.os.path, "exists", side_effect=lambda p: p == "/sys/class/net/ens18/device"), \
             patch.object(discovery, "SOURCE", "", create=True), \
             patch.object(discovery.subprocess, "Popen") as spawn, \
             patch.object(discovery.time, "sleep", side_effect=[None] * (len(snapshots)-1) + [StopIteration]), \
             self.assertRaises(StopIteration):
            discovery.supervise(db, "node.sqlite", *options)
        return spawn

    def test_headless_waits_for_lan_and_honors_saved_policy(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key,value text,rev integer)")
        early = {self.overlay: ("tailscale0", "100.64.0.1")}
        ready = {**early, self.lan: ("ens18", "192.168.1.130")}
        self.run_supervisor(db, [ready]).assert_not_called()
        spawned = self.run_supervisor(db, [early, ready], "headless")
        self.assertEqual(spawned.call_args.args[0][-2:], [self.lan, "headless"])
        self.assertEqual(discovery.grants(db), [self.lan])
        for rules, enabled in (([self.lan], False), ([], False)):
            discovery.save(db, rules, enabled)
            before = db.total_changes
            self.run_supervisor(db, [ready], "headless").assert_not_called()
            self.assertEqual(db.total_changes, before)
            self.assertEqual(discovery.saved(db), rules)
            self.assertFalse(discovery.enabled(db))


    def test_managed_worker_uses_only_existing_inbound_selection(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key,value text,rev integer)")
        available = {self.lan: ("ens18","192.168.1.130"), self.overlay: ("tailscale0","100.64.0.1")}
        self.run_supervisor(db, [available], "managed").assert_not_called()
        self.assertFalse(discovery.grants(db))
        discovery.save(db,[self.overlay],forward=[self.overlay])
        spawned = self.run_supervisor(db, [available], "managed")
        spawned.assert_called_once()
        self.assertEqual(spawned.call_args.args[0][-2:], [self.overlay,"managed"])
        self.assertEqual(discovery.grants(db), [self.overlay])

    def test_concurrent_setup_selection(self):
        with tempfile.TemporaryDirectory() as folder:
            path = str(Path(folder)/"policy.db")
            with contextlib.closing(sqlite3.connect(path)) as db:
                db.execute("create table local_runtime(key text primary key,value text,rev integer)")
                def during_selection():
                    with contextlib.closing(sqlite3.connect(path)) as other:
                        discovery.save(other,[self.overlay],forward=[self.overlay])
                    return {self.lan: ("ens18","192.168.1.130")}
                with patch.object(discovery,"profiles",side_effect=during_selection):
                    discovery.setup_networks(db,["ens18"])
                self.assertEqual(discovery.grants(db),[self.overlay])
                self.assertEqual(discovery.transit(db),[self.overlay])

    def test_rule_edit_scope(self):
        with tempfile.TemporaryDirectory() as folder, patch.object(discovery, "profiles", return_value={
                self.lan: ("ens18","192.168.1.130"), self.overlay: ("tailscale0","100.64.0.1")}):
            path = str(Path(folder)/"policy.db")
            with contextlib.closing(sqlite3.connect(path)) as db:
                db.execute("create table local_runtime(key text primary key,value text,rev integer)")
                def edit(*args):
                    with patch.object(sys,"argv",["worker",args[0],path,*args[1:]]):
                        discovery.main()
                def view():
                    with contextlib.redirect_stdout(io.StringIO()) as stream:
                        discovery.interfaces(db)
                    return json.loads(stream.getvalue())
                discovery.save(db,[self.lan],forward=[self.lan])
                previous = view()
                edit("grant",self.overlay)
                with self.subTest("add inbound"):
                    self.assertCountEqual(discovery.grants(db),[self.lan,self.overlay])
                    self.assertEqual(view()["Transit"],[self.lan])
                with contextlib.redirect_stdout(io.StringIO()) as out:
                    edit("list")
                self.assertEqual(json.loads(out.getvalue())["transit"],[self.lan])
                with self.assertRaises(ValueError):
                    edit("grant","unavailable")
                self.assertCountEqual(discovery.grants(db),[self.lan,self.overlay])
                with self.assertRaises(ValueError):
                    discovery.interfaces(db,previous)
                both = [self.lan,self.overlay]
                discovery.save(db,both,forward=both)
                edit("revoke",self.overlay)
                with self.subTest("withdraw one"):
                    self.assertEqual(discovery.grants(db),[self.lan])
                    self.assertEqual(view()["Transit"],[self.lan])
                discovery.save(db,both,forward=both)
                stale = view()
                edit("revoke",self.overlay)
                discovery.save(db,both,forward=both)
                with self.assertRaises(ValueError):
                    discovery.interfaces(db,stale)
                edit("disable")
                self.assertEqual(view()["Selected"],[])
                self.assertEqual(view()["Transit"],[])
                edit("grant",self.overlay)
                with self.subTest("after disable"):
                    self.assertEqual(view()["Selected"],[self.overlay])
                    self.assertEqual(view()["Transit"],[])

    def test_client_only_without_resolver(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key,value text,rev integer)")
        with patch.object(discovery, "profiles", side_effect=OSError):
            discovery.setup_networks(db, ["none"])
            discovery.setup_networks(db, ["eth0"])
            self.assertFalse(discovery.enabled(db))
            self.assertEqual(discovery.saved(db), [])
            self.assertFalse(discovery.transit(db))

    def test_network_selection_and_upgrade(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key,value text,rev integer)")
        choices = {self.overlay: ("tailscale0", "100.64.0.1"), self.lan: ("ens18", "192.168.1.130")}
        with patch.object(discovery, "profiles", return_value=choices):
            discovery.setup_networks(db, ["tailscale0"])
            discovery.setup_networks(db, ["ens18"])
            self.assertEqual(discovery.grants(db), [self.overlay])
            with contextlib.redirect_stdout(io.StringIO()) as out:
                discovery.interfaces(db)
            state = json.loads(out.getvalue())
            state["Selected"] = ["unknown"]
            with self.assertRaises(ValueError):
                discovery.interfaces(db, state)
            self.assertEqual(discovery.grants(db), [self.overlay])
            self.assertEqual(state["Transit"], [self.overlay])
            discovery.save(db, [self.overlay])
            with contextlib.redirect_stdout(io.StringIO()) as out:
                discovery.interfaces(db)
            state = json.loads(out.getvalue())
            self.assertEqual(state["Transit"], [])
            state["Selected"] = [self.overlay]
            state["Transit"] = [self.lan]
            with self.assertRaises(ValueError):
                discovery.interfaces(db, state)
            state["Transit"] = [self.overlay]
            discovery.interfaces(db, state)
            self.assertEqual(discovery.transit(db), [self.overlay])
            with self.assertRaises(ValueError):
                discovery.interfaces(db, state)
            with contextlib.redirect_stdout(io.StringIO()) as out:
                discovery.interfaces(db)
            state = json.loads(out.getvalue())
            state["Selected"] = []
            state["Transit"] = []
            discovery.interfaces(db, state)
            self.assertFalse(discovery.enabled(db))
            self.assertEqual(discovery.transit(db), [])
            state["Selected"] = [self.lan]
            with self.assertRaises(ValueError):
                discovery.interfaces(db, state)
            self.assertFalse(discovery.enabled(db))


class ScheduleTest(unittest.TestCase):
    def schedule_db(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("create table local_runtime(key text primary key,value text,rev integer)")
        db.execute("create table project_entries(kind text, body text)")
        return db

    @patch.object(discovery.time, "time", return_value=100)
    def test_each_pool_delays_installation(self, _clock):
        for pool in ("Chat Pool", "Project Pool", "Comrade Pool", "Research Pool"):
            with self.subTest(pool=pool):
                db = self.schedule_db()
                db.execute("create table pool_tasks(pool text, state text, lease_until integer)")
                with db:
                    db.execute("insert into pool_tasks values(?, 'queued', 0)", (pool,))
                self.assertFalse(discovery.claim_update(db))
                with db:
                    db.execute("update pool_tasks set state='succeeded'")
                self.assertTrue(discovery.claim_update(db))
                with db:
                    db.execute("insert into pool_tasks values(?, 'queued', 0)", (pool,))
                with self.assertRaises(SystemExit):
                    discovery.update_command(db, "drain", [])
                discovery.update_command(db, "check", [])
                self.assertFalse(discovery.claim_update(db, manual=True))
                with db:
                    discovery.put(db, "drain_requested", 1)
                    db.execute("update pool_tasks set state='running', lease_until=100001 where state='queued'")
                self.assertFalse(discovery.claim_update(db, manual=True))
                with self.assertRaises(SystemExit):
                    discovery.update_command(db, "drain", ["manual"])
                self.assertEqual(discovery.value(db, "installing", "0"), "0")
                with db:
                    db.execute("update pool_tasks set lease_until=100000")
                self.assertTrue(discovery.claim_update(db, manual=True))
                discovery.update_command(db, "drain", ["manual"])
                self.assertEqual(discovery.value(db, "installing", "0"), "1")
                discovery.update_command(db, "result", ["failed"])
                for flag in ("drain_requested", "installing", "manual"):
                    self.assertEqual(discovery.value(db, flag, "missing"), "0")

    def test_request_cadence_and_owner_controls(self):
        db = self.schedule_db()
        self.assertTrue(discovery.claim_update(db, now=100))
        self.assertFalse(discovery.claim_update(db, now=3699))
        self.assertTrue(discovery.claim_update(db, now=3700))
        discovery.update_command(db, "result", ["current"])
        self.assertFalse(discovery.claim_update(db, now=90099))
        self.assertTrue(discovery.claim_update(db, now=90100))
        discovery.update_command(db, "disable", [])
        self.assertFalse(discovery.claim_update(db, now=200000))
        discovery.update_command(db, "check", [])
        with db:
            db.execute("""insert into project_entries values('run','{"State":"running"}')""")
        self.assertFalse(discovery.claim_update(db, manual=True, now=90101))
        with db:
            db.execute("delete from project_entries")
        self.assertTrue(discovery.claim_update(db, manual=True, now=90102))
        self.assertFalse(discovery.claim_update(db, manual=True, now=90103))
        discovery.update_command(db, "enable", [])
        self.assertFalse(discovery.claim_update(db, now=90104))


class BrowserTest(unittest.TestCase):
    def test_avahi_capacity_and_goodbye(self):
        signals = {}
        browser = Mock()
        browser.connect_to_signal.side_effect = lambda key, callback: signals.update({key: callback})
        bus = Mock()
        bus.get_object.return_value = browser
        modules = {"dbus.mainloop.glib": Mock(), "gi.repository": Mock()}
        output = io.StringIO()
        with patch.dict(sys.modules, modules), patch.object(discovery, "avahi", return_value=(bus, Mock())), \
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
