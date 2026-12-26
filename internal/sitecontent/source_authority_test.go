package sitecontent

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestRepoLocalFrozenGitArchiveMetadata(t *testing.T) {
	h := &tar.Header{Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header", PAXRecords: map[string]string{"comment": UpstreamCommit}}
	if err := verifyFrozenGitArchiveMetadata(h); err != nil {
		t.Fatal(err)
	}
	h.PAXRecords["comment"] = strings.Repeat("0", 40)
	if err := verifyFrozenGitArchiveMetadata(h); err == nil {
		t.Fatal("archive from another commit accepted")
	}
}

func sourceAuthorityFixture(t *testing.T) (string, FrozenSourceManifest, []byte) {
	t.Helper()
	root := t.TempDir()
	m := FrozenSourceManifest{Schema: sourceManifestSchema, Repository: "https://github.com/golang/website.git", Commit: UpstreamCommit, Files: []FrozenSourceFile{}, Legacy: LegacySourceSubset{Path: SnapshotPath, Encoding: "go-zip-deflate-0644-v1", Paths: []string{"_content/doc/tutorial/index.html", "internal/web/page.go"}}}
	payloads := map[string][]byte{"_content/doc/tutorial/index.html": []byte("<h1>Frozen source</h1>\n"), "internal/web/page.go": []byte("package web\n"), "_content/images/unregistered.bin": {0, 1, 255}}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, p := range m.Legacy.Paths {
		h := &zip.FileHeader{Name: p, Method: zip.Deflate}
		h.SetMode(0644)
		w, _ := z.CreateHeader(h)
		w.Write(payloads[p])
	}
	z.Close()
	m.Legacy.SHA256 = digest(out.Bytes())
	for p, b := range payloads {
		name := adoptedSourcePath(p)
		writeFixture(t, root, name, b)
		m.Files = append(m.Files, FrozenSourceFile{Path: name, UpstreamPath: p, GitMode: "100644", LocalMode: 0644, Classification: "upstream-exact", Role: sourceRole(p), Size: int64(len(b)), SHA256: digest(b), UpstreamSHA256: digest(b), UpstreamBlob: strings.Repeat("1", 40), Provenance: "synthetic test Git object"})
	}
	sealSourceManifest(&m)
	b, _ := Encode(m)
	writeFixture(t, root, SourceManifestPath, b)
	return root, m, out.Bytes()
}

func TestRepoLocalFrozenSourceSubsetAndIntegrity(t *testing.T) {
	root, m, legacy := sourceAuthorityFixture(t)
	got, err := ReadSourceSnapshot(root)
	if err != nil || !bytes.Equal(got, legacy) {
		t.Fatal("no physical ZIP should be required", err)
	}
	if _, err := CheckFrozenSources(root); err != nil {
		t.Fatal(err)
	}
	// Package currentness must not depend on an unrelated mirror asset. The full
	// adoption integrity checker still catches its corruption.
	writeFixture(t, root, "_content/images/unregistered.bin", []byte("changed unrelated asset"))
	if got, err := ReadSourceSnapshot(root); err != nil || !bytes.Equal(got, legacy) {
		t.Fatal("unrelated asset made registered package stale", err)
	}
	if _, err := CheckFrozenSources(root); err == nil {
		t.Fatal("complete mirror integrity accepted changed asset")
	}
	writeFixture(t, root, "_content/doc/tutorial/index.html", []byte("changed registered source"))
	if _, err := ReadSourceSnapshot(root); err == nil {
		t.Fatal("registered source drift accepted")
	}
	writeFixture(t, root, "_content/doc/tutorial/index.html", []byte("<h1>Frozen source</h1>\n"))
	m.Legacy.SHA256 = digest([]byte("different legacy identity"))
	sealSourceManifest(&m)
	b, _ := Encode(m)
	writeFixture(t, root, SourceManifestPath, b)
	if _, err := ReadSourceSnapshot(root); err == nil {
		t.Fatal("unproven legacy digest accepted")
	}
}

func TestAdoptedScopePresentationOwnership(t *testing.T) {
	for _, tc := range []struct {
		path, kind, origin, role, classification string
		presentation                             bool
	}{
		{"_content/tour/static/css/fixture.css", "asset", "repository", "project-runtime", "project-owned", true},
		{"_content/tour/static/js/fixture.js", "asset", "repository", "runtime-script", "upstream-exact", true},
		{"_content/tour/static/partials/fixture.html", "asset", "repository", "website-source", "upstream-exact", true},
		{"_content/tour/fixture.article", "page", "repository", "website-source", "upstream-exact", false},
		{"_content/tour/basics/fixture.go", "asset", "repository", "asset", "upstream-exact", false},
		{"_content/doc/fixture.md", "page", "frozen-upstream", "website-source", "upstream-exact", false},
		{"_content/doc/fixture.css", "asset", "frozen-upstream", "project-runtime", "project-override", false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			root := t.TempDir()
			old, updated := []byte("enrolled source\n"), []byte("current source\n")
			writeFixture(t, root, tc.path, updated)
			s := Source{Path: tc.path, Kind: tc.kind, Origin: tc.origin, Package: "tour-v1", SHA256: digest(old)}
			f := FrozenSourceFile{Path: tc.path, Role: tc.role, Classification: tc.classification, SHA256: digest(old), Size: int64(len(old)), LocalMode: 0644}
			presentation := adoptedScopePresentation(s, f)
			if presentation != tc.presentation {
				t.Fatalf("presentation owner: got %v, want %v", presentation, tc.presentation)
			}
			if err := checkAdoptedScopeFile(root, f, s.SHA256, presentation); (err == nil) != tc.presentation {
				t.Fatalf("adopted scope currentness: %v", err)
			}
			if !presentation {
				return
			}
			if err := checkAdoptedScopeFile(root, f, s.SHA256, false); err == nil {
				t.Fatal("exact source dependency accepted changed bytes")
			}
			if f.Classification == "upstream-exact" {
				if err := checkAdoptedScopeFile(root, f, digest(updated), true); err == nil {
					t.Fatal("presentation accepted mismatched enrolled provenance")
				}
			}
			name := pathJoin(root, tc.path)
			if err := os.Chmod(name, 0755); err != nil {
				t.Fatal(err)
			}
			if err := checkAdoptedScopeFile(root, f, s.SHA256, true); err == nil {
				t.Fatal("presentation accepted changed executable mode")
			}
			if err := os.Remove(name); err != nil {
				t.Fatal(err)
			}
			if err := checkAdoptedScopeFile(root, f, s.SHA256, true); err == nil {
				t.Fatal("presentation accepted missing registered path")
			}
			target := pathJoin(root, "target")
			writeFixture(t, root, "target", updated)
			if err := os.Symlink(target, name); err != nil {
				t.Fatal(err)
			}
			if err := checkAdoptedScopeFile(root, f, s.SHA256, true); err == nil {
				t.Fatal("presentation accepted symlink")
			}
		})
	}
}

