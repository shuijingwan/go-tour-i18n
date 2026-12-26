package sitecontent

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func TestStorageCompatibilityHistoricalStructuredPointer(t *testing.T) {
	// Adopt the exact registered subset and the fixture's Tour files. Keep a
	// complete manifest for this disposable repository so retirement exercises
	// the full adoption checker, not just the historical corpus helper.
	repo := repositoryRoot(t)
	m, err := loadSourceManifest(repo)
	if err != nil {
		t.Fatal(err)
	}
	var tour []string
	for _, f := range m.Files {
		if strings.HasPrefix(f.Path, "_content/tour/") {
			tour = append(tour, f.Path)
		}
	}
	root := siteFixtureWithTour(t, tour, "current-authorization-fresh-fixture")
	name := "data/site-shell/translation.html"
	before, err := readRegular(root, name)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.LastIndex(before, []byte("</main>"))
	proposal := func(label string) Reference {
		t.Helper()
		body := append(bytes.Clone(before[:at]), []byte("<section><p>Synthetic "+label+" source.</p></section>\n")...)
		body = append(body, before[at:]...)
		path := "data/storage-" + label + "-body.html"
		writeFixture(t, root, path, body)
		p := StructuredSourceProposal{Schema: StructuredSourceSuccessorSchema, Package: "site-v2-shell", Previous: Reference{name, digest(before)}, Body: Reference{path, digest(body)}, InsertAt: at}
		b, _ := Encode(p)
		path = "data/storage-" + label + "-proposal.json"
		writeFixture(t, root, path, b)
		ref, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}
	first := proposal("first")
	a, err := BuildStructuredSourceSuccessor(root, first)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptStructuredSourceSuccessor(root, first, a.BaseIdentity); err != nil {
		t.Fatal(err)
	}
	old, err := BuildAdoptedCorpusSuccessor(root)
	if err != nil {
		t.Fatal(err)
	}
	oldBytes, _ := Encode(old.Result)
	archive := "data/glossary-corpus-history/" + digest(oldBytes) + ".json"
	pointer := structuredSourceCurrent(name)
	prior, err := ReferenceFile(root, pointer)
	if err != nil {
		t.Fatal(err)
	}
	frozenReceipt, err := ReferenceFile(root, StructuredSourceSuccessorPath(a))
	if err != nil {
		t.Fatal(err)
	}
	frozenPointer, err := Encode(frozenReceipt)
	if err != nil || digest(frozenPointer) != prior.SHA256 {
		t.Fatal("historical pointer must bind the exact explicit receipt", err)
	}
	if _, err := CorrectUnconsumedStructuredSource(root, proposal("second"), a.BaseIdentity, prior.SHA256); err != nil {
		t.Fatal(err)
	}
	currentPointer, err := ReferenceFile(root, pointer)
	if err != nil || currentPointer == prior {
		t.Fatal("fixture must advance the physical pointer", err)
	}
	currentBytes, err := readRegular(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptCorpusProjection(root, digest(currentBytes), true); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, archive, oldBytes)
	if _, err := i18n.LoadUnifiedGlossaryCorpus(root); err != nil {
		t.Fatal("current pointer must remain strictly current", err)
	}
	if _, err := i18n.LoadGlossaryCorpusAt(root, archive); err == nil {
		t.Fatal("regression fixture did not advance the physical pointer")
	}
	frozen, err := readStorageCompatibilityCorpus(root, archive)
	if err != nil || !reflect.DeepEqual(*frozen, old.Result) {
		t.Fatal("historical pointer replaced by current bytes or projection", err)
	}
	proof, _, err := CreateSourceStorageCompatibility(root, false)
	if err != nil {
		t.Fatal("storage compatibility must consume the proven historical pointer", err)
	}
	writeProof(t, root, *proof)
	for _, state := range []string{"present", "absent"} {
		t.Run("retirement-"+state, func(t *testing.T) {
			if state == "absent" {
				zip, err := readRegular(root, SnapshotPath)
				if err != nil {
					t.Fatal(err)
				}
				defer writeFixture(t, root, SnapshotPath, zip)
				if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
					t.Fatal(err)
				}
			}
			result, err := CheckSourceZIPRetirement(root)
			if err != nil || result.Status != "READY" || result.CoveredReferences == 0 {
				t.Fatal("retirement must consume the archive's frozen receipt binding", result, err)
			}
			if got, err := ReferenceFile(root, pointer); err != nil || got != currentPointer {
				t.Fatal("retirement changed the current pointer", got, err)
			}
			if _, err := i18n.LoadUnifiedGlossaryCorpus(root); err != nil {
				t.Fatal("current corpus must remain strictly current", err)
			}
		})
	}
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err == nil {
		t.Fatal("storage history granted new language eligibility")
	}
	for _, mode := range []string{"missing-receipt", "tampered-receipt", "broken-proposal", "current-stale", "arbitrary-stale", "missing-explicit-receipt", "wrong-pointer-path", "semantic-identity", "archive-bytes", "pointer-symlink"} {
		t.Run(mode, func(t *testing.T) {
			changed := old.Result
			changed.Sources = append([]i18n.GlossaryArchiveReference(nil), old.Result.Sources...)
			path := ""
			switch mode {
			case "missing-receipt", "tampered-receipt":
				path = StructuredSourceSuccessorPath(a)
			case "broken-proposal":
				path = first.Path
			case "current-stale":
				path = pointer
			case "archive-bytes":
				path = archive
			case "pointer-symlink":
				path = pointer
			case "arbitrary-stale":
				path = "data/storage-unrelated-pointer.json"
				writeFixture(t, root, path, []byte("current unrelated bytes"))
				defer os.Remove(pathJoin(root, path))
				changed.Sources = append(changed.Sources, i18n.GlossaryArchiveReference{Path: path, SHA256: digest([]byte("old unrelated bytes"))})
				path = ""
			case "missing-explicit-receipt":
				for i, ref := range changed.Sources {
					if ref.Path == StructuredSourceSuccessorPath(a) {
						changed.Sources = append(changed.Sources[:i], changed.Sources[i+1:]...)
						break
					}
				}
			case "wrong-pointer-path":
				for i := range changed.Sources {
					if changed.Sources[i].Path == pointer {
						changed.Sources[i].Path = structuredSourceCurrent("data/unrelated-source.html")
					}
				}
			case "semantic-identity":
				changed.Identity = digest([]byte("incorrect semantic identity"))
			}
			if path != "" {
				b, err := readRegular(root, path)
				if err != nil {
					t.Fatal(err)
				}
				defer writeFixture(t, root, path, b)
				if mode == "pointer-symlink" {
					if err := os.Remove(pathJoin(root, path)); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(pathJoin(root, first.Path), pathJoin(root, path)); err != nil {
						t.Fatal(err)
					}
					defer os.Remove(pathJoin(root, path))
				} else if mode == "missing-receipt" {
					if err := os.Remove(pathJoin(root, path)); err != nil {
						t.Fatal(err)
					}
				} else {
					writeFixture(t, root, path, append(bytes.Clone(b), ' '))
				}
			} else {
				sort.Slice(changed.Sources, func(i, j int) bool { return changed.Sources[i].Path < changed.Sources[j].Path })
				b, _ := Encode(changed)
				path = "data/glossary-corpus-history/" + digest(b) + ".json"
				writeFixture(t, root, path, b)
				defer os.Remove(pathJoin(root, path))
			}
			if _, _, err := CreateSourceStorageCompatibility(root, false); err == nil {
				t.Fatal("unproven storage/corpus history accepted", mode)
			}
			if result, err := CheckSourceZIPRetirement(root); err == nil && result.Status == "READY" {
				t.Fatal("retirement accepted unproven storage/corpus history", mode)
			}
		})
	}
	if b, _ := readRegular(root, archive); !bytes.Equal(b, oldBytes) {
		t.Fatal("historical corpus was modified")
	}
	if got, err := ReferenceFile(root, frozenReceipt.Path); err != nil || got != frozenReceipt {
		t.Fatal("historical receipt was modified", got, err)
	}
}

