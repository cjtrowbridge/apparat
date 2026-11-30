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


def compare(original, candidate):
    for group in ("HostConfig", "Config"):
        before, after = original[group].copy(), candidate[group].copy()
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
        if all(env.get(k) == v for k, v in settings.items()):
            ready("ollama")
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
    cmd = ["create", "--name", name, "--restart", "unless-stopped", "--gpus", "all",
           "-v", "ollama:/root/.ollama"]
    for port in publish:
        cmd.extend(["-p", port])
    for key in env:
        cmd.extend(["-e", key])
    docker(*cmd, image, env={**os.environ, **env})
    renamed = False
    stopped = False
    candidate = inspect(name)["Id"]
    try:
        created = inspect(candidate)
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
    args = parser.parse_args()
    if args.cache_ram_mib is not None and args.cache_ram_mib <= 0:
        parser.error("--cache-ram-mib must be positive")
    try:
        configure(args)
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        parser.exit(1, f"Ollama setup failed: {error}\n")
