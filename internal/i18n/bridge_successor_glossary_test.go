package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestHistoricalBridgeAdoptedSource(t *testing.T) {
	const source = "_content/doc/fixture.md"
	old, current := []byte("old frozen source\n"), []byte("current adopted source\n")
	history := sourcestorage.HistoryReference(old)
	for _, mode := range []string{"unchanged", "adopted", "missing-history", "tampered-history", "unsafe-history", "no-adoption", "pending-adoption", "unrelated-path", "immutable-dependency"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			base := contentidentity.Reference{Path: source, SHA256: sum(current)}
			m := sourcestorage.FrozenSourceManifest{
				Schema: sourcestorage.ManifestSchema, Repository: "https://github.com/golang/website.git", Commit: strings.Repeat("a", 40),
				Files:    []sourcestorage.FrozenSourceFile{{Path: source, UpstreamPath: source, GitMode: "100644", LocalMode: 0644, Role: "website-source", Classification: "upstream-exact", Size: int64(len(current)), SHA256: base.SHA256, UpstreamSHA256: base.SHA256, UpstreamBlob: strings.Repeat("b", 40), Provenance: "fixture"}},
				Legacy:   sourcestorage.LegacySourceSubset{Path: sourcestorage.LegacyZIPPath, SHA256: history.SHA256, Encoding: "go-zip-deflate-0644-v1", Paths: []string{source}},
				Adoption: &sourcestorage.AdoptedProjection{PredecessorManifest: history, LegacyManifest: history, LegacyScope: base, Scope: history, PageRegistry: base},
			}
			if mode == "no-adoption" {
				m.Adoption, m.Commit = nil, sourcestorage.UpstreamCommit
			}
			sourcestorage.SealManifest(&m)
			encoded, err := sourcestorage.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			writeSnapshotSource(t, root, sourcestorage.ManifestPath, encoded)
			writeSnapshotSource(t, root, source, current)
			writeSnapshotSource(t, root, history.Path, old)
			ref := GlossaryArchiveReference{Path: source, SHA256: history.SHA256}
			switch mode {
			case "unchanged":
				writeSnapshotSource(t, root, source, old)
			case "missing-history", "unsafe-history":
				if err := os.Remove(filepath.Join(root, history.Path)); err != nil {
					t.Fatal(err)
				}
				if mode == "unsafe-history" {
					writeSnapshotSource(t, root, "unrelated.md", old)
					if err := os.Symlink(filepath.Join(root, "unrelated.md"), filepath.Join(root, history.Path)); err != nil {
						t.Fatal(err)
					}
				}
			case "tampered-history":
				writeSnapshotSource(t, root, history.Path, current)
			case "pending-adoption":
				writeSnapshotSource(t, root, sourcestorage.MigrationLock, []byte("pending"))
			case "unrelated-path", "immutable-dependency":
				ref.Path = "unrelated.md"
				if mode == "immutable-dependency" {
					ref.Path = "data/quality-check-reopens/zh-CN/fixture.json"
				}
				writeSnapshotSource(t, root, ref.Path, current)
			}
			lineage := bridgeResponseLineage{Dependencies: []GlossaryArchiveReference{ref}}
			before := mustJSON(lineage)
			resolved, got, err := readHistoricalBridgeReference(root, "zh-CN", ref)
			wantPass := mode == "unchanged" || mode == "adopted"
			if (err == nil) != wantPass || (lineage.check(root, "zh-CN") == nil) != wantPass {
				t.Fatalf("unexpected historical source result: %v", err)
			}
			if wantPass {
				wantPath := source
				if mode == "adopted" {
					wantPath = history.Path
				}
				if resolved.Path != wantPath || resolved.SHA256 != ref.SHA256 || !bytes.Equal(got, old) {
					t.Fatal("wrong exact source history binding")
				}
			}
			if !bytes.Equal(before, mustJSON(lineage)) {
				t.Fatal("frozen lineage rewritten")
			}
		})
	}
}