func storageProofFixture(t *testing.T) (string, sourcestorage.Compatibility, []byte) {
	t.Helper()
	root, m, old := sourceAuthorityFixture(t)
	corpus := []byte("immutable historical corpus bytes\n")
	writeFixture(t, root, i18n.GlossaryCorpusPath, corpus)
	manifest, _ := readRegular(root, SourceManifestPath)
	name := "_content/doc/tutorial/index.html"
	b, _ := readRegular(root, name)
	p := sourcestorage.Compatibility{
		Schema:           sourcestorage.CompatibilitySchema,
		OldStorage:       contentidentity.Reference{Path: SnapshotPath, SHA256: digest(old)},
		Manifest:         contentidentity.Reference{Path: SourceManifestPath, SHA256: digest(manifest)},
		ManifestIdentity: m.Identity, Equality: "byte-exact",
		Corpora: []sourcestorage.CorpusBinding{{Reference: contentidentity.Reference{Path: i18n.GlossaryCorpusPath, SHA256: digest(corpus)}, SemanticIdentity: digest([]byte("unchanged language contexts")), RequiredEntries: []string{name}}},
		Entries: []sourcestorage.EquivalentEntry{{OldPath: name, OldSHA: digest(b), NewPath: name, NewSHA: digest(b), Role: "website-source"}},
	}
	sourcestorage.SealCompatibility(&p)
	return root, p, old
}

