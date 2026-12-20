"""
Exercise bootstrap and the shared build gate at failure and recovery boundaries.
Mocks process execution so missing prerequisites never compile or install software.
Temporary directories verify check mode preserves absent installation state.
"""
import contextlib
import importlib.util
import io
import json
import runpy
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from scripts import build_gate

SPEC = importlib.util.spec_from_file_location('bootstrap_v1', Path('scripts/bootstrap-v1.py'))
bootstrap = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(bootstrap)


class BuildGovernanceTest(unittest.TestCase):
    def test_release_launchers_share_one_no_flag_entrypoint(self):
        root = Path(__file__).resolve().parents[1]
        canonical = '${workspaceFolder}/scripts/build.py'
        windows = r'${workspaceFolder}\scripts\run_build_pipeline.ps1'
        tasks = json.loads((root / '.vscode/tasks.json').read_text())['tasks']
        default, = [task for task in tasks if task.get('group') == {'kind': 'build', 'isDefault': True}]
        self.assertEqual((default['command'], default['args']), ('python3', [canonical]))
        self.assertEqual(default['windows']['args'][-2:], ['-File', windows])
        launch, = json.loads((root / '.vscode/launch.json').read_text())['configurations']
        self.assertEqual(launch['command'], f'python3 "{canonical}"')
        self.assertTrue(launch['windows']['command'].endswith(f'-File "{windows}"'))
        script = (root / 'scripts/run_build_pipeline.ps1').read_text()
        self.assertIn(r'& python (Join-Path $repoRoot "scripts\build.py")', script.splitlines())
        makefile = (root / 'Makefile').read_text()
        for target in ('build', 'build-android', 'check-android-build-env'):
            self.assertIn(f'{target}:\n\t$(GO_ENV) python3 scripts/build.py\n', makefile)
        self.assertIn('\nbuild-fast: build\n', makefile)
        wrapper = runpy.run_path(str(root / 'build.py'))
        with patch.object(sys, 'argv', ['build.py']), patch.object(runpy, 'run_path') as delegate:
            self.assertEqual(wrapper['main'](), 0)
            delegate.assert_called_once_with(str(root / 'scripts/build.py'), run_name='__main__')

    def test_failing_gate_never_runs_requested_command(self):
        with patch.object(sys, 'argv', ['build_gate.py', '--', 'compiler']), patch.object(
            build_gate.subprocess, 'run', side_effect=subprocess.CalledProcessError(7, 'check')
        ), patch.object(build_gate.subprocess, 'call') as invoke:
            with self.assertRaises(subprocess.CalledProcessError):
                build_gate.main()
            invoke.assert_not_called()

    def test_valid_gate_runs_once_and_preserves_failure_status(self):
        with patch.object(sys, 'argv', ['build_gate.py', '--', 'compiler', 'input']), patch.object(
            build_gate.subprocess, 'run'
        ), patch.object(build_gate.subprocess, 'call', return_value=9) as invoke:
            self.assertEqual(build_gate.main(), 9)
            self.assertEqual(invoke.call_count, 1)
            self.assertEqual(invoke.call_args.args[0], ['compiler', 'input'])

    def test_check_mode_never_copies_or_installs_hooks(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            with patch('scripts.checkout_identity.check'), patch.object(bootstrap, 'ROOT', root), patch.object(sys, 'argv', [
                'bootstrap-v1.py', '--check', '--go-source', '/unavailable'
            ]), patch.object(bootstrap, 'probe', return_value=(False, 'absent')) as probe, patch.object(
                bootstrap.shutil, 'copytree'
            ) as copy, contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(bootstrap.main(), 1)
                copy.assert_not_called()
                self.assertIn('--check', probe.call_args.args[0])
                self.assertEqual(list(root.iterdir()), [])

    def test_existing_local_input_is_not_copied_again(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.tools/go1.26.12').mkdir(parents=True)
            with patch('scripts.checkout_identity.check'), patch.object(bootstrap, 'ROOT', root), patch.object(sys, 'argv', [
                'bootstrap-v1.py', '--go-source', '/unavailable'
            ]), patch.object(bootstrap, 'probe', return_value=(True, 'go1.26.12')), patch.object(
                bootstrap.shutil, 'copytree'
            ) as copy, contextlib.redirect_stdout(io.StringIO()):
                bootstrap.main()
                copy.assert_not_called()

    def test_interruption_does_not_invoke_build(self):
        with patch.object(sys, 'argv', ['build_gate.py', '--', 'compiler']), patch.object(
            build_gate.subprocess, 'run', side_effect=KeyboardInterrupt
        ), patch.object(build_gate.subprocess, 'call') as invoke:
            with self.assertRaises(KeyboardInterrupt):
                build_gate.main()
            invoke.assert_not_called()


if __name__ == '__main__':
    unittest.main()