func TestHistoricalBridgeFrozenGlossary(t *testing.T) {
	old := []byte("locale: zh-CN\nmandatory:\n  Go: Go\n")
	sha := sum(old)
	canonical := glossaryReviewGlossaryPath("zh-CN")
	archive, err := glossaryArchivePath("zh-CN", sha)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"same-current", "legal-successor", "missing-archive", "tampered-archive",
		"wrong-filename", "other-locale-archive", "arbitrary-same-hash",
		"archive-symlink", "archive-parent-symlink", "archive-directory",
		"wrong-frozen-sha", "wrong-archive-ref", "wrong-locale-ref", "other-dependency-drift",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeSnapshotSource(t, root, canonical, old)
			writeSnapshotSource(t, root, archive, old)
			receipt := []byte("immutable bridge receipt fixture\n")
			bridge := GlossaryArchiveReference{Path: "data/quality-check-reopens/zh-CN/fixture.json", SHA256: sum(receipt)}
			writeSnapshotSource(t, root, bridge.Path, receipt)
			lineage := bridgeResponseLineage{Bridge: bridge, Dependencies: []GlossaryArchiveReference{bridge, {Path: canonical, SHA256: sha}}}
			if name != "same-current" {
				writeSnapshotSource(t, root, canonical, append(bytes.Clone(old), []byte("# current successor\n")...))
			}
			removeArchive := func() {
				t.Helper()
				if err := os.Remove(filepath.Join(root, archive)); err != nil {
					t.Fatal(err)
				}
			}
			switch name {
			case "missing-archive":
				removeArchive()
			case "tampered-archive":
				writeSnapshotSource(t, root, archive, append(bytes.Clone(old), ' '))
			case "wrong-filename", "other-locale-archive", "arbitrary-same-hash":
				removeArchive()
				path := "unrelated/" + sha + ".yaml"
				if name == "wrong-filename" {
					path = "data/glossary-history/zh-CN/" + strings.Repeat("0", 64) + ".yaml"
				} else if name == "other-locale-archive" {
					path = "data/glossary-history/fr-FR/" + sha + ".yaml"
				}
				writeSnapshotSource(t, root, path, old)
			case "archive-symlink":
				removeArchive()
				writeSnapshotSource(t, root, "unrelated.yaml", old)
				if err := os.Symlink(filepath.Join(root, "unrelated.yaml"), filepath.Join(root, archive)); err != nil {
					t.Fatal(err)
				}
			case "archive-parent-symlink":
				parent := filepath.Join(root, "data/glossary-history/zh-CN")
				if err := os.Rename(parent, parent+"-saved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(parent+"-saved", parent); err != nil {
					t.Fatal(err)
				}
			case "archive-directory":
				removeArchive()
				if err := os.Mkdir(filepath.Join(root, archive), 0700); err != nil {
					t.Fatal(err)
				}
			case "wrong-frozen-sha":
				lineage.Dependencies[1].SHA256 = strings.Repeat("0", 64)
			case "wrong-archive-ref":
				lineage.Dependencies[1].Path = "data/glossary-history/zh-CN/" + strings.Repeat("0", 64) + ".yaml"
				writeSnapshotSource(t, root, lineage.Dependencies[1].Path, old)
			case "wrong-locale-ref":
				lineage.Dependencies[1].Path = glossaryReviewGlossaryPath("fr-FR")
				writeSnapshotSource(t, root, lineage.Dependencies[1].Path, old)
			case "other-dependency-drift":
				writeSnapshotSource(t, root, bridge.Path, append(bytes.Clone(receipt), ' '))
				writeSnapshotSource(t, root, "unrelated-same-hash.json", receipt)
			}
			before := mustJSON(lineage)
			err := lineage.check(root, "zh-CN")
			wantPass := name == "same-current" || name == "legal-successor"
			if (err == nil) != wantPass {
				t.Fatalf("pass=%v, error=%v", wantPass, err)
			}
			if !bytes.Equal(before, mustJSON(lineage)) {
				t.Fatal("historical lineage bytes changed")
			}
			if wantPass {
				resolved, b, err := readHistoricalBridgeReference(root, "zh-CN", lineage.Dependencies[1])
				if err != nil || resolved.Path != archive || resolved.SHA256 != sha || !bytes.Equal(b, old) {
					t.Fatal("historical proof did not bind exact immutable archive", resolved, err)
				}
				got, err := os.ReadFile(filepath.Join(root, bridge.Path))
				if err != nil || !bytes.Equal(got, receipt) {
					t.Fatal("historical receipt bytes changed", err)
				}
			}
		})
	}
}

func TestHistoricalBridgeGlossaryCurrentAuthorization(t *testing.T) {
	root, c, inputs := finalizedCompositionFixture(t)
	old, err := readCompatibilityFile(root, glossaryReviewGlossaryPath("zh-CN"))
	if err != nil {
		t.Fatal(err)
	}
	lineage := bridgeResponseLineage{Dependencies: []GlossaryArchiveReference{{Path: glossaryReviewGlossaryPath("zh-CN"), SHA256: sum(old)}}}
	checkpointGlossary(t, root, "\n# legitimate later current glossary\n", "bridge-current-review")
	if err := lineage.check(root, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	current, _ := readCompatibilityFile(root, glossaryReviewGlossaryPath("zh-CN"))
	p, _, err := ComposeFinalizedTranslationPackage(root, c, "zh-CN", inputs)
	if err != nil {
		t.Fatal("compatible successor composition", err)
	}
	for _, a := range p.Assessments {
		if !a.Ready() || a.Glossary.Path != glossaryReviewGlossaryPath("zh-CN") || a.Glossary.SHA256 != sum(current) || a.Glossary.SHA256 == sum(old) || !strings.Contains(a.UnifiedReview.Path, "bridge-current-review") {
			t.Fatal("current authorization used historical glossary or Review", a.Glossary, a.UnifiedReview)
		}
	}
	writeSnapshotSource(t, root, glossaryReviewGlossaryPath("zh-CN"), append(current, []byte("# unreviewed change\n")...))
	if err := lineage.check(root, "zh-CN"); err != nil {
		t.Fatal("historical decoder inherited current Review gate", err)
	}
	if _, _, err := ComposeFinalizedTranslationPackage(root, c, "zh-CN", inputs); err == nil {
		t.Fatal("current authorization fell back to historical glossary/Review")
	}
}
