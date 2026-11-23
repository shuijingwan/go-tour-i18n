package sitecontent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestDocsEntryFreshGenerationAdmissionReadonly(t *testing.T) {
	out := os.Getenv("GO_TOUR_FRESH_GENERATION_PROOF")
	if out == "" {
		t.Skip("explicit bounded engineering proof directory required")
	}
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	ref := func(path string) i18n.GlossaryArchiveReference {
		t.Helper()
		b, err := readRegular(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return i18n.GlossaryArchiveReference{Path: path, SHA256: digest(b)}
	}
	snapshot := ref("data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-028/manifest.json")
	o := i18n.RepresentationRevisionOptions{FreshGeneration: true, UnitID: "43d6ed909ba63bed19612b52dadf0a1ba70d2e1231a25a381a7dfa49b3b2098c", ReopenID: "docs-entry-qc028-fresh-doc-root", Reconciliation: i18n.RepresentationReconciliationOptions{Locale: "zh-CN", Package: "learn-docs-v1", ReconciliationID: "docs-entry-qc028-copypaste-successors", PreviousSnapshotID: "learn-docs-v1-qc-028", SnapshotSHA256: snapshot.SHA256, HistoricalDocuments: ref(docsEntryCompositionHistorical), Impact: ref(docsEntryCompositionImpact)}}
	r, path, err := i18n.PrepareRepresentationRevision(root, c, o)
	if err != nil {
		t.Fatal("fresh Generation admission", err)
	}
	if r.UnitCount != 1 || r.Units[0].UnitID != o.UnitID || r.ReplacementContext.Machine.FreshGeneration == nil {
		t.Fatal("wrong fresh authority")
	}
	if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
		t.Fatal("readonly proof wrote receipt", err)
	}
	b, _ := Encode(r)
	if err := os.WriteFile(filepath.Join(out, "fresh-generation-authority.json"), b, 0644); err != nil {
		t.Fatal(err)
	}
	t.Log("FRESH_GENERATION_ADMISSION=PASS; recorded=false mutation=none")
}
