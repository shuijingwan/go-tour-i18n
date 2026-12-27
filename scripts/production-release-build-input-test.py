#!/usr/bin/env python3
"""Local publish input contract only. Never execute a deployment or asset command."""

import contextlib
import importlib.util
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock

SPEC = importlib.util.spec_from_file_location(
    "publish_inputs", Path(__file__).with_name("production-release-batch.py"))
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class PublishInputsTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.out = Path(tmp.name)
        self.locales = ["fr-FR", "de-DE"]
        identity = {"locales": [{"locale": loc, "production_state": "live"} for loc in self.locales]}
        load = mock.patch.object(MODULE.IDENTITY, "load_identity", return_value=identity)
        load.start()
        self.addCleanup(load.stop)
        self.builds = {loc: (letter * 64, str(self.out / f"accepted = {loc}"))
                       for loc, letter in zip(self.locales, ("a", "b"))}
        self.specs = [f"{loc}={sha}={path}" for loc, (sha, path) in self.builds.items()]
        for _, directory in self.builds.values():
            Path(directory).mkdir()

    def batch(self, specs, all_live=False, output=None):
        args = ["--output-root", str(output or self.out)]
        if all_live:
            args += ["--all-live"]
        else:
            for locale in self.locales:
                args += ["--locale", locale]
        for spec in specs:
            args += ["--sealed-build", spec]
        parsed = MODULE.parse_args(args)
        return MODULE.ReleaseBatch(parsed.output_root, parsed.all_live, parsed.locale,
                                   sealed_builds=parsed.sealed_build)

    def summary(self):
        releases = []
        for loc, (sha, _) in self.builds.items():
            release = self.out / ("fixture-" + loc + "-" + "f" * 12)
            release.mkdir(exist_ok=True)
            releases.append({"locale": loc, "result": "PASS", "release_dir": str(release),
                             "published_at": "2026-01-01T00:00:00Z", "input_build_sha256": sha})
        return {"repository_head": "f" * 40, "releases": releases}

    def test_publish_only_preserves_selection_order_and_binding(self):
        for all_live in (False, True):
            obj = self.batch(self.specs[::-1], all_live)
            with mock.patch.object(obj, "_run", return_value=json.dumps(self.summary())) as fake:
                obj._publish()
            fake.assert_called_once()
            stage, cmd, _ = fake.call_args.args
            self.assertEqual(stage, "publish")
            self.assertIn("publish-batch", cmd)
            self.assertEqual(cmd[-8:], ["--locale", self.locales[0], "--sealed-build", self.specs[0],
                                        "--locale", self.locales[1], "--sealed-build", self.specs[1]])
            self.assertEqual(obj.publish_status, "PASS")
            self.assertTrue(obj.needs_shared_assets)

    def test_default_has_no_extra_flags_or_required_summary_fields(self):
        obj = self.batch([])
        response = self.summary()
        for release in response["releases"]:
            del release["input_build_sha256"]
        with mock.patch.object(obj, "_run", return_value=json.dumps(response)) as fake:
            obj._publish()
        self.assertNotIn("--sealed-build", fake.call_args.args[1])
        self.assertEqual(obj.publish_status, "PASS")

    def test_reject_unsafe_paths_before_shared_export(self):
        # The first local write is under the Python output root. Waiting for
        # the Go publisher to discover an overlap could alter the input.
        first, _ = self.specs
        a, b = (Path(directory) for _, directory in self.builds.values())
        child, alias = b / "subdirectory", self.out / "link"
        child.mkdir()
        alias.symlink_to(b, target_is_directory=True)
        original = sorted(self.out.rglob("*"))
        for output, directory in ((b, b), (child, b), (self.out, a), (self.out, alias),
                                  (self.out, alias / child.name), (self.out, self.out / "missing")):
            second = f"{self.locales[1]}={'b' * 64}={directory}"
            with self.subTest(output=output, directory=directory):
                with self.assertRaisesRegex(MODULE.ReleaseBatchError, "sealed-build"):
                    self.batch([first, second], output=output)
                self.assertEqual(sorted(self.out.rglob("*")), original)

    def test_inexact_selection_and_wrong_identity(self):
        first, second = self.specs
        for invalid in ([first], [first, first], [first, second, first], [first, "de-DE=x=y"],
                        [first, second.replace("de-DE", "fr-CA")], [first, "de-DE=" + "a"*64 + "="]):
            with self.assertRaises(MODULE.ReleaseBatchError):
                self.batch(invalid)
        with contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
            MODULE.parse_args(["--sealed-build", first])
        for wrong in ("", self.builds[self.locales[1]][0]):
            obj = self.batch(self.specs)
            response = self.summary()
            response["releases"][0]["input_build_sha256"] = wrong
            with mock.patch.object(obj, "_run", return_value=json.dumps(response)):
                with self.assertRaisesRegex(MODULE.ReleaseBatchError, "identity mismatch"):
                    obj._publish()
            self.assertIsNone(obj.publish_result)

    def test_resume_never_accepts_a_new_selection(self):
        for flag in ("--resume", "--resume-maintenance"):
            for extra in (["--sealed-build", self.specs[0]],
                          ["--locale", self.locales[0], "--sealed-build", self.specs[0]],
                          ["--all-live"], ["--output-root", str(self.out)]):
                for value in ("state.json", "", "   "):
                    with self.subTest(flag=flag, value=value, extra=extra), \
                            contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
                        MODULE.parse_args([flag, value] + extra)

    def prepare_published(self, specs):
        obj = self.batch(specs)
        obj.assets_export.mkdir()
        (obj.assets_export / "SHA256SUMS").write_text("asset manifest\n")
        response = self.summary()
        for item in response["releases"]:
            path = Path(item["release_dir"])
            manifest = {key: item[key] for key in ("locale", "published_at", "input_build_sha256")}
            if not specs:
                # Pre-existing summary and state did not persist a Build choice.
                del item["input_build_sha256"]
            (path / "release.json").write_text(json.dumps(manifest))
            (path / "SHA256SUMS").write_text(MODULE.sha256_file(path / "release.json") + "  release.json\n")
        with mock.patch.object(obj, "_run", return_value=json.dumps(response)):
            obj._publish()
        return obj

    @staticmethod
    def load_release(path, *, current):
        if not current:
            raise AssertionError("release must be checked against current inputs")
        manifest = json.loads((path / "release.json").read_bytes())
        return {"locale": manifest["locale"], "input_identity": MODULE.sha256_file(path / "SHA256SUMS")}

    def test_fresh_state_requires_the_actual_manifest_to_match_the_build(self):
        obj = self.prepare_published(self.specs)
        item = obj.publish_result["releases"][0]
        path = Path(item["release_dir"])
        manifest = json.loads((path / "release.json").read_bytes())
        with mock.patch.object(obj, "_repository_identity", return_value="f" * 40), \
                mock.patch.object(MODULE.MAINTENANCE.CORE.CONTRACT, "load", side_effect=self.load_release):
            manifest["input_build_sha256"] = self.builds[self.locales[1]][0]
            (path / "release.json").write_text(json.dumps(manifest))
            (path / "SHA256SUMS").write_text(MODULE.sha256_file(path / "release.json") + "  release.json\n")
            with self.assertRaisesRegex(MODULE.ReleaseBatchError, "build identity mismatch"):
                obj._write_state()
            self.assertFalse(obj.state_path.exists())
            self.assertFalse(obj.resume_available)
            manifest["input_build_sha256"] = item["input_build_sha256"]
            (path / "release.json").write_text(json.dumps(manifest))
            (path / "SHA256SUMS").write_text(MODULE.sha256_file(path / "release.json") + "  release.json\n")
            obj._write_state()
        self.assertNotIn("sealed_build", obj.state_path.read_text())
        self.assertNotIn("input_build_sha256", obj.state_path.read_text())

    def legacy_state(self):
        obj = self.prepare_published([])
        with mock.patch.object(obj, "_repository_identity", return_value="f" * 40), \
                mock.patch.object(MODULE.MAINTENANCE.CORE.CONTRACT, "load", side_effect=self.load_release):
            obj._write_state()
        receipt = Path(str(obj.assets_export) + ".shared-assets-execution.json")
        receipt.write_text(json.dumps({
            "schema": "go-tour-i18n/shared-assets-production-receipt/v2",
            "export_dir": str(obj.assets_export), "manifest_sha256": MODULE.sha256_file(obj.assets_export / "SHA256SUMS"),
            "deployment_result": "NO_CHANGES", "purge_result": "SKIPPED", "verification_result": "PASS",
        }))
        return obj.state_path, receipt

    def test_old_state_resumes_in_order_without_build_or_republication(self):
        path, receipt = self.legacy_state()
        original = path.read_bytes(), receipt.read_bytes()
        releases = [item["release_dir"] for item in json.loads(original[0])["releases"]]
        for _, build in self.builds.values():
            Path(build).rmdir()
        for flag in ("--resume", "--resume-maintenance"):
            calls = []

            def run(stage, command, timeout):
                calls.append(stage)
                if stage == "maintenance":
                    self.assertEqual(command[1:], releases)

            batch = MODULE.ReleaseBatch
            with self.subTest(flag=flag), \
                    mock.patch.object(batch, "_run", side_effect=run), \
                    mock.patch.object(batch, "_publish", side_effect=AssertionError("unexpected publish")), \
                    mock.patch.object(batch, "_repository_identity", return_value="f" * 40), \
                    mock.patch.object(MODULE.MAINTENANCE.CORE.CONTRACT, "load", side_effect=self.load_release), \
                    mock.patch.object(batch, "_maintenance_complete_snapshot", return_value=set(releases)), \
                    mock.patch.object(batch, "_maintenance_rows") as rows, mock.patch.object(batch, "print_summary"):
                self.assertEqual(MODULE.main([flag, str(path)]), 0)
                rows.assert_called_once_with(set(releases))
                expected = ["resume-assets-validate"]
                if flag == "--resume":
                    expected.append("shared-assets")
                self.assertEqual(calls, expected + ["maintenance"])
                self.assertEqual(original, (path.read_bytes(), receipt.read_bytes()))

    def test_changed_old_inputs_stop_before_maintenance(self):
        path, receipt = self.legacy_state()
        original = path.read_bytes()
        data = json.loads(original)
        release = Path(data["releases"][0]["release_dir"])
        export = Path(data["shared_assets"]["export_dir"])
        with mock.patch.object(MODULE.ReleaseBatch, "_run") as run, \
                mock.patch.object(MODULE.ReleaseBatch, "_repository_identity", return_value="f" * 40) as head, \
                mock.patch.object(MODULE.MAINTENANCE.CORE.CONTRACT, "load", side_effect=self.load_release):
            for target, error in ((export / "SHA256SUMS", "shared-assets manifest"),
                                  (release / "release.json", "release manifest"),
                                  (release / "SHA256SUMS", "sealed current input")):
                saved = target.read_bytes()
                target.write_bytes(saved + b"\n")
                with self.subTest(target=target), self.assertRaisesRegex(MODULE.ReleaseBatchError, error):
                    MODULE.ReleaseBatch.from_state(path).execute(resume=True)
                target.write_bytes(saved)
            head.return_value = "a" * 40
            with self.assertRaisesRegex(MODULE.ReleaseBatchError, "HEAD"):
                MODULE.ReleaseBatch.from_state(path).execute(resume=True)
            run.assert_not_called()
            head.return_value = "f" * 40
            prior = json.loads(receipt.read_bytes())
            prior["manifest_sha256"] = "a" * 64
            receipt.write_text(json.dumps(prior))
            with self.assertRaisesRegex(MODULE.ReleaseBatchError, "complete v2 PASS"):
                MODULE.ReleaseBatch.from_state(path).execute_maintenance_recovery()
            self.assertEqual([call.args[0] for call in run.call_args_list], ["resume-assets-validate"])
            self.assertEqual(path.read_bytes(), original)


if __name__ == "__main__":
    unittest.main()
