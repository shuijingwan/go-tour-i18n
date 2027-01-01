#!/usr/bin/env python3
"""Focused offline regressions and baseline-inventory delta closure.

No inventory discovery, network, Chrome, deployment, or formal artifact writes.
Network and mutation commands are mocked. --check validates the remediation delta.
"""
import contextlib
import hashlib
import importlib.util
import io
import json
import pathlib
import signal
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

sys.dont_write_bytecode=True
ROOT=pathlib.Path(__file__).resolve().parent.parent

def load(name,filename):
    spec=importlib.util.spec_from_file_location(name,ROOT/'scripts'/filename)
    value=importlib.util.module_from_spec(spec);spec.loader.exec_module(value);return value

M=load('release_test_maintenance','maintenance-production.py')
B=load('release_test_batch','maintenance-production-batch.py')
F=load('release_test_first','first-production.py')
S=load('release_test_shared','shared-assets-production.py')
R=load('release_test_top_batch','production-release-batch.py')
H=load('release_test_http','release_http.py')
C=load('release_test_cdn','production-cdn.py')
V=load('release_test_browser','verify-production-browser.py')

class ReleaseRegression(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.parent=pathlib.Path(self.tmp.name)
        self.identity=M.IDENTITY.load_identity(ROOT/'production/identity.json')
        self.profiles=[p for p in self.identity['locales'] if p['production_state']=='live']
        self.infos={}
        self.patches=[]
        patch=mock.patch.object(M,"probe_ssh");patch.start();self.patches.append(patch)
        for core in (M,B.CORE):
            for name,value in [('load',lambda path,current=True:self.infos[str(path.resolve())]),
                               ('shared_freshness',lambda info,shared:{'result':'PASS','shared_assets_identity':info['content']['shared_assets_identity']}),
                               ('prior_state',lambda profile,info:{'pointer':'/prior/'+profile['locale'],'input_identity':info['input_identity'] if self.has_deploy(info) else 'prior','mutation_status':'KNOWN'})]:
                patch=mock.patch.object(core.CONTRACT,name,side_effect=value);patch.start();self.patches.append(patch)
        self.capture=contextlib.redirect_stdout(io.StringIO());self.capture.__enter__()
    def tearDown(self):
        self.capture.__exit__(None,None,None)
        for p in reversed(self.patches):p.stop()
        self.tmp.cleanup()
    def has_deploy(self,info):
        path=pathlib.Path(info['path']+'.maintenance-production-state.json')
        return path.exists() and json.loads(path.read_text())['stages'].get('deploy',{}).get('result')=='PASS'
    def release(self,index=0):
        profile=self.profiles[index];path=self.parent/('go-tour-release-fixture-'+profile['locale']);path.mkdir()
        info={'result':'PASS','kind':'production','locale':profile['locale'],'origin':profile['production_public_url'].rstrip('/'),
              'input_identity':hashlib.sha256(profile['locale'].encode()).hexdigest(),
              'content':{'identity':'b'*64,'shared_assets_identity':'c'*64,'inputs':{}},'path':str(path)}
        self.infos[str(path)]=info;return path
    @staticmethod
    def commands(item,calls,fail=None):
        def command(stage,args,timeout):
            calls.append((item.locale,stage))
            if stage==fail:raise M.MaintenanceProductionError(stage,'PASS','fixture failed','inspect')
        return command
    def complete(self,item,calls):
        with mock.patch.object(item,'run_command',side_effect=self.commands(item,calls)), \
                mock.patch.object(item,'run_verifier',side_effect=lambda stage, verify:calls.append((item.locale,stage))):
            item.execute()

    def test_single_maintenance_and_browser_only_resume_share_acceptance_checks(self):
        path = self.release()
        item = M.Orchestrator(path)
        info = item.info
        original_stages = {}
        counts = []

        def load_release(path_arg, current=True):
            self.assertEqual(path_arg, path)
            if current:
                counts.append("current")
            return info

        def shared_freshness(info_arg, shared):
            self.assertIs(info_arg, info)
            counts.append("shared")
            return {"result": "PASS", "shared_assets_identity": info["content"]["shared_assets_identity"]}

        def command(stage, args, timeout):
            counts.append(stage)
            # The unchanged standalone deployment and purge preflights are
            # represented here and tested independently by their own fixtures.
            if stage in ("deploy", "purge"):
                M.CONTRACT.load(path, current=True)
            if stage == "deploy":
                M.CONTRACT.shared_freshness(info, item.identity["shared"])

        def browser(*args, **kwargs):
            counts.append("browser")
            self.assertIs(kwargs["info"], info)
            if not original_stages:
                raise RuntimeError("fixture browser failure")

        machine = mock.Mock()
        machine.verify_http.side_effect = lambda *args: counts.append("machine HTTP")
        with mock.patch.object(M, "probe_ssh", side_effect=lambda host: counts.append("probe " + host)), \
                mock.patch.object(M.CONTRACT, "load", side_effect=load_release), \
                mock.patch.object(M.CONTRACT, "shared_freshness", side_effect=shared_freshness), \
                mock.patch.object(M.CONTRACT, "shared_origin") as origin, \
                mock.patch.object(M, "module", side_effect=[machine, mock.Mock(acceptance=browser), mock.Mock(acceptance=browser)]):
            with mock.patch.object(item, "run_command", side_effect=command):
                with self.assertRaisesRegex(M.MaintenanceProductionError, "fixture browser failure") as exc:
                    item.execute()
                item.fail(exc.exception)
            probes = ["probe " + item.profile["origin_ssh_alias"], "probe " + item.identity["shared"]["zgocloud_ssh_alias"]]
            self.assertEqual(counts, probes + ["current", "shared", "preflight", "deploy", "current", "shared",
                                      "purge", "current", "machine HTTP", "current", "shared", "browser"])
            self.assertEqual(item.receipt["failure"]["stage"], "browser")
            original_stages.update(item.receipt["stages"])
            self.assertEqual(set(original_stages), {"deploy", "purge", "machine"})
            counts.clear()
            retry = M.Orchestrator(path)
            import production_ssh

            def probe_process(args, **kwargs):
                self.assertEqual(kwargs["timeout"], 15)
                counts.append("probe " + args[-2])
                if len(counts) == 1:
                    raise subprocess.TimeoutExpired(args, 15)
                return subprocess.CompletedProcess(args, 0)

            with mock.patch.object(retry, "run_command", side_effect=command), \
                    mock.patch.object(M, "probe_ssh", production_ssh.probe), \
                    mock.patch.object(production_ssh.subprocess, "run", side_effect=probe_process), \
                    mock.patch.object(production_ssh, "time") as timing:
                retry.execute()
            timing.sleep.assert_called_once_with(2)
            self.assertEqual(counts, probes[:1] + probes + ["current", "shared", "preflight", "browser"])
            self.assertEqual({k:retry.receipt["stages"][k] for k in original_stages}, original_stages)
            self.assertEqual(retry.receipt["RESULT"], "PASS")
            self.assertEqual(origin.call_count, 2)

    def test_single_maintenance_ssh_probe_failure_precedes_heavy_checks(self):
        import production_ssh

        item = M.Orchestrator(self.release())
        with mock.patch.object(M, "probe_ssh", production_ssh.probe), \
                mock.patch.object(production_ssh.subprocess, "run", side_effect=subprocess.TimeoutExpired("ssh", 15)) as probe, \
                mock.patch.object(production_ssh, "time") as timing, \
                mock.patch.object(M.CONTRACT, "load") as load_current, \
                mock.patch.object(M.CONTRACT, "shared_freshness") as shared, \
                mock.patch.object(item, "run_command") as run:
            with self.assertRaises(subprocess.TimeoutExpired):
                item.execute()
        self.assertEqual(probe.call_count, 3)
        self.assertEqual([call.args[0] for call in timing.sleep.call_args_list], [2, 5])
        self.assertTrue(all(call.args[0][-2] == item.profile["origin_ssh_alias"] for call in probe.call_args_list))
        load_current.assert_not_called()
        shared.assert_not_called()
        run.assert_not_called()
        self.assertEqual(item.receipt["MUTATION_STATUS"], "NONE")

    def test_read_only_release_checks_retry_timeout_with_fresh_output(self):
        import production_ssh

        contract = load("readonly_timeout_contract", "release_contract.py")
        profile = self.profiles[0]
        content = {"shared_assets": {"x": "0" * 64}, "shared_assets_identity": "fixture"}
        expected_sha = hashlib.sha256(contract.manifest_bytes(content)).hexdigest()
        prior = {"input_identity": "fixture", "pointer": "/current"}
        for verify, stdout, expected in (
            (lambda: contract.shared_origin(content, self.identity["shared"]), expected_sha + "  SHA256SUMS\n", expected_sha),
            (lambda: contract.prior_state(profile, {"origin": profile["production_public_url"]}), json.dumps(prior), "fixture"),
        ):
            timeout = subprocess.TimeoutExpired("ssh", 300, output=b"partial result")
            with mock.patch.object(contract.subprocess, "run", side_effect=[timeout, subprocess.CompletedProcess([], 0, stdout=stdout)]) as run, \
                    mock.patch.object(production_ssh, "time") as timing:
                self.assertIn(expected, verify().values())
            timing.sleep.assert_called_once_with(2)
            self.assertEqual(run.call_args_list[0], run.call_args_list[1])

    def test_single_browser_resume_rejects_changed_release_runtime_or_origin(self):
        for problem in ("sealed release", "profile", "runtime", "shared origin", "bound input"):
            with self.subTest(problem=problem):
                path = self.release()
                item = M.Orchestrator(path)
                for stage in ("deploy", "purge", "machine"):
                    item.record(stage)
                item.fail(M.MaintenanceProductionError("browser", "PASS", "fixture failure", "retry"))
                changes = contextlib.ExitStack()
                with changes:
                    runner = changes.enter_context(mock.patch.object(M, "module"))
                    changes.enter_context(mock.patch.object(item, "run_command"))
                    origin = changes.enter_context(mock.patch.object(M.CONTRACT, "shared_origin"))
                    if problem == "sealed release":
                        changed = dict(item.info, input_identity="d"*64)
                        changes.enter_context(mock.patch.object(M.CONTRACT, "load", side_effect=[item.info, changed]))
                    elif problem == "profile":
                        changes.enter_context(mock.patch.object(M.IDENTITY, "load_identity", return_value={}))
                    elif problem == "runtime":
                        changes.enter_context(mock.patch.object(M.CONTRACT, "prior_state",
                            side_effect=[{"input_identity": item.info["input_identity"]}, {"input_identity": "old"}]))
                    elif problem == "shared origin":
                        origin.side_effect = M.CONTRACT.ContractError("shared origin drift")
                    else:
                        changes.enter_context(mock.patch.object(M.CONTRACT, "bound_input_versions",
                            side_effect=[{"path": "before"}, {"path": "after"}]))
                    with self.assertRaises(M.MaintenanceProductionError) as exc:
                        item.execute()
                    self.assertEqual(exc.exception.stage, "browser")
                    runner.return_value.acceptance.assert_not_called()
                    self.assertFalse(item.stage_passed("browser"))
                item.receipt_path.unlink()
                path.rmdir()

    def test_bound_input_versions_detect_same_size_edits_and_path_replacement(self):
        authority = self.parent / "authority"
        authority.mkdir()
        source = authority / "source"
        source.write_bytes(b"first")
        info = {"content": {"inputs": {"authority/source": "sha"}}}
        with mock.patch.object(M.CONTRACT, "ROOT", self.parent):
            before = M.CONTRACT.bound_input_versions(info)
            source.write_bytes(b"other")
            self.assertNotEqual(before, M.CONTRACT.bound_input_versions(info))
            before = M.CONTRACT.bound_input_versions(info)
            source.unlink()
            source.symlink_to(self.parent / "not-an-input")
            self.assertNotEqual(before, M.CONTRACT.bound_input_versions(info))

    def test_machine_currentness_failure_prevents_recording_or_browser(self):
        item = M.Orchestrator(self.release())
        info = item.info
        machine = mock.Mock()
        with mock.patch.object(item, "run_command"), \
                mock.patch.object(M, "module", return_value=machine) as adapter, \
                mock.patch.object(M.CONTRACT, "load", side_effect=[
                    info, info, M.CONTRACT.ContractError("stale after HTTP"),
                ]):
            with self.assertRaisesRegex(M.MaintenanceProductionError, "stale after HTTP") as exc:
                item.execute()
        self.assertEqual(exc.exception.stage, "machine")
        self.assertEqual(set(item.receipt["stages"]), {"deploy", "purge"})
        machine.verify_http.assert_called_once()
        adapter.assert_called_once()

    def test_inline_verifier_timeout_restores_stage_signal_handler(self):
        item = M.Orchestrator(self.release())
        previous = signal.getsignal(signal.SIGALRM)
        with self.assertRaisesRegex(M.MaintenanceProductionError, "verifier timed out") as exc:
            item.run_verifier("browser", lambda: signal.raise_signal(signal.SIGALRM))
        self.assertEqual(exc.exception.stage, "browser")
        self.assertEqual(signal.getsignal(signal.SIGALRM), previous)
        self.assertEqual(signal.getitimer(signal.ITIMER_REAL), (0, 0))
        self.assertFalse(item.stage_passed("browser"))

    def test_standalone_acceptance_retains_current_and_full_shared_checks(self):
        machine = load("standalone_machine_for_maintenance_test", "verify-production.py")
        profile = next(p for p in self.profiles if p["locale"] == "zh-CN")
        info = {"locale": profile["locale"]}
        release = self.parent / "fake-release"
        with mock.patch.object(machine.CONTRACT, "load", return_value=info) as current, \
                mock.patch.object(machine.CONTRACT, "shared_freshness", side_effect=machine.CONTRACT.ContractError("stale shared")), \
                mock.patch.object(machine, "verify_http") as http:
            with self.assertRaisesRegex(machine.CONTRACT.ContractError, "stale shared"):
                machine.verify(release)
            current.assert_called_once_with(release, current=True)
            http.assert_not_called()
        with mock.patch.object(sys, "argv", ["verifier", profile["production_public_url"], profile["locale"],
                                            "--release-dir", str(release)]), \
                mock.patch.object(V.CONTRACT, "load", return_value=info) as current, \
                mock.patch.object(V.CONTRACT, "shared_freshness", side_effect=V.CONTRACT.ContractError("stale shared")), \
                mock.patch.object(V, "acceptance") as browser:
            self.assertEqual(V.main(), 1)
            current.assert_called_once_with(str(release), current=True)
            browser.assert_not_called()

    def test_repeat_currentness_every_invocation_and_immutable_carry(self):
        path=self.release();item=M.Orchestrator(path);calls=[];self.complete(item,calls)
        self.assertEqual([stage for _,stage in calls],['preflight','deploy','purge','machine','browser'])
        original=item.result_path.read_bytes();state=item.receipt_path.read_bytes();calls.clear()
        carried=M.Orchestrator(path);self.complete(carried,calls)
        self.assertEqual([stage for _,stage in calls],['preflight','machine','browser'])
        self.assertEqual(original,item.result_path.read_bytes());self.assertEqual(state,item.receipt_path.read_bytes())
        self.assertEqual(item.receipt['INPUT_IDENTITY'],item.info['input_identity'])
        for key in ('PREFLIGHT','PRIOR_STATE','ACTION','RESULT','VERIFIER','MUTATION_STATUS'):self.assertIn(key,item.receipt)

    def test_maintenance_selection_then_one_currentness_and_exact_input(self):
        path = self.release()
        initial = self.infos[str(path)]
        changed = dict(initial, input_identity='d'*64)
        with mock.patch.object(M.CONTRACT, 'load', side_effect=[initial, changed]) as load, \
                mock.patch.object(M.CONTRACT, 'shared_freshness') as shared:
            item = M.Orchestrator(path)
            with self.assertRaisesRegex(M.CONTRACT.ContractError, 'input changed after selection'):
                item.preflight()
            self.assertEqual(load.call_args_list, [mock.call(path, current=False), mock.call(path, current=True)])
            shared.assert_not_called()
            self.assertFalse(item.receipt_path.exists())

    def test_current_contract_timeout_and_mutation_timeout_remains_unknown(self):
        item = M.Orchestrator(self.release())
        contract = load('release_test_contract_timeout', 'release_contract.py')
        for current, timeout in ((False, 300), (True, contract.CURRENT_RELEASE_TIMEOUT)):
            with mock.patch.object(contract, 'run', return_value=json.dumps(item.info)) as run:
                self.assertEqual(contract.load(item.release_dir, current), item.info)
                self.assertEqual('--current' in run.call_args.args[0], current)
                self.assertEqual(run.call_args.kwargs['timeout'], timeout)
        with mock.patch.object(M.subprocess, 'run', side_effect=subprocess.TimeoutExpired('fixture', 1, output=b'partial progress\n')):
            with self.assertRaises(M.MaintenanceProductionError):
                item.run_command('deploy', ['fixture'], M.STAGE_TIMEOUTS['deploy'])
        self.assertEqual(item.receipt['MUTATION_STATUS'], 'UNKNOWN')
        self.assertEqual(json.loads(item.receipt_path.read_text())['MUTATION_STATUS'], 'UNKNOWN')

    def test_deploy_preflight_combines_current_proof_and_rejects_prior_drift(self):
        path = self.release()
        info = self.infos[str(path)]
        origin = info['origin']
        name = ROOT / 'scripts/deploy-production.sh'
        prior = {'pointer': '/data/go-tour/releases/expected', 'input_identity': 'e'*64}
        contract = load('release_test_deploy_preflight', 'release_contract.py')
        info = {**info, 'locale':'zh-CN', 'content':{**info['content'], 'canonical_routes':['/'], 'shared_assets':{}}}
        with mock.patch.object(contract, 'shared_freshness', return_value={'result':'PASS'}) as shared, \
                mock.patch.object(contract, 'prior_state', return_value=prior):
            proof = contract.deploy_preflight(info, {'production_public_url':origin+'/'}, {})
            shared.assert_called_once()
        shell = r"""
source "$1"
release=$2 proof=$3 counter=$4 mode=$5 expected_input=$6
validate_local_tools() { :; }
setup_ssh_multiplex() { :; }
cleanup_ssh_multiplex() { :; }
validate_local_release() { printf 'redundant release validation\n' >&2; return 99; }
python3() {
    if [[ $1 == */release_contract.py ]]; then
        [[ $2 == preflight && $3 == --input && $4 == "$release" ]] || return 98
        printf 'preflight\n' >>"$counter"
        printf '%s\n' "$proof"
    elif [[ $1 == */production_ssh.py ]]; then
        printf 'connect\n' >>"$counter"
        [[ $mode != CONNECTION_FAILED ]]
    else
        command python3 "$@"
    fi
}
prepare_remote() {
    printf '%s\t/data/go-tour/releases/different\t%s\n' "$mode" "$INPUT_IDENTITY"
}
cleanup_before_activation() { :; }
upload_release() { printf 'unsafe upload\n'; return 98; }
verify_already_current_release() { [[ $INPUT_IDENTITY == "$expected_input" ]]; }
check_public() { printf 'public acceptance fixture\n'; }
main "$release"
"""
        counter = self.parent / 'deploy-preflight-calls'
        command = ['bash','-c',shell,'fixture',str(name),str(path),json.dumps(proof),str(counter)]
        result = subprocess.run(command+['EXISTING',info['input_identity']],
                                capture_output=True,text=True,check=False)
        self.assertEqual(counter.read_text(), 'preflight\nconnect\n')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('production predecessor changed', result.stderr)
        self.assertIn('MUTATION_STATUS=NONE', result.stdout)
        self.assertNotIn('unsafe upload', result.stdout)
        counter.unlink()
        carried = subprocess.run(command+['ALREADY_CURRENT',info['input_identity']],
                                 capture_output=True,text=True,check=False)
        self.assertEqual(counter.read_text(), 'preflight\nconnect\n')
        self.assertEqual(carried.returncode, 0, carried.stdout+carried.stderr)
        self.assertIn('ACTION=CARRIED MUTATION_STATUS=NONE', carried.stdout)
        self.assertIn('public acceptance fixture', carried.stdout)
        self.assertNotIn('unsafe upload', carried.stdout)
        counter.unlink()
        failed = subprocess.run(command+['CONNECTION_FAILED',info['input_identity']],
                                capture_output=True,text=True,check=False)
        self.assertEqual(counter.read_text(), 'preflight\nconnect\n')
        self.assertNotEqual(failed.returncode, 0)
        self.assertIn('MUTATION_STATUS=NONE', failed.stdout)
        self.assertNotIn('unsafe upload', failed.stdout)

    def test_stale_input_shared_and_passed_runtime_fail_closed(self):
        path=self.release();item=M.Orchestrator(path);calls=[];self.complete(item,calls)
        self.infos[str(path)]['input_identity']='d'*64
        with self.assertRaises(M.CONTRACT.ContractError):M.Orchestrator(path)
        self.infos[str(path)]['input_identity']=item.receipt['INPUT_IDENTITY']
        item=M.Orchestrator(path)
        with mock.patch.object(M.CONTRACT,'shared_freshness',side_effect=M.CONTRACT.ContractError('stale shared')):
            with self.assertRaises(M.CONTRACT.ContractError):item.execute()
        with mock.patch.object(M.CONTRACT,'prior_state',return_value={'input_identity':'old'}):
            with self.assertRaises(M.CONTRACT.ContractError):item.execute()

    def test_unknown_mutation_and_cdn_attempt_never_replay(self):
        path=self.release();item=M.Orchestrator(path);item.receipt['MUTATION_STATUS']='UNKNOWN';item.write_receipt('failed')
        with self.assertRaises(M.CONTRACT.ContractError):M.Orchestrator(path)
        item.receipt['MUTATION_STATUS']='KNOWN';item.receipt['cdn_attempt_started']=True;item.write_receipt('failed')
        with self.assertRaises(M.CONTRACT.ContractError):M.Orchestrator(path)

    def test_failed_before_mutation_can_retry(self):
        item=M.Orchestrator(self.release())
        with mock.patch.object(M.subprocess,'run',side_effect=OSError('cannot exec')):
            with self.assertRaises(M.MaintenanceProductionError):item.run_command('deploy',['fixture'],1)
        self.assertEqual(item.receipt['MUTATION_STATUS'],'NONE');item.fail(RuntimeError('before mutation'))
        resumed=M.Orchestrator(item.release_dir);calls=[];self.complete(resumed,calls)
        self.assertIn((item.locale,'deploy'),calls)

    def test_batch_failure_stops_before_later_locale_and_no_false_pass(self):
        paths=[self.release(i) for i in range(3)];batch=B.Batch(paths);calls=[]
        def run(item,stage,args,timeout):
            calls.append((item.locale,stage))
            if item.locale==batch.items[1].locale and stage=='machine':
                raise B.CORE.MaintenanceProductionError(stage,'PASS','fixture failure','inspect')
        with mock.patch.object(B.CORE.Orchestrator,'run_command',autospec=True,side_effect=run):
            with self.assertRaises(B.BatchError):batch.execute()
        self.assertEqual([r['RESULT'] for r in batch.rows],['SUCCEEDED','FAILED','BLOCKED'])
        self.assertNotIn((batch.items[2].locale,'deploy'),calls)
        self.assertTrue(batch.items[0].result_path.is_file())
        for row in batch.rows:
            for key in ('PREFLIGHT','INPUT_IDENTITY','PRIOR_STATE','ACTION','RESULT','VERIFIER','MUTATION_STATUS'):self.assertIn(key,row)
        original=batch.items[0].result_path.read_bytes();calls.clear()
        retry=B.Batch(paths)
        with mock.patch.object(B.CORE.Orchestrator,'run_command',autospec=True,side_effect=lambda i,s,a,t:calls.append((i.locale,s))):retry.execute()
        self.assertEqual([r['RESULT'] for r in retry.rows],['CARRIED','RETRIED','SUCCEEDED'])
        for locale in [batch.items[0].locale,batch.items[1].locale]:self.assertNotIn((locale,'deploy'),calls)
        self.assertEqual(original,batch.items[0].result_path.read_bytes())

    def test_single_and_batch_same_exact_contract(self):
        path=self.release();single=M.Orchestrator(path);batch=B.Batch([path]);calls=[]
        with mock.patch.object(single,'run_command',side_effect=self.commands(single,calls)):single.preflight()
        with mock.patch.object(B.CORE.Orchestrator,'run_command'):batch.preflight()
        self.assertEqual(single.info,batch.items[0].info)
        for key in ('INPUT_IDENTITY','CONTENT_IDENTITY','SHARED_ASSETS_IDENTITY','PRIOR_STATE','PREFLIGHT'):
            self.assertEqual(single.receipt[key],batch.items[0].receipt[key])

    def test_first_and_repeat_share_current_release_and_assets_authority(self):
        path=self.release();info=self.infos[str(path)]
        first=F.Orchestrator.__new__(F.Orchestrator);first.release_dir=path;first.info=info;first.shared=self.identity['shared'];first.receipt={}
        proof={'result':'PASS','shared_assets_identity':info['content']['shared_assets_identity']}
        with mock.patch.object(F.CONTRACT,'load',return_value=info) as loader,mock.patch.object(F.CONTRACT,'shared_freshness',return_value=proof) as freshness:
            first.shared_assets_freshness();loader.assert_called_once_with(path,current=True);freshness.assert_called_once_with(info,first.shared)
        self.assertEqual(first.receipt['SHARED_ASSETS_PROOF'],proof)
        with mock.patch.object(F.CONTRACT,'load',return_value={**info,'input_identity':'old'}):
            with self.assertRaises(F.CONTRACT.ContractError):first.shared_assets_freshness()

    def test_zh_cn_and_selected_all_modes_require_same_shared_workflow(self):
        selected=R.ReleaseBatch(self.parent,False,['zh-CN'])
        all_live=R.ReleaseBatch(self.parent,True,[])
        self.assertTrue(selected.needs_shared_assets);self.assertTrue(all_live.needs_shared_assets)
        self.assertIn('zh-CN',all_live.locales)
        source=(ROOT/'scripts/production-release-batch.py').read_text()
        self.assertIn('shared-assets-production.sh',source);self.assertIn('maintenance-production-batch.sh',source)

    def test_top_batch_current_failure_cannot_be_hidden_by_historical_pass(self):
        value=R.ReleaseBatch.__new__(R.ReleaseBatch);value.maintenance_current_result='FAILED';value.maintenance_status='COMPLETE'
        value._refresh_maintenance_status();self.assertEqual(value.maintenance_status,'FAILED')
        with self.assertRaises(R.ReleaseBatchError):value.print_summary([{'result':'BLOCKED','RESULT':'FAILED'}])

    def test_existing_verifier_wrapper_forwards_current_implementation(self):
        wrapper=(ROOT/'scripts/verify-production.sh').read_text()
        self.assertIn('exec python3 "$script_dir/verify-production.py" "$@"',wrapper)
        self.assertNotIn('EXPECTED_SITEMAP_URLS',wrapper)
        current=(ROOT/'scripts/verify-production.py').read_text()
        self.assertIn('HTTP.model(info,release)',current);self.assertIn('HTTP.public(info,release',current)
        first=(ROOT/'scripts/first-production.py').read_text()
        self.assertIn('"--direct-origin"',first);self.assertIn('"--release-dir", self.release_dir',first)

    @staticmethod
    def init_browser_fixture(owner, **kwargs):
        owner.events = []
        owner.current_route = "about:blank"

    @staticmethod
    def browser_info(locale, routes):
        tour = ROOT / "_content/tour/template/index.tmpl"
        return {"content": {"canonical_routes": routes, "shared_assets": {"css/site.css": "h"},
                            "files": {"tour/template/index.tmpl": hashlib.sha256(tour.read_bytes()).hexdigest()},
                            "asset_origin": "https://assets.example", "asset_policy": "shared-cloudflare"},
                "browser_plan": {"locale": locale, "canonical_routes": routes, "pages": []}}

    def test_browser_uses_carried_preview_plan_and_shared_checks(self):
        info=self.browser_info('zh-CN',['/','/tour/list'])
        with (mock.patch.object(V.CORE,'acceptance') as tour,mock.patch.object(V.SITE,'site_browser_acceptance') as site,
                mock.patch.object(V.CORE.Chrome,'__init__',side_effect=self.init_browser_fixture,autospec=True),mock.patch.object(V.CORE.Chrome,'call'),
                mock.patch.object(V.CORE.Chrome,'close'),mock.patch.object(V.CORE.Chrome,'evaluate',return_value=True),
                mock.patch.object(V.SITE,'assert_browser_events'),mock.patch.object(V,'assert_asset_policy')):
            V.acceptance('https://locale.example/','zh-CN',{}, self.identity['shared'],info=info)
            self.assertIs(tour.call_args.kwargs['site_plan'],info['browser_plan'])
            self.assertIs(site.call_args.args[3],info['browser_plan'])
            self.assertEqual(site.call_args.kwargs['playground_origin'], self.identity['shared']['playground_public_origin'])
            upgrade = site.call_args.kwargs['https_upgrade']
            self.assertEqual(upgrade('http://docs.example/a'), 'https://docs.example/a')
            for origin in ('https://locale.example', info['content']['asset_origin'],
                           self.identity['shared']['shared_assets_public_origin'],
                           self.identity['shared']['playground_public_origin'],
                           self.profiles[1]['production_public_url']):
                with self.subTest(origin=origin):
                    self.assertIsNone(upgrade(origin.replace('https:', 'http:') + '/a'))
        info['browser_plan']['canonical_routes']=['/tour/list']
        with self.assertRaises(V.BrowserFailure):V.acceptance('https://locale.example/','zh-CN',{}, {},info=info)

    def test_browser_required_scope_uses_declared_dependencies_and_exact_origins(self):
        base = "https://locale.example/"
        route = "/doc/database/"
        asset_origin = "https://assets.example"
        playground = self.identity["shared"]["playground_public_origin"]
        css = "https://fonts.googleapis.com/css?family=Material+Icons"
        info = self.browser_info("zh-CN", [route])
        info["browser_plan"]["pages"] = [{"route": route, "html": f'<link rel="stylesheet" href="{css}">'}]
        with (mock.patch.object(V.CORE, "acceptance"), mock.patch.object(V.SITE, "site_browser_acceptance") as site,
              mock.patch.object(V.CORE.Chrome, "__init__", autospec=True,
                                side_effect=self.init_browser_fixture),
              mock.patch.object(V.CORE.Chrome, "call"), mock.patch.object(V.CORE.Chrome, "close"),
              mock.patch.object(V.CORE.Chrome, "evaluate"), mock.patch.object(V, "assert_asset_policy")):
            V.acceptance(base, "zh-CN", {}, self.identity["shared"], info=info)
        chrome = site.call_args.args[0]
        for url, params, needed in (
            (base + "doc/database/", {}, True),
            (base + "missing.js", {"documentURL": base + "doc/database/"}, True),
            (base + "observer", {"documentURL": "https://ad.example/frame"}, False),
            (base + "_/site-runtime/doc/demo.js", {}, True),
            ("wss://locale.example/socket", {}, True),
            ("wss://locale.example/runtime-ws", {"type": "WebSocket"}, True),
            ("wss://external.example/runtime-ws", {"type": "WebSocket"}, False),
            (asset_origin + "/css/site.css", {}, True),
            (asset_origin + "/telemetry", {}, False),
            (playground + "/compile?backend=", {"type": "Fetch"}, True),
            (playground + "/telemetry", {"type": "Fetch"}, False),
            (css, {"type": "Stylesheet"}, True),
            ("https://fonts.googleapis.com/css?family=Inconsolata", {"type": "Stylesheet"}, True),
            ("https://fonts.gstatic.com/font.woff2", {"type": "Font", "initiator": {"url": css}}, True),
            ("https://fonts.gstatic.com/s/googlesymbols/font.woff2",
             {"type": "Font", "initiator": {"url": "https://fonts.googleapis.com/css?family=Google+Symbols"}}, False),
            ("https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=fixture", {"type": "Script"}, True),
            ("https://pagead2.googlesyndication.com/pagead/ads", {"type": "Fetch"}, False),
            ("https://unrelated.example/script.js", {"type": "Script"}, False),
        ):
            with self.subTest(url=url):
                self.assertEqual(bool(chrome.required_network_request(url, params)), needed)

    def test_site_ad_configuration_and_request_opportunity_gate(self):
        loader = "https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"
        dynamic = "https://googleads.g.doubleclick.net/pagead/ads"
        chrome = mock.Mock(current_route="/doc/database/")
        for enabled, src, slot, requests, allowed in (
            (True, True, False, [loader], True),
            (True, True, False, [], False),
            (True, False, False, [loader], False),
            (False, False, False, [], True),
            (False, False, False, [dynamic], False),
            (False, False, True, [], False),
        ):
            with self.subTest(enabled=enabled, src=src, slot=slot, requests=requests):
                chrome.evaluate.return_value = {"loader": src, "slot": slot}
                chrome.advertising_requests.return_value = [{"url": url} for url in requests]
                if allowed:
                    V.verify_site_ad_integration(chrome, enabled)
                else:
                    with self.assertRaises(V.BrowserFailure):
                        V.verify_site_ad_integration(chrome, enabled)

    def test_same_origin_keeps_exact_producer_freshness(self):
        contract = V.CONTRACT
        shared = self.identity['shared']
        local = self.profiles[0]['production_public_url'].rstrip('/')
        inventory = {'css/styles.css': hashlib.sha256(b'css').hexdigest()}
        content = {'origin': local, 'asset_origin': local, 'asset_policy': 'same-origin',
                   'shared_assets': inventory, 'shared_assets_identity': 'a' * 64}
        manifest = contract.manifest_bytes(content)
        def run(command, **kwargs):
            if 'export' in command:
                command[-1].mkdir()
                (command[-1] / 'SHA256SUMS').write_bytes(manifest)
        with mock.patch.object(contract, 'run', side_effect=run) as invoked, mock.patch.object(contract, 'shared_origin') as origin:
            proof = contract.shared_freshness({'content': content}, shared)
            origin.assert_called_once_with(content, shared)
            self.assertEqual(invoked.call_count, 3)
            self.assertEqual(proof['origin'], shared['shared_assets_public_origin'])
            self.assertEqual(proof['manifest_sha256'], hashlib.sha256(manifest).hexdigest())
            content['asset_origin'] = shared['shared_assets_public_origin']
            with self.assertRaises(contract.ContractError):
                contract.shared_freshness({'content': content}, shared)

    def test_browser_same_origin_rejects_nested_and_redirect_requests(self):
        local = 'https://go-dev.example'
        shared = self.identity['shared']['shared_assets_public_origin'].rstrip('/')
        content = {'asset_policy': 'same-origin', 'asset_origin': local,
                   'shared_assets': {'fonts/GoRegular.woff': 'h', 'js/index.js': 'h'}}
        chrome = mock.Mock()
        chrome.network_urls.return_value = [local + '/js/index.js', local + '/fonts/GoRegular.woff',
                                           'https://external.example/vendor.js']
        V.assert_asset_requests(chrome, content, shared)
        for bad in (shared + '/fonts/GoRegular.woff', shared + '/unknown.js',
                    'https://go.dev/js/index.js'):
            with self.subTest(bad=bad), self.assertRaises(V.BrowserFailure):
                chrome.network_urls.return_value = [bad, local + '/js/index.js']
                V.assert_asset_requests(chrome, content, shared)

    def test_editor_shared_asset_requires_completed_current_sealed_response(self):
        local = 'https://locale.example'
        shared = self.identity['shared']['shared_assets_public_origin'].rstrip('/')
        chrome = mock.Mock(session_id='page', current_navigation={'frameId': 'main', 'loaderId': 'current'})
        for policy, origin in (('same-origin', local), ('shared-cloudflare', shared)):
            content = {'asset_policy': policy, 'asset_origin': origin, 'shared_assets': {'tour/static/css/app.css': 'h'}}
            url = origin + '/tour/static/css/app.css'
            chrome.network_urls.return_value = [url]
            request = {'method': 'Network.requestWillBeSent', 'sessionId': 'page', 'params': {
                'requestId': 'css', 'frameId': 'main', 'loaderId': 'current', 'request': {'url': url}}}
            response = {'method': 'Network.responseReceived', 'sessionId': 'page', 'params': {
                'requestId': 'css', 'frameId': 'main', 'loaderId': 'current', 'response': {'url': url, 'status': 304}}}
            finished = {'method': 'Network.loadingFinished', 'sessionId': 'page', 'params': {'requestId': 'css'}}
            chrome.events = [request, response, finished]
            V.assert_asset_policy(chrome, {'content': content}, shared, require_loaded=True)
            chrome.evaluate.assert_not_called()
            for events in ([request, response], [response, finished],
                           [request, {**response, 'sessionId': 'other'}, finished],
                           [request, {**response, 'params': {**response['params'], 'loaderId': 'old'}}, finished],
                           [request, {**response, 'params': {**response['params'], 'response': {'url': url, 'status': 404}}}, finished],
                           [request, {**response, 'params': {**response['params'], 'response': {'url': origin + '/unknown.js', 'status': 200}}}, finished]):
                chrome.events = events
                with self.subTest(policy=policy, events=events), self.assertRaises(V.BrowserFailure):
                    V.assert_asset_policy(chrome, {'content': content}, shared, require_loaded=True)

    def test_browser_rejects_legacy_analytics_unload_log(self):
        base = 'https://locale.example/'
        url = 'https://hm.baidu.com/hm.js?' + 'a' * 32
        entry = {
            'source': 'violation', 'level': 'error',
            'text': 'Permissions policy violation: unload is not allowed in this document.',
            'url': url, 'stackTrace': {'callFrames': [{'url': url}, {'url': url}]},
        }
        diagnostic = {'method': 'Log.entryAdded', 'params': {'entry': entry}}
        chrome = mock.Mock(events=[diagnostic], current_route='/tour/')
        with self.assertRaises(V.SITE.CORE.BrowserFailure):
            V.SITE.assert_browser_events(chrome, base)

        info = self.browser_info('zh-CN', ['/tour/'])
        with (mock.patch.object(V.CORE, 'acceptance'), mock.patch.object(V.SITE, 'site_browser_acceptance') as site,
              mock.patch.object(V.CORE.Chrome, '__init__', autospec=True,
                                side_effect=self.init_browser_fixture),
              mock.patch.object(V.CORE.Chrome, 'call'), mock.patch.object(V.CORE.Chrome, 'close'),
              mock.patch.object(V.CORE.Chrome, 'evaluate'), mock.patch.object(V, 'assert_asset_policy')):
            V.acceptance(base, 'zh-CN', {}, self.identity['shared'], info=info)
        chrome = site.call_args.args[0]
        chrome.current_route = '/tour/'
        chrome.events.append(diagnostic)
        with self.assertRaises(V.SITE.CORE.BrowserFailure):
            V.SITE.assert_browser_events(chrome, base)

    def test_browser_classifies_lidar_only_on_eligible_site_with_matching_response(self):
        base = 'https://locale.example/'
        route = '/doc/modules/gomod-ref'
        url = 'https://pagead2.googlesyndication.com/pagead/js/lidar.js?fcd=true'
        entry = {'source': 'violation', 'level': 'error',
                 'text': 'Permissions policy violation: unload is not allowed in this document.', 'url': url,
                 'stackTrace': {'callFrames': [{'functionName': name, 'url': url} for name in ('nd', 'Zk', 'Jm', 'n.C')]}}
        event = {'method': 'Log.entryAdded', 'sessionId': 'ad-frame', 'params': {'entry': entry}}
        response = {'method': 'Network.responseReceived', 'sessionId': 'ad-frame',
                    'params': {'requestId': 'lidar', 'type': 'Script', 'frameId': 'ad-child',
                               'loaderId': 'child-loader', 'response': {'url': url, 'status': 200}}}

        def check(chrome, page, events, allowed=False):
            chrome.current_route = page
            chrome.session_id = 'main'
            chrome.current_navigation = {'requested_url': base.rstrip('/') + page,
                                         'frameId': 'main-frame', 'loaderId': 'main-loader'}
            commit = {'method': 'Page.frameNavigated', 'sessionId': 'main', 'params': {'frame': {
                'id': 'main-frame', 'loaderId': 'main-loader', 'url': chrome.current_navigation['requested_url']}}}
            attach = {'method': 'Page.frameAttached', 'sessionId': 'main', 'params': {
                'frameId': 'ad-child', 'parentFrameId': 'main-frame'}}
            request = {'method': 'Network.requestWillBeSent', 'sessionId': 'ad-frame', 'params': {
                'requestId': 'lidar', 'frameId': 'ad-child', 'loaderId': 'child-loader',
                'type': 'Script', 'request': {'url': url}}}
            chrome.events[:] = [commit, attach, request, *events]
            if allowed:
                V.SITE.assert_browser_events(chrome, base)
            else:
                with self.assertRaises(V.SITE.CORE.BrowserFailure):
                    V.SITE.assert_browser_events(chrome, base)

        for locale, policy in (('zh-CN', 'go-local'), ('en', 'standard'), ('sw-TZ', 'ads-unsupported'),
                               ('kk-KZ', 'ads-unsupported'), ('fa-IR', 'ads-unsupported'), ('am-ET', 'ads-unsupported')):
            def tour(*args, **kwargs):
                check(V.CORE.Chrome(), '/tour/basics/11', [response, event])
                return {'advertising': policy}

            info = self.browser_info(locale, [route])
            with (self.subTest(locale=locale), mock.patch.object(V.CORE, 'acceptance', side_effect=tour),
                  mock.patch.object(V.SITE, 'site_browser_acceptance') as site,
                  mock.patch.object(V.CORE.Chrome, '__init__', autospec=True,
                                    side_effect=self.init_browser_fixture),
                  mock.patch.object(V.CORE.Chrome, 'call'), mock.patch.object(V.CORE.Chrome, 'close'),
                  mock.patch.object(V.CORE.Chrome, 'evaluate'), mock.patch.object(V, 'assert_asset_policy')):
                V.acceptance(base, locale, {}, self.identity['shared'], info=info)
            chrome = site.call_args.args[0]
            check(chrome, route, [response, event], allowed=policy != 'ads-unsupported')
            if locale == 'zh-CN':
                eligible = chrome

        chrome = mock.Mock(events=[], current_route=route)
        check(chrome, route, [response, event])  # Preview has no exception.
        check(eligible, '/', [response, event])
        for events in ([event], [event, response], [{**response, 'sessionId': 'parent'}, event]):
            check(eligible, route, events)
        for change in (
            {'url': base + 'js/site.js'}, {'url': 'https://unknown.example/lidar.js?fcd=true'},
            {'url': url.replace('.com/', '.com.example/')}, {'url': url + '&x=1'},
            {'stackTrace': {'callFrames': [{'url': url}, {'url': base + 'js/site.js'}]}},
            {'stackTrace': {**entry['stackTrace'], 'parentId': {'id': 'unknown'}}},
            {'text': entry['text'].replace('unload', 'geolocation')}, {'source': 'javascript'},
        ):
            with self.subTest(change=change):
                changed = {**entry, **change}
                if 'url' in change:
                    changed['stackTrace'] = {'callFrames': [{'url': change['url']}]}
                check(eligible, route, [response, {**event, 'params': {'entry': changed}}])

        # A permitted diagnostic never masks another error in the same document.
        for failure in (
            {'method': 'Runtime.exceptionThrown', 'params': {'exceptionDetails': {'url': url}}},
            {'method': 'Runtime.consoleAPICalled', 'params': {'type': 'error'}},
            {'method': 'Network.loadingFailed', 'params': {'errorText': 'net::ERR_CERT_AUTHORITY_INVALID'}},
            {'method': 'Network.responseReceived', 'params': {
                'response': {'url': 'https://assets.example/css/site.css', 'status': 503}}},
        ):
            with self.subTest(failure=failure):
                check(eligible, route, [response, event, failure])

    def test_standalone_cmp_probe_requires_current_document_initiator_chain(self):
        base = 'https://locale.example/'
        route = '/tour/basics/11'
        document = base.rstrip('/') + route
        navigation = {'requested_url': document, 'frameId': 'main', 'loaderId': 'loader'}
        session = 'main-session'
        entry_url = 'https://fundingchoicesmessages.google.com/i/pub-123?ers=1'
        module_url = 'https://fundingchoicesmessages.google.com/f/token?fccs=fixture'
        kernel = V.CMP_SOURCE_PREFIX + 'version/m=kernel_loader,loader_js_executable'
        detector = V.CMP_SOURCE_PREFIX + 'version/m=ad_blocking_detection_executable'
        snapshot = {'mount': 1, 'ad': 0, 'loader': False, 'helper': False, 'empty_mount': True}
        captured = []

        def tour(*args, **kwargs):
            captured.append(V.CORE.Chrome())
            return {'advertising': 'go-local'}

        info = self.browser_info('zh-CN', [route])
        with (mock.patch.object(V.CORE, 'acceptance', side_effect=tour),
              mock.patch.object(V.SITE, 'site_browser_acceptance') as site,
              mock.patch.object(V.CORE.Chrome, '__init__', autospec=True, side_effect=self.init_browser_fixture),
              mock.patch.object(V.CORE.Chrome, 'call'), mock.patch.object(V.CORE.Chrome, 'close'),
              mock.patch.object(V.CORE.Chrome, 'evaluate'), mock.patch.object(V, 'assert_asset_policy')):
            V.acceptance(base, 'zh-CN', {}, self.identity['shared'], info=info)
        chrome = captured[0]
        chrome.current_route, chrome.current_navigation, chrome.session_id = route, navigation, session
        site_chrome = site.call_args.args[0]
        site_chrome.current_route, site_chrome.current_navigation, site_chrome.session_id = route, navigation, session

        def request(rid, url, initiator):
            return {'method': 'Network.requestWillBeSent', 'sessionId': session, 'params': {
                'requestId': rid, 'type': 'Script', 'frameId': 'main', 'loaderId': 'loader',
                'documentURL': document, 'request': {'url': url}, 'initiator': initiator}}

        def response(rid, url):
            return {'method': 'Network.responseReceived', 'sessionId': session, 'params': {
                'requestId': rid, 'type': 'Script', 'frameId': 'main', 'loaderId': 'loader',
                'response': {'url': url, 'status': 200}}}

        def parsed(sid, source, url):
            return {'method': 'Debugger.scriptParsed', 'sessionId': session, 'params': {
                'scriptId': sid, 'embedderName': source, 'url': url,
                'executionContextAuxData': {'frameId': 'main', 'isDefault': True}}}

        def caller(sid, url):
            return {'type': 'script', 'stack': {'callFrames': [{'scriptId': sid, 'url': url}]}}

        def chain(url, entry_url=entry_url):
            return [request('entry', entry_url, {'type': 'parser', 'url': document}),
                    response('entry', entry_url), parsed('kernel', entry_url, kernel),
                    request('module', module_url, caller('kernel', kernel)),
                    response('module', module_url), parsed('detector', module_url, detector),
                    request('probe', url, caller('detector', detector)),
                    response('probe', url), parsed('probe-script', url, url)]

        diagnostic = {'method': 'Log.entryAdded', 'sessionId': session, 'params': {'entry': {
            'source': 'violation', 'level': 'error', 'url': V.ADSENSE_LIDAR,
            'text': 'Permissions policy violation: unload is not allowed in this document.',
            'stackTrace': {'callFrames': [{'url': V.ADSENSE_LIDAR, 'scriptId': 'probe-script'}]}}}}

        for url in (V.ADSENSE_LIDAR,
                    'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?fcd=true',
                    'https://pagead2.googlesyndication.com/pagead/show_companion_ad.js?fcd=true',
                    'https://pagead2.googlesyndication.com/pagead/js/google_top_exp.js?fcd=true'):
            with self.subTest(probe=url):
                chrome.events[:] = chain(url)
                self.assertTrue(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
                self.assertFalse(V.CORE.browser_ad_gate({**snapshot, 'loader': True}, chrome.advertising_requests(), False))
                self.assertFalse(V.CORE.browser_ad_gate({**snapshot, 'ad': 1}, chrome.advertising_requests(), False))
                self.assertFalse(V.CORE.browser_ad_gate(
                    {'mount': 1, 'ad': 1, 'loader': True, 'helper': True}, chrome.advertising_requests(), True))
                site_chrome.events[:] = chain(url)
                with mock.patch.object(site_chrome, 'evaluate', return_value={'loader': False, 'slot': False}):
                    V.verify_site_ad_integration(site_chrome, False)
                with mock.patch.object(site_chrome, 'evaluate', return_value={'loader': True, 'slot': False}):
                    with self.assertRaises(V.BrowserFailure):
                        V.verify_site_ad_integration(site_chrome, True)
        for url in ('https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?fcd=true&client=fixture',
                    'https://pagead2.googlesyndication.com/pagead/ads?fcd=true',
                    'https://pagead2.googlesyndication.com/pagead/js/lidar.js?fcd=true&extra=1'):
            chrome.events[:] = chain(url)
            self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))

        bare = entry_url.split('?')[0]
        for entry in (bare, entry_url, bare+'?', bare+'?ers=0', bare+'?ers=1&x=2', bare+'#ers=1',
                      bare+'/', bare+'x', bare.replace('.com/', '.com.example/'), bare.replace('https:', 'http:')):
            with self.subTest(entry=entry):
                chrome.events[:] = chain(V.ADSENSE_LIDAR, entry)
                self.assertEqual(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False),
                                 entry in (bare, entry_url))
                self.assertEqual(len(V.standalone_cmp_probe_evidence(chrome, chrome.events)[1]),
                                 int(entry in (bare, entry_url)))
        for entry in (bare, entry_url):
            for index, changes in ((0, {'initiator': {'type': 'script', 'url': document}}),
                                   (0, {'documentURL': document+'?previous'}),
                                   (3, {'initiator': caller('wrong', kernel)}),
                                   (6, {'initiator': caller('wrong', detector)})):
                chrome.events[:] = chain(V.ADSENSE_LIDAR, entry)
                chrome.events[index]['params'].update(changes)
                self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
            chrome.events[:] = chain(V.ADSENSE_LIDAR, entry) + [
                request('ad', 'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=fixture',
                        caller('detector', detector))]
            self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))

        valid = chain(V.ADSENSE_LIDAR)
        chrome.events[:] = [*valid, diagnostic]
        V.SITE.assert_browser_events(chrome, base)
        for index, changes in (
            (0, {'sessionId': 'previous'}),
            (2, {'params': {**valid[2]['params'], 'embedderName': 'https://unknown.example/kernel.js'}}),
            (3, {'params': {**valid[3]['params'], 'initiator': caller('unknown', kernel)}}),
            (5, {'params': {**valid[5]['params'], 'url': detector + '.other'}}),
            (6, {'params': {**valid[6]['params'], 'frameId': 'other'}}),
            (6, {'params': {**valid[6]['params'], 'loaderId': 'previous'}}),
            (7, {'sessionId': 'previous'}),
            (7, {'params': {**valid[7]['params'], 'response': {'url': V.ADSENSE_LIDAR, 'status': 503}}}),
        ):
            with self.subTest(index=index, changes=changes):
                mutated = [*valid]
                mutated[index] = {**mutated[index], **changes}
                chrome.events[:] = [*mutated, diagnostic]
                self.assertFalse(chrome.allows_browser_diagnostic(diagnostic))
                self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))

        for extra in (
            request('ad', 'https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=fixture', caller('other', document)),
            request('ad', 'https://googleads.g.doubleclick.net/pagead/ads', caller('other', document)),
            request('ad', base + 'tour/static/go-dev/course-ad.js', caller('other', document)),
            request('ad', V.ADSENSE_LIDAR, caller('other', document)),
            request('ad', 'https://pagead2.googlesyndication.com/pagead/js/unknown.js?fcd=true', caller('detector', detector)),
        ):
            chrome.events[:] = [*valid, extra, diagnostic]
            self.assertFalse(chrome.allows_browser_diagnostic(diagnostic))
            self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
        chrome.events[:] = [*valid[:7], diagnostic]
        self.assertFalse(chrome.allows_browser_diagnostic(diagnostic))
        chrome.events[:] = [*valid, diagnostic]
        chrome.current_navigation = {**navigation, 'loaderId': 'new-document'}
        self.assertFalse(chrome.allows_browser_diagnostic(diagnostic))
        chrome.current_navigation = navigation
        for changed in (
            {**diagnostic['params']['entry'], 'text': 'Permissions policy violation: geolocation is not allowed in this document.'},
            {**diagnostic['params']['entry'], 'stackTrace': {'callFrames': [{'url': V.ADSENSE_LIDAR, 'scriptId': 'spoofed'}]}},
            {**diagnostic['params']['entry'], 'stackTrace': {**diagnostic['params']['entry']['stackTrace'], 'parentId': {'id': 'async'}}},
        ):
            event = {**diagnostic, 'params': {'entry': changed}}
            chrome.events[:] = [*valid, event]
            self.assertFalse(chrome.allows_browser_diagnostic(event))
        for error in (
            {'method': 'Runtime.exceptionThrown', 'params': {'exceptionDetails': {'url': V.ADSENSE_LIDAR}}},
            {'method': 'Network.loadingFailed', 'params': {'errorText': 'net::ERR_CERT_AUTHORITY_INVALID'}},
        ):
            chrome.events[:] = [*valid, diagnostic, error]
            with self.assertRaises(V.SITE.CORE.BrowserFailure):
                V.SITE.assert_browser_events(chrome, base)

        # The production transition can receive a previous document's CMP
        # request before the new main frame commits, then only ExtraInfo.
        old_commit = {'method': 'Page.frameNavigated', 'sessionId': session, 'params': {
            'frame': {'id': 'main', 'loaderId': 'loader', 'url': document}}}
        next_navigation = {**navigation, 'loaderId': 'next-loader', 'requested_url': base + 'tour/list'}
        next_commit = {'method': 'Page.frameNavigated', 'sessionId': session, 'params': {
            'frame': {'id': 'main', 'loaderId': 'next-loader', 'url': next_navigation['requested_url']}}}
        # RUM network ownership is useful failure evidence, never a console exemption.
        rum = chain(V.ADSENSE_RUM)
        rum[-1]['params']['executionContextId'] = 12
        frame = {'url': V.ADSENSE_RUM, 'scriptId': 'probe-script'}
        error = {'method': 'Runtime.consoleAPICalled', 'sessionId': session, 'params': {
            'type': 'error', 'args': [{'type': 'object', 'subtype': 'error', 'description': 'Error: carr'}],
            'executionContextId': 12, 'stackTrace': {'callFrames': [frame] * 3}}}

        def blocked(events, observed=error):
            chrome.events[:] = [*events, observed]
            with self.assertRaisesRegex(V.SITE.CORE.BrowserFailure, 'Error: carr'):
                V.SITE.assert_browser_events(chrome, base)
            self.assertIs(chrome.events[-1], observed)
            return chrome.rum_failure_evidence(len(events))

        self.assertFalse(blocked([])['cmp_probe'])
        full = [old_commit, *rum]
        self.assertEqual(blocked(full), {'session': session, 'context': 12, 'script': 'probe-script',
                         'frame': 'main', 'loader': 'loader', 'request': 'probe', 'http_status': 200,
                         'initiator': 'script', 'ads_eligible': False, 'document': route, 'cmp_probe': True})
        for index, fields in ((0, {'loaderId': 'other'}), (6, {'frameId': 'other'}),
                              (7, {'response': {'url': V.ADSENSE_RUM, 'status': 503}}),
                              (8, {'hasSourceURL': True}), (8, {'embedderName': base+'site.js'}),
                              (8, {'executionContextId': 13})):
            changed = list(rum)
            changed[index] = {**rum[index], 'params': {**rum[index]['params'], **fields}}
            self.assertFalse(blocked([old_commit, *changed])['cmp_probe'])
        self.assertFalse(blocked(full, {**error, 'sessionId': 'other'})['cmp_probe'])
        self.assertIsNone(blocked(full, {**error, 'params': {**error['params'], 'type': 'assert'}}))
        self.assertFalse(blocked([*full[:-1], rum[6], full[-1]])['cmp_probe'])
        with self.assertRaisesRegex(V.SITE.CORE.BrowserFailure, 'Error: carr'):
            V.SITE.assert_browser_events(mock.Mock(events=[*full, error], current_route=route), base)
        for stack in ({'callFrames': [frame, {**frame, 'url': base+'site.js'}, frame]},
                      {'callFrames': [frame, {**frame, 'scriptId': 'fake'}, frame]},
                      {'callFrames': [frame] * 3, 'parentId': {'id': 'async'}}):
            other = {**error, 'params': {**error['params'], 'stackTrace': stack}}
            self.assertFalse(blocked(full, other)['cmp_probe'])
        # The observed route can already be eligible, while the caller belongs to a retired no-ad page.
        site_chrome.previous_navigation, site_chrome.previous_events = navigation, full
        eligible = base + 'doc/tutorial/create-module'
        site_chrome.current_navigation = {**next_navigation, 'requested_url': eligible}
        site_chrome.current_route = '/doc/tutorial/create-module'
        commit = {**next_commit, 'params': {'frame': {**next_commit['params']['frame'], 'url': eligible}}}
        site_chrome.events[:] = [commit, error]
        output = io.StringIO()
        with mock.patch.object(V.CORE.Chrome, 'close'), contextlib.redirect_stderr(output):
            with self.assertRaisesRegex(V.SITE.CORE.BrowserFailure, 'Error: carr'):
                try:
                    V.SITE.assert_browser_events(site_chrome, base)
                finally:
                    site_chrome.close()
        self.assertIn("'ads_eligible': False", output.getvalue())
        self.assertIn("'cmp_probe': True", output.getvalue())
        site_chrome.previous_navigation, site_chrome.previous_events = {}, []
        site_chrome.current_navigation, site_chrome.current_route = navigation, route

        loader_probe = chain('https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?fcd=true')
        chrome.events[:] = [old_commit, *loader_probe[:6]]
        chrome.events.clear()
        self.assertEqual(chrome.previous_navigation, navigation)
        chrome.current_navigation = next_navigation
        chrome.events[:] = [loader_probe[6], next_commit]
        self.assertEqual(chrome.retired_document_request_ids(), {'entry', 'module', 'probe'})
        self.assertTrue(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
        with (mock.patch.object(chrome, 'evaluate', return_value=True),
              mock.patch.object(chrome, 'main_document_response_evidence',
                                return_value={'http_status': 200, 'final_response_url': next_navigation['requested_url']}),
              mock.patch.object(V.SITE.time, 'monotonic', side_effect=[0, 0, 0, 1])):
            V.SITE.settle_site_page(chrome, base, require_main=False)
        chrome.events.append({'method': 'Network.loadingFailed', 'sessionId': session, 'params': {
            'requestId': 'probe', 'errorText': 'net::ERR_CERT_AUTHORITY_INVALID'}})
        with self.assertRaises(V.SITE.CORE.BrowserFailure):
            V.SITE.assert_browser_events(chrome, base)
        chrome.events[:] = [loader_probe[6]]
        self.assertFalse(chrome.retired_document_request_ids())
        self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
        current_probe = {**loader_probe[6], 'params': {**loader_probe[6]['params'], 'loaderId': 'next-loader'}}
        chrome.events[:] = [current_probe, next_commit]
        self.assertFalse(V.CORE.browser_ad_gate(snapshot, chrome.advertising_requests(), False))
        late_ad = request('ad', 'https://googleads.g.doubleclick.net/pagead/ads', caller('other', document))
        chrome.events[:] = [late_ad, next_commit]
        with self.assertRaises(V.BrowserFailure):
            chrome.advertising_requests()
        # A late log is still tied to the successful, previously parsed script.
        chrome.previous_events = [old_commit, *valid]
        chrome.events[:] = [next_commit, diagnostic]
        self.assertTrue(chrome.allows_browser_diagnostic(diagnostic))
        chrome.events[:] = [next_commit, {**diagnostic, 'sessionId': 'unknown'}]
        self.assertFalse(chrome.allows_browser_diagnostic(chrome.events[-1]))
        forged_log = {**diagnostic, 'params': {'entry': {**diagnostic['params']['entry'],
                      'stackTrace': {'callFrames': [{'url': V.ADSENSE_LIDAR, 'scriptId': 'new-script'}]}}}}
        chrome.events[:] = [next_commit, parsed('new-script', V.ADSENSE_LIDAR, V.ADSENSE_LIDAR), forged_log]
        self.assertFalse(chrome.allows_browser_diagnostic(forged_log))

        site_chrome.previous_navigation = {**navigation, 'requested_url': base + 'doc/modules/gomod-ref'}
        site_chrome.current_navigation = {**next_navigation, 'requested_url': base + 'translation/'}
        site_chrome.events[:] = [
            {**late_ad, 'params': {**late_ad['params'], 'documentURL': site_chrome.previous_navigation['requested_url']}},
            {**next_commit, 'params': {'frame': {**next_commit['params']['frame'],
                                                'url': site_chrome.current_navigation['requested_url']}}}]
        with mock.patch.object(site_chrome, 'evaluate', return_value={'loader': False, 'slot': False}):
            V.verify_site_ad_integration(site_chrome, False)
        site_chrome.previous_navigation = navigation
        site_chrome.current_navigation = {**next_navigation, 'requested_url': base + 'doc/modules/gomod-ref'}
        site_chrome.events[:] = [valid[7], {**next_commit, 'params': {'frame': {**next_commit['params']['frame'],
                                'url': site_chrome.current_navigation['requested_url']}}}, diagnostic]
        self.assertFalse(site_chrome.allows_browser_diagnostic(diagnostic))

        # Ad iframes can be attached by the previous document after the new
        # navigation starts, before its main frame commits. Their own loader
        # IDs differ from both main documents, including across an OOPIF swap.
        site_chrome.previous_navigation = {**navigation, 'requested_url': base + 'doc/modules/gomod-ref'}
        site_chrome.previous_events = [old_commit]
        site_chrome.current_navigation = {**next_navigation, 'requested_url': base + 'doc/install'}
        previous_child = {'method': 'Page.frameAttached', 'sessionId': session,
                          'params': {'frameId': 'ad-frame', 'parentFrameId': 'main'}}
        previous_nested = {'method': 'Page.frameAttached', 'sessionId': 'ad-session',
                           'params': {'frameId': 'nested-ad', 'parentFrameId': 'ad-frame'}}
        child_ad = {**late_ad, 'params': {**late_ad['params'], 'requestId': 'child-ad',
                    'frameId': 'ad-frame', 'loaderId': 'child-loader'}}
        nested_ad = {**child_ad, 'sessionId': 'nested-session', 'params': {**child_ad['params'],
                     'requestId': 'nested-ad', 'frameId': 'nested-ad', 'loaderId': 'nested-loader'}}
        install_commit = {**next_commit, 'params': {'frame': {**next_commit['params']['frame'],
                          'url': site_chrome.current_navigation['requested_url']}}}
        handoff = [previous_child, child_ad, previous_nested, install_commit, nested_ad]
        site_chrome.events[:] = handoff
        self.assertEqual(site_chrome.retired_document_request_ids(), {'child-ad', 'nested-ad'})
        with mock.patch.object(site_chrome, 'evaluate', return_value={'loader': False, 'slot': False}):
            V.verify_site_ad_integration(site_chrome, False)
            current_child = {**previous_child, 'params': {**previous_child['params'], 'frameId': 'current-ad'}}
            current_ad = {**child_ad, 'params': {**child_ad['params'], 'requestId': 'current-ad',
                          'frameId': 'current-ad'}}
            for events in ([*handoff, current_child, current_ad], [*handoff, current_ad]):
                site_chrome.events[:] = events
                with self.assertRaises(V.BrowserFailure):
                    V.verify_site_ad_integration(site_chrome, False)
        site_chrome.events[:] = [*handoff, {'method': 'Network.loadingFailed', 'sessionId': 'nested-session',
                                'params': {'requestId': 'nested-ad', 'errorText': 'net::ERR_CERT_AUTHORITY_INVALID'}}]
        with self.assertRaises(V.SITE.CORE.BrowserFailure):
            V.SITE.assert_browser_events(site_chrome, base)
        site_chrome.previous_navigation = navigation
        site_chrome.events[:] = handoff
        with self.assertRaises(V.BrowserFailure):
            site_chrome.advertising_requests()

        # The unload diagnostic may be delivered during the navigation
        # handoff. Its actual script and response determine eligibility.
        eligible_previous = {**navigation, 'requested_url': base + 'doc/modules/gomod-ref'}
        eligible_commit = {**old_commit, 'params': {'frame': {**old_commit['params']['frame'],
                           'url': eligible_previous['requested_url']}}}
        site_chrome.previous_navigation = eligible_previous
        site_chrome.previous_events = [eligible_commit]
        site_chrome.events[:] = [*valid[6:], diagnostic, install_commit]
        self.assertTrue(site_chrome.allows_browser_diagnostic(diagnostic))
        site_chrome.events[:] = [*valid[6:], install_commit, diagnostic]
        self.assertTrue(site_chrome.allows_browser_diagnostic(diagnostic))
        site_chrome.previous_navigation = navigation
        site_chrome.previous_events = [old_commit, *valid[6:]]
        site_chrome.current_navigation = {**next_navigation, 'requested_url': base + 'doc/modules/gomod-ref'}
        new_request = {**valid[6], 'params': {**valid[6]['params'], 'requestId': 'new-probe',
                       'loaderId': 'next-loader'}}
        new_response = {**valid[7], 'params': {**valid[7]['params'], 'requestId': 'new-probe',
                        'loaderId': 'next-loader'}}
        current_commit = {**install_commit, 'params': {'frame': {**install_commit['params']['frame'],
                          'url': site_chrome.current_navigation['requested_url']}}}
        site_chrome.events[:] = [current_commit, new_request, new_response,
                                 parsed('new-script', V.ADSENSE_LIDAR, V.ADSENSE_LIDAR), diagnostic]
        self.assertFalse(site_chrome.allows_browser_diagnostic(diagnostic))

    def test_shared_historical_pass_still_validates_current_export(self):
        export=self.parent/'assets';export.mkdir();(export/'SHA256SUMS').write_text('a'*64+'  css/site.css\n')
        workflow=S.Workflow.__new__(S.Workflow);workflow.export_dir=export;workflow.needs_state_write=False;workflow.shared=self.identity['shared']
        workflow.receipt={'verification_result':'PASS','deployment_result':'NO_CHANGES','purge_result':'SKIPPED'};workflow.receipt_path=self.parent/'state'
        stages=[]
        def fail(stage,args,timeout):
            stages.append(stage);raise S.SharedAssetsProductionError(stage,'stale bytes')
        with mock.patch.object(workflow,'_run',side_effect=fail):
            with self.assertRaises(S.SharedAssetsProductionError):workflow.execute()
        self.assertEqual(stages,['current-export'])

    def test_shared_purge_pass_retries_only_verification(self):
        export = self.parent / 'assets-resume'
        export.mkdir()
        manifest = b'fixture\n'
        (export / 'SHA256SUMS').write_bytes(manifest)
        state = pathlib.Path(str(export) + '.shared-assets-execution.json')
        origin = self.identity['shared']['shared_assets_public_origin']
        digest = hashlib.sha256(manifest).hexdigest()
        paths = ['css/site.css']
        chunks = S.CDN.shared_purge_chunks([origin + '/' + p for p in paths], digest)
        chunks[0]['result'] = 'PASS'
        state.write_text(json.dumps(dict(schema=S.CDN.SHARED_ASSETS_RECEIPT_V2,
            export_dir=str(export), manifest_sha256=digest, deployment_result='DEPLOYED',
            production_base_url=origin, changed_paths=paths, boundary_paths=S.CDN.SHARED_ASSETS_BOUNDARY_PATHS,
            purge_result='PASS', verification_result='PENDING', purge_chunks=chunks)))
        before = state.read_bytes()
        for _ in range(2):
            workflow = S.Workflow(export)
            stages = []
            def run(stage, command, timeout):
                stages.append(stage)
                if stage == 'verify':
                    raise S.SharedAssetsProductionError(stage, 'font CORS failure')
            with mock.patch.object(workflow, '_run', side_effect=run), self.assertRaises(S.SharedAssetsProductionError):
                workflow.execute()
            self.assertEqual(stages, ['current-export', 'verify'])
            self.assertEqual(state.read_bytes(), before)

    def test_shared_chunk_failure_retry_carries_successful_exact_urls(self):
        export=self.parent/'assets-chunks';export.mkdir();(export/'SHA256SUMS').write_text('fixture\n')
        paths=['css/chunk-%d.css'%i for i in range(C.SHARED_PURGE_BATCH_LIMIT+1)]
        receipt={'schema':C.SHARED_ASSETS_RECEIPT_V2,'export_dir':str(export),'manifest_sha256':hashlib.sha256((export/'SHA256SUMS').read_bytes()).hexdigest(),
                 'deployment_result':'DEPLOYED','production_base_url':self.identity['shared']['shared_assets_public_origin'],
                 'changed_paths':paths,'boundary_paths':C.SHARED_ASSETS_BOUNDARY_PATHS,'purge_result':'PENDING','verification_result':'PENDING'}
        state=pathlib.Path(str(export)+'.shared-assets-execution.json');state.write_text(json.dumps(receipt));calls=[]
        def remote(shared,config):
            calls.append(list(config['files']))
            if len(calls)==2:raise C.CDNError('definite failure')
        with mock.patch.object(C.subprocess,'run',return_value=subprocess.CompletedProcess([],0)),mock.patch.object(C,'_run_remote_config',side_effect=remote):
            with self.assertRaises(C.CDNError):C.shared_assets_coordinator('purge-shared-assets',state)
        partial=json.loads(state.read_text());self.assertEqual(partial['purge_result'],'PENDING');self.assertEqual([c['result'] for c in partial['purge_chunks']],['PASS','PENDING'])
        previous=list(calls[0]);calls.clear()
        with mock.patch.object(C.subprocess,'run',return_value=subprocess.CompletedProcess([],0)),mock.patch.object(C,'_run_remote_config',side_effect=lambda sh,cf:calls.append(list(cf['files']))):C.shared_assets_coordinator('purge-shared-assets',state)
        self.assertEqual(len(calls),1);self.assertNotEqual(calls[0],previous);self.assertEqual(json.loads(state.read_text())['purge_result'],'PASS')

    def test_locale_post_attempt_is_durable_and_unknown_cannot_replay(self):
        path=self.release();item=M.Orchestrator(path);item.receipt['stages']['deploy']={'result':'PASS','input_identity':item.info['input_identity']}
        item.receipt.update(ACTION='PURGE',MUTATION_STATUS='ATTEMPTED');item.write_receipt()
        fake_contract=type('Contract',(),{'load':staticmethod(lambda *a,**k:item.info),'prior_state':staticmethod(lambda *a,**k:{'input_identity':item.info['input_identity']})})
        real_factory=C.importlib.util.module_from_spec
        def factory(spec):return fake_contract if spec.name=='cdn_current_release_contract' else real_factory(spec)
        real_exec=C.importlib.machinery.SourceFileLoader.exec_module
        def execute(loader,module):
            if loader.name!='cdn_current_release_contract':return real_exec(loader,module)
        def remote(shared,config,before_request=None):
            before_request();self.assertTrue(pathlib.Path(str(item.receipt_path)+'.cdn-attempt').is_file())
            self.assertTrue(json.loads(item.receipt_path.read_text())['cdn_attempt_started'])
            raise C.MutationUncertain('lost response after POST')
        with mock.patch.object(C.importlib.util,'module_from_spec',side_effect=factory),mock.patch.object(C.importlib.machinery.SourceFileLoader,'exec_module',autospec=True,side_effect=execute),mock.patch.object(C,'_run_remote_config',side_effect=remote) as run:
            marker = pathlib.Path(str(item.receipt_path) + '.cdn-attempt')
            state = item.receipt_path.read_bytes()
            def connection_failed(*args, **kwargs):
                marker.write_text(item.info['input_identity'] + '\n')
                raise OSError('failed before this invocation acquired the marker')
            run.side_effect = connection_failed
            with self.assertRaises(OSError): C.coordinator('purge', item.locale, item.receipt_path)
            self.assertEqual(item.receipt_path.read_bytes(), state)
            self.assertEqual(marker.read_text(), item.info['input_identity'] + '\n')
            marker.unlink()
            run.reset_mock(side_effect=True)
            run.side_effect = remote
            with self.assertRaises(C.MutationUncertain):C.coordinator('purge',item.locale,item.receipt_path)
            with self.assertRaises(C.MutationUncertain):C.coordinator('purge',item.locale,item.receipt_path)
            self.assertEqual(run.call_count,1)

    def test_prior_state_rejects_other_locale_and_binds_current_target(self):
        import os,shlex
        releases=self.parent/'prior-releases';target=releases/'previous';(target/'bin').mkdir(parents=True);(target/'_content/site').mkdir(parents=True)
        current=self.parent/'prior-current';current.symlink_to(target)
        profile={**self.profiles[0],'current':str(current),'releases_root':str(releases),'deployment_lock':str(self.parent/'prior-lock')}
        info={'locale':profile['locale'],'origin':profile['production_public_url'].rstrip('/')}
        (target/'release.json').write_text(json.dumps({'schema_version':3,'locale':profile['locale']}));(target/'SHA256SUMS').write_text('fixture identity\n')
        artifact={'locale':profile['locale'],'origin':info['origin'],'identity':'content','shared_assets_identity':'assets'}
        source=target/'_content/site/release-content.json';source.write_text(json.dumps(artifact))
        (target/'bin/tour').write_text('#!/bin/bash\npython3 -c \'import json,sys;print(json.dumps({"content":json.load(open(sys.argv[1]))}))\' '+shlex.quote(str(source))+'\n');os.chmod(target/'bin/tour',0o755)
        real_run=subprocess.run
        def run(command,**kwargs):
            args=command[command.index('--')+1:]
            prefix='systemctl(){ if [[ $2 == -p || $1 == show ]]; then printf "MainPID=4242";else printf active;fi; }\nreadlink(){ if [[ ${*: -1} == /proc/4242/exe ]];then printf \'%s\' '+shlex.quote(str(target/'bin/tour'))+';else command readlink "$@";fi; }\n'
            return real_run(['bash','-s','--',*args],input=prefix+kwargs['input'],capture_output=True,text=True,check=False)
        with mock.patch.object(C.subprocess,'run',side_effect=run):
            # M.CONTRACT.prior_state is mocked by setUp; use the independent
            # current adapter rather than weakening that unit fixture.
            contract=load('prior_target_contract','release_contract.py')
            state=contract.prior_state(profile,info);self.assertEqual(state['pointer'],str(target))
            artifact['locale']='different';source.write_text(json.dumps(artifact))
            with self.assertRaises(contract.ContractError):contract.prior_state(profile,info)


class AtomicAssetsRegression(unittest.TestCase):
    def test_public_workers_require_each_exact_entry_and_reap_failures(self):
        with tempfile.TemporaryDirectory() as directory:
            root = pathlib.Path(directory)
            manifest = root / 'SHA256SUMS'
            requested = root / 'requested'
            scratch = root / 'scratch'
            scratch.mkdir()
            expected = [f'css/{i}.css' for i in range(9)]
            digest = hashlib.sha256(b'public body').hexdigest()
            manifest.write_text(''.join(f'{digest}  {name}\n' for name in expected))
            source = r"""
set -euo pipefail
source "$1"
export TMPDIR=$5
SHARED_ASSETS_PUBLIC_BASE_URL=https://assets.example
requests=$3
bad_path=$4
shared_assets_public_http_request() {
    printf '%s\n' "${1#https://assets.example/}" >>"$requests"
    SHARED_ASSETS_LAST_CURL_EXIT=0
    SHARED_ASSETS_LAST_HTTP_STATUS=200
    printf 'Content-Type: text/css\r\n' >"$3"
    if [[ $1 == */"$bad_path" ]]; then
        printf 'corrupted' >"$2"
    else
        printf 'public body' >"$2"
    fi
}
shared_assets_verify_public_assets "$2"
"""
            def run(bad_path=''):
                requested.write_text('')
                return subprocess.run(['bash', '-c', source, 'fixture',
                    str(ROOT/'scripts/shared-assets-public-verification.sh'),
                    str(manifest), str(requested), bad_path, str(scratch)], capture_output=True, text=True)
            result = run()
            self.assertEqual(result.returncode, 0, result.stdout+result.stderr)
            self.assertCountEqual(requested.read_text().splitlines(), expected)
            self.assertIn('(9/9 files)', result.stdout)
            self.assertEqual(list(scratch.iterdir()), [])
            failed = run(expected[0])
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn('public asset SHA-256 mismatch', failed.stderr)
            self.assertNotIn('PASS', failed.stdout)
            self.assertIn(expected[7], requested.read_text().splitlines())
            self.assertEqual(list(scratch.iterdir()), [])
            with manifest.open('a') as duplicate:
                duplicate.write(f'{digest}  {expected[0]}\n')
            self.assertNotEqual(run().returncode, 0)
            self.assertEqual(requested.read_text(), '')

    def run_fixture(self,fail=False):
        import grp,os,pwd,shutil
        with tempfile.TemporaryDirectory() as directory:
            www=pathlib.Path(directory);origin=www/'assets-go-dev.shuijingwanwq.com';staging=www/'.assets-go-dev.staging-fixture';backup=www/'assets-go-dev.shuijingwanwq.com.bak.fixture';lock=www/'.assets-go-dev.deploy.lock'
            def tree(p,data):
                p.mkdir();(p/'css').mkdir();(p/'css/site.css').write_text(data);(p/'SHA256SUMS').write_text(hashlib.sha256(data.encode()).hexdigest()+'  css/site.css\n')
            tree(origin,'old');tree(staging,'new');shutil.copytree(origin,backup);lock.mkdir()
            source=(ROOT/'scripts/deploy-shared-assets.sh').read_text().split("<<'REMOTE_UPDATE'\n",1)[1].split('\nREMOTE_UPDATE',1)[0]
            if fail:
                # Fault only after the atomic swap: the first validation fails,
                # while restoration must validate the complete original tree.
                source=source.replace("printf '[deploy-shared-assets:remote] production mutation starting\\n'", "saved_normalizer=$(declare -f normalize_and_validate);eval \"${saved_normalizer/normalize_and_validate/real_normalizer}\"\nnormalized_once=0\nnormalize_and_validate(){ if (( ! normalized_once )); then normalized_once=1;return 1;fi;real_normalizer \"$@\"; }\nprintf '[deploy-shared-assets:remote] production mutation starting\\n'")
            result=subprocess.run(['bash','-s','--',str(www),str(origin),str(lock),str(staging),str(backup),pwd.getpwuid(os.getuid()).pw_name,grp.getgrgid(os.getgid()).gr_name,'755','644'],input=source,text=True,capture_output=True,check=False)
            self.assertEqual(result.returncode,20 if fail else 0,result.stdout+result.stderr)
            self.assertEqual((origin/'css/site.css').read_text(),'old' if fail else 'new');self.assertEqual((backup/'css/site.css').read_text(),'old')
            self.assertFalse(lock.exists());self.assertFalse(staging.exists())
    def test_assets_apply_switches_complete_tree(self):self.run_fixture()
    def test_assets_failed_apply_restores_whole_predecessor(self):self.run_fixture(True)
    def test_public_font_cors_and_non_html_content_are_required(self):
        import shlex
        with tempfile.TemporaryDirectory() as directory:
            root=pathlib.Path(directory);asset=root/'font';asset.write_bytes(b'font-bytes');manifest=root/'SHA256SUMS';manifest.write_text(hashlib.sha256(b'font-bytes').hexdigest()+'  fonts/current.woff2\n')
            for headers,expected in [('Content-Type: font/woff2\r\nAccess-Control-Allow-Origin: *\r\n',0),('Content-Type: font/woff2\r\n',1),('Content-Type: text/html\r\nAccess-Control-Allow-Origin: *\r\n',1)]:
                shell='source '+shlex.quote(str(ROOT/'scripts/shared-assets-public-verification.sh'))+'\nSHARED_ASSETS_PUBLIC_BASE_URL=https://assets.example\nshared_assets_public_http_request(){ cp '+shlex.quote(str(asset))+' "$2";printf \'%s\' '+shlex.quote(headers)+' > "$3";SHARED_ASSETS_LAST_CURL_EXIT=0;SHARED_ASSETS_LAST_HTTP_STATUS=200; }\nshared_assets_verify_public_assets '+shlex.quote(str(manifest))+'\n'
                result=subprocess.run(['bash','-c',shell],capture_output=True,text=True,check=False)
                self.assertEqual(result.returncode,expected,result.stdout+result.stderr)

    def test_cache_checkpoint_carries_only_exact_completed_cache_stage(self):
        with tempfile.TemporaryDirectory() as directory:
            export = pathlib.Path(directory) / 'assets'
            export.mkdir()
            font = b'fixture-font'
            (export / 'font').write_bytes(font)
            manifest = hashlib.sha256(font).hexdigest() + '  fonts/a.woff\n'
            (export / 'SHA256SUMS').write_text(manifest)
            state = pathlib.Path(str(export) + '.shared-assets-execution.json')
            checkpoint = pathlib.Path(str(state) + '.cache-pass')
            origin = 'https://assets-go-dev.shuijingwanwq.com'
            receipt = dict(schema=S.CDN.SHARED_ASSETS_RECEIPT_V2, export_dir=str(export),
                manifest_sha256=hashlib.sha256(manifest.encode()).hexdigest(), deployment_result='DEPLOYED',
                production_base_url=origin, changed_paths=['fonts/a.woff','css/a.css'],
                boundary_paths=S.CDN.SHARED_ASSETS_BOUNDARY_PATHS, purge_result='PASS', verification_result='PENDING')
            state.write_text(json.dumps(receipt))
            source = r"""
source "$1"
go() { :; }
shared_assets_setup_network_ssh() { :; }
shared_assets_cleanup_network_ssh() { :; }
shared_assets_public_http_request() {
    SHARED_ASSETS_LAST_CURL_EXIT=0
    SHARED_ASSETS_LAST_HTTP_STATUS=200
    if [[ $2 == /dev/null && $1 == */tour/* ]]; then
        SHARED_ASSETS_LAST_HTTP_STATUS=404
    elif [[ $2 == /dev/null ]]; then
        printf 'cache request\n'
        count=$(( ${count:-0} + 1 ))
        status=MISS
        if (( count % 2 == 0 )); then status=HIT; fi
        if [[ $CORS == partial && $1 == */css/a.css ]]; then status=HIT; fi
        printf 'CF-Cache-Status: %s\r\n' "$status" >"$3"
    else
        printf 'public request\n'
        cp -- "$FONTPATH" "$2"
        printf 'Content-Type: font/woff\r\n' >"$3"
        if [[ $CORS == yes ]]; then printf 'Access-Control-Allow-Origin: *\r\n' >>"$3"; fi
    fi
}
FONTPATH=$3 CORS=$4
main "$2"
"""
            def run(cors):
                return subprocess.run(['bash','-c',source,'fixture',
                    str(ROOT/'scripts/verify-shared-assets-production.sh'),str(state),str(export/'font'),cors],
                    text=True,capture_output=True)
            self.assertNotEqual(run('partial').returncode, 0)
            self.assertFalse(checkpoint.exists())
            failed = run('no')
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn('font CORS policy missing', failed.stderr)
            self.assertEqual(failed.stdout.count('cache request'), 4)
            self.assertTrue(checkpoint.is_file())
            still_failed = run('no')
            self.assertNotEqual(still_failed.returncode, 0)
            self.assertNotIn('cache request', still_failed.stdout)
            self.assertIn('font CORS policy missing', still_failed.stderr)
            continued = run('yes')
            self.assertEqual(continued.returncode, 0, continued.stderr)
            self.assertIn('CACHE VERIFICATION CARRIED', continued.stdout)
            self.assertNotIn('cache request', continued.stdout)
            self.assertIn('public request', continued.stdout)
            saved = checkpoint.read_bytes()
            checkpoint.write_bytes(saved[:-2])
            self.assertIn('checkpoint does not match', run('yes').stderr)
            checkpoint.write_bytes(saved)
            receipt['changed_paths'].reverse()
            state.write_text(json.dumps(receipt))
            self.assertIn('checkpoint does not match', run('yes').stderr)
            receipt['manifest_sha256'] = '0' * 64
            state.write_text(json.dumps(receipt))
            self.assertIn('manifest identity does not match', run('yes').stderr)

class LocaleRecoveryRegression(unittest.TestCase):
    def base_guard(self, root, change):
        system = root / 'system'
        system.mkdir(mode=0o755)
        unit = system / 'fixture.service'
        template = (ROOT / 'scripts/analytics-consent.html').read_text()
        cmp = '<script src="https://fundingchoicesmessages.google.com/i/pub-123"></script>'
        html = template.replace('REPLACE_GA4_ID', 'G-TEST').replace(
            '<!-- Replace with the complete official independent Funding Choices tag. -->', cmp)
        if change == 'legacy':
            html = html.replace('const gaID', 'const baiduID = "old"; const gaID')
        base = str(root / 'go-tour.env')
        pathlib.Path(base).write_text('TOUR_ANALYTICS=' + json.dumps(html).replace(r'\n', '\n') + '\n')
        pathlib.Path(base).chmod(0o600)
        unit.write_text('[Service]\nEnvironmentFile=' + base + '\n')
        unit.chmod(0o644)
        if change in ('dropin', 'type'):
            folder = system / ('service.d' if change == 'type' else 'fixture.service.d')
            folder.mkdir(mode=0o755)
            (folder / 'zz-env.conf').write_text('[Service]\nEnvironmentFile=/other.env\n')
        profile = dict(systemd_service=unit.name, production_state='live', environment_file=base,
                       deployment_lock=str(root / '.deploy.lock'))
        req = dict(profile=profile, services={unit.name: base}, overlay='/etc/go-tour/analytics-site-v2-ga4.env',
                   template=template, ads=False,
                   assets_lock=str(root / '.assets-go-dev.deploy.lock'))
        reload = 'yes' if change == 'reload' else 'no'
        manager = ('Id=fixture.service\nFragmentPath=' + str(unit) + '\nLoadState=loaded\n'
                   'DropInPaths=\nNeedDaemonReload=' + reload +
                   '\nEnvironmentFiles=' + base + ' (ignore_errors=no)\n')
        if change == 'peer':
            peer = system / 'peer.service'
            peer.write_text('[Service]\nEnvironmentFile=/other.env\n')
            peer.chmod(0o644)
            req['services'][peer.name] = base
            manager += '\n' + manager.replace(unit.name, peer.name)
        # Run the actual origin gate inside REMOTE_ACTIVATE with an isolated
        # filesystem and a manager that still has only the base file loaded.
        return (ROOT / 'scripts/analytics_origin.py').read_text() + f"""
FS_ROOT = Path({str(root)!r})
SYSTEM = FS_ROOT / 'system'
ROOT = (os.getuid(), os.getgid())
command = lambda cmd: {manager.encode()!r}
service = lambda req: inventory(req)[0]['fixture.service']
process = lambda profile, row: ({{ANALYTICS: {html.encode()!r}}}, None)
deployment({req!r}, *sys.argv[1:])
"""

    def fixture(self,mismatch=False,base_case=None,config=False,after=None):
        import os
        with tempfile.TemporaryDirectory() as directory:
            root=pathlib.Path(directory);releases=root/'releases';releases.mkdir();old=releases/'old';staging=releases/'.new.staging-fixture';final=releases/'new';current=root/'current';lock=root/'.deploy.lock';assets=root/'assets-go-dev.shuijingwanwq.com'
            assets.mkdir();(assets/'file').write_text('asset');(assets/'SHA256SUMS').write_text(hashlib.sha256(b'asset').hexdigest()+'  file\n');shared_sha=hashlib.sha256((assets/'SHA256SUMS').read_bytes()).hexdigest()
            expected_assets='a'*64;expected_input='b'*64
            def tree(path,new):
                (path/'bin').mkdir(parents=True);body=json.dumps({'input_identity':expected_input if new else 'old-input','content':{'shared_assets_identity':'wrong' if mismatch and not new else expected_assets,'canonical_routes':['/tour/list']}})
                (path/'bin/tour').write_text("#!/bin/bash\npython3 - \"$0\" <<'PY_PROOF'\nimport hashlib,json,pathlib,sys\na=json.loads("+repr(body)+")\n"+("" if new else "a['input_identity']=hashlib.sha256((pathlib.Path(sys.argv[1]).parent.parent/'SHA256SUMS').read_bytes()).hexdigest()\n")+"print(json.dumps(a))\nPY_PROOF\n");os.chmod(path/'bin/tour',0o755)
                (path/'coverage').write_text('current complete Site routes' if new else 'previous complete Site routes')
                files=['bin/tour','coverage'];(path/'SHA256SUMS').write_text(''.join(hashlib.sha256((path/p).read_bytes()).hexdigest()+'  '+p+'\n' for p in files))
            tree(old,False);tree(staging,True);old_sha=hashlib.sha256((old/'SHA256SUMS').read_bytes()).hexdigest()
            current.symlink_to(old);lock.mkdir()
            source=(ROOT/'scripts/deploy-production.sh').read_text().split("<<'REMOTE_ACTIVATE'\n",1)[1].split('\nREMOTE_ACTIVATE',1)[0]
            link_before = current.lstat()
            prior_bytes = {p: p.read_bytes() for p in old.rglob('*') if p.is_file()}
            prior_inodes = {p: p.stat().st_ino for p in prior_bytes}
            import base64, zlib
            source=source.replace('9</etc/systemd/system', '9<'+str(root))
            gate=self.base_guard(root, base_case) if base_case else 'print("BASE_ONLY")'
            if config:gate='print("PENDING-fixture")'
            if after:
                gate='print("PENDING-fixture" if sys.argv[1] == "before" else '+repr(after)+')'
            guard=base64.b64encode(zlib.compress(gate.encode())).decode()
            # Fixture-only shell functions ensure no real service or HTTP call.
            prefix='''systemctl(){ if [[ $1 == restart ]]; then [[ $(readlink -f "$4/current") == "$4/releases/old" ]]; else printf active; fi; }
curl(){ printf 200; }
journalctl(){ :; }
sleep(){ :; }
'''.replace('$4/current',str(current)).replace('$4/releases/old',str(old))
            if after:
                prefix+='systemctl(){ printf active; }\n'
            calls = root / 'systemctl.calls'
            if base_case:
                prefix += f'''systemctl(){{ echo "$1" >>"{calls}"; printf active; }}\n'''
            result=subprocess.run(['bash','-s','--',str(releases),str(current),str(lock),'fixture.service','http://127.0.0.1:3999/tour/list','3','0','EXISTING',str(old),str(staging),str(final),'fixture',expected_assets,expected_input,old_sha,str(assets),shared_sha,guard],input=prefix+source,text=True,capture_output=True,check=False)
            if after:
                drift=after!='fixture'
                self.assertEqual(result.returncode,21 if drift else 0,result.stdout+result.stderr)
                self.assertEqual(current.resolve(),final)
                self.assertEqual(lock.exists(),drift)
                self.assertEqual((root/'.assets-go-dev.deploy.lock').exists(),drift)
                self.assertEqual('MUTATION_STATUS=KNOWN' in result.stdout,not drift)
                return
            if base_case == 'clean':
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('MUTATION_STATUS=KNOWN', result.stdout)
                self.assertEqual(current.resolve(), final)
                self.assertEqual(calls.read_text().splitlines()[:2], ['daemon-reload', 'restart'])
                self.assertFalse(lock.exists() or (root/'.assets-go-dev.deploy.lock').exists())
                return
            if base_case:
                reason = {'reload': 'UNRELATED_RELOAD', 'dropin': 'DROPIN_ORDER',
                          'legacy': 'BASE_TEMPLATE', 'peer': 'UNIT_ORDER', 'type': 'TYPE_DROPIN'}[base_case]
                self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
                self.assertIn('analytics guard: ' + reason, result.stderr)
                self.assertIn('RESULT=FAILED_BEFORE_CURRENT_SWITCH',result.stdout)
                self.assertNotIn('MUTATION_STATUS=', result.stdout)
                self.assertEqual(current.resolve(),old)
                self.assertEqual(current.lstat().st_ino, link_before.st_ino)
                self.assertEqual({p: p.read_bytes() for p in old.rglob('*') if p.is_file()}, prior_bytes)
                self.assertEqual({p: p.stat().st_ino for p in prior_bytes}, prior_inodes)
                self.assertFalse(calls.exists() or staging.exists())
                self.assertFalse(lock.exists() or (root/'.assets-go-dev.deploy.lock').exists() or final.exists())
                return
            self.assertEqual(result.returncode,21 if mismatch else 20,result.stdout+result.stderr)
            if config:self.assertIn("MUTATION_STATUS=UNKNOWN",result.stdout)
            self.assertEqual(current.resolve(),final if mismatch else old)
            self.assertEqual(lock.exists(),mismatch);self.assertEqual((root/'.assets-go-dev.deploy.lock').exists(),mismatch)
            self.assertTrue((old/'coverage').is_file());self.assertTrue(final.is_dir())
    def test_rollback_cannot_confirm_config_restoration(self):self.fixture(config=True)
    def test_pending_activation_requires_exact_post_restart_configuration(self):
        self.fixture(after='fixture')
        self.fixture(after='changed')
    def test_base_only_maintenance(self):self.fixture(base_case='clean')
    def test_pending_change_stops_before_switch(self):
        for change in ('reload', 'dropin', 'legacy', 'peer', 'type'):
            with self.subTest(change=change):
                self.fixture(base_case=change)
    def test_locale_rollback_restores_whole_same_assets_predecessor(self):self.fixture()
    def test_different_assets_predecessor_stops_with_unknown_evidence(self):self.fixture(True)
    def test_first_recovery_never_removes_unhealthy_current_or_rolls_back_binary(self):
        source=(ROOT/'scripts/recover-first-production-health-failure.sh').read_text()
        self.assertIn('bin/tour" -verify-bundle',source);self.assertIn('/proc/$pid/exe',source);self.assertIn('consumer-token',source)
        self.assertNotIn('mv -T -- "$current"',source);self.assertNotIn('systemctl restart',source)

class HTTPRegression(unittest.TestCase):
    def test_remote_curl_uses_python36_subprocess_contract(self):
        def run(argv, *, stdout, stderr, universal_newlines, check):
            self.assertEqual((stdout, stderr), (subprocess.PIPE, subprocess.PIPE))
            self.assertTrue(universal_newlines)
            pathlib.Path(argv[argv.index('-D')+1]).write_bytes(b'HTTP/1.1 200 OK\r\nCF-Cache-Status: HIT\r\n')
            pathlib.Path(argv[argv.index('-o')+1]).write_bytes(b'payload')
            return subprocess.CompletedProcess(argv, 0, '200', '')
        with mock.patch.object(H.subprocess, 'run', side_effect=run):
            self.assertEqual(H.curl_request('https://locale.example/'),
                             (200, b'payload', {'cf-cache-status':'HIT'}))

    def test_http2_stream_retry_is_a_fresh_get_with_one_budget(self):
        error = 'curl: (92) HTTP/2 stream 0 was not closed cleanly: INTERNAL_ERROR (err 2)\n'
        url = 'https://locale.example/image.png'
        for status, code, message, attempts, succeeds in (
                ('200', 92, error, 2, True), ('000', 92, 'HTTP/2 stream 1 was not closed cleanly: REFUSED_STREAM', 5, True),
                ('200', 92, error, 5, False), ('404', 92, error, 1, False),
                ('200', 92, error.replace('INTERNAL_ERROR', 'INADEQUATE_SECURITY'), 1, False),
                ('000', 60, 'certificate error', 1, False), ('200', 23, 'write failed', 1, False)):
            with self.subTest(status=status, code=code, message=message, succeeds=succeeds):
                calls = []

                def run(argv, **kwargs):
                    calls.append(argv)
                    self.assertEqual(argv[:2], ['curl', '-q'])
                    self.assertEqual(argv[-1], url)
                    self.assertNotIn('--http1.1', argv)
                    self.assertIn('--resolve', argv)
                    head, body = (pathlib.Path(argv[argv.index(flag)+1]) for flag in ('-D', '-o'))
                    self.assertFalse(head.exists() or body.exists())
                    if succeeds and len(calls) == attempts:
                        head.write_bytes(b'Content-Type: image/png\r\nCache-Control: public, max-age=60\r\n')
                        body.write_bytes(b'complete')
                        return subprocess.CompletedProcess(argv, 0, '200', '')
                    head.write_bytes(b'X-Partial: true\r\n')
                    body.write_bytes(b'partial')
                    return subprocess.CompletedProcess(argv, code, status, message)

                with mock.patch.object(H.subprocess, 'run', side_effect=run), mock.patch.object(H.time, 'sleep') as sleep:
                    if succeeds:
                        self.assertEqual(H.curl_request(url, origin_ip='127.0.0.1'),
                                         (200, b'complete', {'content-type':'image/png','cache-control':'public, max-age=60'}))
                    else:
                        with self.assertRaisesRegex(H.HTTPError, 'curl_exit=%d HTTP=%d attempts=%d' % (code, int(status), attempts)):
                            H.curl_request(url, origin_ip='127.0.0.1')
                    self.assertEqual(len(calls), attempts)
                    self.assertEqual(sleep.call_args_list, [mock.call(i) for i in range(1, attempts)])

    def setUp(self):
        self.m={'input_identity':'a','content_identity':'b','coverage_identity':'c','shared_assets_identity':'d','locale':'zz-ZZ',
                'origin':'https://locale.example','routes':['/','/doc/security/','/learn/','/tour/list','/translation/'],
                'families':['/','/doc/security/**','/learn/**','/tour/**','/translation/'],
                'asset_policy':'shared-cloudflare','asset_origin':'https://assets.example',
                'shared_assets':{'css/site.css':hashlib.sha256(b'css').hexdigest()},'page_main_sha256':{}}
        self.pages={route:('<html lang="zz-ZZ"><head><link rel="canonical" href="'+self.m['origin']+route+'"><link rel="stylesheet" href="https://assets.example/css/site.css"></head><body><main>local '+route+'</main></body></html>').encode() for route in self.m['routes']}
        self.m['page_main_sha256']={r:H.main_digest(H.page(body)) for r,body in self.pages.items() if not r.startswith('/tour/')}
        self.sitemap=('<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'+''.join('<url><loc>'+self.m['origin']+r+'</loc></url>' for r in self.m['routes'])+'</urlset>').encode()
    def request(self,url,headers=None,origin_ip=None):
        path=H.urllib.parse.urlsplit(url).path
        if path=='/site-release.json':return 200,json.dumps({'identity':'b','input_identity':'a','coverage_identity':'c','shared_assets_identity':'d'}).encode(),{}
        if path=='/sitemap.xml':return 200,self.sitemap,{}
        if path=='/robots.txt':return 200,b'Sitemap: https://locale.example/sitemap.xml',{}
        if path in self.pages:return 200,self.pages[path],{'cf-cache-status':'HIT'}
        return 404,b'missing',{}
    def test_origin_public_and_direct_share_exact_coverage_and_404(self):
        for kwargs in ({'base':'http://127.0.0.1:3999'},{'cache_header':'cf-cache-status'},{'origin_ip':'127.0.0.1'}):
            self.assertEqual(H.verify(self.m,request=self.request,**kwargs)['result'],'PASS')

    def test_same_origin_checks_sealed_bytes_mime_cache_and_self_csp(self):
        self.m.update(asset_policy='same-origin', asset_origin=self.m['origin'])
        self.pages = {r: body.replace(b'https://assets.example/css/site.css', b'/css/site.css')
                      for r, body in self.pages.items()}
        asset = [b'css', {'content-type': 'text/css; charset=utf-8', 'cache-control': 'public, max-age=3600'}]
        csp = ["default-src 'none'; script-src-elem 'self'; style-src 'self'; img-src 'self'; font-src 'self'"]
        def request(url, **kwargs):
            path = H.urllib.parse.urlsplit(url).path
            if path == '/css/site.css':
                return 200, *asset
            status, body, headers = self.request(url, **kwargs)
            return status, body, {**headers, 'content-security-policy': csp[0]}
        for kwargs in ({'base':'http://127.0.0.1:3999'}, {'cache_header':'cf-cache-status'}):
            self.assertEqual(H.verify(self.m, request=request, **kwargs)['result'], 'PASS')
        valid = asset.copy()
        for body, headers in ((b'stale', valid[1]), (b'css', {**valid[1], 'content-type':'text/html'}),
                              (b'css', {**valid[1], 'cache-control':'private, max-age=0'})):
            asset[:] = [body, headers]
            with self.assertRaises(H.HTTPError):
                H.verify(self.m, request=request)
        asset[:] = valid
        self.pages['/'] = self.pages['/'].replace(b'href="/css/site.css"', b'href="https://assets.example/css/site.css"')
        with self.assertRaisesRegex(H.HTTPError, 'wrong shared asset hostname'):
            H.verify(self.m, request=request)
        self.pages['/'] = self.pages['/'].replace(b'https://assets.example/css/site.css', b'/css/site.css')
        csp[0] = "default-src 'self'; style-src-elem 'none'"
        with self.assertRaisesRegex(H.HTTPError, 'CSP blocks'):
            H.verify(self.m, request=request)

    def test_translation_status_projection_preserves_sealed_main_digest(self):
        route = '/translation/'
        stable = '<dt>Pages</dt><dd>103</dd>'
        development = H.PROJECT_STATUS_OPEN + stable + '<dt>Environment</dt><dd>Development</dd></dl>'
        published = H.PROJECT_STATUS_OPEN + stable + '<dt>Published</dt><dd>2026-12-12 15:25:16</dd></dl>'
        panels = {'development':development, 'published':published}
        page = self.pages[route]
        sealed = page.replace(b'</main>', development.encode() + b'</main>')
        actual = page.replace(b'</main>', published.encode() + b'</main>')
        self.m['page_main_sha256'][route] = H.main_digest(H.page(sealed))
        self.m['translation_status_panels'] = panels
        self.pages[route] = actual
        self.assertEqual(H.verify(self.m,request=self.request)['result'], 'PASS')
        for bad in (sealed, page, actual.replace(b'15:25:16', b'15:25:17'),
                    actual.replace(b'<dd>103</dd>', b'<dd>104</dd>'),
                    actual.replace(b'local /translation/', b'altered reviewed text'),
                    actual.replace(b'</main>', published.encode()+b'</main>'),
                    page + b'<!--' + published.encode() + b'-->'):
            self.pages[route] = bad
            with self.assertRaises(H.HTTPError):
                H.verify(self.m,request=self.request)

    def test_translation_status_panels_use_sealed_upstream(self):
        with tempfile.TemporaryDirectory() as directory:
            content = pathlib.Path(directory)
            metadata_path = content / 'tour' / 'site-metadata.json'
            metadata_path.parent.mkdir()
            metadata = {'locale': 'zh-CN', 'published_at': '2026-12-23T11:02:00Z',
                        'pages': 103, 'articles': 7}
            sources = (
                ('db076098077c07d3cef1b85a2cf56ff52777f587', '2026-09-10T14:36:53Z', '2026-09-10 22:36:53'),
                ('fda1870763c2d1c14862ea4943971afb20251f11', '2026-12-17T02:38:56Z', '2026-12-17 10:38:56'),
            )
            for commit, utc, local in sources:
                with self.subTest(commit=commit):
                    metadata.update(upstream_commit=commit, upstream_commit_time=utc)
                    metadata_path.write_text(json.dumps(metadata))
                    panels = H.project_status_panels('zh-CN', content)
                    for panel in panels.values():
                        self.assertIn('/commit/' + commit + '"', panel)
                        self.assertIn(local, panel)
                    self.assertIn('开发环境', panels['development'])
                    self.assertIn('2026-12-23 19:02:00', panels['published'])
            for bad in ({'upstream_commit_time': sources[0][1]},
                        {'upstream_commit': 'f' * 40}, {'locale': 'fr-FR'}):
                metadata_path.write_text(json.dumps(dict(metadata, **bad)))
                with self.assertRaises(H.HTTPError):
                    H.project_status_panels('zh-CN', content)

    def test_false_404_stale_sitemap_wrong_renderer_and_assets_fail_closed(self):
        original=self.sitemap;self.sitemap=b'<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"/>'
        with self.assertRaises(H.HTTPError):H.verify(self.m,request=self.request)
        self.sitemap=original
        for replacement in (b'<html lang="zz-ZZ"><main>stale</main></html>',self.pages['/'].replace(b'https://assets.example',b'https://go.dev')):
            previous=self.pages['/'];self.pages['/']=replacement
            with self.assertRaises(H.HTTPError):H.verify(self.m,request=self.request)
            self.pages['/']=previous
        def false404(url,**kw):
            status,body,headers=self.request(url,**kw);return (200,b'Tour SPA',{}) if status==404 else (status,body,headers)
        with self.assertRaises(H.HTTPError):H.verify(self.m,request=false404)


def closure_check():
    baseline=json.loads((ROOT/'docs/RELEASE_EXECUTABLE_INVENTORY.json').read_text())
    report=json.loads((ROOT/'docs/SITE_V2_RELEASE_PATH_REMEDIATION.json').read_text())
    delta=json.loads((ROOT/'docs/RELEASE_EXECUTABLE_INVENTORY_DELTA.json').read_text())
    assert report['RESULT']=='PASS' and len(report['BLOCKERS'])==report['BLOCKER_COUNT']==12
    assert baseline['COUNT']==len(baseline['ENTRIES']) and delta['BASELINE_SHA256']==hashlib.sha256((ROOT/'docs/RELEASE_EXECUTABLE_INVENTORY.json').read_bytes()).hexdigest()
    assert [b['BLOCKER_ID'] for b in report['BLOCKERS']]==['G%02d'%i for i in range(1,13)]
    for b in report['BLOCKERS']:assert b['STATUS']=='PASS' and b['TARGETED_TEST'] and b['CLOSURE_EVIDENCE']
    for path,digest in delta['SOURCE_SHA256'].items():
        assert hashlib.sha256((ROOT/path).read_bytes()).hexdigest()==digest,path
    allowed={entry['ENTRYPOINT'] for entry in baseline['ENTRIES']}
    for update in delta['UPDATES']:assert update['ENTRYPOINT'] in allowed
    effective={entry['ENTRYPOINT']:dict(entry) for entry in baseline['ENTRIES']}
    for update in delta['UPDATES']:effective[update['ENTRYPOINT']].update(update)
    for added in delta['ADDITIONS']:
        assert added['ENTRYPOINT'] not in effective;effective[added['ENTRYPOINT']]=added
    for entry in effective.values():
        assert entry['STATUS'] in ('ACTIVE','LEGACY','DIAGNOSTIC_ONLY','TEST_ONLY','RETIRED')
        if entry['STATUS']=='RETIRED':assert not entry['CALLERS'] and not entry['CALLEES']
        for target in entry['CALLEES']:
            assert target in effective,(entry['ENTRYPOINT'],target)
            assert entry['ENTRYPOINT'] in effective[target]['CALLERS']
        for caller in entry['CALLERS']:
            if caller.startswith('doc:'):continue
            assert caller in effective and entry['ENTRYPOINT'] in effective[caller]['CALLEES']
    assert not [e['ENTRYPOINT'] for e in effective.values() if e['CLASSIFICATION']=='LEGACY_REFERENCED']
    assert all(row['RESULT']=='PASS' for row in report['MODES'])
    assert all(value=='PASS' for value in report['CONTRACT_RESULTS'].values())
    assert delta['FORMAL_ARTIFACT_MUTATION']=='none'
    for path,digest in delta['FORMAL_SOURCE_SHA256'].items():assert hashlib.sha256((ROOT/path).read_bytes()).hexdigest()==digest,path
    print('RELEASE PATH DELTA CHECK: PASS (baseline consumed; no inventory discovery)')

if __name__=='__main__':
    if sys.argv[1:]==['--check']:closure_check()
    else:unittest.main()
