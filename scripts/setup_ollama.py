"""Configure a standalone NVIDIA Docker Ollama service for one active generation per host.
Run locally with Docker access. Existing R720-style containers retain their image, ports,
model volume and environment. Unsupported configuration differences abort before restart.
"""
import argparse
import json
import os
import subprocess
import time
import uuid
from urllib import request


CDI_DEVICE = "nvidia.com/gpu=all"
DEFAULT_MODEL = "qwen3.8:27b"


SETTINGS = {
    "OLLAMA_NUM_PARALLEL": "1",
    "OLLAMA_MAX_LOADED_MODELS": "1",
    "OLLAMA_FLASH_ATTENTION": "1",
    "OLLAMA_KV_CACHE_TYPE": "q8_0",
    "LLAMA_ARG_SPEC_DRAFT_CACHE_TYPE_K": "q8_0",
    "LLAMA_ARG_SPEC_DRAFT_CACHE_TYPE_V": "q8_0",
}


def docker(*args, env=None):
    return subprocess.check_output(["docker", *args], text=True, env=env).strip()


def inspect(name):
    return json.loads(docker("container", "inspect", name))[0]


def environment(container):
    return dict(entry.split("=", 1) for entry in container["Config"]["Env"])


def gpu_mode(host):
    """Recognize only unrestricted all-GPU requests produced by the Docker CLI."""
    requests = host.get("DeviceRequests") or []
    if len(requests) != 1:
        return None
    device = requests[0]
    if device.get("Options"):
        return None
    driver = device.get("Driver")
    if driver == "cdi" and device.get("DeviceIDs") == [CDI_DEVICE]:
        return "cdi"
    if driver in ("", "nvidia") and device.get("Count") == -1:
        if not device.get("DeviceIDs") and device.get("Capabilities") == [["gpu"]]:
            return "legacy"
    return None


def published_url(name):
    """Resolve a Docker-published Ollama port from the running container."""
    ports = inspect(name)["NetworkSettings"]["Ports"].get("11434/tcp") or []
    if not ports:
        raise ValueError("No published Ollama port. Specify --api-url for the client route.")
    address = ports[0]["HostIp"] or "127.0.0.1"
    if address == "0.0.0.0":
        address = "127.0.0.1"
    if address == "::":
        address = "::1"
    if ":" in address:
        address = f"[{address}]"
    return f"http://{address}:{ports[0]['HostPort']}"


def api_json(url, path, payload=None):
    """Call the operator-selected Ollama endpoint with a bounded timeout."""
    data = None
    if payload is not None:
        data = json.dumps(payload).encode()
    headers = {"Content-Type": "application/json"}
    call = request.Request(url.rstrip("/") + path, data=data, headers=headers)
    with request.urlopen(call, timeout=120) as response:
        return json.load(response)


def verify_inference(name, args):
    """Check a short chat and full GPU placement for the same model."""
    url = args.api_url or published_url(name)
    model = args.model
    if ":" not in model.rsplit("/", 1)[-1]:
        model += ":latest"
    if args.pull_model:
        subprocess.run(["docker", "exec", name, "ollama", "pull", model], check=True)
    print(f"Checking chat and GPU placement for {model} at {url}", flush=True)
    result = api_json(url, "/api/chat", {
        "model": model, "messages": [{"role": "user", "content": "Say OK"}],
        "stream": False, "think": False, "options": {"num_predict": 2},
    })
    if result.get("done") is not True or not result.get("eval_count", 0):
        raise ValueError("Ollama did not complete the verification chat")
    models = api_json(url, "/api/ps").get("models", [])
    for loaded in models:
        if loaded.get("name") == model and loaded.get("size", 0) > 0:
            if loaded.get("size_vram") == loaded["size"]:
                print(f"Verified {model}: {loaded['size_vram']} bytes on GPU")
                return
    raise ValueError(f"Expected full GPU placement for {model} at {url}")


def compare(original, candidate):
    for group in ("HostConfig", "Config"):
        before, after = original[group].copy(), candidate[group].copy()
        if group == "HostConfig":
            if gpu_mode(before) == "legacy" and gpu_mode(after) == "cdi":
                before["DeviceRequests"] = after["DeviceRequests"]
            # Docker can serialize the default OOM-killer setting as null or false.
            if before.get("OomKillDisable") is None and after.get("OomKillDisable") is False:
                before["OomKillDisable"] = False
            if after.get("OomKillDisable") is None and before.get("OomKillDisable") is False:
                after["OomKillDisable"] = False
        if group == "Config":
            before.pop("Env")
            after.pop("Env")
            if before["Hostname"] == original["Id"][:12] and after["Hostname"] == candidate["Id"][:12]:
                before.pop("Hostname")
                after.pop("Hostname")
            before["Image"] = original["Image"]
            after["Image"] = candidate["Image"]
        changed = [k for k in before.keys() | after.keys() if before.get(k) != after.get(k)]
        if changed:
            raise ValueError("Existing deployment differs in " + ", ".join(sorted(changed)))


