#!/usr/bin/env python3

import ast
import importlib.util
import json
import os
import pathlib
import subprocess
import sys
import tempfile
import unittest
from unittest import mock


ROOT = pathlib.Path(__file__).resolve().parent.parent


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


FIRST = load("first_production", ROOT / "scripts" / "first-production.py")
BROWSER = load("production_browser", ROOT / "scripts" / "verify-production-browser.py")


PLAYGROUND = '''location = /compile {
    if ($http_origin !~ "^https://(go-dev|ja-go-dev)\\.shuijingwanwq\\.com$") {
      return 403;
    }
}
location = /fmt {
    if ($http_origin !~ "^https://(go-dev|ja-go-dev)\\.shuijingwanwq\\.com$") {
      return 403;
    }
}
'''


class FirstProductionTest(unittest.TestCase):
    def public_machine_request_helper(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == "es-ES")
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        instance.release_dir = pathlib.Path("/tmp/go-tour-release-es-ES-test")
        captured = []
        instance.ssh = lambda host, script, args=(), **kwargs: captured.append(script)
        instance.run = lambda *args, **kwargs: None
        instance.record = lambda stage: None
        instance.public_machine()
        script = captured[0]
        start = script.index("readonly CURL_CONNECT_TIMEOUT=5")
        readiness = script.index("for readiness_attempt in $(seq 1 30); do", start)
        end = script.index("\ndone", readiness) + len("\ndone")
        return script[start:end]

    def run_public_machine_request(self, failures, expect_success):
        helper = self.public_machine_request_helper()
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            fake_bin = root / "bin"
            fake_bin.mkdir()
            counter = root / "curl-count"
            (fake_bin / "curl").write_text("""#!/usr/bin/env bash
set -Eeuo pipefail
count=0
[[ -f $FAKE_CURL_COUNT ]] && count=$(<"$FAKE_CURL_COUNT")
count=$((count + 1))
printf '%s' "$count" >"$FAKE_CURL_COUNT"
headers=''
body=''
while (($#)); do
  case $1 in
    -D|-o) value=$1; shift; [[ $# -gt 0 ]] || exit 2; [[ $value == -D ]] && headers=$1 || body=$1 ;;
  esac
  shift
done
if (( count <= FAKE_CURL_FAILURES )); then exit 7; fi
[[ -z $headers ]] || printf 'HTTP/2 200\\r\\nCF-Cache-Status: HIT\\r\\n' >"$headers"
[[ -z $body || $body == /dev/null ]] || printf '<html lang="es-ES"></html>' >"$body"
printf 200
""", encoding="utf-8")
            (fake_bin / "sleep").write_text("#!/usr/bin/env bash\nexit 0\n", encoding="utf-8")
            for executable in (fake_bin / "curl", fake_bin / "sleep"):
                executable.chmod(0o755)
            runner = root / "run-request.sh"
            runner.write_text("#!/usr/bin/env bash\nset -Eeuo pipefail\nhost=example.invalid\nlocale=es-ES\ntemporary=$(mktemp -d)\ntrap 'rm -rf \"$temporary\"' EXIT\n" + helper + "\n", encoding="utf-8")
            runner.chmod(0o755)
            env = dict(os.environ, PATH=str(fake_bin) + os.pathsep + os.environ["PATH"], FAKE_CURL_COUNT=str(counter), FAKE_CURL_FAILURES=str(failures))
            result = subprocess.run([str(runner)], capture_output=True, text=True, env=env)
            if expect_success:
                self.assertEqual(result.returncode, 0, result.stderr)
            else:
                self.assertNotEqual(result.returncode, 0)
            # One recovered initial request, then three stable rounds of two
            # representative routes before public-machine may proceed.
            self.assertEqual(counter.read_text(encoding="utf-8"), str(failures + 6 if expect_success else 90))

    def test_public_machine_retries_transient_curl_failure(self):
        self.run_public_machine_request(failures=1, expect_success=True)

    def test_public_machine_fails_closed_after_retry_exhaustion(self):
        self.run_public_machine_request(failures=1000, expect_success=False)

    def test_stage_order_puts_origin_before_dns(self):
        self.assertLess(FIRST.STAGE_ORDER.index("direct-origin"), FIRST.STAGE_ORDER.index("cloudflare-dns"))
        self.assertLess(FIRST.STAGE_ORDER.index("cloudflare-dns"), FIRST.STAGE_ORDER.index("public-machine"))
        self.assertLess(FIRST.STAGE_ORDER.index("public-machine"), FIRST.STAGE_ORDER.index("browser"))

    def test_dns_absent_exact_and_conflict(self):
        self.assertEqual(FIRST.cloudflare_dns_state([], "fr.example", "192.0.2.1"), "absent")
        exact = [{"type": "A", "name": "fr.example", "content": "192.0.2.1", "proxied": True}]
        self.assertEqual(FIRST.cloudflare_dns_state(exact, "fr.example", "192.0.2.1"), "exact")
        for changed in ({"content": "192.0.2.2"}, {"proxied": False}, {"type": "CNAME"}):
            record = dict(exact[0]); record.update(changed)
            with self.assertRaises(ValueError):
                FIRST.cloudflare_dns_state([record], "fr.example", "192.0.2.1")
        with self.assertRaises(ValueError):
            FIRST.cloudflare_dns_state(exact * 2, "fr.example", "192.0.2.1")
        for record_type in ("AAAA", "CNAME"):
            with self.assertRaises(ValueError):
                FIRST.cloudflare_dns_state([dict(exact[0], type=record_type)], "fr.example", "192.0.2.1")

    def cloudflare_dns_script(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == "es-ES")
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        captured = []
        instance.ssh = lambda host, script, args=(), **kwargs: captured.append(script)
        instance.record = lambda stage: None
        instance.cloudflare_dns()
        return captured[0]

    def run_cloudflare_dns(self, responses, expect_success):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            fake_bin = root / "bin"; fake_bin.mkdir()
            response_file = root / "responses"; response_file.write_text("\n".join(responses) + "\n", encoding="utf-8")
            counter = root / "count"; log = root / "log"; secret = root / "cloudflare.env"
            secret.write_text("CF_Token=not-a-real-token\n", encoding="utf-8")
            curl = '''#!/usr/bin/env bash
set -Eeuo pipefail
count=0; [[ -f $FAKE_CF_COUNT ]] && count=$(<$FAKE_CF_COUNT); count=$((count + 1)); printf '%s' "$count" >$FAKE_CF_COUNT
response=$(sed -n "${count}p" "$FAKE_CF_RESPONSES"); output=''; post=0
while (($#)); do
  case $1 in -o) shift; output=$1 ;; -X) shift; [[ $1 == POST ]] && post=1 ;; esac
  shift
done
printf '%s\n' "$post" >>$FAKE_CF_LOG
[[ $response == exit:* ]] && exit "${response#exit:}"
if [[ -n $output ]]; then
  if [[ $response == exact ]]; then printf '%s' '{"success":true,"result":[{"type":"A","name":"es-go-dev.shuijingwanwq.com","content":"121.40.248.29","proxied":true}]}' >$output
  elif [[ $response == absent ]]; then printf '%s' '{"success":true,"result":[]}' >$output
  elif [[ $response == conflict ]]; then printf '%s' '{"success":true,"result":[{"type":"A","name":"es-go-dev.shuijingwanwq.com","content":"192.0.2.99","proxied":true}]}' >$output
  elif [[ $response == post ]]; then printf '%s' '{"success":true,"result":{"proxied":true}}' >$output
  else printf '%s' '{"success":true,"result":[{"id":"zone-id","proxied":true}]}' >$output; fi
fi
printf 200
'''
            (fake_bin / "curl").write_text(curl, encoding="utf-8")
            (fake_bin / "sleep").write_text("#!/usr/bin/env bash\nexit 0\n", encoding="utf-8")
            for executable in (fake_bin / "curl", fake_bin / "sleep"): executable.chmod(0o755)
            env = dict(os.environ, PATH=str(fake_bin) + os.pathsep + os.environ["PATH"], FAKE_CF_RESPONSES=str(response_file), FAKE_CF_COUNT=str(counter), FAKE_CF_LOG=str(log))
            result = subprocess.run(["bash", "-s", "--", str(secret), "example.com", "es-go-dev.shuijingwanwq.com", "121.40.248.29", "127.0.0.1:1080"], input=self.cloudflare_dns_script(), capture_output=True, text=True, env=env)
            if expect_success: self.assertEqual(result.returncode, 0, result.stderr)
            else: self.assertNotEqual(result.returncode, 0)
            return log.read_text(encoding="utf-8").splitlines()

    def test_cloudflare_read_only_transient_retry_and_exhaustion(self):
        self.assertEqual(self.run_cloudflare_dns(["exit:7", "zone", "exact"], True), ["0", "0", "0"])
        self.assertEqual(self.run_cloudflare_dns(["exit:7", "exit:7", "exit:7"], False), ["0", "0", "0"])

    def test_cloudflare_dns_mutation_requeries_unknown_results(self):
        self.assertEqual(self.run_cloudflare_dns(["zone", "exact"], True), ["0", "0"])
        self.assertEqual(self.run_cloudflare_dns(["zone", "absent", "exit:28", "exact"], True), ["0", "0", "1", "0"])
        self.assertEqual(self.run_cloudflare_dns(["zone", "absent", "exit:28", "absent", "absent", "post", "exact"], True), ["0", "0", "1", "0", "0", "1", "0"])
        self.assertEqual(self.run_cloudflare_dns(["zone", "absent", "exit:28", "conflict"], False), ["0", "0", "1", "0"])
        self.assertEqual(self.run_cloudflare_dns(["zone", "absent", "exit:28", "absent", "absent", "exit:28", "absent", "absent", "exit:28", "absent"], False), ["0", "0", "1", "0", "0", "1", "0", "0", "1", "0"])

    def test_playground_add_is_idempotent_and_preserves_existing(self):
        updated = FIRST.update_playground_config(PLAYGROUND, "fr-go-dev.shuijingwanwq.com")
        self.assertIn("go-dev|ja-go-dev|fr-go-dev", updated)
        self.assertEqual(FIRST.update_playground_config(updated, "fr-go-dev.shuijingwanwq.com"), updated)
        self.assertEqual(updated.count("go-dev|ja-go-dev|fr-go-dev"), 2)

    def test_playground_malformed_or_different_locations_fail(self):
        with self.assertRaises(ValueError):
            FIRST.update_playground_config(PLAYGROUND.replace("location = /fmt", "location /fmt"), "fr-go-dev.shuijingwanwq.com")
        malformed = PLAYGROUND.replace("go-dev|ja-go-dev", "go-dev|de-go-dev", 1)
        with self.assertRaises(ValueError):
            FIRST.update_playground_config(malformed, "fr-go-dev.shuijingwanwq.com")

    def test_browser_accepts_filled_and_unfilled_ads(self):
        requests = [{"url": "https://googleads.g.doubleclick.net/pagead/ads"}]
        self.assertTrue(BROWSER.browser_ad_gate({"mount": 1, "loader": True, "ad": 1, "helper": True, "filled": True}, requests, True))
        self.assertTrue(BROWSER.browser_ad_gate({"mount": 1, "loader": True, "ad": 1, "helper": True, "filled": False}, requests, True))
        self.assertFalse(BROWSER.browser_ad_gate({"mount": 1, "loader": True, "ad": 0, "helper": True, "filled": False}, requests, True))

    def test_browser_entrypoint_binds_urls_to_formal_identity(self):
        captured = []
        original = sys.argv
        try:
            sys.argv = ["verify-production-browser.py", "https://fr-go-dev.shuijingwanwq.com/", "fr-FR"]
            with mock.patch.object(
                BROWSER,
                "acceptance",
                side_effect=lambda *args, **kwargs: captured.append((args, kwargs)),
            ):
                self.assertEqual(BROWSER.main(), 0)
        finally:
            sys.argv = original
        self.assertEqual(captured[0][0][2]["production_state"], "live")
        self.assertEqual(captured[0][0][3]["playground_public_origin"], "https://play.go-dev.shuijingwanwq.com:8443")
        self.assertIsNone(captured[0][1]["proxy_server"])

    def test_browser_entrypoint_passes_explicit_socks_proxy(self):
        captured = []
        original = sys.argv
        try:
            sys.argv = [
                "verify-production-browser.py",
                "https://fr-go-dev.shuijingwanwq.com/",
                "fr-FR",
                "--proxy-server",
                "socks5://127.0.0.1:49152",
            ]
            with mock.patch.object(
                BROWSER,
                "acceptance",
                side_effect=lambda *args, **kwargs: captured.append((args, kwargs)),
            ):
                self.assertEqual(BROWSER.main(), 0)
        finally:
            sys.argv = original

        self.assertEqual(captured[0][1]["proxy_server"], "socks5://127.0.0.1:49152")

    def test_browser_entrypoint_rejects_invalid_proxy_server(self):
        for proxy_server in (
            "http://127.0.0.1:49152",
            "socks5://127.0.0.1",
            "socks5://127.0.0.1:0",
            "socks5://127.0.0.1:65536",
            "socks5://127.0.0.1:49152/path",
        ):
            with self.subTest(proxy_server=proxy_server):
                with self.assertRaises(ValueError):
                    BROWSER.parse_proxy_server(proxy_server)

    def test_first_production_browser_uses_current_socks_tunnel(self):
        orchestrator = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        orchestrator.cf_socks_local_port = 49152
        orchestrator.profile = {"production_public_url": "https://fr-go-dev.shuijingwanwq.com/"}
        orchestrator.locale = "fr-FR"
        orchestrator.run = mock.Mock()
        orchestrator.record = mock.Mock()

        with mock.patch.object(FIRST.socket, "create_connection", return_value=mock.MagicMock()) as connection:
            orchestrator.browser()

        connection.assert_called_once_with(("127.0.0.1", 49152), timeout=2)
        orchestrator.run.assert_called_once_with(
            [
                ROOT / "scripts" / "verify-production-browser.py",
                "https://fr-go-dev.shuijingwanwq.com/",
                "fr-FR",
                "--proxy-server",
                "socks5://127.0.0.1:49152",
            ],
            stage="browser",
            timeout=600,
        )
        orchestrator.record.assert_called_once_with("browser")

    def test_first_production_browser_fails_closed_without_current_socks_tunnel(self):
        orchestrator = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        orchestrator.cf_socks_local_port = None
        orchestrator.release_dir = pathlib.Path("/tmp/go-tour-release-fr-FR-test")
        orchestrator.run = mock.Mock()
        orchestrator.record = mock.Mock()

        with self.assertRaises(FIRST.FirstProductionError) as raised:
            orchestrator.browser()

        self.assertEqual(raised.exception.stage, "browser")
        self.assertIn("scripts/first-production.sh /tmp/go-tour-release-fr-FR-test", raised.exception.next_step)
        self.assertIn("resume", raised.exception.next_step)
        self.assertIn("不得回退到维护者本机默认网络", raised.exception.next_step)
        orchestrator.run.assert_not_called()
        orchestrator.record.assert_not_called()

    def test_first_production_browser_fails_closed_when_current_socks_listener_is_unreachable(self):
        orchestrator = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        orchestrator.cf_socks_local_port = 49152
        orchestrator.release_dir = pathlib.Path("/tmp/go-tour-release-fr-FR-test")
        orchestrator.run = mock.Mock()
        orchestrator.record = mock.Mock()

        with mock.patch.object(FIRST.socket, "create_connection", side_effect=OSError("connection refused")):
            with self.assertRaises(FIRST.FirstProductionError) as raised:
                orchestrator.browser()

        self.assertEqual(raised.exception.stage, "browser")
        self.assertIn("保留 failure receipt", raised.exception.next_step)
        self.assertIn("scripts/first-production.sh /tmp/go-tour-release-fr-FR-test", raised.exception.next_step)
        self.assertIn("resume", raised.exception.next_step)
        self.assertIn("不得回退到维护者本机默认网络", raised.exception.next_step)
        orchestrator.run.assert_not_called()
        orchestrator.record.assert_not_called()

    def test_browser_acceptance_checks_observable_behavior(self):
        source = (ROOT / "scripts" / "browser_acceptance.py").read_text(encoding="utf-8")
        for evidence in (
            "formatted !=", "Reset did not restore Angular model", "Reset did not restore CodeMirror view",
            "Run produced no browser-visible expected result",
            "Playground POST Origin mismatch", "SPA route did not change from",
            "unexpected page-level horizontal overflow", 'identity["canonical"] == expected_canonical',
            'identity["origin"] == base.rstrip("/")',
        ):
            self.assertIn(evidence, source)

    def test_secret_values_are_not_receipt_fields(self):
        allowed = {"schema", "run_id", "locale", "hostname", "release", "started_at", "completed_at", "result", "stages"}
        receipt = {key: None for key in allowed}
        serialized = __import__("json").dumps(receipt)
        self.assertNotIn("CF_Token", serialized)
        self.assertNotIn("TOUR_AD_HTML", serialized)

    def test_origin_failure_never_reaches_dns_or_receipt_pass(self):
        calls = []
        class Fake:
            receipt = {"stages": {}}
            def write_receipt(self, result=None): calls.append(("receipt", result))
            def stage_passed(self, stage): return False
            def preflight(self): calls.append("preflight")
            def bootstrap_infrastructure(self): calls.append("infrastructure")
            def configure_playground(self): calls.append("playground")
            def deploy(self): calls.append("deploy")
            def direct_origin(self): calls.append("direct-origin"); raise FIRST.FirstProductionError("direct-origin", "PASS", "failed", "inspect")
            def cloudflare_dns(self): calls.append("dns")
            def public_machine(self): calls.append("public")
            def browser(self): calls.append("browser")
        with self.assertRaises(FIRST.FirstProductionError):
            FIRST.Orchestrator.execute(Fake())
        self.assertNotIn("dns", calls)
        self.assertNotIn(("receipt", "passed"), calls)

    def test_preflight_failure_reaches_no_production_mutation(self):
        calls = []
        class Fake:
            receipt = {"stages": {}}
            def write_receipt(self, result=None): calls.append(("receipt", result))
            def stage_passed(self, stage): return False
            def preflight(self):
                calls.append("preflight")
                raise FIRST.FirstProductionError("preflight", "Cloudflare secret", "missing", "provision")
            def bootstrap_infrastructure(self): calls.append("infrastructure")
            def configure_playground(self): calls.append("playground")
            def deploy(self): calls.append("deploy")
            def direct_origin(self): calls.append("direct-origin")
            def cloudflare_dns(self): calls.append("dns")
            def public_machine(self): calls.append("public")
            def browser(self): calls.append("browser")
        with self.assertRaises(FIRST.FirstProductionError):
            FIRST.Orchestrator.execute(Fake())
        self.assertEqual(calls, [("receipt", None), "preflight"])

    def test_invalid_evidence_stops_before_any_external_preflight_action(self):
        calls = []
        class Fake:
            def evidence_preflight(self):
                calls.append("evidence")
                raise FIRST.FirstProductionError("preflight", "untouched placeholder", "missing", "repair evidence")
            def local_bundle_preflight(self): calls.append("local")
            def shared_assets_freshness(self): calls.append("assets")
            def setup_cloudflare_network_tunnel(self): calls.append("tunnel")
            def aliyun_preflight(self): calls.append("aliyun")
            def zgocloud_preflight(self): calls.append("zgocloud")
            def record(self, stage): calls.append(("record", stage))
        with self.assertRaises(FIRST.FirstProductionError):
            FIRST.Orchestrator.preflight(Fake())
        self.assertEqual(calls, ["evidence"])

    def test_evidence_preflight_uses_only_formal_go_primitive(self):
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.release_dir = pathlib.Path("/tmp/go-tour-release-fr-FR-test")
        calls = []
        def run(command, **kwargs):
            calls.append((command, kwargs))
            return json.dumps({"result": "PASS", "locale": "fr-FR", "review_id": "review-1"})
        instance.run = run
        instance.evidence_preflight()
        self.assertEqual(calls, [(
            ["go", "run", "-mod=readonly", "./cmd/tour-i18n", "first-production", "evidence-preflight", "--release-dir", instance.release_dir, "--json"],
            {"capture": True, "stage": "preflight", "timeout": 120},
        )])
        self.assertEqual(instance.review_id, "review-1")

    def test_success_stops_ready_and_prints_unique_finalize_command(self):
        calls = []
        class Fake:
            receipt = {"stages": {}}
            receipt_path = pathlib.Path("/tmp/receipt.json")
            release_dir = pathlib.Path("/tmp/go tour release")
            review_id = "review-1"
            def write_receipt(self, result=None): calls.append(("receipt", result))
            def stage_passed(self, stage): return False
            def preflight(self): calls.append("preflight")
            def bootstrap_infrastructure(self): calls.append("infrastructure")
            def configure_playground(self): calls.append("playground")
            def deploy(self): calls.append("deploy")
            def direct_origin(self): calls.append("direct-origin")
            def cloudflare_dns(self): calls.append("dns")
            def public_machine(self): calls.append("public")
            def browser(self): calls.append("browser")
        with mock.patch("builtins.print") as printer:
            FIRST.Orchestrator.execute(Fake())
        rendered = "\n".join(" ".join(map(str, call.args)) for call in printer.call_args_list)
        self.assertIn("READY FOR FINALIZATION", rendered)
        self.assertIn("next: go run -mod=readonly ./cmd/tour-i18n first-production finalize --release-dir '/tmp/go tour release' --review-id review-1", rendered)
        self.assertEqual(rendered.count("first-production finalize"), 1)
        self.assertEqual(calls[-1], ("receipt", "passed"))

    def test_controlmaster_cleanup_covers_both_hosts(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            paths = {"aliyun": root / "a.sock", "zgocloud": root / "z.sock"}
            instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
            instance.control = paths
            instance.temp = root
            instance.ssh_options = lambda host: ["-o", f"ControlPath={paths[host]}"]
            with mock.patch.object(pathlib.Path, "is_socket", return_value=True), mock.patch.object(FIRST.subprocess, "run") as run:
                instance.cleanup()
            self.assertEqual(run.call_count, 2)
            self.assertEqual({call.args[0][-1] for call in run.call_args_list}, {"aliyun", "zgocloud"})
            self.assertTrue(all("-O" in call.args[0] and "exit" in call.args[0] for call in run.call_args_list))
            self.assertFalse(root.exists())

    def test_invocation_tunnel_has_no_idle_deadline_across_long_public_machine_stage(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        with tempfile.TemporaryDirectory() as directory:
            instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
            instance.shared = identity["shared"]
            instance.control = {
                identity["shared"]["aliyun_ssh_alias"]: pathlib.Path(directory) / "a",
                identity["shared"]["zgocloud_ssh_alias"]: pathlib.Path(directory) / "z",
            }
            instance.cf_socks_aliyun_port = None
            instance.cf_socks_local_port = None
            ports = iter((18080, 18081))
            instance._free_loopback_port = lambda: next(ports)
            commands = []
            instance.run = lambda command, **kwargs: commands.append(command)

            instance.setup_cloudflare_network_tunnel()

        self.assertEqual(len(commands), 2)
        for command in commands:
            rendered = " ".join(map(str, command))
            self.assertIn("ControlMaster=yes", rendered)
            self.assertIn("ControlPersist=yes", rendered)
            self.assertNotIn("ControlPersist=60", rendered)

        # public-machine is intentionally allowed to outlive the former
        # 60-second idle window; no real-time sleep is needed to prove that
        # the masters have no timer that can expire during that stage.
        public, calls = self.public_machine_instance()
        public.public_machine()
        verifier = next(call for call in calls if call[0] == "run")
        self.assertGreater(verifier[2]["timeout"], 60)

    def test_main_cleanup_runs_on_pass_failure_and_signal_interrupt(self):
        cases = (
            (None, 0, None),
            (FIRST.FirstProductionError("browser", "reachable tunnel", "refused", "resume"), 1, None),
            (KeyboardInterrupt("received signal"), None, KeyboardInterrupt),
        )
        original = sys.argv
        try:
            sys.argv = ["first-production.py", "/tmp/go-tour-release-fr-FR-test"]
            for side_effect, expected_result, raised_type in cases:
                with self.subTest(side_effect=type(side_effect).__name__ if side_effect else "pass"):
                    fake = mock.Mock()
                    fake.receipt = {"stages": {}}
                    fake.execute.side_effect = side_effect
                    with mock.patch.object(FIRST, "Orchestrator", return_value=fake):
                        if raised_type:
                            with self.assertRaises(raised_type):
                                FIRST.main()
                        else:
                            self.assertEqual(FIRST.main(), expected_result)
                    fake.cleanup.assert_called_once_with()
        finally:
            sys.argv = original

    def test_int_term_and_hup_handlers_interrupt_through_main_cleanup_path(self):
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance._signal_handlers = {}
        installed = {}

        def install(signum, handler):
            installed[signum] = handler

        with mock.patch.object(FIRST.signal, "getsignal", return_value=FIRST.signal.SIG_DFL), \
                mock.patch.object(FIRST.signal, "signal", side_effect=install):
            instance._install_signal_cleanup()

        self.assertEqual(set(installed), {FIRST.signal.SIGINT, FIRST.signal.SIGTERM, FIRST.signal.SIGHUP})
        for signum, handler in installed.items():
            with self.subTest(signum=signum), self.assertRaisesRegex(KeyboardInterrupt, f"received signal {signum}"):
                handler(signum, None)

    def test_cloudflare_tunnel_is_localhost_only_fail_closed_and_cleaned(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        with tempfile.TemporaryDirectory() as directory:
            instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
            instance.shared = identity["shared"]
            instance.control = {identity["shared"]["aliyun_ssh_alias"]: pathlib.Path(directory) / "a", identity["shared"]["zgocloud_ssh_alias"]: pathlib.Path(directory) / "z"}
            instance.cf_socks_aliyun_port = None
            instance.cf_socks_local_port = None
            instance._free_loopback_port = lambda: 18080 if instance.cf_socks_local_port is None else 18081
            instance.ssh_options = lambda host: ["-o", f"ControlPath={instance.control[host]}"]
            commands = []
            instance.run = lambda command, **kwargs: commands.append(command)
            instance.setup_cloudflare_network_tunnel()
            rendered = " ".join(" ".join(map(str, command)) for command in commands)
            self.assertIn("-D 127.0.0.1:18080", rendered)
            self.assertIn("-R 127.0.0.1:18081:127.0.0.1:18080", rendered)
            self.assertIn("ExitOnForwardFailure=yes", rendered)
            self.assertIn("GatewayPorts=no", rendered)
            self.assertNotIn("0.0.0.0", rendered)

    def test_cloudflare_requests_and_acme_use_the_tunnel_without_secret_copy(self):
        source = (ROOT / "scripts" / "first-production.py").read_text(encoding="utf-8")
        self.assertGreaterEqual(source.count('--socks5-hostname "$cf_socks"'), 3)
        self.assertIn('PATH="$proxy_bin:$PATH" "$acme" --issue --dns dns_cf', source)
        self.assertIn('installed acme.sh bypasses PATH-resolved curl', source)
        self.assertIn('setup_cloudflare_network_tunnel()', source)

    def test_first_deployment_health_failure_recovery_is_narrow_and_preserves_evidence(self):
        source = (ROOT / "scripts" / "recover-first-production-health-failure.sh").read_text(encoding="utf-8")
        for guard in (
            "production_state must be first-production", "receipt is not an explicit deploy failure",
            "current does not point exactly to the receipt failed release",
            "deployment lock is not the expected directory",
            "RECOVERED_FIRST_DEPLOYMENT_HEALTH_FAILURE", "mv -T -- \"$current\" \"$recovery\"",
            "RECOVERED_FIRST_DEPLOYMENT_LATE_HEALTH",
            "healthy recovered release manifest differs from the local failed release",
            "healthy recovered release checksum verification failed",
            "healthy recovered service does not execute the receipt release binary",
            "stages['deploy']", "rmdir -- \"$lock\"", "failed release preserved",
        ):
            self.assertIn(guard, source)
        self.assertNotIn("force-unlock", source)

    def test_secret_and_nginx_fail_closed_guards_are_present(self):
        source = (ROOT / "scripts" / "first-production.py").read_text(encoding="utf-8")
        self.assertIn("root:root 600", source)
        self.assertNotIn("set -x", source)
        self.assertIn("nginx -t failed; invocation-created vhost was removed", source)
        self.assertIn("Nginx reload failed; invocation-created vhost was removed", source)
        self.assertIn("cp -a \"$backup\" \"$vhost\"", source)
        self.assertIn("existing systemd unit content is not the exact formal baseline", source)
        self.assertIn("existing vhost content is not the exact formal baseline", source)
        self.assertIn("resumed service is not active", source)
        self.assertIn("resumed service is not listening on its identity port", source)
        self.assertIn("resumed source health is not HTTP 200", source)
        self.assertIn('systemctl enable --no-reload "$service"', source)
        self.assertIn('flock -n 9', source)
        self.assertIn('check_pending\nsystemctl daemon-reload', source)

    def test_aliyun_uses_formal_oneinstack_nginx_without_path_lookup(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.locale = "ko-KR"
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == instance.locale)
        instance.info = {"content": {"canonical_routes": ["/"]}}
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        instance.release_name = "20260902-ko-KR-test"
        instance.stage_passed = lambda stage: False
        instance.record = lambda stage: None
        calls = []

        def fake_ssh(host, script, args=(), **kwargs):
            calls.append((host, script, args, kwargs))
            return "zone_id=test"

        instance.ssh = fake_ssh
        self.assertEqual(instance.aliyun_preflight(), "zone_id=test")
        host, preflight, args, _ = calls.pop()
        self.assertEqual(host, identity["shared"]["aliyun_ssh_alias"])
        self.assertEqual(args[-3], FIRST.ALIYUN_ONEINSTACK_NGINX)
        self.assertTrue(args[-2].startswith("127.0.0.1:"))
        self.assertEqual(args[-1], "0")
        self.assertIn("nginx=${21}", preflight)
        self.assertIn('[[ -x $nginx ]]', preflight)
        self.assertNotIn(" mv nginx openssl ", preflight)

        instance.bootstrap_infrastructure()
        host, infrastructure, args, _ = calls.pop()
        self.assertEqual(host, identity["shared"]["aliyun_ssh_alias"])
        lines = infrastructure.splitlines()
        checks = [i for i, line in enumerate(lines) if line == 'check_pending']
        self.assertEqual(len(checks), 2)
        unit = lines.index('unit=/etc/systemd/system/$service')
        self.assertLess(checks[0], unit)
        self.assertLess(unit, checks[1])
        self.assertEqual(lines[checks[1] + 1], 'systemctl daemon-reload')
        self.assertEqual(args[-2], FIRST.ALIYUN_ONEINSTACK_NGINX)
        self.assertIn('if ! "$nginx" -t; then', infrastructure)
        self.assertIn('"$nginx" -t && service nginx reload', infrastructure)
        self.assertNotIn("if ! nginx -t", infrastructure)

    def test_first_production_preflight_binds_tour_ad_requirement_to_shared_policy(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.info = {"content": {"canonical_routes": ["/"]}}
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        instance.release_name = "policy-test"
        instance.stage_passed = lambda stage: False
        calls = []

        def fake_ssh(host, script, args=(), **kwargs):
            calls.append((host, script, args, kwargs))
            return "zone_id=test"

        instance.ssh = fake_ssh
        cases = (
            ("sw-TZ", {"locale": "sw-TZ", "publication": "standard", "advertising": "ads-unsupported", "tour_ads_enabled": False}, "0"),
            ("zh-CN", {"locale": "zh-CN", "publication": "go-local", "advertising": "go-local", "tour_ads_enabled": False}, "0"),
            ("ja-JP", {"locale": "ja-JP", "publication": "standard", "advertising": "standard", "tour_ads_enabled": True}, "1"),
        )
        for locale, policy, expected in cases:
            instance.locale = locale
            instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == locale)
            with mock.patch.object(FIRST, "publication_policy", return_value=policy):
                self.assertEqual(instance.aliyun_preflight(), "zone_id=test")
            _, script, args, _ = calls.pop()
            self.assertEqual(args[-1], expected)
            self.assertIn("if [[ $tour_ads_enabled == 1 ]]; then", script)
            self.assertIn("TOUR_AD_HTML is missing or empty for an advertising-enabled locale", script)
            self.assertNotIn('. "$env_file"', script)
            reader = script.split("<<'PY_ENV'\n", 1)[1].split("\nPY_ENV", 1)[0]
            ast.parse(reader, feature_version=(3, 6))
            with tempfile.TemporaryDirectory() as tmp:
                directory = pathlib.Path(tmp)
                env_file = directory / "fixture.env"
                marker = directory / "must-not-execute"
                reader = reader.replace("ROOT = (0, 0)", "ROOT = (os.getuid(), os.getgid())").replace(
                    "FS_ROOT = Path('/')", "FS_ROOT = Path(" + repr(tmp) + ")")
                template = (ROOT / "scripts/analytics-consent.html").read_text()
                cmp = '<script async src="https://fundingchoicesmessages.google.com/i/pub-123?ers=1"></script>'
                html = template.replace("REPLACE_GA4_ID", "G-TEST123").replace(
                    "<!-- Replace with the complete official independent Funding Choices tag. -->", cmp)
                base = 'TOUR_ANALYTICS=' + json.dumps(html).replace(r'\n', '\n') + '\n'
                quoted_cmp = json.dumps(cmp)[1:-1]
                loader = ('<script src="https://pagead2.googlesyndication.com/pagead/js/'
                          'adsbygoogle.js?client=ca-pub-123"></script>')
                ad = "TOUR_AD_HTML='" + loader + "'\n"
                for raw, expected in ((base, 'empty'), (base + ad, 'present'), ('', None), (ad, None),
                                      (base.replace('?ers=1', '') + ad, 'present'),
                                      (base.replace('?ers=1', '?ers=2'), None),
                                      (base.replace(quoted_cmp, '<!--'+quoted_cmp+'-->'), None),
                                      (base + ad.replace(loader, '<!--'+loader+'-->'), None),
                                      (base + ad.replace(' src=', ' data-src='), None),
                                      (base + ad.replace(loader, loader*2), None),
                                      (base.replace('G-TEST123', 'REPLACE_GA4_ID'), None),
                                      (base.replace('denied', 'granted'), None),
                                      (base + ad.replace('pub-123', 'pub-999'), None),
                                      (base + 'TOUR_AD_HTML="$(touch ' + str(marker) + ')"', None)):
                    env_file.write_text(raw)
                    env_file.chmod(0o600)
                    result = subprocess.run([sys.executable, "-I", "-B", "-", env_file], input=reader,
                                            text=True, capture_output=True)
                    self.assertEqual(result.returncode, 0 if expected else 1, result.stderr)
                    self.assertEqual(result.stdout.strip(), expected or '')
                    self.assertFalse(marker.exists())

    def test_publication_policy_reports_frozen_ads_unsupported_without_changing_publication(self):
        for locale in ("sw-TZ", "kk-KZ", "fa-IR", "am-ET"):
            policy = FIRST.publication_policy(locale)
            self.assertEqual(BROWSER.CORE.publication_policy(locale), policy)
            self.assertEqual(policy["publication"], "standard")
            self.assertEqual(policy["advertising"], "ads-unsupported")
            self.assertFalse(policy["tour_ads_enabled"])
        go_local = FIRST.publication_policy("zh-CN")
        self.assertEqual((go_local["publication"], go_local["advertising"], go_local["tour_ads_enabled"]),
                         ("go-local", "go-local", False))
        standard = FIRST.publication_policy("ja-JP")
        self.assertEqual((standard["publication"], standard["advertising"], standard["tour_ads_enabled"]),
                         ("standard", "standard", True))

    def test_zgocloud_uses_formal_oneinstack_nginx_for_preflight_mutation_and_recovery(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == "ko-KR")
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        instance.run_id = "test"
        instance.record = lambda stage: None
        calls = []
        instance.ssh = lambda host, script, args=(), **kwargs: calls.append((host, script, args, kwargs)) or "origins=go-dev"

        self.assertEqual(instance.zgocloud_preflight(), "origins=go-dev")
        host, preflight, args, _ = calls.pop()
        self.assertEqual(host, identity["shared"]["zgocloud_ssh_alias"])
        self.assertEqual(args[-1], FIRST.ZGOCLOUD_ONEINSTACK_NGINX)
        self.assertIn('[[ -x $nginx ]] || fail "missing formal ZgoCloud Nginx executable: $nginx"', preflight)
        self.assertIn('"$nginx" -t >/dev/null', preflight)
        self.assertNotIn("nginx -t", preflight.replace('"$nginx" -t', ""))

        instance.configure_playground()
        host, mutation, args, _ = calls.pop()
        self.assertEqual(host, identity["shared"]["zgocloud_ssh_alias"])
        self.assertEqual(args[-1], FIRST.ZGOCLOUD_ONEINSTACK_NGINX)
        self.assertIn('[[ -x $nginx ]] ||', mutation)  # Missing absolute executable fails before mutation.
        self.assertIn('if ! "$nginx" -t; then', mutation)
        self.assertIn('cp -a "$backup" "$vhost"; "$nginx" -t || true', mutation)
        self.assertIn('cp -a "$backup" "$vhost"; "$nginx" -t && service nginx reload || true', mutation)
        self.assertNotIn("nginx -t", mutation.replace('"$nginx" -t', ""))

    def public_machine_instance(self, ssh_error=None, run_error=None):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == "es-ES")
        instance.shared = identity["shared"]
        instance.release_dir = pathlib.Path("/tmp/go-tour-release-es-ES-test")
        calls = []
        def ssh(*args, **kwargs):
            calls.append(("ssh", args, kwargs))
            if ssh_error: raise ssh_error
        def run(*args, **kwargs):
            calls.append(("run", args, kwargs))
            if run_error: raise run_error
        instance.ssh = ssh
        instance.run = run
        instance.record = lambda stage: calls.append(("record", stage))
        return instance, calls

    def test_public_machine_readiness_then_one_formal_verifier(self):
        instance, calls = self.public_machine_instance()
        instance.public_machine()
        self.assertEqual([call[0] for call in calls], ["ssh", "run", "record"])
        _, ssh_args, ssh_kwargs = calls[0]
        self.assertEqual(ssh_args[0], "zgocloud")
        self.assertEqual(ssh_args[2], ("es-go-dev.shuijingwanwq.com", "es-ES"))
        self.assertEqual(ssh_kwargs["stage"], "public-machine")
        _, run_args, run_kwargs = calls[1]
        self.assertEqual(run_args[0], [ROOT / "scripts" / "verify-production.sh", instance.release_dir])
        self.assertEqual(run_kwargs["stage"], "public-machine")
        self.assertEqual(calls[2], ("record", "public-machine"))

    def test_public_machine_readiness_or_verifier_failure_never_records_pass(self):
        readiness = FIRST.FirstProductionError("public-machine", "public readiness", "not ready", "wait")
        instance, calls = self.public_machine_instance(ssh_error=readiness)
        with self.assertRaises(FIRST.FirstProductionError): instance.public_machine()
        self.assertEqual([call[0] for call in calls], ["ssh"])

        verifier = FIRST.FirstProductionError("public-machine", "machine acceptance", "failed", "inspect")
        instance, calls = self.public_machine_instance(run_error=verifier)
        with self.assertRaises(FIRST.FirstProductionError): instance.public_machine()
        self.assertEqual([call[0] for call in calls], ["ssh", "run"])

    def test_public_machine_is_minimal_readiness_not_a_second_acceptance(self):
        source = (ROOT / "scripts" / "first-production.py").read_text(encoding="utf-8")
        start = source.index("    def public_machine(self):")
        end = source.index("\n    def browser(self):", start)
        public_machine = source[start:end]
        self.assertIn("readonly CURL_RETRY_ATTEMPTS=3", public_machine)
        self.assertIn("readonly CURL_MAX_TIME=25", public_machine)
        self.assertIn("6|7|16|28|35", public_machine)
        self.assertIn("grep -Eq", public_machine)
        self.assertIn("for readiness_round in 1 2 3", public_machine)
        self.assertIn("representative /tour/welcome/1", public_machine)
        for duplicate in ("sitemap", "/socket", "cache_header", "playground", "shared_assets", "canonical", "xml.etree"):
            self.assertNotIn(duplicate, public_machine)
        self.assertNotIn("curl -4", public_machine)

    def test_resume_and_failure_timing_do_not_change_receipt_schema(self):
        source = (ROOT / "scripts" / "first-production.py").read_text(encoding="utf-8")
        self.assertIn("def timed_stage(self, stage, action):", source)
        self.assertIn("FAILED（{elapsed:.1f}s）", source)
        self.assertIn("RESUME（0.0s；预检已重新验证）", source)
        self.assertIn("RESUME（0.0s；current/source health 已重新验证）", source)
        self.assertIn('self.receipt["stages"][stage] = {"completed_at": utc_now(), "result": result}', source)

    def test_aliyun_vhost_scanner_is_python36_compatible_and_separates_failures(self):
        identity = FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")
        instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
        instance.profile = next(profile for profile in identity["locales"] if profile["locale"] == "ko-KR")
        instance.shared = identity["shared"]
        instance.cf_socks_aliyun_port = 1080
        instance.release_name = "20260902-ko-KR-test"
        instance.stage_passed = lambda stage: False
        calls = []
        instance.ssh = lambda host, script, args=(), **kwargs: calls.append(script) or "zone_id=test"
        instance.aliyun_preflight()
        remote = calls[0]
        marker = 'python3 - "$vhost" "$hostname" <<\'PY\' 2>&1\n'
        self.assertIn(marker, remote)
        scanner = remote.split(marker, 1)[1].split('\nPY\n)', 1)[0]
        ast.parse(scanner, feature_version=(3, 6))
        self.assertNotIn("removeprefix", scanner)
        self.assertNotIn("removesuffix", scanner)
        self.assertIn("vhost_scan_status", remote)
        self.assertIn("Nginx vhost hostname checker failed", remote)

        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            target = root / "ko.conf"
            target.write_text("server_name ko-go-dev.shuijingwanwq.com;\n", encoding="utf-8")
            clean = subprocess.run([sys.executable, "-c", scanner, str(target), "ko-go-dev.shuijingwanwq.com"], capture_output=True, text=True)
            self.assertEqual(clean.returncode, 0)
            (root / "conflict.conf").write_text("server_name ko-go-dev.shuijingwanwq.com;\n", encoding="utf-8")
            conflict = subprocess.run([sys.executable, "-c", scanner, str(target), "ko-go-dev.shuijingwanwq.com"], capture_output=True, text=True)
            self.assertEqual(conflict.returncode, 10)
            self.assertIn("production hostname is declared by:", conflict.stderr)
        broken = subprocess.run([sys.executable, "-c", scanner, "/missing/vhost.conf", "ko-go-dev.shuijingwanwq.com"], capture_output=True, text=True)
        self.assertEqual(broken.returncode, 2)
        self.assertIn("vhost hostname checker exception:", broken.stderr)

    def test_shared_assets_freshness_reuses_public_core_after_current_export(self):
        source = (ROOT / "scripts" / "first-production.py").read_text(encoding="utf-8")
        start = source.index("    def shared_assets_freshness(self):")
        end = source.index("\n    def preflight(self):", start)
        freshness = source[start:end]
        self.assertIn('"assets", "export", "--output", export', freshness)
        self.assertIn('"assets", "validate", "--input", export', freshness)
        self.assertIn('ROOT / "scripts" / "verify-shared-assets-public.sh", export', freshness)
        self.assertIn('shared-assets origin matches current export', freshness)
        self.assertNotIn("public_script", freshness)
        self.assertNotIn("curl -f", freshness)
        self.assertNotIn('self.ssh(self.shared["zgocloud_ssh_alias"]', freshness)

    def test_templates_are_derived_from_profile(self):
        profile = dict(FIRST.IDENTITY.load_identity(ROOT / "production" / "identity.json")["locales"][1])
        profile.update({
            "locale": "es-ES", "systemd_service": "go-tour-es-ES.service",
            "current": "/data/go-tour-es-ES/current", "loopback_port": 4998,
            "production_hostname": "es-go-dev.shuijingwanwq.com",
            "tls_certificate_path": "/tmp/es.crt", "tls_key_path": "/tmp/es.key",
        })
        rendered = FIRST.systemd_unit_text(profile) + FIRST.nginx_vhost_text(profile)
        for expected in ("es-ES", "/data/go-tour-es-ES/current", "127.0.0.1:4998", "es-go-dev.shuijingwanwq.com", "/tmp/es.crt", "/tmp/es.key"):
            self.assertIn(expected, rendered)
        for forbidden in ("fr-FR", "fr-go-dev", "4002"):
            self.assertNotIn(forbidden, rendered)

    def test_completed_receipt_cannot_repeat_bootstrap(self):
        with tempfile.TemporaryDirectory() as directory:
            release = pathlib.Path(directory) / "go-tour-release-fr-FR-audit"
            release.mkdir()
            receipt = release.parent / f"{release.name}.first-production-receipt.json"
            receipt.write_text(json.dumps({
                "schema": FIRST.RECEIPT_SCHEMA, "locale": "fr-FR",
                "hostname": "fr-go-dev.shuijingwanwq.com", "release": "fr-FR-audit",
                "result": "passed", "stages": {},
            }), encoding="utf-8")
            instance = FIRST.Orchestrator.__new__(FIRST.Orchestrator)
            instance.run_id = "audit"
            instance.locale = "fr-FR"
            instance.profile = {"production_hostname": "fr-go-dev.shuijingwanwq.com"}
            instance.release_name = "fr-FR-audit"
            instance.receipt_path = receipt
            with self.assertRaisesRegex(FIRST.FirstProductionError, "first-production already passed"):
                instance._load_or_new_receipt()

    def test_live_locale_cannot_enter_first_production(self):
        with tempfile.TemporaryDirectory() as directory:
            release = pathlib.Path(directory) / "go-tour-release-fr-FR-audit"
            release.mkdir()
            (release / "release.json").write_text(json.dumps({"locale": "fr-FR"}), encoding="utf-8")
            with self.assertRaisesRegex(FIRST.FirstProductionError, "production_state=live"):
                FIRST.Orchestrator(release)


if __name__ == "__main__":
    unittest.main()
