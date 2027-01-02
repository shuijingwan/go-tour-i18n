package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func runStageFixture(t *testing.T, root string, c *i18n.Catalog, pkg, stage string, args ...string) (lifecycleStageResult, error) {
	t.Helper()
	var output bytes.Buffer
	err := lifecycleStageCommand(root, c, stage, pkg, append([]string{"--locale", "zh-CN"}, args...), &output)
	var r lifecycleStageResult
	if e := json.Unmarshal(output.Bytes(), &r); e != nil {
		t.Fatal(e, output.String())
	}
	return r, err
}

// Change one value without accidentally testing duplicate flag rejection.
func replaceStageFlag(t *testing.T, args []string, key, value string) []string {
	t.Helper()
	out := append([]string(nil), args...)
	for i, arg := range out {
		if arg == key && i+1 < len(out) {
			out[i+1] = value
			return out
		}
	}
	t.Fatalf("missing stage fixture flag %s", key)
	return nil
}

func mustStage(t *testing.T, root string, c *i18n.Catalog, pkg, stage, stop string, args ...string) lifecycleStageResult {
	t.Helper()
	r, err := runStageFixture(t, root, c, pkg, stage, args...)
	if err != nil || r.Result != "PASS" || r.Stop != stop {
		t.Fatalf("%s: %+v %v", stage, r, err)
	}
	return r
}

type stageMachineFailureAdapter struct{ *authorizationDiagnosisAdapter }

func (a *stageMachineFailureAdapter) Validate(b []byte, g *i18n.Glossary) error {
	if bytes.Contains(b, []byte("ENGINEERING_FIXTURE_INVALID")) {
		return fmt.Errorf("engineering fixture current machine validation failure")
	}
	return a.authorizationDiagnosisAdapter.Validate(b, g)
}

