"""Exercise GPU Docker setup decisions without privileges or an Ollama download.
Verify new-host arguments, idempotence and preflight rejection of networking changes.
"""
import unittest
from types import SimpleNamespace
from unittest.mock import call, patch

from scripts import setup_ollama as setup


class OllamaSetupTests(unittest.TestCase):
    def setUp(self):
        self.args = SimpleNamespace(image=None, publish=None, cache_ram_mib=None,
                                    model="fixture:latest", api_url="http://fixture", pull_model=False)
        self.cdi = {"Driver": "cdi", "DeviceIDs": [setup.CDI_DEVICE]}
        self.legacy = {"Driver": "", "Count": -1, "Capabilities": [["gpu"]]}
        self.old = self.container("old", self.legacy)
        self.new = self.container("new", self.cdi)

    def container(self, name, device):
        return {
            "Id": name, "Image": "image-id", "State": {"Running": True},
            "Config": {"Env": [f"{k}={v}" for k, v in setup.SETTINGS.items()],
                       "Hostname": name, "Image": "image-id"},
            "HostConfig": {"DeviceRequests": [device], "NetworkMode": "bridge",
                           "PortBindings": {"11434/tcp": [{"HostIp": "127.0.0.1",
                                                           "HostPort": "11434"}]}},
            "Mounts": [{"Type": "volume", "Name": "ollama"}],
        }

    def configure(self, existing, probe="GPU 0: Tesla", failure=None):
        def docker_result(*args, **kwargs):
            return {"container": existing, "run": probe, "create": "new"}.get(args[0], "")

        self.docker = self.enterContext(patch.object(setup, "docker", side_effect=docker_result))
        self.enterContext(patch.object(setup, "inspect", side_effect=lambda name:
                                      self.old if name == "old" else self.new))
        self.enterContext(patch.object(setup, "ready"))
        self.verify = self.enterContext(patch.object(setup, "verify_inference", side_effect=failure))
        setup.configure(self.args)

    def test_fresh_host(self):
        self.args.image = "fixture"
        self.args.publish = ["192.0.2.10:11434:11434"]
        self.configure("")
        create = next(item for item in self.docker.call_args_list if item.args[0] == "create")
        self.assertIn(self.args.publish[0], create.args)
        self.assertIn(setup.CDI_DEVICE, create.args)
        self.assertNotIn("--gpus", create.args)
        for key, value in setup.SETTINGS.items():
            self.assertEqual(create.kwargs["env"][key], value)
        self.verify.assert_called_once_with("new", self.args)

    def test_existing_cdi_checks_gpu_without_restart(self):
        self.old = self.container("old", self.cdi)
        self.configure("old")
        self.assertEqual(self.docker.call_count, 1)
        self.verify.assert_called_once_with("ollama", self.args)

    def test_migrates_legacy_even_when_settings_match(self):
        self.old["HostConfig"]["OomKillDisable"] = None
        self.new["HostConfig"]["OomKillDisable"] = False
        self.configure("old")
        self.assertIn(call("stop", "old"), self.docker.call_args_list)
        self.verify.assert_called_once_with("new", self.args)

    def test_gpu_probe_failure_leaves_old_service_running(self):
        with self.assertRaisesRegex(ValueError, "CDI probe"):
            self.configure("old", probe="No devices found")
        self.assertNotIn(call("stop", "old"), self.docker.call_args_list)

    def test_restricted_gpu_selection_is_preserved(self):
        self.old["HostConfig"]["DeviceRequests"][0]["DeviceIDs"] = ["GPU-specific"]
        with self.assertRaisesRegex(ValueError, "Unsupported GPU"):
            self.configure("old")
        self.assertEqual(self.docker.call_count, 1)

    def test_failed_inference_restores_old_container(self):
        with self.assertRaisesRegex(ValueError, "CPU"):
            self.configure("old", failure=ValueError("CPU"))
        calls = self.docker.call_args_list
        self.assertIn(call("rm", "-f", "new"), calls)
        self.assertEqual(calls[-2:], [call("rename", "old", "ollama"), call("start", "old")])

    def test_api_checks_selected_model_on_client_route(self):
        chat = {"done": True, "eval_count": 1}
        for vram in (0, 8, 16):
            models = [{"name": "other", "size": 16, "size_vram": 16},
                      {"name": self.args.model, "size": 16, "size_vram": vram}]
            with self.subTest(vram=vram), patch.object(
                    setup, "api_json", side_effect=[chat, {"models": models}]) as api:
                if vram == 16:
                    setup.verify_inference("new", self.args)
                else:
                    with self.assertRaisesRegex(ValueError, "full GPU placement"):
                        setup.verify_inference("new", self.args)
                self.assertEqual(api.call_args_list[0].args[:2], (self.args.api_url, "/api/chat"))
                self.assertEqual(api.call_args.args, (self.args.api_url, "/api/ps"))

    def test_port_change_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "PortBindings"):
            setup.compare({"HostConfig": {"PortBindings": {"11434/tcp": []}}},
                          {"HostConfig": {"PortBindings": {}}})
