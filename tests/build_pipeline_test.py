"""
Checks build pipeline test behavior with isolated unittest fixtures.
Uses temporary directories and mocks; no device deployment is performed.
"""
import unittest
from contextlib import redirect_stderr, redirect_stdout
from io import StringIO
from pathlib import Path
from unittest import mock
from xml.etree import ElementTree

from scripts import build, install_worker
from scripts import build_orchestrator
from scripts import android_wrapper
from scripts import generate_gitingest


class BuildPipelineTest(unittest.TestCase):
    def test_linux_x86_64_maps_to_go_values(self):
        with mock.patch("platform.system", return_value="Linux"), mock.patch(
            "platform.machine", return_value="x86_64"
        ):
            self.assertEqual(build.host_goos(), "linux")
            self.assertEqual(build.host_goarch(), "amd64")

    def test_installer_uses_private_desktop_prompt_only_on_desktop(self):
        for display in ("", ":1"):
            with mock.patch.dict(install_worker.os.environ, {"DISPLAY": display}, clear=True), mock.patch.object(
                    install_worker.shutil, "which", return_value="/usr/bin/ssh-askpass"):
                args, env = install_worker.installer_ssh("test-host")
                self.assertIn("-oStrictHostKeyChecking=yes", args)
                self.assertIn("-oPreferredAuthentications=publickey", args)
                self.assertEqual("-oBatchMode=yes" in args, not display)
                self.assertEqual(env.get("SSH_ASKPASS_REQUIRE") == "force", bool(display))

    def test_installer_selects_qualified_worker_for_each_machine(self):
        import hashlib
        import tempfile
        with tempfile.TemporaryDirectory() as directory, mock.patch.object(install_worker, "ROOT", Path(directory)):
            report = {"targets": []}
            for machine, arch in [("Linux x86_64", "amd64"), ("Linux aarch64", "arm64")]:
                target = f"linux/{arch}/apparatd"
                binary = Path(directory) / "releases" / target / "latest"
                binary.parent.mkdir(parents=True)
                binary.write_bytes(arch.encode())
                digest = hashlib.sha256(arch.encode()).hexdigest()
                report["targets"].append({"name": target, "state": "passed", "sha256": digest})
                self.assertEqual(install_worker.qualified_worker(machine, report), (binary, digest))
                binary.write_bytes(b"changed")
                with self.assertRaises(ValueError):
                    install_worker.qualified_worker(machine, report)
            with self.assertRaises(ValueError):
                install_worker.qualified_worker("Linux armv7l", report)

    @unittest.skipUnless(install_worker.platform.system() == "Linux", "Linux worker receiver")
    def test_worker_receiver_interrupted_transfer(self):
        import hashlib
        import shutil
        import subprocess
        import tempfile
        import time
        with tempfile.TemporaryDirectory(prefix="worker receiver ") as directory:
            home = Path(directory)
            tools = home / "tools"
            tools.mkdir()
            for name in ("uname", "mkdir", "flock", "mktemp", "cat", "sha256sum",
                         "chmod", "cmp", "mv", "id", "rm"):
                (tools / name).symlink_to(shutil.which(name))
            for name in ("systemctl", "loginctl"):
                tool = tools / name
                tool.write_text('#!/bin/sh\necho "' + name + ' $*" >> "$HOME/events"\n')
                tool.chmod(0o700)
            # Both real service managers are unreachable through this PATH.
            env = {"HOME": directory, "PATH": str(tools)}
            installed = home / ".local/bin/apparatd"
            installed.parent.mkdir(parents=True)
            installed.write_bytes(b"previous")
            events = home / "events"
            candidate = b'#!/bin/sh\necho "candidate $1" >> "$HOME/events"\n'
            digest = hashlib.sha256(candidate).hexdigest()
            platform = subprocess.check_output(["uname", "-sm"], text=True).strip()

            argv = ["/bin/sh", "-c", install_worker.INSTALL, "install-worker",
                    digest, "fixture", platform, "none"]

            def staging():
                return {p for p in installed.parent.glob(".apparat-install.*") if p.is_dir()}

            def receive(payload):
                events.write_text("")
                before = staging()
                result = subprocess.run(argv, cwd=home, env=env, input=payload,
                                        capture_output=True, timeout=10)
                self.assertEqual(staging(), before)
                return result.returncode, events.read_text().splitlines()

            for partial in (b"", candidate[:len(candidate)//2], candidate[:-1], candidate[:-1]+b"x", candidate+b"x"):
                with self.subTest(length=len(partial)):
                    code, calls = receive(partial)
                    self.assertNotEqual(code, 0)
                    self.assertEqual(calls, ["systemctl --user show-environment"])
                    self.assertEqual(installed.read_bytes(), b"previous")
            events.write_text("")
            chunk = candidate[:12]
            with subprocess.Popen(argv, cwd=home, env=env, stdin=subprocess.PIPE,
                                  stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL) as shell:
                try:
                    shell.stdin.write(chunk)
                    shell.stdin.flush()
                    deadline = time.monotonic() + 5
                    while time.monotonic() < deadline:
                        files = list(installed.parent.glob(".apparat-install.*/apparatd"))
                        if files and files[0].stat().st_size == len(chunk):
                            break
                        time.sleep(.01)
                    else:
                        self.fail("receiver never staged the first chunk")
                finally:
                    shell.kill()
                    shell.wait(timeout=5)
            self.assertEqual(installed.read_bytes(), b"previous")
            self.assertEqual(events.read_text().splitlines(), ["systemctl --user show-environment"])
            abandoned, = staging()
            partial = abandoned / "apparatd"
            self.assertEqual(partial.stat().st_mode & 0o777, 0o600)
            for action in ("restart", "start"):
                code, calls = receive(candidate)
                self.assertEqual(code, 0)
                self.assertEqual(installed.read_bytes(), candidate)
                self.assertEqual(partial.read_bytes(), chunk)
                self.assertEqual(installed.stat().st_mode & 0o777, 0o700)
                self.assertIn("candidate network-setup", calls)
                self.assertIn("systemctl --user " + action + " apparatd.service", calls)
                self.assertEqual(calls[-1], "systemctl --user is-active --quiet apparatd.service")

    def test_windows_artifact_uses_exe_suffix(self):
        path = build.artifact_path("windows", "amd64", "apparat")
        self.assertEqual(path.as_posix().split("/")[-5:], ["releases", "windows", "amd64", "apparat", "latest.exe"])

    def test_windows_headless_artifact_uses_exe_suffix(self):
        path = build.artifact_path("windows", "amd64", "apparatd")
        self.assertEqual(path.as_posix().split("/")[-5:], ["releases", "windows", "amd64", "apparatd", "latest.exe"])

    def test_linux_artifact_uses_latest_without_suffix(self):
        path = build.artifact_path("linux", "arm64", "apparat")
        self.assertEqual(path.as_posix().split("/")[-5:], ["releases", "linux", "arm64", "apparat", "latest"])

    def test_linux_headless_artifact_uses_latest_without_suffix(self):
        path = build.artifact_path("linux", "arm64", "apparatd")
        self.assertEqual(path.as_posix().split("/")[-5:], ["releases", "linux", "arm64", "apparatd", "latest"])

    def test_android_artifact_uses_apk_suffix(self):
        path = build.artifact_path("android", "arm64", "apparat")
        self.assertEqual(path.as_posix().split("/")[-5:], ["releases", "android", "arm64", "apparat", "latest.apk"])

    def test_all_targets_selects_gui_and_headless_for_desktop(self):
        self.assertEqual(build.selected_targets("all", "linux"), ("apparat", "apparatd"))

    def test_all_targets_selects_gui_only_for_android(self):
        self.assertEqual(build.selected_targets("all", "android"), ("apparat",))

    def test_gui_build_uses_gui_tag(self):
        command = build.desktop_build_command("go", "apparat", build.artifact_path("linux", "amd64", "apparat"))
        self.assertIn("-tags", command)
        self.assertIn("gui", command)

    def test_headless_build_does_not_use_gui_tag(self):
        command = build.desktop_build_command("go", "apparatd", build.artifact_path("linux", "amd64", "apparatd"))
        self.assertNotIn("-tags", command)


    def test_android_sdk_metadata_constants_are_modern(self):
        self.assertEqual(build.ANDROID_MIN_API, "23")
        self.assertEqual(build.ANDROID_API, "35")
        self.assertEqual(build.ANDROID_TARGET_API, "35")

    def test_android_badging_expectations_include_sdk_and_abi(self):
        self.assertEqual(
            build.android_badging_expectations("arm64"),
            ("minSdkVersion:'23'", "targetSdkVersion:'35'", "native-code: 'arm64-v8a'"),
        )

    def test_android_manifest_does_not_force_orientation(self):
        manifest = Path("android/apparat/AndroidManifest.xml").read_text(encoding="utf-8")
        self.assertNotIn("android:screenOrientation", manifest)
        self.assertNotIn('android:screenOrientation="landscape"', manifest)
        self.assertIn('android:name=".MainActivity"', manifest)

    def test_android_launcher_reuses_top_activity(self):
        root = ElementTree.parse("android/apparat/AndroidManifest.xml")
        android = "{http://schemas.android.com/apk/res/android}"
        activities = [item for item in root.findall("application/activity")
                      if item.get(android + "name") == ".MainActivity"]
        self.assertEqual(len(activities), 1)
        self.assertEqual(activities[0].get(android + "launchMode"), "singleTop")

    def test_android_wrapper_activity_uses_ebiten_view(self):
        activity = Path("android/apparat/src/com/cjtrowbridge/apparat/MainActivity.java").read_text(encoding="utf-8")
        self.assertIn("Apparatmobile.initialize(getFilesDir().getAbsolutePath(), PromptGameView.resizesForKeyboard())", activity)
        self.assertIn("new PromptGameView(this)", activity)

    def test_android_manifest_declares_temporary_update_installer_boundary(self):
        manifest = Path("android/apparat/AndroidManifest.xml").read_text(encoding="utf-8")
        self.assertIn("android.permission.REQUEST_INSTALL_PACKAGES", manifest)
        self.assertIn('android:icon="@drawable/app_icon"', manifest)
        self.assertIn("UpdateApkProvider", manifest)
        self.assertIn("com.cjtrowbridge.apparat.update", manifest)

    def test_android_wrapper_has_temporary_update_button(self):
        activity = Path("android/apparat/src/com/cjtrowbridge/apparat/MainActivity.java").read_text(encoding="utf-8")
        provider = Path("android/apparat/src/com/cjtrowbridge/apparat/UpdateApkProvider.java").read_text(encoding="utf-8")
        mobile = Path("cmd/apparatmobile/mobile.go").read_text(encoding="utf-8")
        self.assertIn("raw.githubusercontent.com/cjtrowbridge/apparat/main/releases/android/arm64/apparat/latest.apk", activity)
        self.assertIn("ACTION_MANAGE_UNKNOWN_APP_SOURCES", activity)
        self.assertIn("canRequestPackageInstalls", activity)
        self.assertIn("setUseCaches(false)", activity)
        self.assertIn("application/vnd.android.package-archive", provider)

    def test_all_targets_builds_distinct_outputs(self):
        outputs = [build.artifact_path("linux", "amd64", target) for target in build.selected_targets("all", "linux")]
        self.assertEqual(
            [path.as_posix().split("/")[-2:] for path in outputs],
            [["apparat", "latest"], ["apparatd", "latest"]],
        )

    def test_build_script_rejects_target_flags(self):
        with self.assertRaises(SystemExit):
            with redirect_stderr(StringIO()):
                build.main(["--target", "apparat"])

    def test_gitingest_default_command_excludes_submodules_and_generated_files(self):
        command = generate_gitingest.generate_command()
        self.assertEqual(command[1:3], ["-m", "gitingest"])
        self.assertNotIn("--include-submodules", command)
        self.assertIn("third_party/", command)
        self.assertIn("releases/", command)
        self.assertEqual(command[-1], str(generate_gitingest.OUTPUT))

    def test_gitingest_submodules_are_explicit(self):
        command = generate_gitingest.generate_command(include_submodules=True)
        self.assertIn("--include-submodules", command)
        self.assertNotIn("third_party/", command)

    def test_gitingest_install_is_pinned(self):
        self.assertIn("gitingest==0.3.1", generate_gitingest.install_command())

    def test_cross_arm64_gui_eligibility(self):
        with mock.patch.object(build, 'host_goos', return_value='linux'), mock.patch.object(
                build, 'host_goarch', return_value='amd64'), mock.patch.object(
                build, 'resolve_android_toolchain', return_value=(None, ['missing sdk'], [])):
            for issues in ([], ['missing qemu-aarch64']):
                with mock.patch.object(build_orchestrator.linux_arm64, 'missing', return_value=issues):
                    plans = build_orchestrator.build_plans('/usr/bin/go')
                cross = [plan for plan in plans if plan.name.startswith('linux/arm64/')]
                self.assertEqual({p.target for p in cross}, {'apparat', 'apparatd'})
                for plan in cross:
                    self.assertEqual(plan.possible, not issues)
                    self.assertEqual(plan.reasons, tuple(issues))


    def test_build_plan_reports_android_headless_impossible(self):
        with mock.patch("scripts.build.resolve_android_toolchain", return_value=(None, ["missing sdk"], [])):
            plans = build_orchestrator.build_plans("go")
        headless = [plan for plan in plans if plan.name == "android/arm64/apparatd"][0]
        self.assertFalse(headless.possible)
        self.assertIn("GUI `apparat` APK", headless.reasons[0])

    def test_build_plan_reports_android_prerequisite_failures(self):
        with mock.patch("scripts.build.resolve_android_toolchain", return_value=(None, ["missing sdk"], [])):
            plans = build_orchestrator.build_plans("go")
        android = [plan for plan in plans if plan.name == "android/arm64/apparat"][0]
        self.assertFalse(android.possible)
        self.assertIn("missing sdk", android.reasons)

    def test_main_runs_all_possible_targets(self):
        plans = [
            build_orchestrator.BuildPlan("linux/amd64/apparat", "linux", "amd64", "apparat", Path("out"), True),
            build_orchestrator.BuildPlan(
                "android/arm64/apparat", "android", "arm64", "apparat", Path("apk"), False, ("missing sdk",)
            ),
        ]
        with mock.patch("scripts.build_orchestrator.load_build_environment", return_value=[]), mock.patch(
            "scripts.build_orchestrator.build_plans", return_value=plans
        ), mock.patch("scripts.build_orchestrator.build_evidence.qualify", return_value=1) as run:
            pass_output = "--- PASS: TestClusterWorkspaceRoleMatrix (1s)\n--- PASS: TestWorkspaceSessionBoundary (1s)"
            for code, output, publishes in [(0, pass_output, True), (1, pass_output, False), (0, "no tests to run", False)]:
                run.reset_mock()
                completed = mock.Mock(returncode=code, stdout=output)
                with mock.patch.object(build_orchestrator.subprocess, "run", return_value=completed), redirect_stdout(StringIO()):
                    result = build_orchestrator.main([])
                self.assertEqual(run.called, publishes)
                if publishes:
                    self.assertEqual(run.call_args.args[1], plans)
        self.assertEqual(result, 1)

    def test_android_eligibility_with_optional_device(self):
        for reason in ['Pixel unavailable', '']:
            with mock.patch('scripts.build.resolve_android_toolchain', return_value=(object(), [], [])), mock.patch(
                'scripts.artifact_acceptance.android_device_reason', return_value=reason
            ), mock.patch(
                'scripts.build_orchestrator.shutil.which', return_value='/usr/bin/go'
            ):
                plans = build_orchestrator.build_plans('go')
            android = next(p for p in plans if p.name == 'android/arm64/apparat')
            self.assertTrue(android.possible)
            if reason:
                self.assertIn("Device testing pending: " + reason, android.warnings)

    def test_android_env_reports_missing_prerequisites(self):
        with mock.patch("scripts.build.default_sdk_root", return_value=Path("/missing-sdk")), mock.patch(
            "scripts.build.default_java_home", return_value=None
        ), mock.patch("scripts.build.ensure_patched_gomobile", return_value=None):
            error = StringIO()
            with redirect_stderr(error):
                result = build.check_android_env("go")
        self.assertEqual(result, 1)
        self.assertIn("Android build environment check failed", error.getvalue())

    def test_android_pipeline_does_not_reference_salvagecore(self):
        text = Path("scripts/build.py").read_text(encoding="utf-8")
        self.assertNotIn("third_party/salvagecore", text)



if __name__ == "__main__":
    unittest.main()
