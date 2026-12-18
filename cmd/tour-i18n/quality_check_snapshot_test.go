package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/site"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestQC034ConsumedFreshRepresentationPreflight(t *testing.T) {
	scopeOnly := os.Getenv("GO_TOUR_QC034_SCOPE_ONLY") == "1"
	if os.Getenv("GO_TOUR_QC034_CONSUMED_PREFLIGHT") != "1" && !scopeOnly {
		t.Skip("requires local QC034, its successor receipt, and Batch 090 evidence")
	}
	testQC034ConsumedFreshRepresentation(t, scopeOnly, nil)
}

func TestQC035SnapshotCreateAndScope(t *testing.T) {
	path := os.Getenv("GO_TOUR_QC035_CREATE_PREFLIGHT")
	if path == "" {
		t.Skip("requires the trusted QC035 Preflight output and local Batch 090 evidence")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const trustedSHA = "98acebd50e99c0deb4bb94c9a21cf9c0ae462dc57900e3108553ca92fedfaab4"
	if contentidentity.SHA256Hex(b) != trustedSHA {
		t.Fatal("expected the trusted QC035 Preflight bytes")
	}
	var preflight struct {
		Manifest i18n.QualityCheckSnapshotManifest `json:"manifest"`
		Recorded bool                              `json:"recorded"`
		Mutation string                            `json:"mutation"`
	}
	if err := json.Unmarshal(b, &preflight); err != nil || preflight.Recorded || preflight.Mutation != "none" {
		t.Fatal("expected the successful read-only plan", err)
	}
	testQC034ConsumedFreshRepresentation(t, false, &preflight.Manifest)
}

func testQC034ConsumedFreshRepresentation(t *testing.T, scopeOnly bool, createExpected *i18n.QualityCheckSnapshotManifest) {
	t.Helper()
	defer contentidentity.BeginMemoization()()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	const (
		snapshot = "learn-docs-v1-qc-034"
		pkg      = "learn-docs-v1"
		locale   = "zh-CN"
		oldID    = "dd353848a883a0ce4efa4a6c72b49d08551f13701c8b98b35520092d45c6ebbe"
		newID    = "99bcfc67d240232a8ae7ad829fcd765e1343185e205b4e48c1f0605b72ed7be1"
	)
	probe := "engineering-qc034-consumed-successor-probe"
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	snapshotPath := "data/quality-check-snapshots/zh-CN/" + snapshot + "/manifest.json"
	oldBytes := read(snapshotPath)
	var old i18n.QualityCheckSnapshotManifest
	if err := json.Unmarshal(oldBytes, &old); err != nil || old.ConsumedFreshSurfaceAuthority == nil {
		t.Fatalf("missing original QC034 authority: %v", err)
	}
	receiptPath := old.ConsumedFreshSurfaceAuthority.Path
	receiptBytes := read(receiptPath)
	var m i18n.QualityCheckSnapshotManifest
	if createExpected != nil {
		probe, m = "learn-docs-v1-qc-035", *createExpected
	} else if scopeOnly {
		m = qc034ScopeFixture(t, old, probe, newID, read)
	} else {
		m = qc034ReadonlyPreflight(t, root, locale, probe, pkg)
	}
	if m.UnitCount != 51 || m.PageCount != 51 || m.ExampleCount != 0 || len(m.Units) != 51 ||
		m.ContentPackage == nil || m.ContentPackage.ID != pkg || len(m.ContentPackage.UnitIDs) != 51 ||
		!reflect.DeepEqual(m.ConsumedFreshSurfaceAuthority, old.ConsumedFreshSurfaceAuthority) {
		t.Fatal("preflight changed scope, receipt, or mutation mode")
	}
	for i, u := range m.Units {
		if i == 25 {
			if u.Index != 26 || old.Units[i].UnitID != oldID || u.UnitID != newID || m.ContentPackage.UnitIDs[i] != newID ||
				u.SelectedBatchID != "chatgpt-zh-CN-090" || u.SourcePath != old.Units[i].SourcePath || u.SourceSHA256 != old.Units[i].SourceSHA256 ||
				u.RepresentationReconciliation != nil {
				t.Fatal("Index 26 did not select the authorized fresh re-QC candidate", u)
			}
		} else if !reflect.DeepEqual(u, old.Units[i]) {
			t.Fatalf("unchanged candidate cannot carry at index %d", i+1)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "data/quality-check-snapshots", locale, probe)); !os.IsNotExist(err) {
		t.Fatal("readonly preflight created a Snapshot", err)
	}
	if !bytes.Equal(oldBytes, read(snapshotPath)) || !bytes.Equal(receiptBytes, read(receiptPath)) {
		t.Fatal("preflight changed historical evidence")
	}
	if createExpected != nil {
		t.Log("CREATE will independently prepare and check the trusted plan in an isolated repository")
	} else if scopeOnly {
		t.Log("scope-only: reusing the previously verified QC034 Preflight selection")
	} else {
		t.Log("preflight: 51 Pages, Batch 090 at Index 26, 50 exact unchanged candidates, mutation=none")
	}
	// Exercise the normal scope reader in an isolated copy. The Preflight
	// test installs its plan as a fixture. The CREATE test publishes it.
	var frozen sitecontent.HistoricalPageRepresentations
	if err := json.Unmarshal(read("docs/protected-representation-evidence/docs-entry-qc028-historical-representations.json"), &frozen); err != nil || frozen.Composition == nil {
		t.Fatal("missing historical Page composition", err)
	}
	bundle := frozen.Composition.Bundle
	const bundlePath = "zh-CN-integrated-surface-reviewer-9ecc0537191d9964.zip"
	if bundle.Path != bundlePath {
		t.Fatalf("historical Page composition references %q instead of %q", bundle.Path, bundlePath)
	}
	originalBundleSHA := contentidentity.SHA256Hex(read(bundle.Path))
	if originalBundleSHA != bundle.SHA256 {
		t.Fatalf("original Page composition Bundle SHA-256 = %s, historical reference = %s", originalBundleSHA, bundle.SHA256)
	}
	copyRoot := t.TempDir()
	for _, path := range []string{"data", "locales", "internal", "docs", "_content", "cmd", "production", "scripts", "go.mod", "go.sum", "AGENTS.md", "README.md", "README.en.md", "UPSTREAM_MANIFEST.tsv", bundle.Path} {
		if output, err := exec.Command("cp", "-a", "--reflink=auto", filepath.Join(root, path), copyRoot).CombinedOutput(); err != nil {
			t.Fatalf("copy scope fixture %s: %v: %s", path, err, output)
		}
	}
	copiedBundle, err := os.ReadFile(filepath.Join(copyRoot, bundle.Path))
	if err != nil {
		t.Fatal(err)
	}
	copiedBundleSHA := contentidentity.SHA256Hex(copiedBundle)
	if copiedBundleSHA != bundle.SHA256 {
		t.Fatalf("copied Page composition Bundle SHA-256 = %s, historical reference = %s", copiedBundleSHA, bundle.SHA256)
	}
	t.Logf("Page composition Bundle %s: original SHA-256=%s, copy SHA-256=%s", bundle.Path, originalBundleSHA, copiedBundleSHA)
	dir := filepath.Join(copyRoot, "data/quality-check-snapshots", locale, probe)
	if createExpected != nil {
		ok := t.Run("CREATE", func(t *testing.T) {
			t.Chdir(copyRoot)
			if err := run([]string{"quality-check", "snapshot", "--locale", locale, "--snapshot-id", probe, "--content-package", pkg}); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 || entries[0].Name() != "manifest.json" || !entries[0].Type().IsRegular() {
				t.Fatal("CREATE must publish only the manifest", err, entries)
			}
			b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			var actual i18n.QualityCheckSnapshotManifest
			if err := json.Unmarshal(b, &actual); err != nil || !reflect.DeepEqual(actual, m) {
				t.Fatal("CREATE manifest differs from the trusted Preflight", err)
			}
			if staging, err := filepath.Glob(filepath.Join(filepath.Dir(dir), "."+probe+".staging-*")); err != nil || len(staging) != 0 {
				t.Fatal("CREATE left staging", err, staging)
			}
			t.Logf("CREATE manifest matches all trusted Preflight fields, SHA-256=%s", contentidentity.SHA256Hex(b))
		})
		if !ok {
			return
		}
	} else {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	copyCatalog, err := i18n.BuildCatalog(copyRoot)
	if err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(copyRoot, copyCatalog); err != nil {
		t.Fatal(err)
	}
	sitecontent.AttachIntegratedSurfaceAuthority(copyCatalog)
	site.AttachPreviewFailureAuthority(copyCatalog)
	if err := copyCatalog.UseTranslationPackage(pkg); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(copyCatalog.TranslationScope, m.ContentPackage.UnitIDs) {
		t.Fatal("Scope fixture differs from the current ordered package")
	}
	scope, err := i18n.BuildQualityCheckScope(copyRoot, copyCatalog, i18n.QualityCheckScopeOptions{Locale: locale, SnapshotID: probe, PreviousSnapshotID: snapshot})
	if err != nil {
		t.Fatal(err)
	}
	if scope.SnapshotID != probe || scope.PreviousSnapshotID != snapshot || scope.UnitCount != 51 ||
		scope.ACount != 50 || scope.CarryForwardCount != 50 || len(scope.CarryForward) != 50 || scope.PendingCount != 1 || len(scope.Pending) != 1 ||
		scope.Pending[0].UnitID != newID || scope.Pending[0].Index != 26 || scope.Pending[0].BatchID != "chatgpt-zh-CN-090" ||
		scope.Pending[0].Rating != "" || scope.Pending[0].RequiredAction != i18n.QualityCheckActionRequired || scope.ReadyForFinalization {
		t.Fatalf("unexpected QC scope: snapshot=%s previous=%s units=%d A=%d carry=%d pending=%+v", scope.SnapshotID, scope.PreviousSnapshotID, scope.UnitCount, scope.ACount, scope.CarryForwardCount, scope.Pending)
	}
	for i, carried := range scope.CarryForward {
		index := i
		if index >= 25 {
			index++
		}
		u := old.Units[index]
		if carried.Index != u.Index || carried.UnitID != u.UnitID || carried.BatchID != u.SelectedBatchID || carried.Rating != "A" || carried.FromSnapshotID == "" {
			t.Fatalf("Index %d did not retain its exact predecessor A: %+v", u.Index, carried)
		}
	}
	t.Log("scope: 51 Units, 50 carried A, Index 26 pending independent re-QC")
	for _, path := range []string{m.Units[25].CandidatePath, m.Units[25].ValidationPath} {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			original := read(path)
			local := filepath.Join(copyRoot, path)
			if err := os.WriteFile(local, append(bytes.Clone(original), ' '), 0644); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.WriteFile(local, original, 0644); err != nil {
					t.Error(err)
				}
			}()
			if _, err := i18n.BuildQualityCheckScope(copyRoot, copyCatalog, i18n.QualityCheckScopeOptions{Locale: locale, SnapshotID: probe, PreviousSnapshotID: snapshot}); err == nil {
				t.Fatal("edited successor evidence was accepted")
			}
		})
	}
	if !bytes.Equal(oldBytes, read(snapshotPath)) || !bytes.Equal(receiptBytes, read(receiptPath)) {
		t.Fatal("Scope changed historical evidence")
	}
	if _, err := os.Lstat(filepath.Join(root, "data/quality-check-snapshots", locale, probe)); !os.IsNotExist(err) {
		t.Fatal("isolated acceptance changed its source repository", err)
	}
}

