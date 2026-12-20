#!/usr/bin/env python3
"""
Assemble the Android GUI APK with Ebitengine's generated mobile view.
Uses repository-local paths; see scripts/README.md for prerequisites and side effects.
"""
from __future__ import annotations

import shutil
import subprocess
import os
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
JAVA_PACKAGE = "com.cjtrowbridge.apparat"
PREFIX = "apparatmobile"
PREFIX_UPPER = "Apparatmobile"


def build_wrapper_apk(toolchain, go: str, goarch: str, output: Path, settings: dict[str, str]) -> None:
    if goarch != "arm64":
        raise ValueError("Android wrapper currently supports only arm64")
    work = ROOT / ".tmp" / "android-apparat-wrapper"
    if work.exists():
        shutil.rmtree(work)
    source_dir = work / "src" / "com" / "cjtrowbridge" / "apparat" / PREFIX
    classes_dir = work / "classes"
    dex_dir = work / "dex"
    apk_dir = work / "apk" / "lib" / "arm64-v8a"
    for path in (source_dir, classes_dir, dex_dir, apk_dir):
        path.mkdir(parents=True, exist_ok=True)
    aar = work / "apparat.aar"
    from speech_build import prepare as prepare_speech
    prepare_speech(toolchain.ndk_root)
    env = wrapper_env(toolchain, settings)
    subprocess.run([
        str(toolchain.gomobile), "bind", "-target", "android/arm64", "-androidapi", settings["api"],
        "-javapkg", JAVA_PACKAGE, "-o", str(aar), "-tags", "gui,speech",
        "-ldflags", f"-extldflags=-Wl,-z,max-page-size={settings['page_size']}", "./cmd/apparatmobile",
        "github.com/hajimehoshi/ebiten/v2/mobile/ebitenmobileview",
    ], cwd=ROOT, env=env, check=True)
    write_ebiten_view_sources(source_dir)
    copy_android_wrapper_sources(work / "src")
    run = lambda args: subprocess.run(args, cwd=ROOT, env=env, check=True)
    base_jar = work / "classes-base.jar"
    native_lib = apk_dir / "libgojni.so"
    base_jar.write_bytes(read_zip_member(aar, "classes.jar"))
    native_lib.write_bytes(read_zip_member(aar, "jni/arm64-v8a/libgojni.so"))
    from pocket_assets import prepare as prepare_pocket
    onnx = prepare_pocket(work, apk_dir)
    java_files = sorted(str(path) for path in (work / "src").rglob("*.java"))
    android_jar = toolchain.sdk_root / "platforms" / f"android-{settings['api']}" / "android.jar"
    run([str(toolchain.java_home / "bin" / "javac"), "-source", "1.8", "-target", "1.8", "-bootclasspath", str(android_jar), "-classpath", os.pathsep.join([str(base_jar), str(onnx)]), "-d", str(classes_dir), *java_files])
    wrapper_jar = work / "wrapper.jar"
    run([str(toolchain.java_home / "bin" / "jar"), "cf", str(wrapper_jar), "-C", str(classes_dir), "."])
    build_tools = toolchain.sdk_root / "build-tools" / settings["build_tools"]
    resources = work / "resources.zip"
    if (ROOT / "android" / "apparat" / "res").exists():
        run([str(build_tools / exe("aapt2")), "compile", "--dir", "android/apparat/res", "-o", str(resources)])
    run([str(build_tools / exe("d8")), "--min-api", settings["min_api"], "--classpath", str(android_jar), "--output", str(dex_dir), str(base_jar), str(wrapper_jar), str(onnx)])
    unsigned = work / "unsigned.apk"
    apk = work / "apparat.apk"
    aligned = work / "aligned.apk"
    link_command = [str(build_tools / exe("aapt2")), "link", "-I", str(android_jar), "--manifest", "android/apparat/AndroidManifest.xml", "--min-sdk-version", settings["min_api"], "--target-sdk-version", settings["target_api"], "-o", str(unsigned)]
    if resources.exists():
        link_command.extend(["-R", str(resources)])
    run(link_command)
    shutil.copy2(unsigned, apk)
    run([str(toolchain.java_home / "bin" / "jar"), "uf", str(apk), "-C", str(work / "apk"), "lib", "-C", str(work / "apk"), "assets"])
    run([str(toolchain.java_home / "bin" / "jar"), "uf", str(apk), "-C", str(dex_dir), "classes.dex"])
    run([str(build_tools / exe("zipalign")), "-p", "-f", "4", str(apk), str(aligned)])
    output.parent.mkdir(parents=True, exist_ok=True)
    run([str(build_tools / exe("apksigner")), "sign", "--ks", str(ROOT / ".tools" / "android" / "debug.keystore"), "--ks-pass", "pass:android", "--key-pass", "pass:android", "--out", str(output), str(aligned)])
    output.with_name(output.name + ".idsig").unlink(missing_ok=True)


