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
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

// Freeze only the input epoch. Code and Bundle authorities come from the
// implementation under test. Every write, including synthetic judgments and
// the installation transaction, stays in this private engineering fixture.
func mixedTourFixture(t *testing.T, revision string, extra ...string) (string, *i18n.Catalog) {
	t.Helper()
	if os.Getenv("GO_TOUR_UPGRADE_SCALE") != "1" {
		t.Skip("opt in to the installed Tour engineering fixture")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Cleanup(contentidentity.BeginMemoization())
	root := t.TempDir()
	const locale = "ja-JP"
	paths := strings.Fields(`_content scripts content.go production/identity.json UPSTREAM_MANIFEST.tsv locales/ja-JP data/tour-pages.tsv data/tour-conditional-pages.tsv data/tour-examples.tsv data/site-source-manifest.json data/site-source-history data/site-content-scope.json data/content-package-adoptions data/site-source-contracts data/course-seo data/site-shell data/structured-source-successors data/terminology-discovery-sources.json data/terminology-discovery-sources.zip data/glossary-source-corpus.json data/glossary-review-legacy-coverage.json data/unified-glossary-reviews/ja-JP-bundles`)
	for _, dir := range strings.Fields("generation-archives glossary-compatibility glossary-history locale-surface-reviews quality-check-snapshots retranslation-runs unified-glossary-reviews") {
		paths = append(paths, "data/"+dir+"/"+locale)
	}
	upgradeEpoch(t, root, revision, append(paths, extra...)...)
	for _, dir := range []string{"cmd", "internal", "docs"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS("../../"+dir)); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"AGENTS.md", "go.mod", "go.sum"} {
		courseContextWrite(t, root, path, courseContextRead(t, "../..", path))
	}
	c, err := loadNativeCommandCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := sitecontent.AttachSourceSuccessorHistory(root, c); err != nil || !ok {
		t.Fatal("source history", err)
	}
	return root, c
}