func TestStageRereviewTwoSuccessors(t *testing.T) {
	root, c, previous := authorizationDiagnosisFixture(t, 2)
	adapter := &stageMachineFailureAdapter{c.Adapted[0].Adapter.(*authorizationDiagnosisAdapter)}
	c.Adapted[0].Adapter = adapter
	c.TranslationPackages[0].Units[0].Adapter = adapter
	pkg := c.TranslationPackages[0].ID
	output := t.TempDir()
	const rootID = "engineering-stage-root"
	review := filepath.Join(output, "root.zip")
	bad, err := runStageFixture(t, root, c, pkg, "review-prepare", "--snapshot-id", rootID, "--full-rereview", "--previous-snapshot-id", previous, "--reviewer-output", review)
	if err == nil || bad.Mutation != "none" {
		t.Fatal("unauthorized Snapshot mutation", bad, err)
	}
	mustStage(t, root, c, pkg, "review-prepare", "independent_reviewer", "--apply", "--snapshot-id", rootID, "--full-rereview", "--previous-snapshot-id", previous, "--reviewer-output", review)
	record := func(snapshot, prior, review string, full bool, rating string, want string) {
		b, err := os.ReadFile(review)
		if err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(b, 512, 128<<20)
		if err != nil {
			t.Fatal(err)
		}
		var ctx i18n.QualityCheckReviewerContext
		if err = json.Unmarshal(files["quality-check.json"], &ctx); err != nil {
			t.Fatal(err)
		}
		if full && ctx.Scope.CarryForwardCount != 0 {
			t.Fatal("history carried into rereview")
		}
		var js []i18n.QualityCheckJudgment
		for i, u := range ctx.Units {
			j := i18n.QualityCheckJudgment{UnitID: u.UnitID, Rating: "A"}
			if i == 0 && rating != "A" {
				j.Rating = rating
				j.Finding = "ENGINEERING FIXTURE finding"
			}
			js = append(js, j)
		}
		if len(js) == 0 {
			t.Fatal("empty fixture review")
		}
		judgments := filepath.Join(output, snapshot+".json")
		draft := filepath.Join(output, snapshot+".md")
		evidence := "fixtures/" + snapshot + ".md"
		data, _ := json.Marshal(js)
		if err := os.WriteFile(judgments, data, 0644); err != nil {
			t.Fatal(err)
		}
		text := []byte("# ENGINEERING FIXTURE judgment\n")
		if err := os.WriteFile(draft, text, 0644); err != nil {
			t.Fatal(err)
		}
		args := []string{"--apply", "--snapshot-id", snapshot, "--reviewer-bundle", review, "--bundle-sha256", hashCommandBytes(b), "--reviewer-session", "engineering-fixture", "--judgments-file", judgments, "--evidence-draft", draft, "--evidence", evidence, "--evidence-sha256", hashCommandBytes(text)}
		if full {
			args = append(args, "--full-rereview")
		} else {
			args = append(args, "--previous-snapshot-id", prior)
		}
		if snapshot == "engineering-stage-s1" && rating == "C" {
			want = "language_generation"
			args = append(args, "--revision-output", filepath.Join(output, "engineering-stage-s2-generation.zip"), "--revision-unit-kind", "page", "--revision-id", js[0].UnitID, "--revision-batch-id", "codex-zh-CN-012")
		}
		if snapshot == rootID {
			badArgs := replaceStageFlag(t, args, "--bundle-sha256", "wrong-sha")
			if bad, err := runStageFixture(t, root, c, pkg, "review-record", badArgs...); err == nil || bad.Mutation != "none" {
				t.Fatal("wrong Reviewer Bundle identity admitted", bad, err)
			}
			outside := append([]i18n.QualityCheckJudgment(nil), js...)
			outside[0].UnitID = "outside/reviewer-scope"
			outsideData, _ := json.Marshal(outside)
			if err := os.WriteFile(judgments, outsideData, 0644); err != nil {
				t.Fatal(err)
			}
			if bad, err := runStageFixture(t, root, c, pkg, "review-record", args...); err == nil || bad.Mutation != "none" {
				t.Fatal("wrong exact set published Reviewer evidence", bad, err)
			}
			if _, err := os.Lstat(filepath.Join(root, evidence)); !os.IsNotExist(err) {
				t.Fatal("unexpected Reviewer evidence", err)
			}
			incomplete, _ := json.Marshal(js[:len(js)-1])
			if err := os.WriteFile(judgments, incomplete, 0644); err != nil {
				t.Fatal(err)
			}
			if bad, err := runStageFixture(t, root, c, pkg, "review-record", args...); err == nil || bad.Mutation != "none" {
				t.Fatal("incomplete Reviewer judgments admitted", bad, err)
			}
			if err := os.WriteFile(judgments, data, 0644); err != nil {
				t.Fatal(err)
			}
		}
		mustStage(t, root, c, pkg, "review-record", want, args...)
		if snapshot == rootID {
			results := "data/quality-check-snapshots/zh-CN/" + snapshot + "/quality-check-results.json"
			before := courseContextRead(t, root, results)
			replay := []string{}
			for i := 0; i < len(args); i++ {
				if args[i] == "--evidence-draft" {
					i++
					continue
				}
				replay = append(replay, args[i])
			}
			bad, err := runStageFixture(t, root, c, pkg, "review-record", replay...)
			if err == nil || bad.Mutation != "none" || !bytes.Equal(before, courseContextRead(t, root, results)) {
				t.Fatal("duplicate judgment mutated immutable lineage", bad, err)
			}
		}
	}
	record(rootID, "", review, true, "B", "revision_required")
	if r, err := runStageFixture(t, root, c, pkg, "finalize", "--apply", "--snapshot-id", rootID); err == nil || r.Result == "PASS" {
		t.Fatal("non-A finalization passed", r, err)
	}
	id := c.TranslationPackages[0].Units[0].Unit.ID
	previous = rootID
	for i := 1; i <= 2; i++ {
		snapshot := fmt.Sprintf("engineering-stage-s%d", i)
		generation := filepath.Join(output, snapshot+"-generation.zip")
		batch := fmt.Sprintf("codex-zh-CN-%03d", 10+i)
		if i == 1 {
			mustStage(t, root, c, pkg, "generation-prepare", "language_generation", "--apply", "--mode", "export", "--batch-id", batch, "--unit-kind", "page", "--previous-snapshot-id", previous, "--id", id, "--output", generation)
		}
		b, err := os.ReadFile(generation)
		if err != nil {
			t.Fatal(err)
		}
		m, err := i18n.InspectTranslationUnitGenerationBundle(b)
		if err != nil {
			t.Fatal(err)
		}
		files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		out := filepath.Base(m.ExpectedOutputs[0].BundlePath)
		raw := files["formal/protected-candidates/"+out]
		if len(raw) == 0 {
			t.Fatal("fixture baseline missing")
		}
		if err = os.WriteFile(filepath.Join(dir, out), raw, 0644); err != nil {
			t.Fatal(err)
		}
		review = filepath.Join(output, snapshot+".zip")
		args := []string{"--apply", "--bundle", generation, "--bundle-sha256", hashCommandBytes(b), "--batch-id", batch, "--unit-kind", "page", "--attempt", "1", "--input-dir", dir, "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel, "--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--reviewer-output", review}
		// Scope failure is checked before any import.
		wrong := replaceStageFlag(t, args, "--batch-id", "codex-zh-CN-999")
		if r, err := runStageFixture(t, root, c, pkg, "generation-land", wrong...); err == nil || !strings.Contains(err.Error(), "Generation Bundle exact stage scope mismatch") || r.Mutation != "none" {
			t.Fatal("wrong batch must reach the scope gate", r, err)
		}
		duplicate := append(append([]string{}, args...), "--batch-id", "codex-zh-CN-999")
		if r, err := runStageFixture(t, root, c, pkg, "generation-land", duplicate...); err == nil || !strings.Contains(err.Error(), "duplicate --batch-id") || r.Mutation != "none" {
			t.Fatal("duplicate batch must fail at parsing", r, err)
		}
		if i == 1 {
			// Rejected local outputs and malformed Result ZIPs never enter
			// the installer. Report them as read-only failures.
			unexpected := filepath.Join(dir, "extra")
			if err := os.WriteFile(unexpected, []byte("wrong set"), 0644); err != nil {
				t.Fatal(err)
			}
			if r, err := runStageFixture(t, root, c, pkg, "generation-land", args...); err == nil || r.Mutation != "none" || r.FailedStep != "generation_import" {
				t.Error("invalid directory must fail before publication", r, err)
			}
			zipArgs := append([]string{}, args[:11]...)
			zipArgs = append(zipArgs, "--result", unexpected)
			if r, err := runStageFixture(t, root, c, pkg, "generation-land", zipArgs...); err == nil || r.Mutation != "none" || r.FailedStep != "generation_import" {
				t.Error("invalid result must fail before publication", r, err)
			}
			if err := os.Remove(unexpected); err != nil {
				t.Fatal(err)
			}
			// Import valid transport bytes whose machine restoration is invalid.
			if err := os.WriteFile(filepath.Join(dir, out), []byte("ENGINEERING_FIXTURE_INVALID\n"), 0644); err != nil {
				t.Fatal(err)
			}
			partial, err := runStageFixture(t, root, c, pkg, "generation-land", args...)
			if err == nil || partial.Result != "PARTIAL" || partial.Stop != "machine_failures" || partial.Mutation != "known" {
				t.Fatal("machine failure not preserved", partial, err)
			}
			retryZip := filepath.Join(output, "retry.zip")
			mustStage(t, root, c, pkg, "generation-prepare", "language_generation", "--mode", "retry", "--batch-id", batch, "--unit-kind", "page", "--attempt", "2", "--target", "ordinary:"+id, "--output", retryZip)
			retryBytes, err := os.ReadFile(retryZip)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, out), raw, 0644); err != nil {
				t.Fatal(err)
			}
			selected, err := i18n.SelectCurrentValidationReopenPackage(c, pkg)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := i18n.ImportRetryHandoffOutputDirectory(root, selected, retryBytes, "codex", i18n.FormalCodexExtraHighModel, dir); err != nil {
				t.Fatal(err)
			}
			mustStage(t, root, c, pkg, "generation-land", "independent_reviewer", "--apply", "--retry-handoff", retryZip, "--bundle-sha256", hashCommandBytes(retryBytes), "--batch-id", batch, "--unit-kind", "page", "--attempt", "2", "--process-only", "--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--reviewer-output", review)
		} else {
			mustStage(t, root, c, pkg, "generation-land", "independent_reviewer", args...)
		}
		rating, want := "C", "revision_required"
		if i == 2 {
			rating, want = "A", "ready_for_finalization"
		}
		record(snapshot, previous, review, false, rating, want)
		if i == 2 {
			finalized := mustStage(t, root, c, pkg, "finalize", "current_authorization_ready", "--apply", "--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--current-authorization")
			if len(finalized.Artifacts) != 2 || finalized.Mutation != "known" {
				t.Fatal(finalized)
			}
			resumed := mustStage(t, root, c, pkg, "finalize", "current_authorization_ready", "--apply", "--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--existing-finalization-sha256", finalized.Artifacts[0].SHA256, "--current-authorization")
			if resumed.Mutation != "none" || !reflect.DeepEqual(finalized.Artifacts, resumed.Artifacts) {
				t.Fatal("existing Finalization/current checkpoint was replayed", resumed)
			}
		}
		previous = snapshot
	}

	// The last accepted revision now supplies language history, not a
	// request for another replacement. Repeat after a delta-free acceptance.
	for i := 1; i <= 2; i++ {
		snapshot := fmt.Sprintf("engineering-glossary-s%d", i)
		glossary := "locales/zh-CN/glossary.yaml"
		g := courseContextRead(t, root, glossary)
		if i == 1 {
			g = append(g, "preferred:\n"...)
		}
		courseContextWrite(t, root, glossary, append(g, fmt.Sprintf("  message number %d: 消息%d\n", i, i)...))
		bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := i18n.RecordUnifiedGlossaryReview(root, bundle, snapshot, "synthetic-reviewer", "synthetic-generator", "passed", nil); err != nil {
			t.Fatal(err)
		}
		review := filepath.Join(output, snapshot+".zip")
		args := []string{"--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--reviewer-output", review}
		mustStage(t, root, c, pkg, "review-prepare", "independent_reviewer", append(args, "--apply")...)
		var s i18n.QualityCheckSnapshotManifest
		if err := json.Unmarshal(courseContextRead(t, root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json"), &s); err != nil {
			t.Fatal(err)
		}
		if s.CurrentRevision != nil || s.CurrentReattestation == nil || s.CurrentReattestation.Historical.Finalization.SnapshotID != previous || s.CurrentReattestation.Affected != 1 || s.CurrentReattestation.Compatible != 1 || s.CurrentReattestation.Units[i-1].Classification != "affected" {
			t.Fatal("expected exact affected-only assessment from", previous)
		}
		args[5] = filepath.Join(output, snapshot+"-existing.zip")
		r := mustStage(t, root, c, pkg, "review-prepare", "independent_reviewer", append(args, "--existing-snapshot")...)
		if r.Mutation != "none" || !bytes.Equal(courseContextRead(t, output, snapshot+".zip"), courseContextRead(t, output, snapshot+"-existing.zip")) {
			t.Fatal("existing review changed")
		}
		record(snapshot, previous, review, false, "A", "ready_for_finalization")
		mustStage(t, root, c, pkg, "finalize", "current_authorization_ready", "--apply", "--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--current-authorization")
		previous = snapshot
	}
}

