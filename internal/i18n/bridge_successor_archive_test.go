package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalBridgeArchivedSurfaceAuthority(t *testing.T) {
	root := t.TempDir()
	const projection = "locales/zh-CN/candidates/fixture.article"
	old := []byte("historical canonical projection\n")
	member := "formal/surface-authority/" + sum(old) + ".txt"
	entries := []TransportBundleEntry{
		{Path: "formal/bridge.json", Data: []byte("immutable bridge authority\n")},
		{Path: "formal/candidate.article", Data: []byte("reviewed historical candidate\n")},
		{Path: "formal/raw.article", Data: []byte("historical protected response\n")},
		{Path: "formal/source.article", Data: []byte("canonical source\n")},
		{Path: member, Data: old},
	}
	paths := []string{
		"data/quality-check-reopens/zh-CN/fixture.json",
		"data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/candidates/fixture.article",
		"data/retranslation-runs/zh-CN/chatgpt-zh-CN-001/raw-responses/fixture.article",
		"_content/fixture.article", projection,
	}
	m := GenerationBundleManifest{SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle", Locale: "zh-CN", BatchID: "chatgpt-zh-CN-001", TaskKind: "translation-unit-revision", UnitKind: UnitKindPage, Attempt: 1,
		ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: "fixture", BundlePath: "outputs/fixture.article", InstallPath: "raw-responses/fixture.article"}}}
	var inputIdentity strings.Builder
	for i, e := range entries {
		f := NewTransportBundleFile(e.Path, paths[i], e.Data)
		m.Files = append(m.Files, f)
		inputIdentity.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		writeSnapshotSource(t, root, paths[i], e.Data)
	}
	m.InputIdentitySHA256 = sum([]byte(inputIdentity.String()))
	manifest := mustJSON(m)
	bundle, err := WriteDeterministicTransportBundle(manifest, entries)
	if err != nil {
		t.Fatal(err)
	}
	receipt := GenerationResultBundleManifest{SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle", Locale: m.Locale, BatchID: m.BatchID, TaskKind: m.TaskKind, Attempt: m.Attempt, Provider: "chatgpt", Model: FormalChatGPTGenerationModel,
		GenerationBundleSHA256: sum(bundle), InputIdentitySHA256: m.InputIdentitySHA256, GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", manifest), Outputs: []TransportBundleFile{NewTransportBundleFile("outputs/fixture.article", "", entries[2].Data)}}
	// Use the same archive/inventory/import checks that precede the production
	// loop. The loop must not turn an archived input's origin path into a SHA oracle.
	bound := map[string]bool{}
	verify := func(archive []byte, r GenerationResultBundleManifest) error {
		original, files, err := readGenerationBundle(archive)
		if err != nil {
			return err
		}
		if err := checkImportedGenerationIdentity(r, original, archive, files); err != nil {
			return err
		}
		return checkHistoricalBridgeImportedInputs(root, nil, original, files, func(path, sha string) ([]byte, error) {
			bound[path] = true
			_, b, err := readHistoricalBridgeReference(root, m.Locale, GlossaryArchiveReference{Path: path, SHA256: sha})
			return b, err
		})
	}
	current := []byte("legitimately advanced current projection\n")
	writeSnapshotSource(t, root, projection, current)
	if err := verify(bundle, receipt); err != nil {
		t.Fatal("immutable archive required today's mutable candidate", err)
	}
	if bound[projection] || !bound[paths[0]] || !bound[paths[1]] || !bound[paths[2]] || !bound[paths[3]] {
		t.Fatal("historical dependencies crossed the archive/current boundary", bound)
	}
	got, err := os.ReadFile(filepath.Join(root, projection))
	if err != nil || !bytes.Equal(got, current) {
		t.Fatal("historical read modified current projection", err)
	}
	for _, field := range []string{"archive-sha", "manifest-sha", "batch", "task", "attempt", "input-identity"} {
		t.Run(field, func(t *testing.T) {
			bad := receipt
			switch field {
			case "archive-sha":
				bad.GenerationBundleSHA256 = sum([]byte("wrong archive"))
			case "manifest-sha":
				bad.GenerationManifest.SHA256 = sum([]byte("wrong manifest"))
			case "batch":
				bad.BatchID = "chatgpt-zh-CN-002"
			case "task":
				bad.TaskKind = "translation-unit-retry"
			case "attempt":
				bad.Attempt++
			case "input-identity":
				bad.InputIdentitySHA256 = sum([]byte("wrong inputs"))
			}
			if err := verify(bundle, bad); err == nil {
				t.Fatal("import/archive identity drift accepted")
			}
		})
	}
	t.Run("archive-member-tamper", func(t *testing.T) {
		bad := append([]TransportBundleEntry(nil), entries...)
		bad[len(bad)-1].Data = append(bytes.Clone(old), 'x')
		archive, err := WriteDeterministicTransportBundle(manifest, bad)
		if err != nil {
			t.Fatal(err)
		}
		// Even a resealed ZIP SHA cannot conceal a logical member/hash mismatch.
		r := receipt
		r.GenerationBundleSHA256 = sum(archive)
		if err := verify(archive, r); err == nil {
			t.Fatal("tampered archive member accepted")
		}
	})
	t.Run("not-a-content-addressed-Surface-member", func(t *testing.T) {
		bad := m
		bad.Files = append([]TransportBundleFile(nil), m.Files...)
		bad.Files[len(bad.Files)-1].BundlePath = "formal/surface-authority/unbound.txt"
		var aggregate strings.Builder
		for _, f := range bad.Files {
			aggregate.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		}
		bad.InputIdentitySHA256 = sum([]byte(aggregate.String()))
		payload := append([]TransportBundleEntry(nil), entries...)
		payload[len(payload)-1].Path = bad.Files[len(bad.Files)-1].BundlePath
		manifest := mustJSON(bad)
		archive, err := WriteDeterministicTransportBundle(manifest, payload)
		if err != nil {
			t.Fatal(err)
		}
		r := receipt
		r.GenerationBundleSHA256, r.InputIdentitySHA256 = sum(archive), bad.InputIdentitySHA256
		r.GenerationManifest = NewTransportBundleFile("generation-manifest.json", "", manifest)
		if err := verify(archive, r); err == nil {
			t.Fatal("arbitrary Surface prefix member accepted")
		}
	})
	for i, path := range paths[:4] {
		for _, mode := range []string{"tampered", "missing"} {
			t.Run(mode+"/"+path, func(t *testing.T) {
				defer writeSnapshotSource(t, root, path, entries[i].Data)
				if mode == "missing" {
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeSnapshotSource(t, root, path, []byte("tampered immutable evidence\n"))
				}
				if err := verify(bundle, receipt); err == nil {
					t.Fatal("immutable lineage/source/raw/candidate drift accepted")
				}
			})
		}
	}
}

