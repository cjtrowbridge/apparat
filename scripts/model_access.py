"""Check or install a boot-persistent read-only view of Ollama blobs.
Only the standard local Docker volume is supported. Keep keys outside the view.
"""
import argparse
import grp
import json
import os
from pathlib import Path
import pwd
import stat
import subprocess
import sys


def check_account(user):
    account = pwd.getpwnam(user)
    group = grp.getgrgid(account.pw_gid)
    if not account.pw_uid or not account.pw_gid or group.gr_name != user:
        raise ValueError("Requires a non-root account with a private primary group")
    if set(group.gr_mem) - {user} or any(
            u.pw_gid == group.gr_gid and u.pw_name != user for u in pwd.getpwall()):
        raise ValueError("The requested primary group has other members")
    return account


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def source_path():
    mounts = json.loads(command("/usr/bin/docker", "--host", "unix:///var/run/docker.sock",
                                "inspect", "--type", "container", "--format",
                                "{{json .Mounts}}", "ollama"))
    volume = Path("/var/lib/docker/volumes/ollama/_data")
    if not any(m["Destination"] == "/root/.ollama" and m["Type"] == "volume" and
               m["Name"] == "ollama" and m["Source"] == str(volume) for m in mounts):
        raise ValueError("Expected the standard local ollama volume")
    source = volume / "models/blobs"
    for directory in (source, *source.parents):
        info = directory.lstat()
        if not stat.S_ISDIR(info.st_mode) or info.st_uid or info.st_mode & 0o022:
            raise ValueError(f"Unsafe directory {directory}")
    return source


def unit_text(source, target, gid):
    return f"""[Unit]
Description=Apparat read-only local model blobs for UID {target.parent.name}
After=docker.service
RequiresMountsFor={source}

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStartPre=/usr/bin/install -d -m 0755 -o root -g root /run/apparat-models
ExecStartPre=/usr/bin/install -d -m 0710 -o root -g {gid} {target.parent}
ExecStartPre=/usr/bin/mkdir -p {target}
ExecStartPre=/usr/bin/test ! -L {target}
ExecStartPre=/usr/bin/test ! -L {source}
ExecStartPre=/usr/bin/test ! -L {source.parent}
ExecStart=/usr/bin/mount -o bind,ro,nosuid,nodev,noexec {source} {target}
ExecStop=/usr/bin/umount {target}

[Install]
WantedBy=multi-user.target
"""


def setup(user, install):
    if os.geteuid() != 0:
        raise ValueError("Run with sudo to inspect the Docker volume")
    account = check_account(user)
    source = source_path()
    target = Path("/run/apparat-models") / str(account.pw_uid) / "blobs"
    unit = Path("/etc/systemd/system") / f"apparat-models-{account.pw_uid}.service"
    text = unit_text(source, target, account.pw_gid)
    print(f"{source} -> {target} for {user}", flush=True)
    for directory in (target.parent.parent, target.parent, target):
        if directory.is_symlink():
            raise ValueError(f"Unexpected symlink at {directory}")
        if directory.exists():
            info = directory.stat()
            if not directory.is_dir() or info.st_uid or info.st_mode & 0o022:
                raise ValueError(f"Unsafe view directory {directory}")
    if unit.is_symlink() or unit.exists() and unit.read_text() != text:
        raise ValueError("Refusing to overwrite an unrelated unit")
    if target.is_mount() or subprocess.run(
            ["/usr/bin/mountpoint", "-q", str(target)]).returncode == 0:
        if not unit.exists() or not target.samefile(source):
            raise ValueError("Unexpected existing mount")
    if install:
        if not unit.exists():
            with unit.open("x") as stream:
                stream.write(text)
        command("/usr/bin/systemctl", "daemon-reload")
        command("/usr/bin/systemctl", "enable", "--now", unit.name)
    flags = command("/usr/bin/findmnt", "-n", "-o", "OPTIONS", "-M", str(target))
    if not target.samefile(source) or not {"ro", "nosuid", "nodev", "noexec"} <= set(flags.split(",")):
        raise ValueError("Missing or unsafe model mount")
    command("/usr/sbin/runuser", "-u", user, "--", "/usr/bin/test", "-r", str(target))
    command("/usr/bin/systemctl", "is-enabled", unit.name)
    command("/usr/bin/systemctl", "is-active", unit.name)
    print(f"Verified {unit.name} {flags}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--user", required=True, help="Local unprivileged apparatd account")
    parser.add_argument("--install", action="store_true",
                        help="Create and start the systemd unit. Default only verifies it.")
    args = parser.parse_args()
    os.environ["PATH"] = "/usr/sbin:/usr/bin:/sbin:/bin"
    try:
        setup(args.user, args.install)
    except (KeyError, OSError, ValueError, subprocess.CalledProcessError) as exc:
        sys.exit(f"Model view failed: {exc}")


if __name__ == "__main__":
    main()