func TestStageRetryHandoffCLIContract(t *testing.T) {
	root, c, _ := authorizationDiagnosisFixture(t, 1)
	pkg := c.TranslationPackages[0].ID
	output := t.TempDir()
	handoff := filepath.Join(output, "handoff.zip")
	data := []byte("invalid engineering Handoff")
	if err := os.WriteFile(handoff, data, 0600); err != nil {
		t.Fatal(err)
	}
	base := []string{"--apply", "--retry-handoff", handoff, "--bundle-sha256", hashCommandBytes(data), "--batch-id", "codex-zh-CN-001", "--unit-kind", "page", "--attempt", "2", "--input-dir", output, "--provider", "codex", "--model", "gpt-6.2-sol-high"}
	for _, tc := range []struct {
		name    string
		args    []string
		message string
	}{
		{"wrong ZIP", base, "open transport bundle"},
		{"duplicate input mode", append(append([]string{}, base...), "--bundle", handoff), "excludes --bundle and --result"},
		{"without authorization", base[1:], "--apply required"},
		{"initial attempt", replaceStageFlag(t, base, "--attempt", "1"), "requires explicit package and retry attempt"},
		{"duplicate attempt", append(append([]string{}, base...), "--attempt", "1"), "duplicate --attempt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := runStageFixture(t, root, c, pkg, "generation-land", tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.message) || r.Mutation != "none" || r.Result != "FAILED" {
				t.Fatal(r, err)
			}
		})
	}
}