func TestHistoricalBridgeArchivedFreshSurfaceAuthority(t *testing.T) {
	const prefix = "formal/surface-authority/"
	const repositoryPath = "data/locale-language/zh-CN/surface-evidence/fixture.md"
	content := []byte("frozen Surface evidence\n")
	member := NewTransportBundleFile(prefix+repositoryPath, repositoryPath, content)
	manifest := GenerationBundleManifest{
		SchemaVersion: GenerationBundleSchemaVersion,
		Kind:          "go-tour-i18n/generation-bundle",
		Locale:        "zh-CN",
		BatchID:       "chatgpt-zh-CN-079",
		TaskKind:      surfaceFreshGenerationTask,
		UnitKind:      UnitKindPage,
		Attempt:       1,
		Files:         []TransportBundleFile{member},
		ExpectedOutputs: []GenerationBundleExpectedOutput{
			{UnitID: "fixture", BundlePath: "outputs/fixture.article", InstallPath: "raw-responses/fixture.article"},
		},
	}
	manifest.InputIdentitySHA256 = sum([]byte(member.BundlePath + "\x00" + member.SHA256 + "\x00"))
	manifestBytes := mustJSON(manifest)
	archive, err := WriteDeterministicTransportBundle(manifestBytes, []TransportBundleEntry{{Path: member.BundlePath, Data: content}})
	if err != nil {
		t.Fatal(err)
	}
	original, files, err := readGenerationBundle(archive)
	if err != nil {
		t.Fatal(err)
	}
	receipt := GenerationResultBundleManifest{
		SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle",
		Locale: manifest.Locale, BatchID: manifest.BatchID, TaskKind: manifest.TaskKind, Attempt: manifest.Attempt,
		Provider: "chatgpt", Model: FormalChatGPTGenerationModel, GenerationBundleSHA256: sum(archive),
		InputIdentitySHA256: manifest.InputIdentitySHA256,
		GenerationManifest:  NewTransportBundleFile("generation-manifest.json", "", manifestBytes),
		Outputs:             []TransportBundleFile{NewTransportBundleFile("outputs/fixture.article", "", []byte("candidate\n"))},
	}
	if err := checkImportedGenerationIdentity(receipt, original, archive, files); err != nil {
		t.Fatal(err)
	}
	if err := checkHistoricalBridgeImportedInputs("", nil, original, files, func(path, _ string) ([]byte, error) {
		t.Fatalf("archived Surface evidence unexpectedly required a current read of %s", path)
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"ordinary-revision", "retry", "path-mismatch", "repository-path-missing", "traversal", "missing-empty-member", "content-tamper", "size-mismatch"} {
		t.Run(name, func(t *testing.T) {
			bad := original
			f := member
			payload := content
			switch name {
			case "ordinary-revision":
				bad.TaskKind = "translation-unit-revision"
			case "retry":
				bad.TaskKind = "translation-unit-retry"
			case "path-mismatch":
				f.RepositoryPath = "data/other.md"
			case "repository-path-missing":
				f.BundlePath, f.RepositoryPath = prefix+f.SHA256+".txt", ""
			case "traversal":
				f.RepositoryPath = "../fixture.md"
				f.BundlePath = prefix + f.RepositoryPath
			case "missing-empty-member":
				f.SHA256, f.Size = sum(nil), 0
			case "content-tamper":
				payload = bytes.Repeat([]byte{'x'}, len(content))
			case "size-mismatch":
				f.Size++
			}
			bad.Files = []TransportBundleFile{f}
			// Exercise this boundary independently of the archive inventory reader
			// above, including absent members whose declared payload is empty.
			members := map[string][]byte{}
			if name != "missing-empty-member" {
				members[f.BundlePath] = payload
			}
			if err := checkHistoricalBridgeImportedInputs(t.TempDir(), &RetranslationBatchManifest{Locale: bad.Locale, BatchID: bad.BatchID}, bad, members, nil); err == nil {
				t.Fatal("invalid Surface evidence was accepted")
			}
		})
	}
}

func TestHistoricalBridgeArchivedFreshSurfaceAuthorityRetry(t *testing.T) {
	root := t.TempDir()
	batch := &RetranslationBatchManifest{
		Locale: "zh-CN", BatchID: "chatgpt-zh-CN-079", UnitCount: 1, UnitKind: UnitKindPage,
		Units: []RetranslationBatchUnit{{UnitID: "fixture", RevisionFeedbackSource: "surface_review"}},
	}
	base := "data/retranslation-runs/" + batch.Locale + "/" + batch.BatchID + "/"
	initialReceiptPath := base + "generation-imports/initial-manifest.json"
	const notes = "data/locale-language/zh-CN/surface-evidence/fixture.md"
	const reopen = "data/quality-check-reopens/zh-CN/fixture.json"
	initialBytes := []byte("initial output\n")
	retryBytes := []byte("retry output\n")
	build := func(task string, attempt int, installPath string, output []byte) (GenerationBundleManifest, map[string][]byte, []byte, GenerationResultBundleManifest) {
		t.Helper()
		m := GenerationBundleManifest{
			SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle",
			Locale: batch.Locale, BatchID: batch.BatchID, TaskKind: task, UnitKind: batch.UnitKind, Attempt: attempt,
			ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: "fixture", BundlePath: "outputs/fixture.article", InstallPath: installPath}},
		}
		references := []struct{ member, repo string }{
			{"formal/manifest.json", base + "manifest.json"},
			{historicalBridgeSurfacePrefix + notes, notes},
			{historicalBridgeSurfacePrefix + reopen, reopen},
		}
		payload := [][]byte{mustJSON(batch), []byte("original review\n"), []byte("original reopen\n")}
		var identity strings.Builder
		var entries []TransportBundleEntry
		for i, ref := range references {
			f := NewTransportBundleFile(ref.member, ref.repo, payload[i])
			m.Files = append(m.Files, f)
			entries = append(entries, TransportBundleEntry{Path: f.BundlePath, Data: payload[i]})
			identity.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		}
		m.InputIdentitySHA256 = sum([]byte(identity.String()))
		manifestBytes := mustJSON(m)
		bundle, err := WriteDeterministicTransportBundle(manifestBytes, entries)
		if err != nil {
			t.Fatal(err)
		}
		original, files, err := readGenerationBundle(bundle)
		if err != nil {
			t.Fatal(err)
		}
		r := GenerationResultBundleManifest{
			SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle",
			Locale: m.Locale, BatchID: m.BatchID, TaskKind: m.TaskKind, Attempt: m.Attempt,
			Provider: "chatgpt", Model: FormalChatGPTGenerationModel, GenerationBundleSHA256: sum(bundle),
			InputIdentitySHA256: m.InputIdentitySHA256, GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", manifestBytes),
			Outputs: []TransportBundleFile{NewTransportBundleFile(m.ExpectedOutputs[0].BundlePath, "", output)},
		}
		if err := checkImportedGenerationIdentity(r, original, bundle, files); err != nil {
			t.Fatal(err)
		}
		return original, files, bundle, r
	}
	const initialRaw = "raw-responses/fixture.article"
	_, _, archive, receipt := build(surfaceFreshGenerationTask, 1, initialRaw, initialBytes)
	original, files, _, _ := build("translation-unit-retry", 6, "retries/fixture/attempt-006.article", retryBytes)
	archivePath := importedGenerationArchive(batch.Locale, receipt.GenerationBundleSHA256)
	receiptBytes, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	receiptBytes = append(receiptBytes, '\n')
	writeSnapshotSource(t, root, archivePath, archive)
	writeSnapshotSource(t, root, initialReceiptPath, receiptBytes)
	writeSnapshotSource(t, root, base+initialRaw, initialBytes)
	writeSnapshotSource(t, root, base+"manifest.json", mustJSON(batch))
	writeSnapshotSource(t, root, notes, []byte("current review bytes differ\n"))
	observed := map[string]bool{}
	bind := func(path, sha string) ([]byte, error) {
		if path == notes || path == reopen {
			t.Fatalf("used mutable Surface repository path %s", path)
		}
		observed[path] = true
		return readCompatibilityReference(root, GlossaryArchiveReference{Path: path, SHA256: sha})
	}
	if err := checkHistoricalBridgeImportedInputs(root, batch, original, files, bind); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{archivePath, initialReceiptPath, base + initialRaw} {
		if !observed[path] {
			t.Fatalf("initial proof dependency not bound: %s", path)
		}
	}

	for _, name := range []string{"missing-inventory", "extra-member", "path-mismatch", "traversal", "missing-member", "sha-mismatch", "size-mismatch", "resealed-member"} {
		t.Run(name, func(t *testing.T) {
			bad := original
			bad.Files = append([]TransportBundleFile(nil), original.Files...)
			members := make(map[string][]byte, len(files))
			for path, payload := range files {
				members[path] = payload
			}
			f := &bad.Files[1]
			switch name {
			case "missing-inventory":
				bad.Files = bad.Files[:1]
				delete(members, original.Files[1].BundlePath)
				delete(members, original.Files[2].BundlePath)
			case "extra-member":
				extra := NewTransportBundleFile(historicalBridgeSurfacePrefix+"data/extra.md", "data/extra.md", []byte("extra"))
				bad.Files = append(bad.Files, extra)
				members[extra.BundlePath] = []byte("extra")
			case "path-mismatch":
				f.RepositoryPath = reopen
			case "traversal":
				f.BundlePath, f.RepositoryPath = historicalBridgeSurfacePrefix+"../fixture.md", "../fixture.md"
				members[f.BundlePath] = members[original.Files[1].BundlePath]
			case "missing-member":
				delete(members, f.BundlePath)
			case "sha-mismatch":
				members[f.BundlePath] = bytes.Repeat([]byte{'x'}, len(members[f.BundlePath]))
			case "size-mismatch":
				f.Size++
			case "resealed-member":
				members[f.BundlePath] = []byte("different frozen review\n")
				*f = NewTransportBundleFile(f.BundlePath, f.RepositoryPath, members[f.BundlePath])
			}
			if err := checkHistoricalBridgeImportedInputs(root, batch, bad, members, bind); err == nil {
				t.Fatal("invalid retry Surface inventory accepted")
			}
		})
	}
	t.Run("missing-initial-archive", func(t *testing.T) {
		withoutArchive := t.TempDir()
		writeSnapshotSource(t, withoutArchive, initialReceiptPath, receiptBytes)
		if err := checkHistoricalBridgeImportedInputs(withoutArchive, batch, original, files, nil); err == nil {
			t.Fatal("retry accepted without the claimed initial archive")
		}
	})
	t.Run("ordinary-retry", func(t *testing.T) {
		ordinaryRoot := t.TempDir()
		ordinaryReceipt := receipt
		ordinaryReceipt.TaskKind = "translation-unit-revision"
		writeSnapshotSource(t, ordinaryRoot, initialReceiptPath, mustJSON(ordinaryReceipt))
		ordinary := original
		member := original.Files[1]
		ordinary.Files = []TransportBundleFile{member}
		if err := checkHistoricalBridgeImportedInputs(ordinaryRoot, batch, ordinary, files, nil); err == nil {
			t.Fatal("ordinary retry accepted a path-based member")
		}
		member.BundlePath = historicalBridgeSurfacePrefix + member.SHA256 + ".txt"
		ordinary.Files = []TransportBundleFile{member}
		if err := checkHistoricalBridgeImportedInputs(ordinaryRoot, batch, ordinary, map[string][]byte{member.BundlePath: files[original.Files[1].BundlePath]}, nil); err != nil {
			t.Fatal("ordinary retry lost content-addressed support", err)
		}
	})
}

