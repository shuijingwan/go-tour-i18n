package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Simulate an unavailable Generation authority after publication. The
// engineering fixture must resume the same export without another write.
func TestStagePartialGenerationResume(t *testing.T) {
	root, c := generationRunSourceFixture(t)
	const pkg, batch = "tour-v1", "codex-zh-CN-001"
	installCurrentValidationExportAuthority(t, currentValidationExportFixture{root: root, catalog: c, locale: "zh-CN", pkg: pkg})
	const path = "docs/CODEX_TRANSLATION.md"
	doc := courseContextRead(t, root, path)
	if err := os.Remove(filepath.Join(root, path)); err != nil {
		t.Fatal(err)
	}
	z := filepath.Join(t.TempDir(), "engineering.zip")
	args := []string{"--batch-id", batch, "--unit-kind", "page", "--output", z}
	r, err := runStageFixture(t, root, c, pkg, "generation-prepare", append(args, "--mode", "export", "--apply")...)
	if err == nil || r.Result != "PARTIAL" || r.Stop != "input_or_gate_failure" || r.Mutation != "known" ||
		!slices.Equal(r.Completed, []string{"export"}) || r.FailedStep != "generation_bundle_current" || len(r.Artifacts) != 1 {
		t.Fatal("lost publication boundary", r, err)
	}
	if _, err := os.Lstat(z); !os.IsNotExist(err) {
		t.Fatal("partial published a ZIP")
	}
	courseContextWrite(t, root, path, doc)
	before := authorizationDiagnosisInventory(t, root)
	r = mustStage(t, root, c, pkg, "generation-prepare", "language_generation", append(args, "--mode", "existing")...)
	if r.Mutation != "none" || !slices.Equal(r.Completed, []string{"generation_bundle_current", "generation_bundle"}) ||
		!maps.Equal(before, authorizationDiagnosisInventory(t, root)) {
		t.Fatal("existing changed the repository")
	}
}