func qc034ReadonlyPreflight(t *testing.T, root, locale, probe, pkg string) i18n.QualityCheckSnapshotManifest {
	t.Helper()
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	sitecontent.AttachIntegratedSurfaceAuthority(c)
	site.AttachPreviewFailureAuthority(c)
	out, err := os.Create(filepath.Join(t.TempDir(), "preflight.json"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	err = qualityCheckSnapshotCommand(root, c, []string{"--locale", locale, "--snapshot-id", probe, "--content-package", pkg, "--preflight"})
	os.Stdout = stdout
	if closeErr := out.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Manifest i18n.QualityCheckSnapshotManifest `json:"manifest"`
		Recorded bool                              `json:"recorded"`
		Mutation string                            `json:"mutation"`
	}
	if err := json.Unmarshal(b, &result); err != nil || result.Recorded || result.Mutation != "none" {
		t.Fatal("preflight did not produce a read-only plan", err)
	}
	return result.Manifest
}

// Reuse the accepted Preflight selection using the 50 exact original rows
// and the single installed Batch 090 result. Scope still verifies all lineage.
func qc034ScopeFixture(t *testing.T, original i18n.QualityCheckSnapshotManifest, probe, successor string, read func(string) []byte) i18n.QualityCheckSnapshotManifest {
	t.Helper()
	const batch = "chatgpt-zh-CN-090"
	base := "data/retranslation-runs/" + original.Locale + "/" + batch + "/"
	var result i18n.RetranslationProcessResult
	if err := json.Unmarshal(read(base+"result.json"), &result); err != nil || result.BatchID != batch || result.Locale != original.Locale ||
		len(result.Units) != 1 || result.Units[0].UnitID != successor || result.Units[0].Status != "passed" {
		t.Fatal("expected the single installed Batch 090 result", err)
	}
	row := result.Units[0]
	vb := read(base + row.ValidationPath)
	candidateSHA := contentidentity.SHA256Hex(read(base + row.CandidatePath))
	var v i18n.RetranslationValidation
	if err := json.Unmarshal(vb, &v); err != nil || v.BatchID != batch || v.Locale != original.Locale || v.UnitID != successor ||
		v.Status != "passed" || v.Attempt != 1 || v.CandidatePath != row.CandidatePath || v.CandidateSHA256 != candidateSHA {
		t.Fatal("expected the exact installed Batch 090 validation", err)
	}
	if len(original.Units) != 51 || original.ContentPackage == nil || len(original.ContentPackage.UnitIDs) != 51 {
		t.Fatal("expected the original 51-Page QC034 Snapshot")
	}
	m := original
	m.SnapshotID = probe
	m.Units = append([]i18n.QualityCheckSnapshotUnit(nil), original.Units...)
	binding := *original.ContentPackage
	binding.UnitIDs = append([]string(nil), binding.UnitIDs...)
	binding.UnitIDs[25] = successor
	m.ContentPackage = &binding
	u := &m.Units[25]
	if v.SourceSHA256 != u.SourceSHA256 || row.UnitKind != u.UnitKind || u.RepresentationReconciliation != nil {
		t.Fatal("Batch 090 did not retain the original Index 26 source identity")
	}
	u.UnitID, u.SelectedBatchID, u.Attempt = successor, batch, v.Attempt
	u.CandidatePath, u.CandidateSHA256 = base+row.CandidatePath, candidateSHA
	u.ValidationPath, u.ValidationSHA256 = base+row.ValidationPath, contentidentity.SHA256Hex(vb)
	return m
}

func TestQualityCheckSnapshotExplicitPackageCLI(t *testing.T) {
	args := []string{"quality-check", "snapshot", "--locale", "zh-CN", "--snapshot-id", "new-id", "--content-package", "site-v2-shell", "--preflight"}
	pkg, remaining, err := parseTranslationContentPackageArgs(args)
	if err != nil || pkg != "" || !reflect.DeepEqual(args, remaining) {
		t.Fatal("dispatcher consumed Snapshot's explicit flag", pkg, remaining, err)
	}
	o, preflight, err := parseQualityCheckSnapshotOptions(remaining[2:])
	if err != nil || !preflight || o.ContentPackage != "site-v2-shell" || o.SnapshotID != "new-id" {
		t.Fatal(o, preflight, err)
	}
	_, prefixed, err := parseTranslationContentPackageArgs([]string{"--content-package", "site-v2-shell", "quality-check", "snapshot", "--locale", "zh-CN", "--snapshot-id", "new-id"})
	if err != nil {
		t.Fatal(err)
	}
	prefixOptions, _, err := parseQualityCheckSnapshotOptions(prefixed[2:])
	if err != nil || prefixOptions.ContentPackage != "site-v2-shell" {
		t.Fatal("legacy prefix became hidden scope", prefixOptions, err)
	}
	o, preflight, err = parseQualityCheckSnapshotOptions([]string{"--locale", "zh-CN", "--snapshot-id", "site-v2-shell-qc-003"})
	if err != nil || preflight || o.ContentPackage != "" {
		t.Fatal("Snapshot ID inferred package", o, err)
	}
	base := []string{"--locale", "zh-CN", "--snapshot-id", "new-id"}
	const prior = "data/translation-authorizations/zh-CN/scope/prior/identity.json"
	o, preflight, err = parseQualityCheckSnapshotOptions(append(append([]string{}, base...), "--source-predecessor", prior, "--preflight"))
	if err != nil || !preflight || o.SourcePredecessor != prior {
		t.Fatal("source predecessor did not reach Snapshot preflight", o, err)
	}
	for _, extra := range [][]string{
		{"--content-package", ""}, {"--content-package", "first", "--content-package", "second"},
		{"--source-predecessor", ""}, {"--source-predecessor", "/tmp/authorization.json"}, {"--source-predecessor", "../authorization.json"},
		{"--source-predecessor", prior, "--source-predecessor", prior},
		{"--unit-id", "arbitrary"}, {"--id", "arbitrary"}, {"--limit", "1"}, {"--start-index", "1"}, {"--unit-kind", "page"}, {"--apply"}, {"--record"}, {"unexpected"},
	} {
		if _, _, err := parseQualityCheckSnapshotOptions(append(append([]string{}, base...), extra...)); err == nil {
			t.Fatal("unsafe/partial/ambiguous CLI accepted", extra)
		}
	}
	c := &i18n.Catalog{TranslationScope: []string{"hidden"}}
	if err := qualityCheckSnapshotCommand(t.TempDir(), c, base); err == nil || !strings.Contains(err.Error(), "no hidden scope") {
		t.Fatal("omitted package inherited caller state", err)
	}
	doc, err := os.ReadFile("../../docs/RETRANSLATION_RUNBOOK.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"Candidate Snapshot command contract", "COMMAND", "OPERATION", "INPUT_KIND", "INPUT_PATH_CONTRACT", "MUTATION_EXPECTATION", "IDEMPOTENCE", "CURRENTNESS_CHECK", "PRIOR_OR_CAS", "SUCCESS_STOP", "FAILURE_STOP", "site-v2-shell-qc-003"} {
		if !strings.Contains(string(doc), field) {
			t.Error("canonical Snapshot contract missing", field)
		}
	}
}

func TestFullRereviewSnapshotCLI(t *testing.T) {
	base := []string{"--locale", "zh-CN", "--snapshot-id", "new-review", "--content-package", "learn-docs-v1"}
	o, preflight, err := parseQualityCheckSnapshotOptions(append(append([]string{}, base...), "--previous-snapshot-id", "finalized", "--full-rereview", "--preflight"))
	if err != nil || !preflight || !o.FullRereview || o.PreviousSnapshotID != "finalized" || o.ContentPackage != "learn-docs-v1" {
		t.Fatal(o, preflight, err)
	}
	for _, extra := range [][]string{
		{"--full-rereview"},
		{"--full-rereview", "--previous-snapshot-id", "finalized", "--source-predecessor", "data/old.json"},
		{"--previous-snapshot-id", "finalized", "--source-predecessor", "data/old.json"},
		{"--previous-snapshot-id", "finalized", "--previous-snapshot-id", "other", "--full-rereview"},
		{"--previous-snapshot-id", ""},
	} {
		if _, _, err := parseQualityCheckSnapshotOptions(append(append([]string{}, base...), extra...)); err == nil {
			t.Fatal("ambiguous full rereview accepted", extra)
		}
	}
}

// Opt-in readonly proof of the real current Homepage successor. No import,
// process, Snapshot publication or QC action; output goes only to /tmp.
func TestPackageSnapshotCurrentRepositoryPreflight(t *testing.T) {
	out := os.Getenv("GO_TOUR_PACKAGE_SNAPSHOT_PREFLIGHT")
	if out == "" {
		t.Skip("explicit /tmp readonly proof destination required")
	}
	if !strings.HasPrefix(filepath.Clean(out), "/tmp/") {
		t.Fatal("evidence must be outside the repository")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	done := contentidentity.BeginMemoization()
	defer done()
	current, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	c, err := i18n.ReadCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := i18n.HydrateCatalogSources(c, current); err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	sitecontent.AttachIntegratedSurfaceAuthority(c)
	site.AttachPreviewFailureAuthority(c)
	f, err := os.Create(filepath.Join(out, "real-preflight.json"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = f
	err = qualityCheckSnapshotCommand(root, c, []string{"--locale", "zh-CN", "--snapshot-id", "site-v2-shell-qc-004", "--content-package", "site-v2-shell", "--preflight"})
	os.Stdout = stdout
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Manifest i18n.QualityCheckSnapshotManifest `json:"manifest"`
		Recorded bool                              `json:"recorded"`
		Mutation string                            `json:"mutation"`
	}
	b, err := os.ReadFile(filepath.Join(out, "real-preflight.json"))
	if err != nil || json.Unmarshal(b, &result) != nil {
		t.Fatal("invalid preflight result", err)
	}
	m := result.Manifest
	if result.Recorded || result.Mutation != "none" || m.ContentPackage == nil || m.ContentPackage.ID != "site-v2-shell" || m.UnitCount != 1 || m.PageCount != 1 || m.ExampleCount != 0 || m.Units[0].UnitID != "f4365d05fcff295676c0964f81058e6485bb0361f8440cbf243220a6acc1e97d" {
		t.Fatal("wrong current package selection", m)
	}
	if _, err := os.Stat(filepath.Join(root, "data/quality-check-snapshots/zh-CN/site-v2-shell-qc-004")); !os.IsNotExist(err) {
		t.Fatal("preflight created real 004")
	}
	for _, id := range []string{"site-v2-shell-qc-001", "site-v2-shell-qc-002", "site-v2-shell-qc-003"} {
		path := filepath.Join(root, "data/quality-check-snapshots/zh-CN", id, "manifest.json")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var legacy i18n.QualityCheckSnapshotManifest
		if err := contentidentity.StrictJSON(b, &legacy); err != nil || legacy.SnapshotID != id || legacy.ContentPackage != nil {
			t.Fatal("legacy Snapshot schema became unreadable", id, err)
		}
	}
	t.Logf("readonly current shell selection PASS: Units=%d Unit=%s mutation=none", m.UnitCount, m.Units[0].UnitID)
}
