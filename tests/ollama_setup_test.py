"""Exercise GPU Docker setup decisions without privileges or an Ollama download.
Verify new-host arguments, idempotence and preflight rejection of networking changes.
"""
import unittest
from types import SimpleNamespace
from unittest.mock import patch

from scripts import setup_ollama as setup


class OllamaSetupTests(unittest.TestCase):
    def test_fresh_host(self):
        args = SimpleNamespace(image="fixture", publish=["192.0.2.10:11434:11434"], cache_ram_mib=None)
        with patch.object(setup, "docker", return_value="") as docker, patch.object(
                setup, "ready"), patch.object(setup, "inspect", return_value={"Id": "new"}):
            setup.configure(args)
        create = next(call for call in docker.call_args_list if call.args[0] == "create")
        self.assertIn(args.publish[0], create.args)
        env = create.kwargs["env"]
        for key in ["OLLAMA_MAX_LOADED_MODELS", "OLLAMA_NUM_PARALLEL", "OLLAMA_FLASH_ATTENTION"]:
            self.assertEqual(env[key], "1")
        for key in ["OLLAMA_KV_CACHE_TYPE", "LLAMA_ARG_SPEC_DRAFT_CACHE_TYPE_K", "LLAMA_ARG_SPEC_DRAFT_CACHE_TYPE_V"]:
            self.assertEqual(env[key], "q8_0")

    def test_existing_configured_container_keeps_running(self):
        old = {"Config": {"Env": [f"{k}={v}" for k, v in setup.SETTINGS.items()]}, "State": {"Running": True}}
        args = SimpleNamespace(image=None, publish=None, cache_ram_mib=None)
        with patch.object(setup, "docker", return_value="existing") as docker, patch.object(
                setup, "ready") as ready, patch.object(setup, "inspect", return_value=old):
            setup.configure(args)
        self.assertEqual(docker.call_count, 1)
        ready.assert_called_once_with("ollama")

    def test_port_change_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "PortBindings"):
            setup.compare({"HostConfig": {"PortBindings": {"11434/tcp": []}}},
                          {"HostConfig": {"PortBindings": {}}})
