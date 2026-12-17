#!/usr/bin/env python3

import importlib.util
import os
import pathlib
import subprocess
import sys
import tempfile
import unittest
from unittest import mock


SCRIPTS = pathlib.Path(__file__).resolve().parent


def load(name):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS / (name + ".py"))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


FAKE_SSH = r"""
import os, pathlib, stat, sys

args = sys.argv[1:]
path = pathlib.Path(next(arg.split("=", 1)[1] for arg in args if arg.startswith("ControlPath=")))
with open(os.environ["SSH_TEST_LOG"], "a", encoding="utf-8") as log:
    if "-O" in args:
        assert args[args.index("-O") + 1] == "exit"
        log.write(f"close {path}\n")
        path.unlink(missing_ok=True)
    elif not path.exists():
        assert path.parent.parent == pathlib.Path("/tmp")
        assert stat.S_IMODE(path.parent.stat().st_mode) == 0o700
        log.write(f"open {path}\n")
        transient = os.environ.get("SSH_TEST_TRANSIENT", "")
        attempt_marker = pathlib.Path(os.environ["SSH_TEST_LOG"]).with_suffix(".attempted")
        if transient and (transient == "always" or not attempt_marker.exists()):
            attempt_marker.touch()
            print("Connection to 192.0.2.1 port 22 timed out", file=sys.stderr)
            sys.exit(255)
        attempt_marker.unlink(missing_ok=True)
        # Model Linux sun_path including NUL, with margin beyond OpenSSH's
        # temporary suffix. A regular file represents an open fake control.
        assert len(os.fsencode(path)) + len("." + "x" * 24) + 1 <= 108
        path.touch()
        if args[-1] == os.environ.get("SSH_TEST_FAIL_HOST"):
            sys.exit(255)
    else:
        log.write(f"use {path}\n")
"""


