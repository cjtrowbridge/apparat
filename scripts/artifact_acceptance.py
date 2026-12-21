"""Exercise built Apparat artifacts with isolated runtime data.
Linux GUI validation runs inside a dedicated virtual display; Android uses
only the authorized Pixel 4a, preserves data and records the rendered screen.
"""
import argparse
import ctypes
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import time
import shutil


def android_device_reason():
    """Return the reason physical testing must wait, or an empty string when available."""
    adb = shutil.which('adb')
    if not adb:
        return 'System ADB unavailable; canonical Pixel 4a qualification is not possible'
    try:
        listing = subprocess.check_output([adb, 'devices', '-l'], text=True, timeout=10)
    except (OSError, subprocess.SubprocessError):
        return 'Cannot inspect canonical Pixel 4a authorization through system ADB'
    devices = re.findall(r'^(\S+)\s+device\s+.*\bmodel:Pixel_4a\b', listing, re.M)
    if '08051JEC218861' not in devices:
        return 'Canonical authorized Pixel 4a 08051JEC218861 unavailable for APK qualification'
    return ''


def run(*args, **kwargs):
    return subprocess.check_output(args, timeout=kwargs.pop('timeout', 90), **kwargs)


def check_projects(path):
    from PIL import Image
    # The fresh registry may be empty. Check the hammer inside the selected
    # tab rectangle independently of registration count, device scale or rail.
    from PIL import ImageChops
    with Image.open(path) as frame:
        rgb = frame.convert('RGB')
    red, green, blue = rgb.split()

    def between(channel, low, high):
        return channel.point(lambda pixel: 255 if low <= pixel <= high else 0)

    selected = ImageChops.multiply(between(red, 58, 74), between(green, 92, 99))
    selected = ImageChops.multiply(selected, between(blue, 140, 154))
    bounds = selected.getbbox()
    if bounds:
        hammer = rgb.crop(bounds)
        orange = sum(r > 205 and 90 < g < 172 and b < 65 for r, g, b in hammer.getdata())
        if orange >= 10:
            # The add/clone control has a teal outline distinct from repo rows.
            teal = ImageChops.multiply(between(red, 35, 98), between(green, 151, 190))
            teal = ImageChops.multiply(teal, between(blue, 135, 175))
            if teal.histogram()[255] >= 120:
                return
            raise ValueError('Projects lacks the live add/clone control')
    raise ValueError('Projects hammer tab is not visibly selected')


def check_divider(x, xt, display, window, directory, pace):
    from PIL import Image
    x.XResizeWindow(display, ctypes.c_ulong(int(window, 16)), 960, 820)
    x.XSync(display, 0)
    time.sleep(.7 * pace)
    y = 250
    x.XDefaultRootWindow.restype = ctypes.c_ulong
    root = x.XDefaultRootWindow(display)
    root_x, root_y, child = ctypes.c_int(), ctypes.c_int(), ctypes.c_ulong()
    def capture(name):
        path = directory/f'divider-{name}.png'
        run('import', '-window', window, path)
        with Image.open(path) as screenshot:
            return screenshot.convert('RGB').crop((0, y, 500, y+1))

    deadline = time.monotonic() + 10 * pace
    while True:
        before = capture('before')
        # The responsive rail shifts the divider. Locate its solid 24-pixel band.
        starts = [i for i in range(160, 450)
                  if before.getpixel((i-1, 0)) != before.getpixel((i, 0))
                  and all(before.getpixel((i+k, 0)) == before.getpixel((i, 0)) for k in range(1, 24))
                  and before.getpixel((i+24, 0)) != before.getpixel((i, 0))]
        if len(starts) == 1 or time.monotonic() >= deadline:
            break
        time.sleep(.25 * pace)
    if len(starts) != 1:
        raise ValueError(f'Expected one Projects divider, found {starts}')
    start_x = starts[0] + 4
    if not x.XTranslateCoordinates(display, ctypes.c_ulong(int(window, 16)), ctypes.c_ulong(root),
                                   start_x, y, ctypes.byref(root_x), ctypes.byref(root_y), ctypes.byref(child)):
        raise ValueError('Could not translate divider position to display coordinates')

    xt.XTestFakeMotionEvent(display, -1, root_x.value, root_y.value, 0)
    x.XSync(display, 0)
    time.sleep(.2 * pace)
    xt.XTestFakeButtonEvent(display, 1, 1, 0)
    x.XSync(display, 0)
    time.sleep(.2 * pace)
    try:
        for offset in (48, 100):
            xt.XTestFakeMotionEvent(display, -1, root_x.value+offset, root_y.value, 0)
            x.XSync(display, 0)
            time.sleep(.3 * pace)
        deadline = time.monotonic() + 5 * pace
        while True:
            moved = capture('held')
            if moved.getpixel((start_x+100, 0)) != moved.getpixel((start_x+100-9, 0)):
                break
            if time.monotonic() >= deadline:
                break
            time.sleep(.1 * pace)
    finally:
        xt.XTestFakeButtonEvent(display, 1, 0, 0)
        x.XSync(display, 0)
    time.sleep(.2 * pace)
    released = capture('released')
    for frame in (moved, released):
        if frame.getpixel((start_x, 0)) == before.getpixel((start_x, 0)):
            raise ValueError('Desktop divider did not leave its initial position')
        if frame.getpixel((start_x+100, 0)) == frame.getpixel((start_x+100-9, 0)):
            raise ValueError('Desktop divider did not track the second drag step')