func TestStageStrictScopeAndDispatch(t *testing.T) {
	root, c, previous := authorizationDiagnosisFixture(t, 1)
	for _, tc := range []struct {
		stage string
		args  []string
	}{
		{"canonical-prepare", []string{"--snapshot-id", previous}},
		{"review-record", []string{"--apply", "--snapshot-id", previous}},
		{"generation-land", []string{"--apply", "--batch-id", "bad", "--unit-kind", "page", "--attempt", "1", "--process-only"}},
		{"finalize", []string{"--apply", "--snapshot-id", previous, "--promotion-preflight"}},
		{"glossary-record", []string{"--apply", "--review-id", "wrong-scope", "--reviewer", "reviewer", "--generation-session", "generation", "--decision", "passed"}},
		{"integrated-surface-record", []string{"--apply", "--input", "missing", "--input-sha256", "bad"}},
	} {
		if r, err := runStageFixture(t, root, c, c.TranslationPackages[0].ID, tc.stage, tc.args...); err == nil || r.Result == "PASS" || r.Mutation != "none" {
			t.Fatal(tc.stage, r, err)
		}
	}
	pkg, args, err := parseTranslationContentPackageArgs([]string{"stage", "review-prepare", "--content-package", "diagnostic-fixture", "--locale", "zh-CN"})
	if err != nil || pkg != "diagnostic-fixture" || len(args) != 4 {
		t.Fatal(pkg, args, err)
	}
	review := sitecontent.IntegratedSurfaceReceipt{
		Schema: sitecontent.IntegratedSurfaceSchema, ReviewID: "engineering-unsafe-evidence", Reviewer: "engineering-fixture",
		Scope:    sitecontent.IntegratedSurfaceScope{Locale: "zh-CN"},
		Evidence: sitecontent.Reference{Path: "data/locale-language/zh-CN/surface/engineering-unsafe-evidence.md"},
	}
	b, err := json.Marshal(review)
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "review.json")
	if err := os.WriteFile(input, b, 0644); err != nil {
		t.Fatal(err)
	}
	bad, err := runStageFixture(t, root, c, "", "integrated-surface-record", "--apply", "--input", input, "--input-sha256", hashCommandBytes(b))
	if err == nil || !strings.Contains(err.Error(), "outside Surface receipt directories") || bad.Mutation != "none" || bad.Result != "FAILED" {
		t.Fatal("receipt namespace evidence admitted", bad, err)
	}
	if _, err := os.Lstat(filepath.Join(root, review.Evidence.Path)); !os.IsNotExist(err) {
		t.Fatal("invalid evidence publication occurred", err)
	}
}

func TestStageStructuredLandContract(t *testing.T) {
	root := t.TempDir()
	c := &i18n.Catalog{}
	bundle := filepath.Join(root, "structured.zip")
	input := filepath.Join(root, "structured.json")
	if err := os.WriteFile(bundle, []byte("invalid bundle"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	flags := []string{"--bundle", bundle, "--bundle-sha256", hashCommandBytes([]byte("invalid bundle")), "--input", input, "--provider", "codex", "--model", i18n.FormalGenerationModel, "--session", "engineering-successor", "--generated-at", "2026-12-20T09:49:13Z"}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"missing apply", flags},
		{"missing provenance", append([]string{"--apply"}, flags[:len(flags)-2]...)},
		{"unsupported flag", append(append([]string{"--apply"}, flags...), "--skip-currentness")},
		{"invalid transport", append([]string{"--apply"}, flags...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := runStageFixture(t, root, c, "", "structured-land", tc.args...)
			if err == nil || r.Result != "FAILED" || r.Mutation != "none" || len(r.Artifacts) != 0 || len(r.Completed) != 0 {
				t.Fatal(r, err)
			}
		})
	}
}