class ProductionSSHControlPathTest(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        root = pathlib.Path(work.name)
        self.long_tmp = root / ("长" * 36) / "ordinary"
        self.long_tmp.mkdir(parents=True)
        self.assertGreater(len(os.fsencode(self.long_tmp)), 108)
        self.log = root / "ssh.log"
        fake_ssh = root / "ssh"
        fake_ssh.write_text(f"#!{sys.executable}\n" + FAKE_SSH, encoding="utf-8")
        fake_ssh.chmod(0o755)
        # Stub only the port selection. Execute the local SSH adapter normally.
        fake_python = root / "python3"
        fake_python.write_text(f"#!/bin/sh\nif [ \"$1\" != - ]; then exec {sys.executable} \"$@\"; fi\n"
                               "cat >/dev/null\nprintf '18080\\n'\n", encoding="utf-8")
        fake_python.chmod(0o755)
        self.enterContext(mock.patch.dict(os.environ, {
            "PATH": f"{root}:{os.environ['PATH']}",
            "TMPDIR": str(self.long_tmp),
            "SSH_TEST_LOG": str(self.log),
            "SSH_TEST_FAIL_HOST": "",
        }))
        self.enterContext(mock.patch.object(tempfile, "tempdir", None))

    def check_controls(self, count, *, expect_exit=True):
        events = self.log.read_text(encoding="utf-8").splitlines()
        opened = [pathlib.Path(event[5:]) for event in events if event.startswith("open ")]
        closed = [pathlib.Path(event[6:]) for event in events if event.startswith("close ")]
        self.assertEqual(len(opened), count, events)
        # Deployment cleanup sends -O exit only for a real socket. Its
        # fake regular control file still exercises unlink and rmdir.
        self.assertCountEqual(opened if expect_exit else [], closed)
        for path in opened:
            self.assertFalse(path.parent.exists(), path)
        self.log.unlink()
        return {path.parent for path in opened}

    def test_shell_entrypoints(self):
        commands = {
            "shared-assets-public-verification.sh": r"""
                trap shared_assets_cleanup_network_ssh EXIT
                SHARED_ASSETS_NETWORK_SSH_HOST=zgocloud
                shared_assets_setup_network_ssh
                [[ ${SHARED_ASSETS_CURL_NETWORK_OPTIONS[0]} == --socks5-hostname ]]
                [[ ${SHARED_ASSETS_CURL_NETWORK_OPTIONS[1]} == 127.0.0.1:* ]]
            """,
            "deploy-production.sh": 'SSH_HOST=aliyun\n',
            "deploy-shared-assets.sh": "",
        }
        for name, command in commands.items():
            with self.subTest(entrypoint=name):
                verifier = name == "shared-assets-public-verification.sh"
                if not verifier:
                    command += r"""
                        trap cleanup_ssh_multiplex EXIT
                        setup_ssh_multiplex
                        [[ $RSYNC_SSH_COMMAND == *"ControlPath=$SSH_CONTROL_PATH"* ]]
                        ssh "${SSH_OPTIONS[@]}" "$SSH_HOST"
                    """
                run = ["bash", "-ec", 'source "$1"\n' + command + '\nmktemp\nprintf "ready\\n"\n',
                       "fixture", str(SCRIPTS / name)]
                result = subprocess.run(run, check=False, capture_output=True, text=True)
                self.assertEqual(result.returncode, 0, result.stderr)
                ordinary = pathlib.Path(result.stdout.splitlines()[-2])
                self.assertEqual(ordinary.parent, self.long_tmp)
                self.assertTrue(ordinary.is_file())
                first_dirs = self.check_controls(1, expect_exit=verifier)
                with mock.patch.dict(os.environ, {"SSH_TEST_FAIL_HOST": "zgocloud" if verifier else "aliyun"}):
                    result = subprocess.run(run, check=False, capture_output=True, text=True)
                self.assertNotEqual(result.returncode, 0)
                self.assertNotIn("ready", result.stdout)
                if verifier:
                    self.assertIn("SSH ControlMaster + SOCKS failed", result.stderr)
                self.assertTrue(first_dirs.isdisjoint(self.check_controls(1, expect_exit=verifier)))

    def test_first_production(self):
        first = load("first-production")
        release = self.long_tmp / "go-tour-release-es-ES-fixture"
        release.mkdir()
        info = {"locale": "es-ES", "input_identity": "a" * 64,
                "content": {"identity": "b" * 64, "shared_assets_identity": "c" * 64}}
        identity = {"locales": [{"locale": "es-ES", "production_state": "first-production",
                                 "cdn": "cloudflare", "production_hostname": "fixture.invalid"}],
                    "shared": {"aliyun_ssh_alias": "aliyun", "zgocloud_ssh_alias": "zgocloud"}}
        with mock.patch.object(first.CONTRACT, "load", return_value=info), \
                mock.patch.object(first.IDENTITY, "load_identity", return_value=identity):
            for fail_host in ("", "aliyun"):
                with self.subTest(fail_host=fail_host), \
                        mock.patch.dict(os.environ, {"SSH_TEST_FAIL_HOST": fail_host}), \
                        mock.patch.object(first.Orchestrator, "_free_loopback_port", side_effect=[18080, 18081]):
                    instance = first.Orchestrator(release)
                    try:
                        if fail_host:
                            with self.assertRaises(first.FirstProductionError):
                                instance.setup_cloudflare_network_tunnel()
                        else:
                            instance.setup_cloudflare_network_tunnel()
                    finally:
                        instance.cleanup()
                    dirs = self.check_controls(2)
                    if fail_host:
                        self.assertTrue(first_dirs.isdisjoint(dirs))
                    else:
                        first_dirs = dirs
        with tempfile.NamedTemporaryFile() as ordinary:
            self.assertEqual(pathlib.Path(ordinary.name).parent, self.long_tmp)

    def test_cdn(self):
        cdn = load("production-cdn")
        hosts = {"aliyun_ssh_alias": "aliyun", "zgocloud_ssh_alias": "zgocloud"}
        for fail_host, count in (("", 2), ("aliyun", 2), ("zgocloud", 1)):
            with self.subTest(fail_host=fail_host), \
                    mock.patch.dict(os.environ, {"SSH_TEST_FAIL_HOST": fail_host}), \
                    mock.patch.object(cdn, "_free_port", side_effect=[18080, 18081]):
                config = {"action": "preflight", "provider": "cloudflare"}
                before_request = mock.Mock()
                if fail_host:
                    with self.assertRaises((cdn.CDNError, subprocess.CalledProcessError)):
                        cdn._run_remote_config(hosts, config, before_request)
                    before_request.assert_not_called()
                else:
                    cdn._run_remote_config(hosts, config, before_request)
                    before_request.assert_called_once_with()
                    self.assertTrue(config["socks"].startswith("127.0.0.1:"))
                dirs = self.check_controls(count)
                if fail_host:
                    self.assertTrue(first_dirs.isdisjoint(dirs))
                else:
                    first_dirs = dirs

    def test_master_retries_before_any_socket_exists(self):
        ssh = load("production_ssh")
        for mode, expected_attempts, expected_status in (("once", 2, 0), ("always", 3, 255)):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory(dir="/tmp", prefix="go-tour-fixture.") as private, \
                    mock.patch.object(ssh, "time") as fake_time, mock.patch.dict(os.environ, {"SSH_TEST_TRANSIENT": mode}):
                path = pathlib.Path(private) / "control"
                result = ssh.open_master("zgocloud", path, forwarding=["-D", "127.0.0.1:18080"])
                self.assertEqual(result.returncode, expected_status)
                self.assertEqual(len(self.log.read_text().splitlines()), expected_attempts)
                self.assertEqual([call.args[0] for call in fake_time.sleep.call_args_list], [2, 5][:expected_attempts - 1])
                self.assertEqual(path.exists(), expected_status == 0)
                self.log.unlink()
        self.assertFalse(path.parent.exists())

    def test_authentication_host_key_and_ambiguous_failures_do_not_retry(self):
        ssh = load("production_ssh")
        for failure in ("Permission denied (publickey).", "Host key verification failed.",
                        "Connection closed by remote host", "",
                        "Host key verification failed.\nConnection to 192.0.2.1 port 22 timed out"):
            with self.subTest(failure=failure), mock.patch.object(ssh, "time") as fake_time:
                command = mock.Mock(return_value=subprocess.CompletedProcess([], 255, stderr=failure))
                self.assertEqual(ssh.retry_connection("aliyun", command).returncode, 255)
                command.assert_called_once()
                fake_time.sleep.assert_not_called()

    def test_probe_retries_local_timeout_with_existing_budget(self):
        ssh = load("production_ssh")
        timeout = subprocess.TimeoutExpired(["ssh"], 15)
        success = subprocess.CompletedProcess(["ssh"], 0)
        for exits, delays in (([timeout, success], [2]), ([timeout] * 3, [2, 5])):
            with self.subTest(delays=delays), mock.patch.object(ssh, "time") as fake_time, \
                    mock.patch.object(ssh.subprocess, "run", side_effect=exits) as run:
                if exits[-1] is timeout:
                    with self.assertRaises(subprocess.TimeoutExpired): ssh.probe("aliyun")
                else:
                    ssh.probe("aliyun")
                self.assertEqual([call.args[0] for call in fake_time.sleep.call_args_list], delays)
                self.assertEqual([call.kwargs["timeout"] for call in run.call_args_list], [15] * len(exits))
                self.assertTrue(all(call.args[0][-2:] == ["aliyun", "true"] for call in run.call_args_list))

    def test_probe_timeout_with_authentication_or_host_key_failure_does_not_retry(self):
        ssh = load("production_ssh")
        for stderr in (b"Permission denied (publickey).", b"Host key verification failed."):
            with self.subTest(stderr=stderr), mock.patch.object(ssh, "time") as fake_time, \
                    mock.patch.object(ssh.subprocess, "run", side_effect=subprocess.TimeoutExpired("ssh", 15, stderr=stderr)) as run:
                with self.assertRaises(subprocess.TimeoutExpired): ssh.probe("aliyun")
                run.assert_called_once()
                fake_time.sleep.assert_not_called()

    def test_master_timeout_retry_requires_connection_evidence_and_no_control_files(self):
        ssh = load("production_ssh")
        early = b"Connection to 192.0.2.1 port 22 timed out\n"
        for stderr, residue, retry in ((early, None, True), (b"", None, False), (early, "control", False),
                                       (early, "control.suffix", False)):
            with self.subTest(stderr=stderr, residue=residue), tempfile.TemporaryDirectory() as private, \
                    mock.patch.object(ssh, "time") as fake_time:
                control = pathlib.Path(private) / "control"

                def timed_out(command, **kwargs):
                    kwargs["stderr"].write(stderr)
                    if residue:
                        control.with_name(residue).symlink_to("missing")
                    raise subprocess.TimeoutExpired(command, 30)

                with mock.patch.object(ssh.subprocess, "run") as run:
                    run.side_effect = lambda *a, **kw: timed_out(*a, **kw) if run.call_count == 1 else subprocess.CompletedProcess([], 0)
                    if retry:
                        self.assertEqual(ssh.open_master("aliyun", control).returncode, 0)
                        fake_time.sleep.assert_called_once_with(2)
                        self.assertFalse(control.exists())
                    else:
                        with self.assertRaises(subprocess.TimeoutExpired): ssh.open_master("aliyun", control)
                        fake_time.sleep.assert_not_called()
                        if residue:
                            self.assertTrue(control.with_name(residue).is_symlink())
                    self.assertEqual([call.kwargs["timeout"] for call in run.call_args_list], [30] * (2 if retry else 1))
                    self.assertTrue(all(call.kwargs["stderr"].closed for call in run.call_args_list))


if __name__ == "__main__":
    unittest.main()
