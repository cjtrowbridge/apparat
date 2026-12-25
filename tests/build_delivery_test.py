"""Exercise first delivery, interruption, no-op and push rejection against local Git.
The fixture supplies a deterministic compiler and download channel without devices.
"""
import hashlib
import io
import urllib.error
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

from scripts import build_delivery as delivery
from scripts.build_orchestrator import BuildPlan


class DownloadTest(unittest.TestCase):
    artifact = 'releases/linux/amd64/apparat/latest'
    expected = hashlib.sha256(b'qualified').hexdigest()
    url = 'https://raw.githubusercontent.com/fixture?token=fixture-only'

    def fetch(self, outcomes, *, errors=None, attempts=1, url=None):
        with patch.object(delivery.subprocess, 'check_output', return_value=url or self.url) as link, \
                patch.object(delivery.urllib.request, 'urlopen', side_effect=outcomes) as download, \
                patch('time.sleep') as wait, \
                patch('sys.stdout', new_callable=io.StringIO) as output:
            if errors:
                with self.assertRaisesRegex(ValueError, errors) as failure:
                    delivery.verify_download(self.artifact, self.expected)
                self.assertNotIn('fixture-only', str(failure.exception))
            else:
                delivery.verify_download(self.artifact, self.expected)
            self.assertNotIn('fixture-only', output.getvalue())
            self.assertEqual(download.call_count, attempts)
            self.assertEqual(link.call_count, max(1, attempts))
            self.assertEqual([c.args[0] for c in wait.call_args_list], [1, 2, 4][:max(0, attempts-1)])

    def unavailable(self, code=503, delay='0'):
        return urllib.error.HTTPError(self.url, code, 'fixture-only', {'Retry-After': delay}, None)

    def test_transient_download(self):
        self.fetch([self.unavailable(), urllib.error.URLError(TimeoutError()), io.BytesIO(b'qualified')], attempts=3)
        self.fetch([self.unavailable() for _ in range(4)], attempts=4, errors='HTTP 503')

    def test_stop_on_refusal_or_invalid_content(self):
        self.fetch([self.unavailable(403)], errors='HTTP 403')
        self.fetch([self.unavailable(delay='60')], errors='HTTP 503')
        self.fetch([urllib.error.URLError('fixture-only')], errors='network error')
        self.fetch([io.BytesIO(b'changed')], errors='read-back failed')
        self.fetch([], url='https://example.org/fixture-only', attempts=0, errors='Unexpected GitHub')


class MigrationHoldTest(unittest.TestCase):
    def test_hold_precedes_all_delivery_side_effects(self):
        with patch.object(delivery, 'MIGRATION_HOLD', True), patch.object(delivery.evidence, 'restore') as restore:
            with self.assertRaisesRegex(ValueError, 'M11'):
                delivery.deliver(None, [], None, None)
            restore.assert_not_called()