func TestRepoLocalFrozenSourceManifestFailClosed(t *testing.T) {
	root, original, _ := sourceAuthorityFixture(t)
	for _, kind := range []string{"duplicate", "traversal", "classification", "role", "commit", "legacy-duplicate", "unproven-override", "mode"} {
		t.Run(kind, func(t *testing.T) {
			b, _ := Encode(original)
			var m FrozenSourceManifest
			if err := StrictJSON(b, &m); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "duplicate":
				m.Files = append(m.Files, m.Files[0])
			case "traversal":
				m.Files[0].Path = "_content/../outside"
			case "classification":
				m.Files[0].Classification = "unknown"
			case "role":
				m.Files[0].Role = "unknown"
			case "commit":
				m.Commit = strings.Repeat("2", 40)
			case "legacy-duplicate":
				m.Legacy.Paths = append(m.Legacy.Paths, m.Legacy.Paths[0])
			case "unproven-override":
				m.Files[0].Classification = "project-override"
			case "mode":
				m.Files[0].GitMode = "120000"
			}
			sealSourceManifest(&m)
			if err := validateSourceManifest(m); err == nil {
				t.Fatal("invalid manifest accepted")
			}
		})
	}
	b, _ := Encode(original)
	for _, raw := range [][]byte{
		bytes.Replace(b, []byte(`"schema":`), []byte(`"unknown":true,"schema":`), 1),
		bytes.Replace(b, []byte(`"schema":`), []byte(`"schema":"duplicate","schema":`), 1),
		append(bytes.Clone(b), []byte("{}")...),
	} {
		writeFixture(t, root, SourceManifestPath, raw)
		if _, err := loadSourceManifest(root); err == nil {
			t.Fatal("non-strict JSON accepted")
		}
	}
}

func TestRepoLocalFrozenSourceSymlinkAndPendingMutation(t *testing.T) {
	root, _, _ := sourceAuthorityFixture(t)
	p := pathJoin(root, "_content/doc/tutorial/index.html")
	if err := os.Rename(p, p+".saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p+".saved", p); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSourceSnapshot(root); err == nil {
		t.Fatal("symlink accepted")
	}
	writeFixture(t, root, sourceMigrationLock, []byte("pending"))
	if _, err := ReadSourceSnapshot(root); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
		t.Fatal("pending migration did not fail closed", err)
	}
}

func TestRepoLocalSourceInstallNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	p := "_content/js/playground.js"
	before := []byte("intentional project override")
	writeFixture(t, root, p, before)
	if err := installSourceFile(root, p, []byte("upstream"), 0644); err == nil {
		t.Fatal("collision overwritten")
	}
	got, _ := readRegular(root, p)
	if !bytes.Equal(before, got) {
		t.Fatal("existing source changed")
	}
	if err := installSourceFile(root, "_content/new-script", []byte("binary\x00"), 0755); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(pathJoin(root, "_content/new-script"))
	if info.Mode().Perm() != 0755 {
		t.Fatal("Git executable mode lost")
	}
	if err := installSourceFile(root, "_content/../outside", nil, 0644); err == nil {
		t.Fatal("traversal accepted")
	}
}

func TestRepoLocalSourcePreservesExistingPermissionProvenance(t *testing.T) {
	root, m, _ := sourceAuthorityFixture(t)
	m.Files[0].LocalMode = 0775
	if err := os.Chmod(pathJoin(root, m.Files[0].Path), 0775); err != nil {
		t.Fatal(err)
	}
	sealSourceManifest(&m)
	b, _ := Encode(m)
	writeFixture(t, root, SourceManifestPath, b)
	if _, err := ReadSourceSnapshot(root); err != nil {
		t.Fatal("existing project permissions must be preserved independently of Git mode", err)
	}
}

func TestRepoLocalHistoricalCorpusRequiresPhysicalZIPOrExactProof(t *testing.T) {
	repo := repositoryRoot(t)
	m, err := loadSourceManifest(repo)
	if err != nil {
		t.Fatal(err)
	}
	corpus, err := i18n.LoadUnifiedGlossaryCorpus(repo)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	copyFile := func(p string) {
		t.Helper()
		b, err := readRegular(repo, p)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, p, b)
		info, _ := os.Stat(pathJoin(repo, p))
		if err := os.Chmod(pathJoin(root, p), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	copyFile(SourceManifestPath)
	copyFile(i18n.GlossaryCorpusPath)
	copySourceRetirementFiles(t, repo, root, "data/site-source-history")
	for _, p := range m.Legacy.Paths {
		copyFile(adoptedSourcePath(p))
	}
	for _, ref := range corpus.Sources {
		if ref.Path != SnapshotPath {
			copyFile(ref.Path)
		}
	}
	legacy, err := ReadSourceSnapshot(repo)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, SnapshotPath, legacy)
	if _, err := i18n.LoadUnifiedGlossaryCorpus(root); err != nil {
		t.Fatal("unchanged historical/current corpus lost its source bindings", err)
	}
	if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadSourceSnapshot(root); err != nil || !bytes.Equal(got, legacy) {
		t.Fatal("migrated source reader lost the exact archive", err)
	}
	if got, err := i18n.LoadUnifiedGlossaryCorpus(root); err != nil || !reflect.DeepEqual(got, corpus) {
		t.Fatal("immutable source history changed corpus identity", err)
	}
	archive := sourcestorage.HistoryRoot + m.Legacy.SHA256
	if err := os.Remove(pathJoin(root, archive)); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSourceSnapshot(root); err == nil {
		t.Fatal("missing historical source accepted")
	}
	// The current projection binds its own source history, independently
	// of the legacy ZIP. Remove a reference it actually owns as well.
	if got, err := i18n.LoadUnifiedGlossaryCorpus(root); err != nil || !reflect.DeepEqual(got, corpus) {
		t.Fatal("unrelated legacy ZIP changed current corpus identity", err)
	}
	for _, ref := range corpus.Sources {
		if strings.HasPrefix(ref.Path, sourcestorage.HistoryRoot) {
			if err := os.Remove(pathJoin(root, ref.Path)); err != nil {
				t.Fatal(err)
			}
			if _, err := i18n.LoadUnifiedGlossaryCorpus(root); err == nil {
				t.Fatal("missing bound corpus source accepted", ref.Path)
			}
			return
		}
	}
	t.Fatal("fixture lacks a historical corpus source")
}