def focus_first_tile(observe, set_down, pace):
    """A slow guest can miss a timed tap. Send one press and always release it."""
    deadline = time.monotonic() + 8 * pace
    while observe() != "toolbar":
        if time.monotonic() >= deadline:
            raise ValueError("Gallery toolbar did not receive directional focus")
        time.sleep(.1)
    try:
        set_down(1)
        while observe() != "tile":
            if time.monotonic() >= deadline:
                raise ValueError("First game tile did not receive directional focus")
            time.sleep(.04)
    finally:
        set_down(0)
    time.sleep(.4 * pace)
    if observe() != "tile":
        raise ValueError("First game tile lost focus after key release")


def desktop_gui(binary, directory, runner=()):
    pace = 6 if runner else 1
    x = ctypes.CDLL('libX11.so.6')
    xt = ctypes.CDLL('libXtst.so.6')
    x.XOpenDisplay.restype = ctypes.c_void_p
    display = ctypes.c_void_p(x.XOpenDisplay(None))
    if not display:
        raise RuntimeError('No test display')
    proc = subprocess.Popen([*runner, binary, '--runtime-dir', directory/'runtime'])
    try:
        for _ in range(300 if runner else 80):
            windows = run('xwininfo', '-root', '-tree', text=True)
            setup = re.search(r'(0x[0-9a-f]+) "(?:Apparat node keys|Unlock node)"', windows)
            if setup:
                x.XSetInputFocus(display, ctypes.c_ulong(int(setup[1], 16)), 1, 0)
                esc = x.XKeysymToKeycode(display, 0xff1b)
                xt.XTestFakeKeyEvent(display, esc, 1, 0)
                xt.XTestFakeKeyEvent(display, esc, 0, 0)
                x.XSync(display, 0)
            found = re.search(r'(0x[0-9a-f]+) "Apparat"', windows)
            if found:
                break
            if proc.poll() is not None:
                raise ValueError('GUI exited before showing its window')
            time.sleep(.15)
        else:
            raise ValueError('Apparat window missing')
        if runner:
            from PIL import Image
            deadline = time.monotonic() + 60
            first = directory/'first-frame.png'
            while time.monotonic() < deadline:
                run('import', '-window', found[1], first)
                with Image.open(first) as frame:
                    if len(frame.convert('RGB').resize((64, 64)).getcolors(4096)) > 8:
                        break
                time.sleep(.25 * pace)
            else:
                raise ValueError('Emulated desktop did not render its first frame')
        window = int(found[1], 16)
        x.XSetInputFocus(display, ctypes.c_ulong(window), 1, 0)
        time.sleep(.7 * pace)
        for sym, down in ((0xffe9, 1), (0x32, 1), (0x32, 0), (0xffe9, 0)):
            key = x.XKeysymToKeycode(display, sym)
            xt.XTestFakeKeyEvent(display, key, down, 0)
            x.XSync(display, 0)
            time.sleep(.12 * pace)
        time.sleep(.4 * pace)
        check_divider(x, xt, display, found[1], directory, pace)
        x.XResizeWindow(display, ctypes.c_ulong(window), 660, 820)
        x.XSync(display, 0)
        time.sleep(.7 * pace)
        xt.XTestFakeMotionEvent(display, -1, 150, 290, 0)
        for _ in range(10):
            xt.XTestFakeButtonEvent(display, 5, 1, 0)
            xt.XTestFakeButtonEvent(display, 5, 0, 0)
            x.XSync(display, 0)
            time.sleep(.05 * pace)
        time.sleep(.3 * pace)
        run('import', '-window', found[1], directory/'projects.png')
        check_projects(directory/'projects.png')
        def press(symbol):
            code = x.XKeysymToKeycode(display, symbol)
            for state in (1, 0):
                xt.XTestFakeKeyEvent(display, code, state, 0)
                x.XSync(display, 0)
                time.sleep((.15 if state else .4) * pace)
        alt = x.XKeysymToKeycode(display, 0xffe9)
        xt.XTestFakeKeyEvent(display, alt, 1, 0)
        press(0x35)
        xt.XTestFakeKeyEvent(display, alt, 0, 0)
        x.XSync(display, 0)
        time.sleep(.7 * pace)
        run('import','-window',found[1],directory/'stmpck.png')
        # Enter the gallery toolbar, then move down into the first game tile.
        press(0xff0d)
        from PIL import Image
        focus = directory/'gallery-focus.png'
        def observe():
            run('import', '-window', found[1], focus)
            with Image.open(focus) as frame:
                tile = frame.crop((0, frame.height//10, frame.width//3, frame.height//4))
                if sum(pixel == (255, 216, 96) for pixel in tile.convert('RGB').getdata()) >= 100:
                    return "tile"
                toolbar = frame.crop((0, 0, frame.width//5, frame.height//18))
                if sum(pixel == (255, 216, 96) for pixel in toolbar.convert('RGB').getdata()) >= 100:
                    return "toolbar"
            return "other"
        def down(state):
            xt.XTestFakeKeyEvent(display, x.XKeysymToKeycode(display, 0xff54), state, 0)
            x.XSync(display, 0)
        focus_first_tile(observe, down, pace)
        press(0xff0d)
        press(0xff0d)
        for direction in (0xff51, 0xff52, 0xff53, 0xff54):
            press(direction)
        run('import','-window',found[1],directory/'merge.png')
        press(0xff1b)
        save = json.loads((directory/'runtime/stmpck/games.json').read_text())
        if not save['Ready'][0] or not save['Merge']['HasUndo']:
            raise ValueError('STMPCK failed to save a playable Merge move')
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def android(binary, directory, digest, *, install=True):
    from shutil import which
    try:
        from scripts import android_release, build
    except ImportError:
        import android_release
        import build
    metadata = android_release.apk_metadata(build.default_sdk_root()/'build-tools'/build.ANDROID_BUILD_TOOLS,binary)
    if metadata['package'] != android_release.PACKAGE or metadata['signers'] != [android_release.expected_signer()]:
        raise ValueError('Unexpected APK package or signer; refusing installation')
    if not install:
        return {'state':'pending','reason':'Migration hold. No device install.'}
    reason = android_device_reason()
    if reason:
        print('Android APK checks passed. Device testing pending: ' + reason, flush=True)
        return {'state': 'pending', 'reason': reason}
    adb = which('adb')
    def phone(*args, **kwargs):
        return run(adb, '-s', '08051JEC218861', *args, **kwargs)
    package = 'com.cjtrowbridge.apparat'
    phone('install', '-r', str(binary))
    remote = phone('shell', 'pm', 'path', package, text=True).strip().removeprefix('package:')
    if phone('shell', 'sha256sum', remote, text=True).split()[0] != digest:
        raise ValueError('Installed ordinary Apparat APK differs from candidate')
    phone('shell', 'am', 'start', '-W', '-n', package+'/.MainActivity')
    time.sleep(1)
    if not phone('shell','pidof',package,text=True).strip():
        raise ValueError('Apparat did not launch on the Pixel')
    tree_path = '/data/local/tmp/apparat-qualification-window.xml'
    try:
        phone('shell', 'uiautomator', 'dump', tree_path)
        tree = phone('exec-out', 'cat', tree_path, text=True)
    finally:
        phone('shell', 'rm', '-f', tree_path)
    if 'text="Unlock Apparat node key"' in tree and 'package="com.android.systemui"' in tree:
        phone('shell', 'input', 'keyevent', 'KEYCODE_BACK')
        time.sleep(.5)
    elif any(f'text="{title}"' in tree for title in ('Apparat node keys', 'Unlock node', 'Unlock personal identity')):
        import xml.etree.ElementTree as ET
        cancel = next(item for item in ET.fromstring(tree).iter('node')
                      if item.get('resource-id') == 'android:id/button2' and item.get('package') == package)
        left, top, right, bottom = map(int, re.findall(r'\d+', cancel.get('bounds','')))
        phone('shell', 'input', 'tap', str((left+right)//2), str((top+bottom)//2))
        time.sleep(.5)
    phone('shell', 'input', 'keycombination', '-t', '180', 'KEYCODE_ALT_LEFT', 'KEYCODE_2')
    time.sleep(.7)
    path = directory/'projects.png'
    path.write_bytes(phone('exec-out', 'screencap', '-p'))
    check_projects(path)
    return {'state': 'passed', 'device': 'Pixel 4a'}


def validate(plan, candidate, directory, digest):
    if plan.goos == 'android':
        return android(candidate, directory, digest)
    runner = []
    if (plan.goos, plan.goarch) == ('linux', 'arm64'):
        with candidate.open('rb') as stream:
            header = stream.read(20)
        if header[:6] != b'\x7fELF\x02\x01' or int.from_bytes(header[18:20], 'little') != 183:
            raise ValueError('Expected a 64-bit little-endian AArch64 ELF')
        if platform.machine() == 'x86_64':
            # QEMU user mode cannot translate host evdev capability ioctls.
            # Give the emulated desktop its own empty input directory.
            prefix = directory/'guest-prefix'
            (prefix/'dev/input').mkdir(parents=True, exist_ok=True)
            runner = ['qemu-aarch64', '-cpu', 'cortex-a72', '-L', str(prefix)]
    if plan.goos == 'linux':
        display = ['xvfb-run', '-a'] if plan.target == 'apparat' else []
        diagnostic = json.loads(run(*display, *runner, candidate, '--runtime-dir', directory/'doctor', '--doctor'))
        expected = (Path(__file__).resolve().parents[1]/'internal/domain/release.txt').read_text().strip()
        if diagnostic.get('Version') != expected:
            raise ValueError(f'{plan.name} does not report release {expected}')
    if plan.target == 'apparatd':
        env = dict(os.environ)
        env.pop('DISPLAY', None)
        run(*runner, candidate, '--runtime-dir', directory/'runtime', '--smoke-test', env=env)
        if runner:
            return {'state': 'passed', 'emulator': 'QEMU Cortex-A72'}
    elif plan.goos == 'linux':
        env = dict(os.environ)
        if runner:
            env.update(GALLIUM_DRIVER='llvmpipe', LP_NUM_THREADS='4', GOMAXPROCS='4')
        env['EGL_PLATFORM'] = 'x11'
        env['GDK_BACKEND'] = 'x11'
        run('xvfb-run', '-a', sys.executable, __file__, candidate, directory, '--', *runner, env=env, timeout=300 if runner else 90)
        if runner:
            return {'state': 'passed', 'emulator': 'QEMU Cortex-A72', 'display': 'Xvfb'}
    else:
        raise ValueError(f'Native GUI qualification unavailable for {plan.goos}; not promoted')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('binary', type=Path)
    parser.add_argument('directory', type=Path)
    parser.add_argument('runner', nargs='*', help='Guest executable runner for cross qualification')
    args = parser.parse_args()
    desktop_gui(args.binary, args.directory, args.runner)
