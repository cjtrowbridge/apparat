"""Install the qualified Linux amd64 or arm64 worker and reserve its first claim for the installer.
Run on the admin's Linux amd64 or arm64 Apparat workstation using a trusted SSH host alias.
"""
import argparse
import hashlib
import json
import os
import platform
import re
import shlex
import shutil
import subprocess
import sys
from pathlib import Path

if __package__:
    from .trashcan_acceptance import OPTIONS
else:
    from trashcan_acceptance import OPTIONS

ROOT = Path(__file__).resolve().parents[1]
INSTALL = r'''
set -eu
umask 077
test "$(uname -sm)" = "$3"
systemctl --user show-environment >/dev/null
mkdir -p "$HOME/.local/bin"
cd "$HOME/.local/bin"
exec 9>.apparat-install.lock
flock -x 9
tmp=$(mktemp -d .apparat-install.XXXXXXXX)
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/apparatd"
printf '%s  %s\n' "$1" "$tmp/apparatd" | sha256sum -c - >/dev/null
chmod 700 "$tmp/apparatd"
"$tmp/apparatd" --runtime-dir "$tmp/test" --smoke-test >/dev/null
if ! "$tmp/apparatd" trust-host >/dev/null 2>&1; then
    "$tmp/apparatd" identity-setup --generate-if-missing
fi
if ! systemctl --user is-active --quiet apparatd.service; then
    "$tmp/apparatd" --services >/dev/null
fi
"$tmp/apparatd" trust-host --install "$2"
if [ "$#" -gt 3 ]; then
    shift 3
    "$tmp/apparatd" network-setup "$@"
fi
changed=0
if ! cmp -s "$tmp/apparatd" apparatd; then
    mv -f "$tmp/apparatd" apparatd
    changed=1
fi
if ! systemctl --user cat apparatd.service >/dev/null 2>&1; then
    units="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
    mkdir -p "$units"
    cat > "$tmp/apparatd.service" <<'UNIT'
[Unit]
Description=Apparat headless cluster worker
After=network.target

[Service]
ExecStart=%h/.local/bin/apparatd
Restart=on-failure
RestartSec=5
UMask=0077

[Install]
WantedBy=default.target
UNIT
    install -m 600 "$tmp/apparatd.service" "$units/apparatd.service"
    systemctl --user daemon-reload
fi
loginctl enable-linger "$(id -un)"
systemctl --user enable apparatd.service
if [ "$changed" = 1 ]; then
    systemctl --user restart apparatd.service
else
    systemctl --user start apparatd.service
fi
systemctl --user is-active --quiet apparatd.service
'''


def qualified_worker(system_machine, report):
    arch = {"Linux x86_64": "amd64", "Linux aarch64": "arm64"}.get(system_machine)
    if not arch:
        raise ValueError(f"Unsupported worker platform {system_machine!r}")
    target = f"linux/{arch}/apparatd"
    binary = ROOT / "releases" / target / "latest"
    with binary.open("rb") as stream:
        digest = hashlib.file_digest(stream, "sha256").hexdigest()
    if not any(t["name"] == target and t["state"] == "passed" and t.get("sha256") == digest
               for t in report["targets"]):
        raise ValueError(f"{target} does not match its qualified release")
    return binary, digest


def installer_ssh(host):
    env = os.environ.copy()
    options = list(OPTIONS)
    helper = shutil.which(env.get("SSH_ASKPASS") or "ssh-askpass")
    if helper and (env.get("DISPLAY") or env.get("WAYLAND_DISPLAY")):
        # Only OpenSSH and the desktop helper handle the private key passphrase.
        options.remove("-oBatchMode=yes")
        options += ["-oBatchMode=no", "-oAddKeysToAgent=yes", "-oPasswordAuthentication=no",
                    "-oKbdInteractiveAuthentication=no"]
        env.update(SSH_ASKPASS=helper, SSH_ASKPASS_REQUIRE="force")
    return ["ssh", *options, "--", host], env


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("host", help="SSH destination for the worker service account")
    parser.add_argument("--interface", action="append", default=[], help="First setup only. Repeat for each worker interface, or specify none for client only. Existing grants are preserved.")
    args = parser.parse_args()
    ssh, env = installer_ssh(args.host)
    remote = subprocess.check_output([*ssh, "uname -sm"], env=env, stdin=subprocess.DEVNULL, text=True).strip()
    report = json.loads((ROOT / "releases/verified.json").read_text())
    try:
        binary, digest = qualified_worker(remote, report)
        local, _ = qualified_worker(f"{platform.system()} {platform.machine()}", report)
    except (ValueError, OSError) as error:
        parser.exit(1, f"{error}\n")
    owner = subprocess.check_output([local, "user-fingerprint"], text=True).strip()
    if not re.fullmatch(r"[A-Za-z0-9_-]{43}", owner):
        parser.exit(1, "Invalid installing identity.\n")
    if not args.interface and sys.stdin.isatty():
        probe = 'if ! "$HOME/.local/bin/apparatd" trust-host >/dev/null 2>&1; then ip -brief -4 addr show; fi'
        choices = subprocess.check_output([*ssh, probe], env=env, stdin=subprocess.DEVNULL, text=True).strip()
        if choices:
            print("Select network interfaces for Apparat to use on", args.host)
            print(choices)
            args.interface = input("Space-separated interface names, none, or Enter for the first eligible LAN: ").split()
    command = shlex.join(["sh", "-c", INSTALL, "install-worker", digest, owner, remote, *args.interface])
    with binary.open("rb") as stream:
        subprocess.run([*ssh, command], stdin=stream, env=env, check=True)
    print("Worker installed. Open Cluster → Add New Device to claim it.")


if __name__ == "__main__":
    main()