def wrapper_env(toolchain, settings: dict[str, str]) -> dict[str, str]:
    env = dict(os.environ)
    paths = [
        toolchain.java_home / "bin",
        ROOT / ".tools" / "go1.26.12" / "bin",
        ROOT / ".tools" / "bin",
        toolchain.sdk_root / "platform-tools",
        toolchain.sdk_root / "build-tools" / settings["build_tools"],
    ]
    env["JAVA_HOME"] = str(toolchain.java_home)
    env["ANDROID_HOME"] = str(toolchain.sdk_root)
    env["ANDROID_SDK_ROOT"] = str(toolchain.sdk_root)
    env["ANDROID_NDK_HOME"] = str(toolchain.ndk_root)
    env["GOFLAGS"] = "-buildvcs=false"
    env["GOTOOLCHAIN"] = "go1.26.12"
    env["GOCACHE"] = str(ROOT / ".tmp" / "go-build")
    env["PATH"] = os.pathsep.join(str(path) for path in paths) + os.pathsep + env.get("PATH", "")
    return env


def write_ebiten_view_sources(source_dir: Path) -> None:
    replacements = {"$Placeholder_JavaPkg$": JAVA_PACKAGE, "$Placeholder_PrefixLower$": PREFIX, "$Placeholder_PrefixUpper$": PREFIX_UPPER}
    template_dir = ROOT / "third_party" / "game" / "ebiten" / "cmd" / "ebitenmobile" / "_files"
    for name in ("EbitenView.java", "EbitenSurfaceView.java"):
        text = (template_dir / name).read_text(encoding="utf-8")
        for old, new in replacements.items():
            text = text.replace(old, new)
        if name == "EbitenSurfaceView.java":
            # Ensure the surface uses RGBA_8888 for correct alpha compositing.
            text = text.replace(
                "setEGLConfigChooser(8, 8, 8, 8, 0, 0);",
                "setEGLConfigChooser(8, 8, 8, 8, 0, 0);\n        getHolder().setFormat(android.graphics.PixelFormat.RGBA_8888);"
            )
        (source_dir / name).write_text(text, encoding="utf-8")


def copy_android_wrapper_sources(destination: Path) -> None:
    source = ROOT / "android" / "apparat" / "src"
    for path in source.rglob("*.java"):
        target = destination / path.relative_to(source)
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(path, target)


def read_zip_member(path: Path, member: str) -> bytes:
    import zipfile
    with zipfile.ZipFile(path) as archive:
        return archive.read(member)


def exe(name: str) -> str:
    import platform
    if platform.system().lower() != "windows":
        return name
    if name in {"apksigner", "d8"}:
        return f"{name}.bat"
    return f"{name}.exe"


if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description="Helper module used by scripts/build.py to assemble the Android GUI wrapper APK.")
    parser.parse_args()
    print("Use `python3 scripts/build.py`.")