func writeProof(t *testing.T, root string, p sourcestorage.Compatibility) {
	t.Helper()
	b, err := Encode(p)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, sourcestorage.CompatibilityPath(p), b)
}

func resolveProof(root string, p sourcestorage.Compatibility) error {
	c := p.Corpora[0]
	return sourcestorage.CheckCorpusReference(root, c.Reference, c.SemanticIdentity, p.OldStorage, c.RequiredEntries)
}

func TestStorageCompatibilityPhysicalAndRetired(t *testing.T) {
	root, p, old := storageProofFixture(t)
	writeFixture(t, root, SnapshotPath, old)
	if err := resolveProof(root, p); err != nil {
		t.Fatal("original physical validation", err)
	}
	if err := sourcestorage.HasCurrentProof(root, p.Corpora[0].Reference, p.Corpora[0].SemanticIdentity, p.OldStorage, p.Corpora[0].RequiredEntries); err == nil {
		t.Fatal("retirement without proof accepted")
	}
	writeProof(t, root, p)
	if err := resolveProof(root, p); err != nil {
		t.Fatal("ZIP-present proof", err)
	}
	writeFixture(t, root, SnapshotPath, append(bytes.Clone(old), 0))
	if err := resolveProof(root, p); err == nil {
		t.Fatal("present corrupt ZIP replaced by proof")
	}
	if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
		t.Fatal(err)
	}
	if err := resolveProof(root, p); err != nil {
		t.Fatal("ZIP-absent proof", err)
	}
	// These bytes belong to the old transport, but are not consumed by this
	// corpus. Their current storage must not become a glossary dependency.
	writeFixture(t, root, adoptedSourcePath("internal/web/page.go"), []byte("unconsumed machine contract changed"))
	if err := resolveProof(root, p); err != nil {
		t.Fatal("unused ZIP entry became glossary dependency", err)
	}
	writeFixture(t, root, p.Entries[0].NewPath, []byte("changed consumed bytes"))
	if err := resolveProof(root, p); err == nil {
		t.Fatal("changed consumed bytes accepted")
	}
}

func TestStorageCompatibilityFailClosed(t *testing.T) {
	for _, kind := range []string{"missing-proof", "missing-entry", "extra-entry", "duplicate-entry", "traversal", "wrong-role", "wrong-byte-sha", "wrong-old-sha", "wrong-old-path", "self-identity", "stale-manifest", "changed-corpus", "wrong-corpus-membership", "wrong-semantic-identity", "unknown-field", "duplicate-field", "noncanonical", "source-symlink", "proof-symlink"} {
		t.Run(kind, func(t *testing.T) {
			root, p, _ := storageProofFixture(t)
			original := p
			original.Corpora = append([]sourcestorage.CorpusBinding{}, p.Corpora...)
			original.Corpora[0].RequiredEntries = append([]string{}, p.Corpora[0].RequiredEntries...)
			switch kind {
			case "missing-proof":
				if err := resolveProof(root, p); err == nil {
					t.Fatal("missing proof accepted")
				}
				return
			case "missing-entry":
				p.Entries = nil
			case "extra-entry", "duplicate-entry":
				p.Entries = append(p.Entries, p.Entries[0])
			case "traversal":
				p.Entries[0].OldPath = "_content/../outside"
			case "wrong-role":
				p.Entries[0].Role = "asset"
			case "wrong-byte-sha":
				p.Entries[0].OldSHA = digest([]byte("different"))
				p.Entries[0].NewSHA = p.Entries[0].OldSHA
			case "wrong-old-sha":
				p.OldStorage.SHA256 = digest([]byte("different zip"))
			case "wrong-old-path":
				p.OldStorage.Path = "data/other.zip"
			case "stale-manifest":
				p.ManifestIdentity = digest([]byte("older manifest"))
			case "changed-corpus":
				writeFixture(t, root, i18n.GlossaryCorpusPath, []byte("changed corpus"))
			case "wrong-corpus-membership":
				p.Corpora[0].RequiredEntries = []string{"_content/doc/another.html"}
				p.Entries[0].OldPath = p.Corpora[0].RequiredEntries[0]
				p.Entries[0].NewPath = p.Entries[0].OldPath
			case "wrong-semantic-identity":
				p.Corpora[0].SemanticIdentity = digest([]byte("different contexts"))
			case "source-symlink":
				name := pathJoin(root, p.Entries[0].NewPath)
				if err := os.Rename(name, name+".saved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(name+".saved", name); err != nil {
					t.Fatal(err)
				}
			}
			sourcestorage.SealCompatibility(&p)
			if kind == "self-identity" {
				p.Identity = digest([]byte("forged"))
			}
			writeProof(t, root, p)
			path := sourcestorage.CompatibilityPath(p)
			raw, _ := readRegular(root, path)
			switch kind {
			case "unknown-field":
				raw = bytes.Replace(raw, []byte(`"schema":`), []byte(`"extra":true,"schema":`), 1)
			case "duplicate-field":
				raw = bytes.Replace(raw, []byte(`"schema":`), []byte(`"schema":"duplicate","schema":`), 1)
			case "noncanonical":
				raw = append(raw, '\n')
			case "proof-symlink":
				name := pathJoin(root, path)
				if err := os.Rename(name, name+".saved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(name+".saved", name); err != nil {
					t.Fatal(err)
				}
			}
			if kind != "proof-symlink" {
				writeFixture(t, root, path, raw)
			}
			if err := resolveProof(root, original); err == nil {
				t.Fatal("invalid storage resolution accepted", kind)
			}
		})
	}
}