func TestHistoricalBridgeFreshSurfaceResponseBoundary(t *testing.T) {
	const locale, batch, snapshot = "zh-CN", "chatgpt-zh-CN-079", "fresh-surface-for-independent-qc"
	root, c, ids := futureContentFixtureSize(t, 1)
	u, err := c.Unit(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	protected, err := prepareTranslationUnitInput(u, g)
	if err != nil {
		t.Fatal(err)
	}
	raw := canonicalizeRetranslationArtifactEOF([]byte(protected.Text))
	restored, failures := protected.restore(string(raw))
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	candidate := canonicalizeRetranslationArtifactEOF([]byte(restored))
	r := RetranslationBatchUnit{
		UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
		InputPath: "inputs/fixture.article", InputSHA256: sum(raw), ProtectedTokenCount: len(protected.Tokens),
		PreviousSnapshotID: "older-representation", RevisionFeedbackSource: "surface_review",
		RevisionAuthorizationID: "fresh-surface-reopen", PreviousRating: "A", PreviousFinding: "Prior Surface finding.",
	}
	base := "data/retranslation-runs/" + locale + "/" + batch + "/"
	manifest := RetranslationBatchManifest{
		SchemaVersion: 2, BatchID: batch, Locale: locale, ProtectionMode: "default",
		ArtifactEOF: retranslationArtifactEOFSingleLF, UnitKind: UnitKindPage, UnitCount: 1, Units: []RetranslationBatchUnit{r},
	}
	writeSnapshotSource(t, root, base+"manifest.json", mustJSON(manifest))
	writeSnapshotSource(t, root, base+r.InputPath, raw)
	const candidatePath, validationPath = "candidates/fixture.article", "validation/fixture.json"
	writeSnapshotSource(t, root, base+candidatePath, candidate)
	result := RetranslationProcessResult{
		SchemaVersion: retranslationProcessSchemaVersion, Locale: locale, BatchID: batch, UnitCount: 1, RestorePassed: 1, ValidationPassed: 1,
		Units: []RetranslationUnitResult{{UnitID: u.ID, UnitKind: u.Kind, Status: "passed", CandidatePath: candidatePath, ValidationPath: validationPath}},
	}
	writeSnapshotSource(t, root, base+"result.json", mustJSON(result))
	const surfaceRef = "data/quality-check-reopens/zh-CN/fresh-surface-reopen.json"
	entries := []TransportBundleEntry{
		{Path: "formal/manifest.json", Data: mustJSON(manifest)},
		{Path: "formal/" + r.InputPath, Data: raw},
		{Path: historicalBridgeSurfacePrefix + surfaceRef, Data: []byte("sealed audit context")},
	}
	paths := []string{base + "manifest.json", base + r.InputPath, surfaceRef}
	install := func(task string, attempt int, rawPath string) (string, string) {
		t.Helper()
		gm := GenerationBundleManifest{
			SchemaVersion: GenerationBundleSchemaVersion, Kind: "go-tour-i18n/generation-bundle",
			Locale: locale, BatchID: batch, TaskKind: task, UnitKind: u.Kind, Attempt: attempt,
			ExpectedOutputs: []GenerationBundleExpectedOutput{{UnitID: u.ID, BundlePath: "outputs/fixture.article", InstallPath: rawPath}},
		}
		var key strings.Builder
		for i, e := range entries {
			f := NewTransportBundleFile(e.Path, paths[i], e.Data)
			gm.Files = append(gm.Files, f)
			key.WriteString(f.BundlePath + "\x00" + f.SHA256 + "\x00")
		}
		gm.InputIdentitySHA256 = sum([]byte(key.String()))
		bundle, err := WriteDeterministicTransportBundle(mustJSON(gm), entries)
		if err != nil {
			t.Fatal(err)
		}
		receipt := GenerationResultBundleManifest{
			SchemaVersion: GenerationResultBundleSchemaVersion, Kind: "go-tour-i18n/generation-result-bundle",
			Locale: locale, BatchID: batch, TaskKind: task, Attempt: attempt, Provider: "chatgpt", Model: FormalChatGPTGenerationModel,
			GenerationBundleSHA256: sum(bundle), InputIdentitySHA256: gm.InputIdentitySHA256,
			GenerationManifest: NewTransportBundleFile("generation-manifest.json", "", mustJSON(gm)),
			Outputs:            []TransportBundleFile{NewTransportBundleFile(gm.ExpectedOutputs[0].BundlePath, "", raw)},
		}
		encoded, err := json.MarshalIndent(receipt, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		receiptPath, err := repositoryRelativePath(root, generationImportReceiptPath(filepath.Join(root, base), gm))
		if err != nil {
			t.Fatal(err)
		}
		archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
		writeSnapshotSource(t, root, receiptPath, append(encoded, '\n'))
		writeSnapshotSource(t, root, archivePath, bundle)
		writeSnapshotSource(t, root, base+rawPath, raw)
		return receiptPath, archivePath
	}
	initialReceipt, initialArchive := install(surfaceFreshGenerationTask, 1, "raw-responses/fixture.article")
	retryReceipt, retryArchive := install("translation-unit-retry", 2, "retries/fixture/attempt-002.article")

	glossaryPath := glossaryReviewGlossaryPath(locale)
	glossary, err := readSnapshotReferencedFile(root, glossaryPath)
	if err != nil {
		t.Fatal(err)
	}
	next := r
	next.PreviousSnapshotID, next.RevisionFeedbackSource = snapshot, "quality_check"
	next.RevisionAuthorizationID, next.PreviousRating, next.PreviousFinding = "", "C", "Independent QC finding."
	for _, tc := range []struct {
		name, rawPath string
		attempt       int
	}{
		{"initial", "raw-responses/fixture.article", 1},
		{"ordinary-retry", "retries/fixture/attempt-002.article", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := RetranslationValidation{
				SchemaVersion: retranslationProcessSchemaVersion, Locale: locale, BatchID: batch,
				UnitID: u.ID, UnitKind: u.Kind, SourceSHA256: u.SourceSHA256, InputPath: r.InputPath, RawResponsePath: tc.rawPath,
				CandidatePath: candidatePath, CandidateSHA256: sum(candidate), Attempt: tc.attempt, Status: "passed",
			}
			vBytes := mustJSON(v)
			writeSnapshotSource(t, root, base+validationPath, vBytes)
			s := QualityCheckSnapshotManifest{
				SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: snapshot, Locale: locale, UnitCount: 1, PageCount: 1,
				GlossaryPath: glossaryPath, GlossarySHA256: sum(glossary),
				Units: []QualityCheckSnapshotUnit{{
					Index: 1, UnitID: u.ID, UnitKind: u.Kind, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
					SelectedBatchID: batch, Attempt: tc.attempt, CandidatePath: base + candidatePath,
					CandidateSHA256: sum(candidate), ValidationPath: base + validationPath, ValidationSHA256: sum(vBytes),
				}},
			}
			snapshotDir := "data/quality-check-snapshots/" + locale + "/" + snapshot + "/"
			snapshotBytes := mustJSON(s)
			writeSnapshotSource(t, root, snapshotDir+"manifest.json", snapshotBytes)
			writeSnapshotSource(t, root, snapshotDir+"quality-check-results.json", mustJSON(QualityCheckResults{
				SchemaVersion: QualityCheckResultsSchemaVersion, EvidenceType: QualityCheckResultsEvidenceType,
				Locale: locale, SnapshotID: snapshot, SnapshotManifestSHA256: sum(snapshotBytes),
				ReviewerSession: "independent-fixture-reviewer", Rubric: TranslationQualityRubric, ResultCount: 1,
				Results: []QualityCheckResult{{Index: 1, UnitID: u.ID, Rating: next.PreviousRating, Finding: next.PreviousFinding}},
			}))
			// The older response representation cannot participate in this
			// import. Following it tries to read an out-of-fixture Snapshot.
			if _, lineage, err := inheritedBridgeOutput(root, c, g, locale, next); err != nil || lineage != nil {
				t.Fatalf("verified source-only boundary acquired historical lineage: %v, %v", lineage, err)
			}
			qc := []RetranslationBatchUnit{next}
			inputs, err := revisionGenerationInputs(root, c, locale, qc)
			if err != nil {
				t.Fatal("ordinary QC revision inputs", err)
			}
			if err := validateOrdinaryQCRevisionTemplates(root, c, g, &RetranslationBatchManifest{
				Locale: locale, ArtifactEOF: retranslationArtifactEOFSingleLF, Units: qc,
			}, inputs); err != nil {
				t.Fatal("ordinary QC response decoder", err)
			}
			bound := false
			for _, input := range inputs {
				if strings.HasPrefix(input.path, "formal/representation-lineage/") {
					t.Fatal("source-only predecessor supplied an inherited mapping")
				}
				if input.path == "formal/protected-candidates/fixture.article" {
					bound = input.repositoryPath == base+tc.rawPath && bytes.Equal(input.data, raw)
				}
			}
			if !bound {
				t.Fatal("ordinary QC did not bind the exact selected raw response")
			}
			for _, path := range []string{initialReceipt, initialArchive, retryReceipt, retryArchive, base + tc.rawPath} {
				if tc.attempt == 1 && (path == retryReceipt || path == retryArchive) {
					continue
				}
				t.Run("missing-"+filepath.Base(path), func(t *testing.T) {
					b, err := readSnapshotReferencedFile(root, path)
					if err != nil {
						t.Fatal(err)
					}
					defer writeSnapshotSource(t, root, path, b)
					if err := os.Remove(filepath.Join(root, path)); err != nil {
						t.Fatal(err)
					}
					if _, _, err := inheritedBridgeOutput(root, c, g, locale, next); err == nil {
						t.Fatalf("missing source-only provenance accepted: %s", path)
					}
				})
			}
		})
	}
}