// All substitutions and judgments below are synthetic engineering fixtures.
// Freeze the first independent review, not a synthetic all-A predecessor.
func TestTourGlossaryQCRevision(t *testing.T) {
	const locale, prior = "ja-JP", "qc-005"
	root, c := mixedTourFixture(t, "8483bcd49775f00b121fefc6a78b60dcfc4777ac",
		"data/learn-docs-pages.json", "data/content-package-memberships", "data/source-storage-compatibility",
		"data/unified-glossary-corpus-successors", "data/glossary-corpus-history",
		"data/quality-check-reopens/"+locale, "data/quality-check-review-evidence/"+locale)
	work := t.TempDir()
	start := time.Now()
	read := func(p string) []byte { return courseContextRead(t, root, p) }
	snapshot := "data/quality-check-snapshots/" + locale + "/" + prior + "/"
	original := map[string][]byte{}
	remember := func(p string) []byte { b := read(p); original[p] = b; return b }
	var reviewed i18n.QualityCheckSnapshotManifest
	var results i18n.QualityCheckResults
	if json.Unmarshal(remember(snapshot+"manifest.json"), &reviewed) != nil || json.Unmarshal(remember(snapshot+"quality-check-results.json"), &results) != nil || len(results.Results) != 122 {
		t.Fatal("review epoch")
	}
	var pages, examples []string
	findings := map[string]i18n.QualityCheckResult{}
	for _, j := range results.Results {
		if j.Rating == "A" {
			continue
		}
		findings[j.UnitID] = j
		if reviewed.Units[j.Index-1].UnitKind == i18n.UnitKindPage {
			pages = append(pages, j.UnitID)
		} else {
			examples = append(examples, j.UnitID)
		}
	}
	if len(pages) != 11 || len(examples) != 2 {
		t.Fatal(pages, examples)
	}
	runStage := func(name string, args ...string) (lifecycleStageResult, error) {
		t.Helper()
		var output bytes.Buffer
		err := lifecycleStageCommand(root, c, name, "tour-v1", append([]string{"--locale", locale}, args...), &output)
		var r lifecycleStageResult
		if json.Unmarshal(output.Bytes(), &r) != nil {
			t.Fatal(err, output.String())
		}
		return r, err
	}
	stage := func(name, stop string, args ...string) lifecycleStageResult {
		t.Helper()
		r, err := runStage(name, args...)
		if err != nil || r.Result != "PASS" || r.Stop != stop {
			t.Fatalf("%s %s %s: %v", name, r.FailedStep, r.Mutation, err)
		}
		t.Log(time.Since(start).Round(time.Millisecond), name, r.Stop, r.Mutation)
		return r
	}
	const first = "engineering-qc-successor"
	const second = "engineering-qc-next"
	const repeated = "concurrency/2"
	generate := func(batch, kind, prev string, ids []string) {
		t.Helper()
		z := filepath.Join(work, batch+".zip")
		args := []string{"--mode", "export", "--apply", "--generator", "codex", "--batch-id", batch, "--unit-kind", kind, "--previous-snapshot-id", prev, "--output", z}
		for _, id := range ids {
			args = append(args, "--id", id)
		}
		if r := stage("generation-prepare", "language_generation", args...); r.Mutation != "known" {
			t.Fatal("export mutation")
		}
		bundle := courseContextRead(t, work, filepath.Base(z))
		m, err := i18n.InspectTranslationUnitGenerationBundle(bundle)
		if err != nil || m.Attempt != 1 || m.TaskKind != "translation-unit-revision" || len(m.ExpectedOutputs) != len(ids) {
			t.Fatal("unexpected revision", err)
		}
		files, err := i18n.ReadTransportBundle(bundle, 8192, 128<<20)
		var manifest i18n.RetranslationBatchManifest
		base := "data/retranslation-runs/" + locale + "/" + batch + "/"
		if err != nil || json.Unmarshal(remember(base+"manifest.json"), &manifest) != nil || !bytes.Equal(files["formal/manifest.json"], original[base+"manifest.json"]) || !bytes.Equal(files["formal/glossary.yaml"], read("locales/"+locale+"/glossary.yaml")) {
			t.Fatal("changed batch", err)
		}
		dir := t.TempDir()
		for i, out := range m.ExpectedOutputs {
			u := manifest.Units[i]
			name := filepath.Base(out.BundlePath)
			b := files["formal/protected-candidates/"+name]
			old := files["formal/historical-protected-candidates/"+name]
			chain := files["formal/glossary-compatibility/"+name+".json"]
			if out.UnitID != ids[i] || u.UnitID != ids[i] || u.PreviousSnapshotID != prev || u.RevisionFeedbackSource != "quality_check" || len(b) == 0 || !bytes.Equal(remember(base+u.InputPath), files["formal/inputs/"+name]) {
				t.Fatal("wrong revision scope", u.UnitID)
			}
			if prev == prior {
				j := findings[u.UnitID]
				s := reviewed.Units[j.Index-1]
				var v i18n.RetranslationValidation
				if j.Rating != u.PreviousRating || j.Finding != u.PreviousFinding || json.Unmarshal(remember(s.ValidationPath), &v) != nil || v.Attempt != s.Attempt || !bytes.Equal(remember(s.CandidatePath), files["formal/candidates/"+name]) {
					t.Fatal("wrong QC predecessor", u.UnitID)
				}
				predecessor := "data/retranslation-runs/" + locale + "/" + s.SelectedBatchID + "/"
				raw := remember(predecessor + v.RawResponsePath)
				input := remember(predecessor + v.InputPath)
				n := map[string]int{"concurrency/2": 3, "concurrency/9": 1}[u.UnitID]
				if n > 0 {
					var refs []i18n.GlossaryArchiveReference
					if json.Unmarshal(chain, &refs) != nil || len(refs) != 1 || hashCommandBytes(remember(refs[0].Path)) != refs[0].SHA256 ||
						!bytes.Equal(old, raw) || bytes.Count(b, []byte("goroutines")) != n || bytes.Count(input, []byte("GTI18N_")) != u.ProtectedTokenCount+n || bytes.Count(b, []byte("GTI18N_")) != u.ProtectedTokenCount {
						t.Fatal("wrong keep release", u.UnitID)
					}
					b = bytes.ReplaceAll(b, []byte("goroutines"), []byte("goroutine"))
				} else {
					if old != nil || chain != nil || !bytes.Equal(b, raw) {
						t.Fatal("ordinary raw changed", u.UnitID)
					}
					switch u.UnitID {
					case "example:basics/numeric-constants.go":
						b = bytes.Replace(b, []byte("もう一度"), []byte("次に"), 1)
					case "example:methods/interfaces.go":
						b = bytes.Replace(b, []byte("ではありません）"), []byte("ではありません）。"), 1)
					default:
						b = bytes.Replace(b, []byte("。"), []byte("！"), 1)
					}
				}
			} else {
				if old != nil || chain != nil || u.PreviousRating != "B" || !bytes.Equal(b, read("data/retranslation-runs/"+locale+"/codex-ja-JP-020/raw-responses/"+name)) {
					t.Fatal("did not reuse current inverse")
				}
				b = bytes.Replace(b, []byte("。"), []byte("！"), 1)
			}
			if bytes.Equal(b, files["formal/protected-candidates/"+name]) {
				t.Fatal("unchanged engineering fixture", u.UnitID)
			}
			courseContextWrite(t, dir, name, append(bytes.TrimRight(b, "\n"), '\n'))
		}
		if prev == prior && kind == "page" {
			again := filepath.Join(work, "resumed.zip")
			r := stage("generation-prepare", "language_generation", "--mode", "existing", "--batch-id", batch, "--unit-kind", kind, "--output", again)
			if r.Mutation != "none" || !bytes.Equal(bundle, courseContextRead(t, work, "resumed.zip")) {
				t.Fatal("existing changed bundle")
			}
			if r, err := runStage("generation-prepare", replaceStageFlag(t, args, "--output", filepath.Join(work, "duplicate.zip"))...); err == nil || r.Result != "FAILED" || r.Stop != "input_or_gate_failure" || r.Mutation != "none" || len(r.Artifacts) != 0 {
				t.Fatal("duplicate export", err, r.Result)
			}
			if r, err := runStage("generation-prepare", "--mode", "existing", "--apply", "--batch-id", batch, "--unit-kind", kind, "--output", filepath.Join(work, "invalid.zip")); err == nil || r.Result != "FAILED" || r.Mutation != "none" {
				t.Fatal("existing accepted export authority", err)
			}
			z = again
		}
		land := []string{"--apply", "--bundle", z, "--bundle-sha256", hashCommandBytes(bundle), "--batch-id", batch, "--unit-kind", kind, "--attempt", "1", "--input-dir", dir, "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel}
		stop := "batch_validated"
		if kind == "example" || prev == first {
			// Only the last batch consumes the changed inventory. The earlier
			// Page batch needs no intermediate assessment to prepare Example.
			const oldGlossary = "42d1cc8edcf027dc3a97b7775db1fc74781289b7fc8548508d3937b186bd1af4"
			id := first
			if prev == first {
				id = second
			}
			land = append(land, "--assess-compatibility-from", oldGlossary, "--snapshot-id", id, "--previous-snapshot-id", prev, "--reviewer-output", filepath.Join(work, id+"page.zip"))
			stop = "independent_reviewer"
		}
		r := stage("generation-land", stop, land...)
		if stop == "independent_reviewer" {
			h := r.Facts["compatibility"].(map[string]any)
			if h["next"] != "consume" || !slices.Contains(r.Completed, "compatibility_current") || !slices.Contains(r.Completed, "snapshot") {
				t.Fatal("missing post-process current gate", r.Completed)
			}
		} else if r.Facts["compatibility"] != nil {
			t.Fatal("unauthorized compatibility operation")
		}
		var processed i18n.RetranslationProcessResult
		if r.Mutation != "known" || json.Unmarshal(read(base+"result.json"), &processed) != nil || processed.ValidationPassed != len(ids) {
			t.Fatal("incomplete processing", batch)
		}
		t.Log(batch, "validated", processed.ValidationPassed)
	}
	review := func(id, prev string, kind i18n.UnitKind, ids []string, carry int) {
		t.Helper()
		z := filepath.Join(work, id+string(kind)+".zip")
		b := courseContextRead(t, work, filepath.Base(z))
		files, err := i18n.ReadTransportBundle(b, 512, 128<<20)
		var ctx i18n.QualityCheckReviewerContext
		var s i18n.QualityCheckSnapshotManifest
		if err != nil || json.Unmarshal(files["quality-check.json"], &ctx) != nil || json.Unmarshal(files["formal/snapshot-manifest.json"], &s) != nil || s.UnitCount != 122 || s.PageCount != 103 || s.ExampleCount != 19 || ctx.PreviousSnapshotID != prev || ctx.Scope.CarryForwardCount != carry || len(ctx.Units) != len(ids) || ctx.WorkingSetKind != kind {
			t.Fatal("successor scope", err, len(ctx.Units), ctx.Scope.CarryForwardCount)
		}
		if s.CurrentRevision == nil || len(s.CurrentRevision.Delta) != 122-carry {
			t.Fatal("wrong machine delta")
		}
		var judgments []i18n.QualityCheckJudgment
		for i, u := range ctx.Units {
			row := s.Units[u.Index-1]
			if u.UnitID != ids[i] || row.UnitID != u.UnitID || u.CurrentTarget != string(read(row.CandidatePath)) || hashCommandBytes([]byte(u.CurrentTarget)) != row.CandidateSHA256 {
				t.Fatal("wrong selected candidate", u.UnitID)
			}
			j := i18n.QualityCheckJudgment{UnitID: u.UnitID, Rating: "A"}
			if id == first && u.UnitID == repeated {
				j.Rating, j.Finding = "B", "ENGINEERING FIXTURE: first sentence terminator."
			}
			judgments = append(judgments, j)
		}
		name := id + string(kind)
		draft := []byte("# ENGINEERING FIXTURE ONLY " + name + "\n")
		courseContextWrite(t, work, name+".md", draft)
		courseContextWrite(t, work, name+".json", courseContextJSON(t, judgments))
		args := []string{"--apply", "--snapshot-id", id, "--previous-snapshot-id", prev, "--reviewer-session", "independent-engineering-fixture", "--reviewer-bundle", z, "--bundle-sha256", hashCommandBytes(b), "--judgments-file", filepath.Join(work, name+".json"), "--evidence", "data/quality-check-review-evidence/" + locale + "/" + name + ".md", "--evidence-draft", filepath.Join(work, name+".md"), "--evidence-sha256", hashCommandBytes(draft)}
		stop := "revision_required"
		var stale []byte
		if id == second {
			stop = "ready_for_finalization"
		} else if kind == i18n.UnitKindPage {
			stop = "independent_reviewer"
			args = append(args, "--next-reviewer-output", filepath.Join(work, id+"example.zip"))
			// Negative fixture only: an Example ZIP frozen before Page record.
			stale, _, err = i18n.ExportQualityCheckReviewerBundle(root, c, i18n.QualityCheckReviewerBundleOptions{Locale: locale, SnapshotID: id, PreviousSnapshotID: prev, StartIndex: findings[examples[0]].Index})
			if err != nil {
				t.Fatal(err)
			}
		}
		stage("review-record", stop, args...)
		if stale != nil {
			if _, err := i18n.VerifyCurrentQualityCheckReviewerBundle(root, c, stale); err == nil || !strings.Contains(err.Error(), "stale or non-canonical") {
				t.Fatal("premature Example ZIP", err)
			}
			t.Log("premature Example ZIP rejected")
		}
		t.Log(id, len(ids), kind, "carry", carry)
	}
	generate("codex-ja-JP-020", "page", prior, pages)
	generate("codex-ja-JP-021", "example", prior, examples)
	review(first, prior, i18n.UnitKindPage, pages, 109)
	review(first, prior, i18n.UnitKindExample, examples, 109)
	generate("codex-ja-JP-022", "page", first, []string{repeated})
	review(second, first, i18n.UnitKindPage, []string{repeated}, 121)
	final := stage("finalize", "promotion_authorization", "--apply", "--snapshot-id", second, "--previous-snapshot-id", first, "--promotion-preflight")
	if final.Facts["a_count"] != float64(122) || !slices.Contains(final.Completed, "promotion_preflight") {
		t.Fatal("A-only consumer", final.Completed)
	}
	t.Log("122 A, exact finalization consumed by native promotion preflight")
	for p, b := range original {
		if !bytes.Equal(b, read(p)) {
			t.Fatal("modified immutable evidence", p)
		}
	}
}