class DeliveryTest(unittest.TestCase):
    def setUp(self):
        hold = patch.object(delivery, 'MIGRATION_HOLD', False)
        hold.start()
        self.addCleanup(hold.stop)
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)/'checkout'
        self.remote = self.root.parent/'remote.git'
        self.root.mkdir()
        self.git('init','-b','main')
        self.git('config','user.name','Fixture')
        self.git('config','user.email','fixture@invalid')
        self.git('init','--bare','-b','main',self.remote)
        self.git('remote','add','origin',self.remote)
        version = self.root/delivery.VERSION
        version.parent.mkdir(parents=True)
        version.write_text('0.1.5\n')
        # The production preflight runs go test in the checkout being delivered.
        app = self.root/'internal/app'
        app.mkdir()
        (self.root/'go.mod').write_text('module deliveryfixture\ngo 1.26\n')
        (app/'knowledge_test.go').write_text('package app\nimport "testing"\nfunc TestKnowledge(t *testing.T) {}\n')
        self.git('add', delivery.VERSION, 'go.mod', 'internal/app')
        self.git('commit','-m','initial')
        self.git('push','origin','main')
        self.output = 'releases/linux/amd64/apparat/latest'
        self.plan = BuildPlan('linux/amd64/apparat','linux','amd64','apparat',self.root/self.output,True)
        self.storage = self.root/'.tmp'
        self.storage.mkdir()
        self.builds = 0

    def test_migration_candidates_never_publish(self):
        android = BuildPlan('android/arm64/apparat','android','arm64','apparat',
                            self.root/'releases/android/arm64/apparat/latest.apk',True)

        def compile_target(plan,dest):
            dest.write_bytes(plan.name.encode())
            return 0

        acceptance = delivery.evidence.artifact_acceptance
        with patch.object(delivery.evidence,'fingerprint',return_value='fixture'), patch.object(delivery,'MIGRATION_HOLD',True), patch.object(
                acceptance,'validate',return_value=None), patch.object(
                acceptance,'android',return_value={'state':'pending'}) as apk, patch.object(
                delivery,'publish') as publish, patch.object(delivery.evidence,'restore') as restore:
            with self.assertRaisesRegex(ValueError,'M11'):
                delivery.deliver(self.root,[self.plan,android],compile_target,self.storage)
            self.assertFalse(apk.call_args.kwargs['install'])
            publish.assert_not_called()
            restore.assert_not_called()
        report = json.loads(next(self.storage.glob('*/report.json')).read_text())
        self.assertFalse(report['accepted'])
        self.assertTrue(report['local_checks_passed'])
        self.assertFalse((self.root/'releases').exists())

    def git(self,*args):
        return subprocess.check_output(['git','-C',self.root,*args],stderr=subprocess.PIPE).decode().strip()

    def qualify(self,*args):
        self.builds += 1
        path = self.root/self.output
        path.parent.mkdir(parents=True,exist_ok=True)
        path.write_bytes(b'qualified')
        row = dict(name=self.plan.name,output=self.output,state='passed',sha256=delivery.evidence.digest(path))
        (self.root/delivery.REPORT).write_text(json.dumps(dict(accepted=True,inputs='inputs',targets=[row])))
        return 0

    def verify(self,path,digest):
        data = subprocess.check_output(['git','--git-dir',self.remote,'show','main:'+path])
        self.assertEqual(hashlib.sha256(data).hexdigest(),digest)

    def run_pipeline(self,qualify=None,verify=None):
        publish = delivery.publish
        with patch.object(delivery.evidence,'locked_run',side_effect=qualify or self.qualify), patch.object(
                delivery.evidence,'fingerprint',return_value='inputs'), patch.object(
                delivery,'publish',side_effect=lambda root,rows: publish(root,rows,verify or self.verify)):
            return delivery.deliver(self.root,[self.plan],None,self.storage)

    def test_resume_after_push_and_repeat(self):
        def interrupted(*args):
            raise OSError('network interrupted')
        with self.assertRaisesRegex(OSError,'network'):
            self.run_pipeline(verify=interrupted)
        head = self.git('rev-parse','HEAD')
        self.assertEqual(self.run_pipeline(),0)
        self.assertEqual(self.run_pipeline(),0)
        self.assertEqual(self.git('rev-parse','HEAD'),head)
        self.assertEqual(self.builds,1)

    def test_dirty_main_preserves_notes_and_blocks_unstaged_inputs(self):
        from scripts import checkout_identity
        notes = self.root / 'notes.md'
        notes.write_text('unrelated')
        with patch.object(Path, 'home', return_value=self.root.parent):
            checkout_identity.check(self.root, register=True)
            checkout_identity.check(self.root)
        self.assertEqual(self.run_pipeline(), 0)
        self.assertEqual(notes.read_text(), 'unrelated')
        self.assertIn('?? notes.md', self.git('status', '--porcelain'))
        (self.root / 'internal/app/changed.go').write_text('package app')
        with self.assertRaisesRegex(ValueError, 'Stage the intended build inputs'):
            self.run_pipeline()
        self.assertEqual(self.builds, 1)

    def test_unrelated_staged_edition_cannot_be_published(self):
        head = self.git('rev-parse', 'HEAD')
        foreign = self.root / 'releases/other-edition/latest'
        foreign.parent.mkdir(parents=True)
        foreign.write_text('unqualified')
        self.git('add', 'releases')
        with self.assertRaisesRegex(ValueError, 'outside this host matrix'):
            self.run_pipeline()
        self.assertEqual(self.git('rev-parse', 'HEAD'), head)
        self.assertEqual(self.git('ls-remote', 'origin', 'refs/heads/main').split()[0], head)

    def test_stale_report_and_changed_binary_require_new_qualification(self):
        self.assertEqual(self.run_pipeline(), 0)
        report = self.root / delivery.REPORT
        prior = json.loads(report.read_text())
        prior['targets'][0]['inputs'] = 'superseded'
        report.write_text(json.dumps(prior))
        self.assertEqual(self.run_pipeline(), 0)
        self.assertEqual(self.builds, 2)
        artifact = self.root / self.output
        artifact.write_bytes(b'unverified replacement')
        self.assertEqual(self.run_pipeline(), 0)
        self.assertEqual(self.builds, 3)
        self.assertEqual(artifact.read_bytes(), b'qualified')

    def test_failed_target_then_rejected_push(self):
        head = self.git('rev-parse','HEAD')
        self.assertEqual(self.run_pipeline(qualify=lambda *args: 1),1)
        self.assertEqual(self.git('rev-parse','HEAD'),head)
        hook = self.remote/'hooks/pre-receive'
        hook.write_text('#!/bin/sh\nexit 1\n')
        hook.chmod(0o755)
        with self.assertRaises(subprocess.CalledProcessError):
            self.run_pipeline()
        self.assertEqual(self.git('ls-remote','origin','refs/heads/main').split()[0],head)
        hook.unlink()
        self.assertEqual(self.run_pipeline(),0)
        self.assertEqual(self.builds,1)

    def test_linux_delivery_preserves_ineligible_android(self):
        apk = self.root/'releases/android/arm64/apparat/latest.apk'
        apk.parent.mkdir(parents=True)
        apk.write_bytes(b'previously qualified Android')
        previous = dict(name='android/arm64/apparat', output=str(apk.relative_to(self.root)),
                        state='passed', sha256=delivery.evidence.digest(apk), inputs='older Android inputs')
        (self.root/delivery.REPORT).write_text(json.dumps(dict(targets=[previous])))
        self.git('add', 'releases')
        self.git('commit', '-m', 'Existing Android qualification')
        self.git('push', 'origin', 'main')
        unavailable = BuildPlan('android/arm64/apparat', 'android', 'arm64', 'apparat', apk,
                                False, ('Canonical Pixel unavailable',))
        publish = delivery.publish
        with patch.object(delivery.evidence, 'locked_run', side_effect=self.qualify), patch.object(
                delivery.evidence, 'fingerprint', return_value='inputs'), patch.object(
                delivery, 'publish', side_effect=lambda root, rows: publish(root, rows, self.verify)):
            result = delivery.deliver(self.root, [self.plan, unavailable], None, self.storage)
        self.assertEqual(result, 0)
        self.assertEqual(apk.read_bytes(), b'previously qualified Android')
        report = json.loads((self.root/delivery.REPORT).read_text())
        android = next(r for r in report['targets'] if r['name'] == previous['name'])
        self.assertEqual(android, previous)
        linux = next(r for r in report['targets'] if r['name'] == self.plan.name)
        self.assertEqual(linux['version'], '0.1.6')
        self.assertEqual(linux['version'], (self.root/delivery.VERSION).read_text().strip())
