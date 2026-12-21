"""Check failure isolation and artifact identity at the release boundary.
Use disposable files and injected build/test outcomes, never an actual phone.
"""
from pathlib import Path
import json
import tempfile
import os
import unittest
from unittest.mock import Mock, patch
from scripts import build_evidence as evidence
from scripts.build_orchestrator import BuildPlan


class QualificationTest(unittest.TestCase):
    def test_gallery_focus_release(self):
        driver = evidence.artifact_acceptance
        with patch.object(driver.time, "sleep"):
            keys = []
            driver.focus_first_tile(Mock(side_effect=["other", "toolbar", "toolbar", "tile", "tile"]), keys.append, 1)
            self.assertEqual(keys, [1, 0])
            for frames in [["toolbar", "tile", "other"], ["toolbar", "toolbar"]]:
                keys = []
                with self.assertRaises(ValueError):
                    driver.focus_first_tile(Mock(side_effect=frames), keys.append, 0)
                self.assertEqual(keys, [1, 0])
            keys = []
            with self.assertRaises(OSError):
                driver.focus_first_tile(Mock(side_effect=["toolbar", OSError()]), keys.append, 1)
            self.assertEqual(keys, [1, 0])

    def test_xvfb_uses_x11_without_changing_host_environment(self):
        plan = BuildPlan('linux/amd64/apparat', 'linux', 'amd64', 'apparat', Path('latest'), True)
        with patch.dict(os.environ, {'EGL_PLATFORM': 'wayland'}), patch.object(evidence.artifact_acceptance, 'run') as run:
            version = Path('internal/domain/release.txt').read_text().strip()
            run.return_value = json.dumps({'Version': version})
            evidence.artifact_acceptance.validate(plan, Path('latest'), Path('evidence'), 'digest')
            self.assertEqual(run.call_args.kwargs['env']['EGL_PLATFORM'], 'x11')
            self.assertEqual(os.environ['EGL_PLATFORM'], 'wayland')

    def test_failed_gui_never_promotes_or_skips_next_target(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            plans = []
            for target in ('apparat','apparatd'):
                dest = root/'releases/linux/amd64'/target/'latest'
                dest.parent.mkdir(parents=True)
                dest.write_text('old')
                plans.append(BuildPlan('linux/amd64/'+target,'linux','amd64',target,dest,True))
            def compile_target(plan,path):
                path.write_text('fresh '+plan.target)
                return 0
            with patch.object(evidence,'fingerprint',return_value='input'), patch.object(evidence,'git',return_value=b'main'), patch.object(evidence.subprocess,'check_output',return_value='go'), patch.object(evidence.artifact_acceptance,'validate',side_effect=[ValueError('GUI not launched'),None]) as validate:
                self.assertEqual(evidence.qualify(root,plans,compile_target),1)
            self.assertEqual(validate.call_count,2)
            for plan in plans:
                self.assertEqual(plan.output.read_text(),'old')

    def test_wrong_checkout_fails_even_with_matching_identity_claim(self):
        from scripts import checkout_identity
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            with patch.object(Path,'home',return_value=root), patch.object(checkout_identity,'identity',return_value=['original','common']):
                checkout_identity.check(root,register=True)
                checkout_identity.check(root)
            with patch.object(Path,'home',return_value=root), patch.object(checkout_identity,'identity',return_value=['copy','other-common']):
                with self.assertRaises(ValueError):
                    checkout_identity.check(root)

    def test_recover_interrupted_promotion(self):
        import json
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            backup = root/'previous'
            backup.write_text('verified')
            (root/'latest').write_text('partial new set')
            journal = root/'promotion.json'
            journal.write_text(json.dumps([['latest',str(backup)]]))
            evidence.restore(root,journal)
            self.assertEqual((root/'latest').read_text(),'verified')
            self.assertFalse(journal.exists())

    def test_checkout_requires_existing_main_and_registered_paths(self):
        import subprocess
        from scripts import checkout_identity
        with tempfile.TemporaryDirectory() as temporary:
            home = Path(temporary).resolve()
            root = home / 'main'
            common = root / '.git'
            main = 'refs/heads/main'
            failure = subprocess.CalledProcessError(1, 'git')
            cases = {
                'detached': [str(root), str(common), failure],
                'unborn': [str(root), str(common), main, failure],
                'other branch': [str(root), str(common), 'refs/heads/other'],
                'different common directory': [str(root), str(home / 'copy'), main, 'same'],
                'linked worktree': [str(home / 'linked'), str(common), main, 'same'],
                'duplicate': [str(home / 'copy'), str(home / 'copy/.git'), main, 'same'],
            }
            with patch.object(Path, 'home', return_value=home):
                valid = [str(root), str(common), main, 'same']
                with patch.object(subprocess, 'check_output', side_effect=valid):
                    checkout_identity.check(root, register=True)
                for case, replies in cases.items():
                    with self.subTest(case=case), patch.object(subprocess, 'check_output', side_effect=replies):
                        with self.assertRaises((ValueError, subprocess.CalledProcessError)):
                            checkout_identity.check(Path(replies[0]))
                with patch.object(subprocess, 'check_output', side_effect=valid):
                    checkout_identity.check(root)

    def test_changed_dependency_pin_changes_build_identity(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            def fingerprint(pin):
                with patch.object(evidence, 'git', side_effect=[b'', pin, b'']):
                    return evidence.fingerprint(root)
            self.assertNotEqual(fingerprint(b'a third_party/stmpck'), fingerprint(b'b third_party/stmpck'))

    def test_missing_candidate_and_wrong_destination_preserve_release(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            name = 'linux/amd64/apparat'
            dest = root / 'releases' / name / 'latest'
            dest.parent.mkdir(parents=True)
            dest.write_bytes(b'qualified')
            for output in (dest, root / 'scratch/latest'):
                plan = BuildPlan(name, 'linux', 'amd64', 'apparat', output, True)
                with self.subTest(output=output), patch.object(evidence, 'fingerprint', return_value='inputs'), \
                        patch.object(evidence, 'git', return_value=b'main'), \
                        patch.object(evidence.subprocess, 'check_output', return_value='go'), \
                        patch.object(evidence.artifact_acceptance, 'validate') as validate:
                    compile_target = Mock(return_value=0)
                    if output == dest:
                        self.assertEqual(evidence.qualify(root, [plan], compile_target), 1)
                        compile_target.assert_called_once()
                    else:
                        with self.assertRaises(ValueError):
                            evidence.qualify(root, [plan], compile_target)
                        compile_target.assert_not_called()
                    validate.assert_not_called()
                    self.assertEqual(dest.read_bytes(), b'qualified')
                    self.assertFalse((root / 'releases/verified.json').exists())

    def test_device_qualification_never_substitutes_another_phone(self):
        from scripts import android_release, artifact_acceptance
        metadata = {'package': android_release.PACKAGE, 'signers': ['fixture']}
        with patch.object(android_release, 'apk_metadata', return_value=metadata), \
                patch.object(android_release, 'expected_signer', return_value='fixture'), \
                patch('shutil.which', return_value='/fixture/adb'), \
                patch.object(artifact_acceptance, 'run') as phone:
            for listing in ('', 'other device model:Pixel_4a', '08051JEC218861 unauthorized model:Pixel_4a',
                            '08051JEC218861 device model:Pixel_10_Pro_XL'):
                with self.subTest(listing=listing), patch.object(artifact_acceptance.subprocess, 'check_output', return_value=listing):
                    result = artifact_acceptance.android(Path('fixture.apk'), None, 'digest')
                    self.assertEqual(result['state'], 'pending')
            with patch.object(artifact_acceptance.subprocess, 'check_output', return_value='08051JEC218861 device model:Pixel_4a'):
                self.assertEqual(artifact_acceptance.android_device_reason(), '')
                metadata['signers'] = ['different']
                with self.assertRaisesRegex(ValueError, 'signer'):
                    artifact_acceptance.android(Path('fixture.apk'), None, 'digest')
            phone.assert_not_called()