func TestStageOtherLocaleInitialAndNoWork(t *testing.T) {
	root, c, _ := authorizationDiagnosisFixture(t, 2)
	// A current package without composition metadata must cross a legacy
	// working set in the default stage, including its existing-batch replay.
	for i := range c.TranslationPackages[0].Units {
		c.TranslationPackages[0].Units[i].WorkingSetLimit = 1
		c.Adapted[i].WorkingSetLimit = 1
	}
	const locale = "en-GB"
	pkg := c.TranslationPackages[0].ID
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	// The locale-wide stage validates the shared source corpus independently
	// of this small synthetic Generation package.
	foundation, native := generationRunSourceFixture(t)
	for _, dir := range []string{"data", "_content"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join(foundation, dir))); err != nil {
			t.Fatal(err)
		}
	}
	const ui = "internal/tour/ui/en.json"
	courseContextWrite(t, root, ui, courseContextRead(t, repo, ui))
	entries := make([]map[string]string, 0, len(native.Pages))
	for _, page := range native.Pages {
		entries = append(entries, map[string]string{"page_id": page.ID, "description": "Read the complete Go example and accompanying explanation in this fixture lesson, " + page.ID + "."})
	}
	seo, err := i18n.AssembleCourseSourceDescriptions(native, i18n.CourseSourceDescriptionAssemblyOptions{
		Provider: "chatgpt", Model: i18n.FormalChatGPTGenerationModel, GeneratedAt: "2026-09-17T00:00:00Z",
		Descriptions: courseContextJSON(t, map[string]any{"pages": entries}),
	})
	if err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, "data/course-seo/source-descriptions.json", seo)
	global, err := sitecontent.LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"learn-docs-v1", "site-v2-shell"} {
		_, sources, err := sitecontent.CurrentPackageDocuments(root, global, id)
		if err != nil {
			t.Fatal(err)
		}
		for path, body := range sources {
			courseContextWrite(t, root, path, body)
		}
	}
	// Replace the diagnostic-only corpus before bootstrapping the scope above.
	if err := os.Remove(filepath.Join(root, i18n.GlossaryCorpusPath)); err != nil {
		t.Fatal(err)
	}
	corpus, err := sitecontent.BuildUnifiedCorpus(root)
	if err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, i18n.GlossaryCorpusPath, courseContextJSON(t, corpus))
	courseContextWrite(t, root, "locales/"+locale+"/locale.json", courseContextRead(t, repo, "locales/"+locale+"/locale.json"))
	courseContextWrite(t, root, "locales/"+locale+"/glossary.yaml", []byte("locale: en-GB\nmandatory:\n  Go: Go\n"))
	if _, _, err := i18n.RecordGlossaryReview(root, locale, "engineering-fixture", "engineering-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	// Locale-wide Review uses the same stage dispatcher and actual receipt
	// writer before the registered package's initial Generation.
	var glossaryResult bytes.Buffer
	glossaryZIP := filepath.Join(t.TempDir(), "glossary.zip")
	if err := lifecycleStageCommand(root, c, "bundle-prepare", "", []string{"--locale", locale, "--task", "glossary-review", "--output", glossaryZIP}, &glossaryResult); err != nil {
		t.Fatal(err, glossaryResult.String())
	}
	b, err := os.ReadFile(glossaryZIP)
	if err != nil {
		t.Fatal(err)
	}
	input, err := i18n.CheckUnifiedGlossaryBundle(root, b)
	if err != nil || input.Role != "reviewer" || input.ProvenanceContract != "chatgpt:gpt-6.2-sol:effort=xhigh:independent-locale-session:findings-only/v1" {
		t.Fatal("stage Reviewer identity", input, err)
	}
	if err := checkGlossaryReviewerBundleCommand(root, nil, []string{"--locale", locale, "--bundle", glossaryZIP}); err != nil {
		t.Fatal("independent CURRENT", err)
	}
	if err := checkGlossaryReviewerBundleCommand(root, nil, []string{"--locale", "zh-CN", "--bundle", glossaryZIP}); err == nil {
		t.Fatal("wrong Reviewer locale admitted")
	}
	generationZIP := filepath.Join(t.TempDir(), "glossary-generation.zip")
	var generationResult bytes.Buffer
	if err := lifecycleStageCommand(root, nil, "bundle-prepare", "", []string{"--locale", locale, "--task", "glossary-generation", "--output", generationZIP}, &generationResult); err != nil {
		t.Fatal(err, generationResult.String())
	}
	if err := checkGlossaryReviewerBundleCommand(root, nil, []string{"--locale", locale, "--bundle", generationZIP}); err == nil {
		t.Fatal("Generation Bundle admitted as Reviewer")
	}
	glossaryResult.Reset()
	recordArgs := []string{"--locale", locale, "--reviewer-bundle", glossaryZIP, "--bundle-sha256", hashCommandBytes(b), "--review-id", "engineering-fixture", "--reviewer", "engineering-reviewer", "--generation-session", "engineering-generator", "--decision", "passed"}
	for _, bad := range []struct{ flag, value string }{{"--bundle-sha256", strings.Repeat("0", 64)}, {"--reviewer", "engineering-generator"}} {
		args := append([]string(nil), recordArgs...)
		for i := range args {
			if args[i] == bad.flag {
				args[i+1] = bad.value
			}
		}
		var out bytes.Buffer
		if err := lifecycleStageCommand(root, nil, "glossary-record", "", args, &out); err == nil || strings.Contains(err.Error(), "--apply required") {
			t.Fatal("invalid glossary input reached authorization gate", err)
		}
	}
	if err := lifecycleStageCommand(root, nil, "glossary-record", "", recordArgs, &glossaryResult); err == nil || !strings.Contains(err.Error(), "--apply required") {
		t.Fatal("readonly glossary gate", err, glossaryResult.String())
	}
	var gate lifecycleStageResult
	if err := json.Unmarshal(glossaryResult.Bytes(), &gate); err != nil || gate.Mutation != "none" || gate.FailedStep != "glossary_apply_authorization" || gate.Facts["reviewer_bundle_current"] != true {
		t.Fatal("readonly glossary qualification", err, gate)
	}
	if _, err := os.Lstat(filepath.Join(root, i18n.UnifiedGlossaryReviewPath(locale, "engineering-fixture"))); !os.IsNotExist(err) {
		t.Fatal("readonly glossary stage wrote receipt", err)
	}
	glossaryResult.Reset()
	if err := lifecycleStageCommand(root, nil, "glossary-record", "", append(recordArgs, "--apply"), &glossaryResult); err != nil {
		t.Fatal(err, glossaryResult.String())
	}
	var glossaryStage lifecycleStageResult
	if err := json.Unmarshal(glossaryResult.Bytes(), &glossaryStage); err != nil || glossaryStage.Stop != "glossary_ready" || glossaryStage.Result != "PASS" {
		t.Fatal(err, glossaryStage)
	}
	var review i18n.UnifiedGlossaryReview
	if err := json.Unmarshal(courseContextRead(t, root, i18n.UnifiedGlossaryReviewPath(locale, "engineering-fixture")), &review); err != nil || review.InputSHA != input.Identity || review.BundleSHA != hashCommandBytes(b) {
		t.Fatal("stage did not bind Reviewer contract", review, err)
	}
	run := func(stage string, args ...string) (lifecycleStageResult, error) {
		var buf bytes.Buffer
		err := lifecycleStageCommand(root, c, stage, pkg, append([]string{"--locale", locale}, args...), &buf)
		var r lifecycleStageResult
		if e := json.Unmarshal(buf.Bytes(), &r); e != nil {
			t.Fatal(e, buf.String())
		}
		return r, err
	}
	dir := t.TempDir()
	bundle := filepath.Join(dir, "initial.zip")
	r, err := run("generation-prepare", "--apply", "--mode", "export", "--unit-kind", "page", "--output", bundle)
	if err != nil || r.Result != "PASS" || r.Stop != "language_generation" {
		t.Fatal(r, err)
	}
	data, err := os.ReadFile(bundle)
	if err != nil {
		t.Fatal(err)
	}
	m, err := i18n.InspectTranslationUnitGenerationBundle(data)
	if err != nil || m.Locale != locale || len(m.ExpectedOutputs) != 2 {
		t.Fatal(m, err)
	}
	again := filepath.Join(dir, "same.zip")
	r, err = run("generation-prepare", "--mode", "existing", "--unit-kind", "page", "--batch-id", m.BatchID, "--output", again)
	if err != nil || r.Result != "PASS" {
		t.Fatal(r, err)
	}
	if other, err := os.ReadFile(again); err != nil || !bytes.Equal(other, data) {
		t.Fatal("existing batch changed transport", err)
	}
	files, err := i18n.ReadTransportBundle(data, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, e := range m.ExpectedOutputs {
		name := filepath.Base(e.BundlePath)
		if err := os.WriteFile(filepath.Join(out, name), files["formal/inputs/"+name], 0644); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"--apply", "--bundle", bundle, "--bundle-sha256", hashCommandBytes(data), "--batch-id", m.BatchID, "--unit-kind", "page", "--attempt", "1", "--input-dir", out, "--provider", "codex", "--model", "gpt-6.2-sol-high"}
	if bad, err := runStageFixture(t, root, c, pkg, "generation-land", args...); err == nil || bad.Mutation != "none" {
		t.Fatal("wrong locale imported", bad, err)
	}
	r, err = run("generation-land", args...)
	if err != nil || r.Result != "PASS" || r.Stop != "batch_validated" {
		t.Fatal(r, err)
	}
	r, err = run("generation-prepare", "--apply", "--mode", "export", "--unit-kind", "page", "--output", filepath.Join(dir, "no-work.zip"))
	if err != nil || r.Result != "NO_WORK" || r.Stop != "no_new_batch" || r.Mutation != "none" {
		t.Fatal(r, err)
	}
}

func TestStageCanonicalPublicationAndResume(t *testing.T) {
	root, c, snapshot := authorizationDiagnosisFixture(t, 2)
	pkg := c.TranslationPackages[0].ID
	selected, err := i18n.SelectCurrentValidationReopenPackage(c, pkg)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := stageSnapshotPath("zh-CN", snapshot, "finalization.json")
	b := courseContextRead(t, root, p)
	var f i18n.QualityCheckFinalization
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, row := range f.Units {
		one := *selected
		one.TranslationScope = []string{row.UnitID}
		targets, err := i18n.CanonicalTranslationUnitTargetPaths(&one, "zh-CN")
		if err != nil || len(targets) != 1 {
			t.Fatal(targets, err)
		}
		for path := range targets {
			courseContextWrite(t, root, path, courseContextRead(t, root, row.Snapshot.CandidatePath))
		}
	}
	noWorkPath := filepath.Join(t.TempDir(), "no-review.zip")
	noWork, err := runStageFixture(t, root, c, pkg, "review-prepare", "--existing-snapshot", "--snapshot-id", snapshot, "--reviewer-output", noWorkPath)
	if err != nil || noWork.Result != "NO_WORK" || noWork.Stop != "ready_for_finalization" || noWork.Mutation != "none" {
		t.Fatal("complete scope incorrectly opened more review", noWork, err)
	}
	if _, err := os.Lstat(noWorkPath); !os.IsNotExist(err) {
		t.Fatal("no-work stage produced empty transport", err)
	}
	args := []string{"--snapshot-id", snapshot, "--finalization-sha256", hashCommandBytes(b)}
	w := mustStage(t, root, c, pkg, "canonical-prepare", "canonical_authorization_ready", append(append([]string{}, args...), "--apply")...)
	if w.Mutation != "known" || len(w.Artifacts) != 1 {
		t.Fatal(w)
	}
	path := w.Artifacts[0].Path
	before := authorizationDiagnosisInventory(t, root)
	resume := mustStage(t, root, c, pkg, "canonical-prepare", "canonical_authorization_ready", append(append([]string{}, args...), "--authorization", path)...)
	if resume.Mutation != "none" || len(resume.Artifacts) != 1 || resume.Artifacts[0] != w.Artifacts[0] {
		t.Fatal(resume)
	}
	repeated := mustStage(t, root, c, pkg, "canonical-prepare", "canonical_authorization_ready", append(append([]string{}, args...), "--apply")...)
	if repeated.Mutation != "none" || repeated.Artifacts[0] != w.Artifacts[0] {
		t.Fatal(repeated)
	}
	if !reflect.DeepEqual(before, authorizationDiagnosisInventory(t, root)) {
		t.Fatal("resume mutated immutable scope")
	}
	targets, err := i18n.CanonicalTranslationUnitTargetPaths(selected, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	for path := range targets {
		courseContextWrite(t, root, path, []byte("engineering fixture invalid canonical bytes\n"))
		break
	}
	rejected, err := runStageFixture(t, root, c, pkg, "canonical-prepare", append(append([]string{}, args...), "--apply")...)
	if err == nil || rejected.Result == "PASS" || rejected.Mutation != "none" {
		t.Fatal("invalid installed target accepted", rejected, err)
	}
}

func TestStageNativeTourSurfaceCatalogIdentity(t *testing.T) {
	_, catalog, _ := authorizationDiagnosisFixture(t, 1)
	native := stageNativeTourSurfaceCatalog(catalog)
	want := *catalog
	want.TranslationPackages, want.Adapted, want.TranslationScope = nil, nil, nil
	actual, err := json.Marshal(native)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := json.Marshal(&want)
	if err != nil || !bytes.Equal(actual, expected) || len(catalog.TranslationPackages) == 0 {
		t.Fatal("native Surface transport identity changed or registration was mutated", err)
	}
}

func TestStageReviewerEvidenceNewLocaleParent(t *testing.T) {
	root := t.TempDir()
	draft := filepath.Join(t.TempDir(), "draft.md")
	data := []byte("# Engineering fixture only\n")
	if err := os.WriteFile(draft, data, 0644); err != nil {
		t.Fatal(err)
	}
	path := "data/locale-language/en-GB/surface/engineering.md"
	r := &lifecycleStageResult{Mutation: "none"}
	if err := stageReviewerEvidence(root, r, path, draft, hashCommandBytes(data)); err != nil || r.Mutation != "known" || len(r.Artifacts) != 1 {
		t.Fatal("first evidence publication", r, err)
	}
	resume := &lifecycleStageResult{Mutation: "none"}
	if err := stageReviewerEvidence(root, resume, path, "", hashCommandBytes(data)); err != nil || resume.Mutation != "none" || resume.Artifacts[0] != r.Artifacts[0] {
		t.Fatal("exact evidence resume", resume, err)
	}
	if err := stageReviewerEvidence(root, resume, path, draft, hashCommandBytes(data)); err == nil {
		t.Fatal("overlapping evidence draft was accepted")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := stageReviewerEvidence(root, resume, "link/unsafe.md", draft, hashCommandBytes(data)); err == nil {
		t.Fatal("symlink evidence parent was accepted")
	}
}

func TestStageGlossaryRecordDispatchBeforeCatalog(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{
		{"stage", "glossary-record", "--locale", "zh-CN"},
		{"stage", "glossary-record", "--locale", "zh-CN", "--content-package", "site-v2-shell"},
	} {
		var output bytes.Buffer
		f, err := os.CreateTemp(t.TempDir(), "stage-stdout")
		if err != nil {
			t.Fatal(err)
		}
		original := os.Stdout
		os.Stdout = f
		err = run(args)
		os.Stdout = original
		if err == nil {
			t.Fatal("invalid glossary record accepted")
		}
		b, readErr := os.ReadFile(f.Name())
		f.Close()
		if readErr != nil {
			t.Fatal(readErr)
		}
		output.Write(b)
		var r lifecycleStageResult
		if err := json.Unmarshal(output.Bytes(), &r); err != nil || r.FailedStep == "catalog_or_arguments" || r.Mutation != "none" || r.Result != "FAILED" {
			t.Fatal("glossary stage did not dispatch independently", err, r)
		}
	}
}

func TestStageLocaleWideBundleDispatchBeforeCatalog(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, task := range []string{"glossary-generation", "glossary-review", "structured-initial", "structured-revision", "integrated-surface"} {
		t.Run(task, func(t *testing.T) {
			out := filepath.Join(root, task+".zip")
			args := []string{"stage", "bundle-prepare", "--locale", "zh-CN", "--task", task, "--output", out}
			if task == "structured-revision" {
				args = append(args, "--finding", "data/missing.json")
			}
			if task == "integrated-surface" {
				args = append(args, "--generation", "data/missing.json")
			}
			f, err := os.CreateTemp(t.TempDir(), "stdout")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			original := os.Stdout
			os.Stdout = f
			err = run(args)
			os.Stdout = original
			b, readErr := os.ReadFile(f.Name())
			var r lifecycleStageResult
			if readErr != nil || json.Unmarshal(b, &r) != nil || err == nil || r.Result != "FAILED" || r.Mutation != "none" || r.FailedStep == "catalog_or_arguments" {
				t.Fatal("task did not reach its own authority boundary", r, err, readErr)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatal("failed preparation published output", err)
			}
		})
	}
	// A locale-wide task must reject an explicit unrelated package before
	// loading any catalog or attempting transport publication.
	r, err := runStageFixture(t, root, nil, "site-v2-shell", "bundle-prepare", "--task", "structured-initial", "--output", filepath.Join(root, "wrong.zip"))
	if err == nil || r.Mutation != "none" || !strings.Contains(err.Error(), "complete locale scope") {
		t.Fatal("wrong package selector admitted", r, err)
	}
}

func TestStageOrdinaryReviewUsesLanguagePredecessor(t *testing.T) {
	f := makeNativeGenerationFixture(t, true)
	root, c, previous := f.f.root, f.f.catalog, f.f.snapshot
	b, err := os.ReadFile(f.output)
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name := filepath.Base(f.manifest.ExpectedOutputs[0].BundlePath)
	raw := bytes.ReplaceAll(files["formal/protected-candidates/"+name], []byte(" !!"), nil)
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.ImportGenerationOutputDirectory(root, c, b, "chatgpt", i18n.FormalChatGPTGenerationModel, dir); err != nil {
		t.Fatal(err)
	}
	if p, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: f.batch.BatchID}); err != nil || p.ValidationPassed != 1 {
		t.Fatal("revision process", p, err)
	}
	const snapshot = "ordinary-stage-successor"
	out := filepath.Join(t.TempDir(), "review.zip")
	args := []string{"--snapshot-id", snapshot, "--previous-snapshot-id", previous, "--reviewer-output", out}
	for _, id := range []string{snapshot, "missing", "../wrong"} {
		bad := append([]string{}, args...)
		bad[3] = id
		if r, err := runStageFixture(t, root, c, "tour-v1", "review-prepare", append(bad, "--apply")...); err == nil || r.Mutation != "none" {
			t.Fatal("invalid predecessor", id, r, err)
		}
	}
	r := mustStage(t, root, c, "tour-v1", "review-prepare", "independent_reviewer", append(args, "--apply")...)
	if r.Mutation != "known" {
		t.Fatal(r)
	}
	check := func(path string) {
		review, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m, err := i18n.VerifyCurrentQualityCheckReviewerBundle(root, c, review)
		if err != nil || m.UnitCount != 1 || m.PreviousSnapshotID != previous || m.StartIndex != 1 {
			t.Fatal("wrong incremental QC", m.UnitCount, m.PreviousSnapshotID, err)
		}
	}
	check(out)
	args[5] = filepath.Join(t.TempDir(), "existing.zip")
	existing := mustStage(t, root, c, "tour-v1", "review-prepare", "independent_reviewer", append(args, "--existing-snapshot")...)
	if existing.Mutation != "none" || len(existing.Artifacts) != 2 || len(r.Artifacts) != 2 || existing.Artifacts[1].SHA256 != r.Artifacts[1].SHA256 {
		t.Fatal(existing)
	}
	check(args[5])
}

func TestStageIntegratedSurfaceConflictBeforeDraft(t *testing.T) {
	root := t.TempDir()
	const locale = "zh-CN"
	jsonBytes := func(v any) []byte {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a := sitecontent.Reference{Path: "engineering/a.json", SHA256: hashCommandBytes([]byte("first"))}
	b := sitecontent.Reference{Path: "engineering/b.json", SHA256: hashCommandBytes([]byte("second"))}
	scope := sitecontent.IntegratedSurfaceScope{Schema: sitecontent.IntegratedSurfaceSchema, Locale: locale, Closures: []sitecontent.Reference{a, b}}
	scope.Identity = hashCommandBytes(jsonBytes(scope))
	prior := sitecontent.IntegratedSurfaceReceipt{Schema: sitecontent.IntegratedSurfaceSchema, Scope: scope, ReviewID: "engineering-first", Reviewer: "engineering-reviewer", Decision: "passed", Findings: []string{}, ExactFindings: []sitecontent.SurfaceFinding{}}
	prior.Identity = hashCommandBytes(jsonBytes(prior))
	write("data/locale-language/zh-CN/surface/engineering-first.json", jsonBytes(prior))
	// Partial overlap must be rejected before saving Markdown. This shell
	// transport deliberately has no authority to pass the later Bundle gate.
	review := prior
	review.Identity, review.ReviewID = "", "engineering-second"
	md := []byte("# Independent engineering fixture\n")
	review.Evidence = sitecontent.Reference{Path: "data/fixture/evidence.md", SHA256: hashCommandBytes(md)}
	for _, tc := range []struct {
		name    string
		closure sitecontent.Reference
		reason  string
	}{
		{"partial-overlap", b, "already has an Integrated Surface PASS"},
		{"invalid-transport", sitecontent.Reference{Path: "engineering/c.json", SHA256: hashCommandBytes([]byte("third"))}, "invalid Integrated Surface bundle identity/schema"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := review
			result.Scope.Closures = []sitecontent.Reference{tc.closure}
			result.Scope.Identity = ""
			result.Scope.Identity = hashCommandBytes(jsonBytes(result.Scope))
			result.Evidence.Path = "data/fixture/" + tc.name + ".md"
			data := jsonBytes(result)
			zip, err := i18n.WriteDeterministicTransportBundle(jsonBytes(sitecontent.IntegratedSurfaceReviewerBundle{Locale: locale, ScopeIdentity: result.Scope.Identity}), nil)
			if err != nil {
				t.Fatal(err)
			}
			r, err := runStageFixture(t, root, &i18n.Catalog{}, "", "integrated-surface-record", "--apply",
				"--input", write(tc.name+".json", data), "--input-sha256", hashCommandBytes(data),
				"--reviewer-bundle", write(tc.name+".zip", zip), "--bundle-sha256", hashCommandBytes(zip),
				"--evidence-draft", write("draft.md", md))
			if err == nil || !strings.Contains(err.Error(), tc.reason) || r.Mutation != "none" || r.Result != "FAILED" {
				t.Errorf("invalid record must precede mutation: result=%s mutation=%s err=%v", r.Result, r.Mutation, err)
			}
			if _, err := os.Lstat(filepath.Join(root, result.Evidence.Path)); !os.IsNotExist(err) {
				t.Fatal("draft landed before rejection", err)
			}
		})
	}
}

func TestSingleStageValues(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"review-record", []string{"--reviewer-session=first", "--reviewer-session", "second"}},
		{"tour-surface-record-a", []string{"--evidence-draft", "one.md", "--evidence-draft=two.md"}},
		{"integrated-surface-record", []string{"--apply=false", "--apply"}},
		{"structured-land", []string{"--provider=codex", "--provider", "chatgpt"}},
		{"seo-land", []string{"--schema-version", "1", "--schema-version=2"}},
		{"generation-land", []string{"--model", "first", "--model", "last"}},
		{"finalize", []string{"--locale=ja-JP"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := runStageFixture(t, root, &i18n.Catalog{}, "", tc.name, tc.args...)
			if err == nil || !strings.Contains(err.Error(), "duplicate") || r.Mutation != "none" || r.Result != "FAILED" || len(r.Completed) != 0 {
				t.Error("ambiguous stage arguments", err, r)
			}
		})
	}
	for _, err := range []error{
		qualityCheckRecordCommand(root, nil, []string{"--rating=B", "--rating", "A"}, &bytes.Buffer{}),
		qualityCheckRecordCommand(root, nil, []string{"--full-rereview", "--full-rereview=false"}, &bytes.Buffer{}),
		recordLocaleSurfaceReviewACommand(root, nil, []string{"--reviewer", "one", "--reviewer=two"}),
	} {
		if err == nil || !strings.Contains(err.Error(), "duplicate") {
			t.Error("ambiguous Reviewer argument", err)
		}
	}
}
