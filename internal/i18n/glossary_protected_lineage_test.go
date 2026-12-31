package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalProtectedInputScope(t *testing.T) {
	const locale = "zh-CN"
	root, catalog, oldSHA := compatibilityFixture(t)
	compatibilityChange(t, root, strings.Replace(compatibilityFixtureGlossary, "  - gofmt\n", "", 1), "relaxed-scope")
	if _, _, err := AssessGlossaryCompatibility(root, locale, oldSHA, catalog); err != nil {
		t.Fatal(err)
	}
	base, err := readQualityCheckSnapshot(root, locale, "qc-001", false)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := catalog.Unit("lesson/1")
	if err != nil {
		t.Fatal(err)
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, locale)
	if err != nil {
		t.Fatal(err)
	}
	choice := latest.selectedByID[unit.ID]
	input, err := readCompatibilityFile(root, "data/retranslation-runs/"+locale+"/"+choice.batchID+"/"+choice.manifest.InputPath)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := readCompatibilityFile(root, base.Units[0].CandidatePath)
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	ordinary, err := prepareTranslationUnitInput(unit, g)
	if err != nil || bytes.Equal(input, []byte(ordinary.Text)) {
		t.Fatal("fixture must require historical protection", err)
	}
	prepared := PrepareGlossaryCompatibility(root, locale, catalog)
	resolve := func() error {
		_, err := compatibleHistoricalProtectedInput(root, catalog, locale, unit, choice.manifest, input, candidate, prepared)
		return err
	}
	if err := resolve(); err != nil {
		t.Fatal("baseline historical input", err)
	}
	foreign := *base
	foreign.SnapshotID = "a-foreign"
	foreign.UnitCount, foreign.PageCount, foreign.ExampleCount = 1, 1, 0
	foreign.ConsumedFreshSurfaceAuthority = &GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum([]byte("missing historical dependency"))}
	path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, foreign.SnapshotID))
	writeForeign := func(u QualityCheckSnapshotUnit) {
		u.Index = 1
		foreign.Units = []QualityCheckSnapshotUnit{u}
		foreign.ContentPackage = &QualityCheckSnapshotPackage{
			ID: "learn-docs-v1", AuthoritySHA256: sum([]byte("foreign package")),
			ScopeIdentitySHA256: sum(mustJSON([]string{"learn-docs-v1", string(u.UnitKind) + ":" + u.SourcePath})),
			UnitIDs:             []string{u.UnitID},
			AuthorityReferences: []GlossaryArchiveReference{{Path: u.SourcePath, SHA256: u.SourceSHA256}},
		}
		writeSnapshotSource(t, root, path, append(mustJSON(foreign), '\n'))
	}
	// Relevant evidence must not bypass the original dependency reader.
	writeForeign(base.Units[0])
	if err := resolve(); err == nil || !strings.Contains(err.Error(), "evidence reference stale") {
		t.Fatal("matching Snapshot with broken evidence was accepted", err)
	}
	// An unrelated package's broken dependency cannot supply or block this proof.
	writeForeign(base.Units[1])
	if _, err := readQualityCheckSnapshot(root, locale, foreign.SnapshotID, false); err == nil || !strings.Contains(err.Error(), "evidence reference stale") {
		t.Fatal("fixture did not reach historical dependency check", err)
	}
	if err := resolve(); err != nil {
		t.Fatal("unrelated Snapshot blocked exact historical input", err)
	}
}