func TestMixedTourUpgrade(t *testing.T) {
	const locale = "ja-JP"
	const prior = "qc-004"
	const reopen = "engineering-machine-failures"
	const review = "engineering-rereview"
	const pkg = "tour-v1"
	root, c := mixedTourFixture(t, "d8656daeefeb2a48c2dd26529cbbbe1b80060db5")
	work := t.TempDir()
	start := time.Now()
	log := func(msg string) { t.Log(time.Since(start).Round(time.Millisecond), msg) }
	read := func(path string) []byte { return courseContextRead(t, root, path) }
	base := "data/quality-check-snapshots/" + locale + "/" + prior + "/"
	original := map[string]string{}
	for _, path := range []string{base + "manifest.json", base + "finalization.json", base + "quality-check-results.json",
		"data/glossary-compatibility/ja-JP/7109133057899b186f70af20fde9e08665f6d015d514f178d4e46e79fd484bec.json"} {
		original[path] = hashCommandBytes(read(path))
	}
	raw, err := authorizationDiagnosisOutput(t, func() error {
		return translationReattestationCommand(root, c, []string{"--locale", locale, "--snapshot-id", prior})
	})
	var a i18n.CurrentTranslationAuthorization
	if err == nil || !strings.Contains(err.Error(), "current re-attestation blocked") || json.Unmarshal(raw, &a) != nil || a.Compatible != 99 || a.Affected != 22 || a.Stale != 1 || a.Unknown != 0 {
		t.Fatal("expected complete ineligible assessment", err)
	}
	log("original A assessment 99 compatible, 22 affected, 1 stale")
	// A changed source and a superseded failed candidate are both resolved,
	// but the other two machine failures must still block Snapshot creation.
	preflight := func() ([]byte, error) {
		return authorizationDiagnosisOutput(t, func() error {
			return qualityCheckSnapshotCommand(root, c, []string{"--locale", locale, "--snapshot-id", review, "--previous-snapshot-id", prior, "--full-rereview", "--preflight"})
		})
	}
	if _, err := preflight(); err == nil || !strings.Contains(err.Error(), "requires complete current machine validation") {
		t.Fatal("incomplete full review", err)
	}
	path := filepath.Join(work, "assessment.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--locale", locale, "--content-package", pkg, "--reopen-id", reopen, "--previous-snapshot-id", prior, "--previous-snapshot-sha256", original[base+"manifest.json"], "--current-reattestation", path, "--current-reattestation-sha256", hashCommandBytes(raw), "--current-reattestation-identity", a.Identity, "--unit-id", "welcome/3", "--unit-id", "concurrency/11"}
	// Explicit IDs constrain the result, never authorize extra work.
	for _, wrong := range [][]string{
		{"welcome/3"}, {"welcome/3", "concurrency/11", "welcome/1"}, {"welcome/2", "concurrency/11"}, {"concurrency/11", "welcome/3"},
	} {
		bad := append([]string{}, args[:len(args)-4]...)
		for _, id := range wrong {
			bad = append(bad, "--unit-id", id)
		}
		if _, err := authorizationDiagnosisOutput(t, func() error { return currentValidationReopenCommand(root, c, bad) }); err == nil || !strings.Contains(err.Error(), "set/order") {
			t.Fatal(wrong, err)
		}
	}
	var planned i18n.QualityCheckSurfaceReopen
	for _, record := range []bool{false, true} {
		if record {
			args = append(args, "--record")
		}
		b, err := authorizationDiagnosisOutput(t, func() error { return currentValidationReopenCommand(root, c, args) })
		var out struct {
			Authority i18n.QualityCheckSurfaceReopen
			Recorded  bool
			Mutation  string
			Path      string `json:"receipt_path"`
		}
		if err != nil || json.Unmarshal(b, &out) != nil || out.Recorded != record || out.Authority.UnitCount != 2 || out.Authority.CurrentValidation == nil {
			t.Fatal("reopen", record, err)
		}
		r := out.Authority
		if !record {
			if _, err := os.Stat(filepath.Join(root, out.Path)); !os.IsNotExist(err) || out.Mutation != "none" {
				t.Fatal("preflight wrote receipt")
			}
			planned = r
			proof := r.CurrentValidation.Successors
			if proof == nil || len(proof.Delta) != 3 || len(proof.Evidence) == 0 ||
				!strings.Contains(r.Units[0].Finding, "sentence-punctuation") || !strings.Contains(r.Units[1].Finding, "glossary link label") {
				t.Fatal("wrong projection or machine findings")
			}
			for _, ref := range proof.Evidence {
				original[ref.Path] = ref.SHA256
			}
		} else if out.Mutation != "known" || !reflect.DeepEqual(r, planned) {
			t.Fatal("record differs from preflight")
		}
		log(fmt.Sprintf("reopen recorded=%t: %s %s", record, r.Units[0].UnitID, r.Units[1].UnitID))
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	// Only change private fixture bytes, restoring them before continuing.
	corrupt := func(path string, check func() error) {
		t.Helper()
		before := read(path)
		courseContextWrite(t, root, path, append(bytes.Clone(before), '!'))
		err := check()
		courseContextWrite(t, root, path, before)
		if err == nil {
			t.Fatal("accepted tampered evidence", path)
		}
	}
	for _, ref := range planned.CurrentValidation.Successors.Evidence {
		if strings.HasPrefix(ref.Path, "data/generation-archives/") {
			corrupt(ref.Path, func() error { _, err := i18n.CheckQualityCheckSurfaceReopen(root, c, locale, reopen); return err })
			break
		}
	}
	export := func(ids ...string) error {
		_, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, BatchID: "codex-ja-JP-099", UnitKind: i18n.UnitKindPage, PreviousSnapshotID: prior, SurfaceReopenID: reopen, AllowReexport: true, UnitIDs: ids})
		return err
	}
	if err := export("concurrency/11", "welcome/3"); err == nil || !strings.Contains(err.Error(), "exactly match") {
		t.Fatal("reverse export", err)
	}
	stage := func(name, stop string, args ...string) []byte {
		t.Helper()
		var output bytes.Buffer
		err := lifecycleStageCommand(root, c, name, pkg, append([]string{"--locale", locale}, args...), &output)
		var r lifecycleStageResult
		if err != nil || json.Unmarshal(output.Bytes(), &r) != nil || r.Result != "PASS" || r.Stop != stop {
			t.Fatalf("%s: %v %.1400s", name, err, output.Bytes())
		}
		log(name + " " + stop)
		return output.Bytes()
	}
	generate := func(batch, previous string, repair bool) []byte {
		t.Helper()
		z := filepath.Join(work, batch+".zip")
		args := []string{"--apply", "--mode", "export", "--batch-id", batch, "--unit-kind", "page", "--previous-snapshot-id", previous, "--output", z, "--id", "welcome/3"}
		if repair {
			args = append(args, "--surface-reopen-id", reopen, "--id", "concurrency/11")
		}
		stage("generation-prepare", "language_generation", args...)
		b := courseContextRead(t, work, batch+".zip")
		m, err := i18n.InspectTranslationUnitGenerationBundle(b)
		if err != nil || len(m.ExpectedOutputs) != map[bool]int{true: 2, false: 1}[repair] {
			t.Fatal("exact output set", err)
		}
		files, err := i18n.ReadTransportBundle(b, 8192, 128<<20)
		if err != nil || !bytes.Equal(files["formal/glossary.yaml"], read("locales/ja-JP/glossary.yaml")) {
			t.Fatal("glossary", err)
		}
		var manifest i18n.RetranslationBatchManifest
		if err := json.Unmarshal(files["formal/manifest.json"], &manifest); err != nil || manifest.BatchID != batch || len(manifest.Units) != len(m.ExpectedOutputs) {
			t.Fatal("batch identity", err)
		}
		if repair {
			if err := export("welcome/3", "concurrency/11"); err == nil {
				t.Fatal("duplicate export while in flight")
			}
			if _, err := preflight(); err == nil {
				t.Fatal("pending batch authorized Snapshot")
			}
		}
		dir := t.TempDir()
		for i, o := range m.ExpectedOutputs {
			name := filepath.Base(o.BundlePath)
			template := files["formal/protected-candidates/"+name]
			if len(template) == 0 || len(files["formal/inputs/"+name]) == 0 {
				t.Fatal("missing protected context", name)
			}
			if repair {
				u := planned.Units[i]
				r := manifest.Units[i]
				prev := "formal/predecessors/" + prior + "/"
				source, err := c.Unit(o.UnitID)
				if err != nil || u.UnitID != o.UnitID || r.UnitID != o.UnitID || r.SourceSHA256 != source.SourceSHA256 || r.SourcePath != source.SourcePath ||
					r.RevisionFeedbackSource != i18n.CurrentValidationRevisionFeedback || r.PreviousRating != "A" || r.RevisionAuthorizationID != reopen || r.PreviousFinding != u.Finding ||
					!bytes.Equal(files["formal/surface-authority/"+r.PreviousReviewSHA256+".txt"], read(r.PreviousReviewPath)) ||
					!bytes.Equal(files[prev+"manifest.json"], read(base+"manifest.json")) || !bytes.Equal(files[prev+"validation/"+name+".json"], read(u.Snapshot.ValidationPath)) ||
					!bytes.Equal(files["formal/inputs/"+name], read("data/retranslation-runs/"+locale+"/"+batch+"/"+r.InputPath)) ||
					!bytes.Equal(template, read("data/retranslation-runs/"+locale+"/"+u.Snapshot.SelectedBatchID+"/raw-responses/"+name)) ||
					!bytes.Equal(files["formal/candidates/"+name], read(u.Snapshot.CandidatePath)) {
					t.Fatal("predecessor", name)
				}
				// Deterministic test substitutions for the recorded validator messages.
				switch o.UnitID {
				case "welcome/3":
					template = bytes.Replace(template, []byte("!"), []byte("！"), 1)
				case "concurrency/11":
					template = bytes.ReplaceAll(template, []byte("][ページ]]"), []byte("][スライド]]"))
				default:
					t.Fatal(o.UnitID)
				}
			} else {
				// Alternate terminators so each ordinary revision changes bytes.
				from, to := "！", "。"
				if !bytes.Contains(template, []byte(from)) {
					from, to = to, from
				}
				template = bytes.Replace(template, []byte(from), []byte(to), 1)
			}
			if bytes.Equal(template, files["formal/protected-candidates/"+name]) {
				t.Fatal("unchanged test substitution", name)
			}
			template = append(bytes.TrimRight(template, "\n"), '\n')
			if err := os.WriteFile(filepath.Join(dir, name), template, 0600); err != nil {
				t.Fatal(err)
			}
		}
		return stage("generation-land", "batch_validated", "--apply", "--bundle", z, "--bundle-sha256", hashCommandBytes(b), "--batch-id", batch, "--unit-kind", "page", "--attempt", "1", "--input-dir", dir, "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel)
	}
	const repairBatch = "codex-ja-JP-019"
	land := generate(repairBatch, prior, true)
	const oldGlossary = "42d1cc8edcf027dc3a97b7775db1fc74781289b7fc8548508d3937b186bd1af4"
	handoff := func(want string) {
		t.Helper()
		h, err := i18n.InspectGlossaryHandoff(root, locale, oldGlossary, c)
		if err != nil || h.Next != want {
			t.Fatal("compatibility handoff", want, err)
		}
	}
	handoff("assess")
	_, fresh, err := i18n.AssessGlossaryCompatibility(root, locale, oldGlossary, c)
	if err != nil {
		t.Fatal("assess current inventory", err)
	}
	handoff("consume")
	log("fresh compatibility " + fresh)
	progress, err := i18n.BuildTranslationUnitProgress(root, c, locale)
	if err != nil || progress.Passed != 122 {
		t.Fatal("machine set", err)
	}
	log("122/122 current machine PASS")
	t.Run("GitCheckpoint", func(t *testing.T) {
		checkMixedTourCheckpoint(t, root, locale, repairBatch, reopen, fresh, land)
	})
	out, err := preflight()
	var plan struct {
		Manifest i18n.QualityCheckSnapshotManifest
		Recorded bool
		Mutation string
	}
	if err != nil || json.Unmarshal(out, &plan) != nil || plan.Recorded || plan.Mutation != "none" || plan.Manifest.UnitCount != 122 {
		t.Fatal("Snapshot preflight", err)
	}
	corrupt("data/retranslation-runs/ja-JP/codex-ja-JP-019/candidates/welcome-3.article", func() error { _, err := preflight(); return err })
	log("denied incomplete, in-flight, conflicting scope, tampered provenance and candidate")
	// The machine predecessor never supplies judgments in the new lineage.
	seen := map[string]bool{}
	reviewGroup := func(id, prev string, full bool, kind i18n.UnitKind, count int, rating string) {
		t.Helper()
		z := filepath.Join(work, id+"-"+string(kind)+".zip")
		args := []string{"--snapshot-id", id, "--reviewer-output", z}
		if kind == i18n.UnitKindExample {
			args = append(args, "--existing-snapshot")
		} else {
			args = append(args, "--apply", "--previous-snapshot-id", prev)
		}
		if full {
			args = append(args, "--full-rereview")
		}
		stage("review-prepare", "independent_reviewer", args...)
		b := courseContextRead(t, work, filepath.Base(z))
		files, err := i18n.ReadTransportBundle(b, 512, 128<<20)
		var ctx i18n.QualityCheckReviewerContext
		var s i18n.QualityCheckSnapshotManifest
		if err != nil || json.Unmarshal(files["quality-check.json"], &ctx) != nil || json.Unmarshal(files["formal/snapshot-manifest.json"], &s) != nil || s.PageCount != 103 || s.ExampleCount != 19 || s.UnitCount != 122 || ctx.WorkingSetKind != kind || len(ctx.Units) != count {
			t.Fatal("review scope", err, ctx.UnitCount)
		}
		record := i18n.QualityCheckRecordJudgmentsOptions{Locale: locale, SnapshotID: id, ReviewerSession: "independent-engineering-fixture", ReviewerBundle: b, FullRereview: full}
		if id == review {
			if !reflect.DeepEqual(plan.Manifest, s) || ctx.Scope.CarryForwardCount != 0 || ctx.PreviousSnapshotID != "" || ctx.Scope.CurrentResultCount != len(seen) || len(s.CurrentRevision.Delta) != 5 {
				t.Fatal("old A carried into full working set")
			}
			for i, u := range s.Units {
				expected := a.Units[i].Snapshot.SelectedBatchID
				switch u.UnitID {
				case "welcome/2":
					expected = "codex-ja-JP-017"
				case "welcome/1", "concurrency/1":
					expected = "codex-ja-JP-018"
				case "welcome/3", "concurrency/11":
					expected = "codex-ja-JP-019"
				default:
					if !reflect.DeepEqual(u, a.Units[i].Snapshot) {
						t.Fatal("changed historical selection", u.UnitID)
					}
				}
				if u.SelectedBatchID != expected {
					t.Fatal("wrong selection", u.UnitID)
				}
			}
		} else {
			record.PreviousSnapshotID = prev
			if ctx.Scope.CarryForwardCount != 121 || ctx.PreviousSnapshotID != prev || ctx.Units[0].UnitID != "welcome/3" {
				t.Fatal("wrong re-QC scope")
			}
			for _, u := range ctx.Scope.CarryForward {
				if u.FromSnapshotID != review {
					t.Fatal("wrong carry origin", u.UnitID)
				}
			}
		}
		for _, u := range ctx.Units {
			row := s.Units[u.Index-1]
			if u.UnitKind != kind || u.UnitID != row.UnitID || u.SelectedBatchID != row.SelectedBatchID || hashCommandBytes([]byte(u.Source)) != row.SourceSHA256 || u.CurrentTarget != string(read(row.CandidatePath)) || hashCommandBytes([]byte(u.CurrentTarget)) != row.CandidateSHA256 {
				t.Fatal("wrong reviewer content", u.UnitID)
			}
			if id == review {
				if seen[u.UnitID] {
					t.Fatal("duplicate judgment", u.UnitID)
				}
				seen[u.UnitID] = true
			}
			j := i18n.QualityCheckJudgment{UnitID: u.UnitID, Rating: "A"}
			if u.UnitID == "welcome/3" && rating != "A" {
				j.Rating, j.Finding = rating, "ENGINEERING FIXTURE: change sentence terminator in first paragraph."
			}
			record.Judgments = append(record.Judgments, j)
		}
		if _, err := i18n.RecordQualityCheckJudgments(root, c, record); err != nil {
			t.Fatal("fixture judgments", err)
		}
		log(fmt.Sprintf("CURRENT %s %d %s judgments, carry=%d", id, count, kind, ctx.Scope.CarryForwardCount))
	}
	reviewGroup(review, prior, true, i18n.UnitKindPage, 103, "B")
	reviewGroup(review, "", false, i18n.UnitKindExample, 19, "A")
	if len(seen) != 122 {
		t.Fatal("incomplete rereview")
	}
	if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: locale, SnapshotID: review}); err == nil {
		t.Fatal("non-A finalized")
	}
	id, prev := review, ""
	for i, rating := range []string{"C", "D", "A"} {
		prev, id = id, fmt.Sprintf("engineering-revision-%d", i+1)
		generate(fmt.Sprintf("codex-ja-JP-%03d", 20+i), prev, false)
		reviewGroup(id, prev, false, i18n.UnitKindPage, 1, rating)
	}
	final, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: locale, SnapshotID: id, PreviousSnapshotID: prev})
	if err != nil || len(final.Units) != 122 {
		t.Fatal("finalization", err)
	}
	for _, u := range final.Units {
		want := review
		if u.UnitID == "welcome/3" {
			want = id
		}
		if u.Rating != "A" || u.SourceSnapshotID != want {
			t.Fatal("unexpected judgment origin", u.UnitID)
		}
	}
	log("122/122 new lineage A-only finalization")
	promotion, err := i18n.PromoteRetranslation(root, c, i18n.RetranslationPromoteOptions{Locale: locale, SnapshotID: id, Apply: true})
	if err != nil || promotion.UnitCount != 122 {
		t.Fatal("isolated promotion", err)
	}
	log("isolated native promotion")
	current, _, err := i18n.EstablishCurrentTranslationAuthorization(root, c, locale, id, true)
	if err != nil || !current.Ready() || len(current.Canonical) != 122 {
		t.Fatal("canonical checkpoint", err)
	}
	got, _, err := i18n.RequireCurrentCanonicalQualityCheck(root, locale, c)
	if err != nil || got.SnapshotID != id {
		t.Fatal("canonical consumer", err)
	}
	for path, sha := range original {
		if hashCommandBytes(read(path)) != sha {
			t.Fatal("changed historical evidence", path)
		}
	}
	log("canonical checkpoint and current consumer PASS")
}