def ready(name):
    for _ in range(60):
        probe = subprocess.run(["docker", "exec", name, "ollama", "list"], capture_output=True, timeout=10)
        if probe.returncode == 0:
            return
        time.sleep(1)
    raise ValueError("Ollama did not become ready")


def configure(args):
    existing = docker("container", "ls", "-a", "--filter", "name=^/ollama$", "--format", "{{.ID}}")
    old = inspect(existing) if existing else None
    settings = SETTINGS.copy()
    if args.cache_ram_mib:
        settings["LLAMA_ARG_CACHE_RAM"] = str(args.cache_ram_mib)
    if old:
        if args.publish or args.image:
            raise ValueError("Existing service retains its ports and image. Omit --publish and --image.")
        env = environment(old)
        if not old["State"]["Running"]:
            raise ValueError("Existing Ollama container is stopped")
        mode = gpu_mode(old["HostConfig"])
        if mode is None:
            raise ValueError("Unsupported GPU device request. Preserve host-specific GPU selection.")
        if mode == "cdi" and all(env.get(k) == v for k, v in settings.items()):
            ready("ollama")
            verify_inference("ollama", args)
            print("Running Ollama already has the requested settings")
            return
        ports = old["HostConfig"]["PortBindings"] or {}
        if set(ports) != {"11434/tcp"} or old["HostConfig"]["NetworkMode"] not in ("bridge", "default"):
            raise ValueError("Unsupported network layout. Apply the settings in the host deployment.")
        publish = []
        for bind in ports["11434/tcp"]:
            ip = bind["HostIp"]
            if ":" in ip:
                ip = f"[{ip}]"
            prefix = ip + ":" if ip else ""
            publish.append(prefix + bind["HostPort"] + ":11434")
        image = old["Image"]
    else:
        if not args.publish or not args.image:
            raise ValueError("New deployment requires --image and --publish")
        image, publish = args.image, args.publish
        env = {"NVIDIA_DRIVER_CAPABILITIES": "compute,utility", "OLLAMA_VULKAN": "0"}
    env.update(settings)
    name = "ollama-setup-candidate"
    backup = "ollama-previous-" + uuid.uuid4().hex[:12]
    print("Checking Docker CDI access before replacing the service", flush=True)
    devices = docker("run", "--rm", "--device", CDI_DEVICE, "--entrypoint",
                     "nvidia-smi", image, "-L")
    if not any(line.startswith("GPU ") for line in devices.splitlines()):
        raise ValueError("CDI probe could not enumerate an NVIDIA GPU")
    cmd = ["create", "--name", name, "--restart", "unless-stopped", "--device", CDI_DEVICE,
           "-v", "ollama:/root/.ollama"]
    for port in publish:
        cmd.extend(["-p", port])
    for key in env:
        cmd.extend(["-e", key])
    candidate = docker(*cmd, image, env={**os.environ, **env})
    renamed = False
    stopped = False
    try:
        created = inspect(candidate)
        if gpu_mode(created["HostConfig"]) != "cdi":
            raise ValueError("Candidate lacks the requested CDI device")
        if old:
            compare(old, created)
            if environment(created) != env or any(m["Type"] != "volume" or m["Name"] != "ollama"
                                                   for m in old["Mounts"]):
                raise ValueError("Container environment or model volume mismatch")
            docker("stop", old["Id"])
            stopped = True
            docker("rename", old["Id"], backup)
            renamed = True
        docker("rename", candidate, "ollama")
        docker("start", candidate)
        ready(candidate)
        verify_inference(candidate, args)
    except BaseException:
        docker("rm", "-f", candidate)
        if renamed:
            docker("rename", old["Id"], "ollama")
        if stopped:
            docker("start", old["Id"])
        raise
    if old:
        print("Previous stopped container retained as", backup)
    print("Ollama ready:", ", ".join(f"{k}={v}" for k, v in settings.items()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", help="Docker image for a new service, preferably pinned by digest")
    parser.add_argument("--publish", action="append", help="Docker port mapping for a new service (repeatable)")
    parser.add_argument("--cache-ram-mib", type=int, help="Explicit machine-specific runner cache RAM limit")
    parser.add_argument("--api-url", help="Client-facing Ollama base URL, including any proxy")
    parser.add_argument("--model", default=DEFAULT_MODEL,
                        help=f"Model expected to fit fully on GPU (default: {DEFAULT_MODEL})")
    parser.add_argument("--pull-model", action="store_true",
                        help="Pull the verification model into the persistent volume first")
    args = parser.parse_args()
    if args.cache_ram_mib is not None and args.cache_ram_mib <= 0:
        parser.error("--cache-ram-mib must be positive")
    try:
        configure(args)
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        parser.exit(1, f"Ollama setup failed: {error}\n")