// Copy the source and corpus authority needed by the retirement readers into
// an isolated repository. The caller controls the physical ZIP and proof.
func sourceRetirementFixture(t *testing.T, repo string, m *FrozenSourceManifest) string {
	t.Helper()
	root := t.TempDir()
	files := []string{
		SourceManifestPath, GlobalPath, PageRegistryPath, ShellAdoptionCurrent,
		"data/site-source-history",
		"data/site-shell/home.html", "data/site-shell/translation.html", "data/site-shell/content",
		PagePackageAdoptionRoot, StructuredSourceSuccessorRoot, CorpusSuccessorRoot,
		filepath.Dir(PackageMembershipPath),
		"_content/tour", "_content/site.tmpl", "_content/article.tmpl", "_content/doc/default.tmpl",
		"UPSTREAM_MANIFEST.tsv", "data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv",
	}
	for _, p := range m.Legacy.Paths {
		files = append(files, adoptedSourcePath(p))
	}
	paths, err := CorpusAuthorityPaths(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		corpus, err := readProjectionCorpus(repo, p)
		if err != nil {
			t.Fatal(p, err)
		}
		files = append(files, p)
		for _, ref := range corpus.Sources {
			if ref.Path != SnapshotPath {
				files = append(files, ref.Path)
			}
		}
	}
	b, err := readRegular(repo, ShellAdoptionCurrent)
	if err != nil {
		t.Fatal(err)
	}
	var adoptionRef Reference
	var adoption ShellAdoption
	var foundation ShellSuccessorAuthority
	if err := StrictJSON(b, &adoptionRef); err != nil {
		t.Fatal(err)
	}
	if err := readReference(repo, adoptionRef, &adoption); err != nil {
		t.Fatal(err)
	}
	if err := readReference(repo, adoption.Foundation, &foundation); err != nil {
		t.Fatal(err)
	}
	files = append(files, adoptionRef.Path, adoption.Foundation.Path)
	for _, source := range adoption.Sources {
		files = append(files, source.Path)
	}
	for _, ref := range foundation.ParserReferences {
		files = append(files, ref.Path)
	}
	for _, dep := range adoption.Package.Dependencies {
		files = append(files, dep.Path)
	}
	copySourceRetirementFiles(t, repo, root, files...)
	return root
}

func copySourceRetirementFiles(t *testing.T, repo, root string, paths ...string) {
	t.Helper()
	copied := map[string]bool{}
	for _, name := range paths {
		err := filepath.WalkDir(pathJoin(repo, name), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			relative, err := filepath.Rel(repo, p)
			if err != nil {
				return err
			}
			p = filepath.ToSlash(relative)
			if copied[p] {
				return nil
			}
			b, err := readRegular(repo, p)
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			writeFixture(t, root, p, b)
			copied[p] = true
			return os.Chmod(pathJoin(root, p), info.Mode().Perm())
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func sourceRetirementGlobal(t *testing.T, root string) *Global {
	t.Helper()
	// The adopted source graph may already contain merged membership.
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRepoLocalRegisteredGlobalIdentityWithoutPhysicalZIP(t *testing.T) {
	repo := repositoryRoot(t)
	legacy, err := ReadSourceSnapshot(repo)
	if err != nil {
		t.Fatal(err)
	}
	want := sourceRetirementGlobal(t, repo)
	source, err := loadSourceCurrent(repo)
	if err != nil {
		t.Fatal(err)
	}
	// The current reader also owns installed representation heads and their
	// source dependencies. The sparse retirement fixture covers corpus only.
	root := copiedCanonicalLocaleFixture(t)
	locales, err := filepath.Glob(pathJoin(repo, "locales/*/content-scope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(locales) != 65 {
		t.Fatal("expected current 65 sparse locale authorities", len(locales))
	}
	for _, state := range []string{"present", "absent"} {
		t.Run(state, func(t *testing.T) {
			if state == "present" {
				writeFixture(t, root, SnapshotPath, legacy)
			} else if _, err := os.Stat(pathJoin(root, SnapshotPath)); !os.IsNotExist(err) {
				t.Fatal("fixture requires retired ZIP", err)
			}
			snapshot, err := ReadSourceSnapshot(root)
			if err != nil || !bytes.Equal(legacy, snapshot) {
				t.Fatal("registered source ZIP identity changed", err)
			}
			gotSource, err := loadSourceCurrent(root)
			if err != nil || !reflect.DeepEqual(source, gotSource) {
				t.Fatal("storage form changed source projection", err)
			}
			// The installed representation separately seals ZIP absence.
			// Restoring an exact ZIP must not satisfy that downstream gate.
			if state == "present" {
				if _, err := LoadCurrent(root); err == nil || !strings.Contains(err.Error(), "representation dependency path/mode/absence changed") {
					t.Fatal("expected sealed representation absence guard", err)
				}
				if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
					t.Fatal(err)
				}
			}
			got := sourceRetirementGlobal(t, root)
			if !reflect.DeepEqual(want, got) {
				t.Fatal("storage form changed global/package identity")
			}
			if _, err := RedirectContracts(root, got); err != nil {
				t.Fatal("redirect contract changed", err)
			}
			docs, _, err := CurrentPackageDocuments(root, got, "learn-docs-v1")
			if err != nil || len(docs) != 58 {
				t.Fatal("51 Page + 7 data changed", len(docs), err)
			}
			for _, p := range locales {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				locale := filepath.Base(filepath.Dir(p))
				writeFixture(t, root, LocalePath(locale), b)
				var original Locale
				if err := StrictJSON(b, &original); err != nil {
					t.Fatal(err)
				}
				gotLocale, err := readLocaleAuthority(root, got, locale)
				if err != nil || !reflect.DeepEqual(&original, gotLocale) {
					t.Fatal("locale completion changed", locale, err)
				}
			}
		})
	}
}
