"""Provision and inspect the Debian amd64 to Linux ARM64 GUI cross toolchain.
The explicit bootstrap option uses Debian multiarch packages and refuses package removals.
"""
import argparse
import os
from pathlib import Path
import platform
import shutil
import subprocess

LIBS = ('libx11-dev', 'libxcursor-dev', 'libxrandr-dev', 'libxinerama-dev', 'libxi-dev',
        'libxxf86vm-dev', 'libgl-dev', 'libasound2-dev', 'libgl1-mesa-dri', 'libglx-mesa0')
PACKAGES = ['g++-aarch64-linux-gnu', 'qemu-user', *(f'{lib}:arm64' for lib in LIBS)]


def install():
    if platform.machine() != 'x86_64' or not Path('/etc/debian_version').exists():
        raise ValueError('Linux ARM64 cross bootstrap requires Debian amd64')
    print('Preparing Debian ARM64 cross-compiler, GUI libraries and emulator', flush=True)
    admin = [] if os.getuid() == 0 else ['sudo']
    subprocess.run([*admin, 'dpkg', '--add-architecture', 'arm64'], check=True)
    apt = [*admin, 'apt-get']
    subprocess.run([*apt, 'update'], check=True)
    subprocess.run([*apt, 'install', '--no-install-recommends', '--no-remove', '-y', *PACKAGES], check=True)


def missing(target='apparat'):
    if target == 'apparatd':
        return [] if shutil.which('qemu-aarch64') else ['missing qemu-aarch64']
    reasons = [f'missing {tool}' for tool in ('aarch64-linux-gnu-gcc', 'aarch64-linux-gnu-g++', 'qemu-aarch64')
               if not shutil.which(tool)]
    for name in ('libX11.so', 'libXcursor.so', 'libXrandr.so', 'libXinerama.so', 'libXi.so',
                 'libXxf86vm.so', 'libGL.so', 'libasound.so', 'libGLX_mesa.so.0'):
        if not (Path('/usr/lib/aarch64-linux-gnu')/name).exists():
            reasons.append(f'missing ARM64 {name}')
    return reasons


if __name__ == '__main__':
    argparse.ArgumentParser(description=__doc__).parse_args()
    issues = missing()
    print('\n'.join(issues) if issues else 'Linux ARM64 cross prerequisites available')
    raise SystemExit(bool(issues))
