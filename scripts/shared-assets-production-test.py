#!/usr/bin/env python3

import hashlib
import importlib.util
import json
import pathlib
import subprocess
import tempfile
import unittest
from unittest import mock


ROOT = pathlib.Path(__file__).resolve().parent.parent
SPEC = importlib.util.spec_from_file_location("shared_assets_production", ROOT / "scripts" / "shared-assets-production.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class SharedAssetsProductionTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.export = pathlib.Path(self.temp.name) / "formal-export"
        self.export.mkdir()
        (self.export / "SHA256SUMS").write_text("formal manifest\n", encoding="utf-8")
        self.receipt = pathlib.Path(str(self.export) + ".verification-receipt.json")

    def tearDown(self):
        self.temp.cleanup()

    def write_v1(self, result, changed):
        digest = hashlib.sha256((self.export / "SHA256SUMS").read_bytes()).hexdigest()
        self.receipt.write_text(json.dumps({
            "schema": MODULE.CDN.SHARED_ASSETS_RECEIPT_V1,
            "export_dir": str(self.export),
            "manifest_sha256": digest,
            "deployment_result": result,
            "production_base_url": "https://assets-go-dev.shuijingwanwq.com",
            "changed_paths": changed,
            "boundary_paths": MODULE.CDN.SHARED_ASSETS_BOUNDARY_PATHS,
        }), encoding="utf-8")

    def finish_purge(self, workflow, command, changed):
        # Only the execution record advances beyond origin deployment.
        path = workflow.receipt_path
        self.assertEqual(command[-2:], ["--receipt", path])
        receipt = json.loads(path.read_text(encoding="utf-8"))
        self.assertEqual(receipt["changed_paths"], changed)
        self.assertEqual(receipt["purge_result"], "PENDING")
        receipt["purge_result"] = "PASS"
        path.write_text(json.dumps(receipt), encoding="utf-8")

    def execute_verified(self, workflow, run, *, carried=False):
        core = {"result": "PASS", "shared_assets": {"fixture.css": "a" * 64}}
        with mock.patch.object(MODULE.Workflow, "_run", side_effect=run), \
                mock.patch.object(MODULE.CONTRACT, "run", return_value=json.dumps(core)) as validate, \
                mock.patch.object(MODULE.CONTRACT, "shared_origin") as origin, \
                mock.patch.object(MODULE.CONTRACT, "shared_freshness") as freshness, \
                mock.patch.object(subprocess, "run", side_effect=AssertionError("unexpected real process")):
            workflow.execute()
        validate.assert_called_once_with(["go", "run", "-mod=readonly", "./cmd/tour-i18n", "assets",
                                          "validate", "--input", self.export, "--json"], capture=True)
        if carried:
            origin.assert_not_called()
            freshness.assert_called_once_with({"content": core}, workflow.shared)
        else:
            origin.assert_called_once_with(core, workflow.shared)
            freshness.assert_not_called()

    def run_fresh_export(self, result, changed):
        workflow = MODULE.Workflow(self.export)
        calls = []
        original = []

        def run(stage, command, timeout):
            calls.append((stage, [str(value) for value in command]))
            if stage == "deploy":
                self.write_v1(result, changed)
                original.append(self.receipt.read_bytes())
            if stage == "purge":
                self.finish_purge(workflow, command, changed)

        self.execute_verified(workflow, run)
        self.assertEqual(original, [self.receipt.read_bytes()])
        self.assertEqual(calls[-1][1][-1], str(workflow.receipt_path))
        receipt = json.loads(workflow.receipt_path.read_text(encoding="utf-8"))
        self.assertEqual(receipt["deployment_result"], result)
        self.assertNotIn("token", json.dumps(receipt).lower())
        return [stage for stage, _ in calls], receipt

    def test_deployed_purges_then_verifies_and_records_pass(self):
        stages, receipt = self.run_fresh_export("DEPLOYED", ["SHA256SUMS", "tour/static/css/app.css"])
        self.assertEqual(stages, ["current-export", "cdn-preflight", "deploy", "purge", "verify"])
        self.assertEqual((receipt["purge_result"], receipt["verification_result"]), ("PASS", "PASS"))

    def test_no_changes_skips_purge_but_still_verifies(self):
        stages, receipt = self.run_fresh_export("NO_CHANGES", [])
        self.assertEqual(stages, ["current-export", "cdn-preflight", "deploy", "verify"])
        self.assertEqual((receipt["purge_result"], receipt["verification_result"]), ("SKIPPED", "PASS"))

    def test_purge_failure_preserves_original_paths_for_resume(self):
        workflow = MODULE.Workflow(self.export)
        changed = ["SHA256SUMS", "tour/static/css/app.css"]
        calls = []

        def first(stage, command, timeout):
            calls.append(stage)
            if stage == "deploy":
                self.write_v1("DEPLOYED", changed)
            if stage == "purge":
                raise MODULE.SharedAssetsProductionError("purge", "definite failure")

        with mock.patch.object(MODULE.Workflow, "_run", side_effect=first), \
                self.assertRaisesRegex(MODULE.SharedAssetsProductionError, "definite failure"):
            workflow.execute()
        self.assertEqual(calls, ["current-export", "cdn-preflight", "deploy", "purge"])
        original = self.receipt.read_bytes()
        pending = json.loads(workflow.receipt_path.read_bytes())
        self.assertEqual(pending["changed_paths"], changed)
        self.assertEqual(pending["purge_result"], "PENDING")
        resumed = MODULE.Workflow(self.export)
        resumed_calls = []

        def resume(stage, command, timeout):
            resumed_calls.append(stage)
            if stage == "purge":
                self.finish_purge(resumed, command, changed)

        self.execute_verified(resumed, resume)
        self.assertEqual(resumed_calls, ["current-export", "cdn-preflight", "purge", "verify"])
        self.assertEqual(self.receipt.read_bytes(), original)
        self.assertEqual(json.loads(original)["changed_paths"], changed)
        completed = json.loads(resumed.receipt_path.read_bytes())
        self.assertEqual(completed["changed_paths"], changed)
        self.assertEqual((completed["purge_result"], completed["verification_result"]), ("PASS", "PASS"))

    def test_verify_failure_retries_without_repeating_purge(self):
        workflow = MODULE.Workflow(self.export)
        changed = ["tour/static/css/app.css"]

        def first(stage, command, timeout):
            if stage == "deploy":
                self.write_v1("DEPLOYED", changed)
            if stage == "purge":
                self.finish_purge(workflow, command, changed)
            if stage == "verify":
                raise MODULE.SharedAssetsProductionError("verify", "public SHA mismatch")

        with mock.patch.object(MODULE.Workflow, "_run", side_effect=first), \
                self.assertRaisesRegex(MODULE.SharedAssetsProductionError, "public SHA mismatch"):
            workflow.execute()
        original = self.receipt.read_bytes()
        pending = json.loads(workflow.receipt_path.read_bytes())
        self.assertEqual((pending["purge_result"], pending["verification_result"]), ("PASS", "PENDING"))
        resumed = MODULE.Workflow(self.export)
        calls = []
        self.execute_verified(resumed, lambda stage, command, timeout: calls.append(stage))
        self.assertEqual(calls, ["current-export", "verify"])
        self.assertEqual(self.receipt.read_bytes(), original)
        self.assertEqual(json.loads(resumed.receipt_path.read_bytes())["verification_result"], "PASS")

    def test_historical_v1_receipt_is_mechanically_migrated(self):
        changed = ["SHA256SUMS"]
        self.write_v1("DEPLOYED", changed)
        original = self.receipt.read_bytes()
        workflow = MODULE.Workflow(self.export)
        self.assertFalse(workflow.receipt_path.exists())
        self.assertEqual(workflow.receipt["schema"], MODULE.CDN.SHARED_ASSETS_RECEIPT_V2)
        # The v2 state may only be published after current-export succeeds.
        with mock.patch.object(MODULE.Workflow, "_run", side_effect=MODULE.SharedAssetsProductionError(
                "current-export", "stale export")) as check, self.assertRaisesRegex(
                MODULE.SharedAssetsProductionError, "stale export"):
            workflow.execute()
        self.assertEqual(check.call_args.args[0], "current-export")
        self.assertFalse(workflow.receipt_path.exists())
        self.assertEqual(self.receipt.read_bytes(), original)
        workflow = MODULE.Workflow(self.export)
        calls = []

        def migrate(stage, command, timeout):
            calls.append(stage)
            if stage == "cdn-preflight":
                migrated = json.loads(workflow.receipt_path.read_bytes())
                self.assertEqual(migrated["schema"], MODULE.CDN.SHARED_ASSETS_RECEIPT_V2)
                self.assertEqual((migrated["purge_result"], migrated["verification_result"]), ("PENDING", "PENDING"))
            if stage == "purge":
                self.finish_purge(workflow, command, changed)

        self.execute_verified(workflow, migrate)
        self.assertEqual(calls, ["current-export", "cdn-preflight", "purge", "verify"])
        self.assertEqual(self.receipt.read_bytes(), original)

    def test_uncertain_attempt_is_never_retried(self):
        self.write_v1("DEPLOYED", ["SHA256SUMS"])
        workflow = MODULE.Workflow(self.export)
        workflow.receipt["purge_result"] = "ATTEMPTED"
        workflow._write()
        with mock.patch.object(MODULE.Workflow, "_run") as run, \
                self.assertRaisesRegex(MODULE.SharedAssetsProductionError, "refusing duplicate"):
            MODULE.Workflow(self.export)
        run.assert_not_called()

    def test_complete_v2_pass_performs_no_deploy_purge_or_verify(self):
        self.write_v1("DEPLOYED", ["SHA256SUMS"])
        workflow = MODULE.Workflow(self.export)
        workflow.receipt["purge_result"] = "PASS"
        workflow.receipt["verification_result"] = "PASS"
        workflow._write()
        resumed = MODULE.Workflow(self.export)
        original = self.receipt.read_bytes(), resumed.receipt_path.read_bytes()
        calls = []
        self.execute_verified(resumed, lambda stage, command, timeout: calls.append(stage), carried=True)
        self.assertEqual(calls, ["current-export"])
        self.assertEqual(original, (self.receipt.read_bytes(), resumed.receipt_path.read_bytes()))

    def test_real_runner_never_reads_stdin(self):
        with mock.patch.object(MODULE.subprocess, "run", return_value=subprocess.CompletedProcess([], 0)) as run:
            MODULE.Workflow._run("test", ["true"], 1)
        self.assertIs(run.call_args.kwargs["stdin"], subprocess.DEVNULL)


if __name__ == "__main__":
    unittest.main()