func TestStorageCompatibilityPresentZIPRejectsFalseHistoricalProof(t *testing.T) {
	root, p, old := storageProofFixture(t)
	writeFixture(t, root, SnapshotPath, old)
	p.ManifestIdentity = digest([]byte("older manifest"))
	p.Entries[0].OldSHA = digest([]byte("false old bytes"))
	p.Entries[0].NewSHA = p.Entries[0].OldSHA
	sourcestorage.SealCompatibility(&p)
	writeProof(t, root, p)
	if err := resolveProof(root, p); err == nil {
		t.Fatal("non-current proof disagreed with present ZIP but was skipped")
	}
}

func TestStorageCompatibilityHistoricalProofWithPresentZIP(t *testing.T) {
	root, p, old := storageProofFixture(t)
	writeFixture(t, root, SnapshotPath, old)
	p.ManifestIdentity = digest([]byte("older manifest"))
	sourcestorage.SealCompatibility(&p)
	writeProof(t, root, p)
	if err := resolveProof(root, p); err != nil {
		t.Fatal("exact physical validation rejected harmless historical proof", err)
	}
	c := p.Corpora[0]
	if err := sourcestorage.HasCurrentProof(root, c.Reference, c.SemanticIdentity, p.OldStorage, c.RequiredEntries); err == nil {
		t.Fatal("historical proof authorized retirement")
	}
	if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
		t.Fatal(err)
	}
	if err := resolveProof(root, p); err == nil {
		t.Fatal("retired ZIP accepted stale manifest proof")
	}
}

func TestStorageCompatibilityZIPRejectsUnsafeEntries(t *testing.T) {
	for _, kind := range []string{"duplicate", "traversal", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			var buf bytes.Buffer
			z := zip.NewWriter(&buf)
			name := "_content/doc/tutorial/index.html"
			mode := fs.FileMode(0644)
			if kind == "traversal" {
				name = "_content/../escape"
			}
			if kind == "symlink" {
				mode |= os.ModeSymlink
			}
			count := 1
			if kind == "duplicate" {
				count = 2
			}
			for i := 0; i < count; i++ {
				h := &zip.FileHeader{Name: name, Method: zip.Deflate}
				h.SetMode(mode)
				w, err := z.CreateHeader(h)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := w.Write([]byte("source")); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := sourcestorage.ZIPEntries(buf.Bytes()); err == nil {
				t.Fatal("unsafe old ZIP accepted")
			}
		})
	}
}