// Synthetic native fixture: a removed keep, a genuinely new QC finding,
// and no restricted editor or representation bridge.
func TestGlossaryQCRevision(t *testing.T) {
	const locale = "zh-CN"
	root, c, oldSHA := compatibilityFixture(t)
	copyBundleAuthority(t, root, translationUnitGenerationAuthorityPaths)
	compatibilityChange(t, root, strings.Replace(compatibilityFixtureGlossary, "  - gofmt\n", "", 1), "relaxed")
	_, proof, err := AssessGlossaryCompatibility(root, locale, oldSHA, c)
	if err != nil {
		t.Fatal(err)
	}
	s, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: locale, SnapshotID: "qc-002"})
	if err != nil {
		t.Fatal(err)
	}
	row := s.Units[0]
	if _, err := RecordQualityCheckResults(root, c, QualityCheckRecordOptions{Locale: locale, SnapshotID: s.SnapshotID, FullRereview: true, UnitIDs: []string{row.UnitID}, Rating: "B", Finding: "ENGINEERING FIXTURE: revised prose"}); err != nil {
		t.Fatal(err)
	}
	recordQualityCheckRatings(t, root, c, s.SnapshotID, "", "A", []string{"lesson/2", "lesson/3"})
	x, err := ExportRetranslationBatch(root, c, RetranslationExportOptions{Locale: locale, UnitIDs: []string{row.UnitID}, AllowReexport: true, PreviousSnapshotID: s.SnapshotID})
	if err != nil {
		t.Fatal(err)
	}
	opts := GenerationBundleOptions{Locale: locale, BatchID: x.BatchID}
	bundle, m, err := ExportTranslationUnitGenerationBundle(root, c, opts)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(m.ExpectedOutputs[0].BundlePath)
	_, files, err := readGenerationBundle(bundle)
	template := files["formal/protected-candidates/"+name]
	historical := files["formal/historical-protected-candidates/"+name]
	if err != nil || !bytes.Contains(template, []byte("gofmt")) || bytes.Contains(historical, []byte("gofmt")) || len(historical) == 0 {
		t.Fatal("wrong release", err)
	}
	oldPath, _ := glossaryArchivePath(locale, oldSHA)
	prior := "data/retranslation-runs/" + locale + "/" + row.SelectedBatchID + "/"
	for _, path := range []string{oldPath, proof, prior + "raw-responses/" + name, prior + "inputs/" + name, row.CandidatePath, row.ValidationPath, row.SourcePath, glossaryReviewGlossaryPath(locale), "data/quality-check-snapshots/" + locale + "/" + s.SnapshotID + "/quality-check-results.json"} {
		t.Run(path, func(t *testing.T) {
			saved, err := readCompatibilityFile(root, path)
			if err != nil {
				t.Fatal(err)
			}
			defer writeSnapshotSource(t, root, path, saved)
			drift := append(bytes.Clone(saved), '!')
			if strings.HasSuffix(path, "quality-check-results.json") {
				drift = bytes.Replace(saved, []byte("revised prose"), []byte("different scope"), 1)
			}
			writeSnapshotSource(t, root, path, drift)
			if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
				t.Fatal("accepted drift", path)
			}
			if path == oldPath || path == proof {
				if err := os.Remove(filepath.Join(root, path)); err != nil {
					t.Fatal(err)
				}
				if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
					t.Fatal("accepted missing proof", path)
				}
			}
		})
	}
	t.Run("unexpected-attempt", func(t *testing.T) {
		path := prior + "retries/" + strings.TrimSuffix(name, filepath.Ext(name)) + "/attempt-002.article"
		writeSnapshotSource(t, root, path, historical)
		defer os.Remove(filepath.Join(root, path))
		if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundle); err == nil {
			t.Fatal("ignored retry history")
		}
	})
	dir := t.TempDir()
	writeSnapshotSource(t, dir, name, files["formal/candidates/"+name])
	if _, err := ImportGenerationOutputDirectory(root, c, bundle, "codex", PreviousCodexGenerationModel, dir); err != nil {
		t.Fatal(err)
	}
	r, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: locale, BatchID: x.BatchID})
	if err != nil || r.Units[0].Status != "restore_failed" {
		t.Fatal("unprotected output", err, r)
	}
	opts.UnitID = row.UnitID
	receipt := "data/retranslation-runs/" + locale + "/" + x.BatchID + "/generation-imports/initial-manifest.json"
	for _, path := range []string{receipt, importedGenerationArchive(locale, sum(bundle)), proof} {
		t.Run("retry/"+path, func(t *testing.T) {
			saved, err := readCompatibilityFile(root, path)
			if err != nil {
				t.Fatal(err)
			}
			defer writeSnapshotSource(t, root, path, saved)
			writeSnapshotSource(t, root, path, []byte("ENGINEERING FIXTURE: corrupt"))
			if _, _, err := ExportTranslationUnitGenerationBundle(root, c, opts); err == nil {
				t.Fatal("accepted damaged invocation", path)
			}
		})
	}
	retry, rm, err := ExportTranslationUnitGenerationBundle(root, c, opts)
	if err != nil || rm.Attempt != 2 {
		t.Fatal("retry", err)
	}
	_, again, err := readGenerationBundle(retry)
	if err != nil || !bytes.Equal(again["formal/protected-candidates/"+name], template) || !bytes.Equal(again["formal/historical-protected-candidates/"+name], historical) {
		t.Fatal("changed predecessor on retry", err)
	}
	writeSnapshotSource(t, dir, name, []byte(appendBeforeRetranslationArtifactEOF(string(template), "工程测试。")))
	if _, err := ImportGenerationOutputDirectory(root, c, retry, "codex", PreviousCodexGenerationModel, dir); err != nil {
		t.Fatal(err)
	}
	r, err = ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: locale, BatchID: x.BatchID, UnitID: row.UnitID})
	if err != nil || r.ValidationPassed != 1 {
		t.Fatal("retry process", err, r)
	}
}

func TestReleaseGlossaryKeeps(t *testing.T) {
	// The released word also occurs unprotected. Two distinct, equally
	// spelled survivors occur in reverse order in the response.
	source := []byte("Drop Keep Drop Keep. \x60x\x60 [[https://go.dev][Go]] *bold*\n.play sample.go\n")
	unit := TranslationUnit{Kind: UnitKindPage, Source: source, SourceSHA256: sum(source)}
	glossary := func(keep ...string) *Glossary {
		return &Glossary{Keep: keep, Mandatory: map[string]string{"Go": "工程测试标签"}}
	}
	prepare := func(keep ...string) protectedTranslation {
		return prepareDefaultTranslationInput(source, sum(source), glossary(keep...))
	}
	old, now := prepare("Drop", "Keep"), prepare("Keep")
	if len(old.Tokens) < 8 || len(old.Tokens) != len(now.Tokens)+2 {
		t.Fatal("fixture inventory", old.Text)
	}
	raw := strings.Replace(old.Text, old.Tokens[1], "placeholder", 1)
	raw = strings.Replace(raw, old.Tokens[3], old.Tokens[1], 1)
	raw = strings.Replace(raw, "placeholder", old.Tokens[3], 1)
	raw = "Drop " + raw
	prior, current := glossary("Drop", "Keep"), glossary("Keep")
	b, err := releaseGlossaryKeeps(&unit, prior, current, old, now, []byte(raw))
	if err != nil || !strings.HasPrefix(string(b), "Drop Drop "+now.Tokens[1]+" Drop "+now.Tokens[0]) {
		t.Fatal(string(b), err)
	}
	a, fail := old.restore(raw)
	c, fail2 := now.restore(string(b))
	if len(fail)+len(fail2) != 0 || a != c || !strings.Contains(c, "工程测试标签") {
		t.Fatal(a, c, fail, fail2)
	}
	for _, tc := range []string{"missing", "duplicate", "value", "kind", "directive", "overlap", "source", "still-kept", "unbound"} {
		t.Run(tc, func(t *testing.T) {
			before, after := prepare("Drop", "Keep"), prepare("Keep")
			u, g, response := unit, current, raw
			switch tc {
			case "still-kept":
				g = prior
			case "unbound":
				response += "⟪GTI18N_12345678_999999⟫"
			case "missing":
				after.Tokens = after.Tokens[1:]
			case "duplicate":
				before.Tokens[1] = before.Tokens[0]
			case "value":
				after.Values[0] = "Other"
			case "kind":
				after.Kinds[0] = protectedDirective
			case "directive":
				before.Kinds[0] = protectedDirective
			case "overlap":
				after = prepare("Drop Keep")
			case "source":
				u.Source = append([]byte("changed"), source...)
			}
			if _, err := releaseGlossaryKeeps(&u, prior, g, before, after, []byte(response)); err == nil {
				t.Fatal("accepted ambiguous or foreign source binding")
			}
		})
	}
}