// This fixture uses the repository's immutable storage proof and removes
// only its own temporary ZIP.
func TestStorageRetirementRealCorpusAndHistory(t *testing.T) {
	repo := repositoryRoot(t)
	m, err := loadSourceManifest(repo)
	if err != nil {
		t.Fatal(err)
	}
	root := sourceRetirementFixture(t, repo, m)
	proofDir := sourcestorage.CompatibilityRoot + "/" + m.Legacy.SHA256
	copySourceRetirementFiles(t, repo, root,
		proofDir,
		"locales/zh-CN/glossary.yaml",
		"data/unified-glossary-reviews/zh-CN",
		"data/unified-glossary-reviews/zh-CN-bundles",
	)
	paths, err := CorpusAuthorityPaths(repo)
	if err != nil {
		t.Fatal(err)
	}
	current, err := i18n.LoadUnifiedGlossaryCorpus(repo)
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]*i18n.GlossarySourceCorpus{}
	var zipArchive string
	for _, p := range paths {
		if p == i18n.GlossaryCorpusPath {
			continue
		}
		c, err := readStorageCompatibilityCorpus(repo, p)
		if err != nil {
			t.Fatal(p, err)
		}
		before[p] = c
		for _, ref := range c.Sources {
			if ref.Path == SnapshotPath {
				zipArchive = p
				break
			}
		}
	}
	if zipArchive == "" {
		t.Fatal("expected a historical corpus bound to the source ZIP")
	}
	legacy, err := ReadSourceSnapshot(repo)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, SnapshotPath, legacy)
	wantReview, err := i18n.RequireUnifiedGlossaryReview(repo, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"present", "absent"} {
		t.Run(state, func(t *testing.T) {
			if state == "absent" {
				if err := os.Remove(pathJoin(root, SnapshotPath)); err != nil {
					t.Fatal(err)
				}
			}
			for p, want := range before {
				got, err := readStorageCompatibilityCorpus(root, p)
				if err != nil || !reflect.DeepEqual(want, got) {
					t.Fatal("historical corpus identity or contexts changed", p, err)
				}
			}
			got, err := i18n.LoadUnifiedGlossaryCorpus(root)
			if err != nil || !reflect.DeepEqual(current, got) {
				t.Fatal("current corpus identity or contexts changed", err)
			}
			if err := CheckUnifiedCorpus(root); err != nil {
				t.Fatal("projected current corpus changed", err)
			}
			if gotReview, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil || gotReview != wantReview {
				t.Fatal("Unified Glossary Review stale", err)
			}
		})
	}

	// Each archive keeps its own binding when later current bytes change.
	currentBytes, err := readRegular(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, i18n.GlossaryCorpusPath, append(bytes.Clone(currentBytes), '\n'))
	for p, want := range before {
		if got, err := readStorageCompatibilityCorpus(root, p); err != nil || !reflect.DeepEqual(want, got) {
			t.Fatal("archive depends on later current corpus bytes", p, err)
		}
	}
	writeFixture(t, root, i18n.GlossaryCorpusPath, currentBytes)

	archiveBytes, err := readRegular(root, zipArchive)
	if err != nil {
		t.Fatal(err)
	}
	tampered := append(bytes.Clone(archiveBytes), '\n')
	writeFixture(t, root, zipArchive, tampered)
	if _, err := readStorageCompatibilityCorpus(root, zipArchive); err == nil || !strings.Contains(err.Error(), "invalid immutable archived corpus path/bytes") {
		t.Fatal("historical corpus accepted changed bytes at its original path", err)
	}
	writeFixture(t, root, zipArchive, archiveBytes)

	// Exact source history is a read authority. Retirement separately requires
	// a proof binding the exact corpus bytes, including their physical SHA.
	tamperedPath := "data/glossary-corpus-history/" + digest(tampered) + ".json"
	writeFixture(t, root, tamperedPath, tampered)
	frozen := before[zipArchive]
	required, err := i18n.CorpusStorageRequirements(frozen)
	if err != nil {
		t.Fatal(err)
	}
	var storage contentidentity.Reference
	for _, ref := range frozen.Sources {
		if ref.Path == SnapshotPath {
			storage = contentidentity.Reference{Path: ref.Path, SHA256: ref.SHA256}
		}
	}
	if err := sourcestorage.HasCurrentProof(root, contentidentity.Reference{Path: tamperedPath, SHA256: digest(tampered)}, frozen.Identity, storage, required); err == nil || !strings.Contains(err.Error(), "proof missing/ambiguous") {
		t.Fatal("storage proof accepted a different corpus SHA", err)
	}

	// A missing proof cannot authorize retirement. Without the registered
	// immutable history, the original archive must also fail to read.
	if err := os.Rename(pathJoin(root, proofDir), pathJoin(root, "saved-storage-proofs")); err != nil {
		t.Fatal(err)
	}
	if err := sourcestorage.HasCurrentProof(root, contentidentity.Reference{Path: zipArchive, SHA256: digest(archiveBytes)}, frozen.Identity, storage, required); err == nil || !strings.Contains(err.Error(), "proof missing") {
		t.Fatal("retirement accepted missing compatibility proof", err)
	}
	if err := os.Remove(pathJoin(root, sourcestorage.HistoryRoot+storage.SHA256)); err != nil {
		t.Fatal(err)
	}
	if _, err := readStorageCompatibilityCorpus(root, zipArchive); err == nil {
		t.Fatal("missing ZIP silently fell back to current source", err)
	}
}
