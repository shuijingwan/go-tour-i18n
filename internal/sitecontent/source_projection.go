package sitecontent

import (
	"fmt"
	"os"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// The adopted projection is already the merged current Content Scope. In
// particular, reading it must not identify the current package by replaying
// historical adoptions or by looking up the predecessor manifest.
func readAdoptedScope(root string, contexts ...*structuredSuccessorValidation) (*Global, error) {
	m, err := loadSourceManifest(root)
	if os.IsNotExist(err) || (err == nil && m.Adoption == nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return readAdoptedScopeAt(root, m, contexts...)
}

func readAdoptedScopeAt(root string, m *FrozenSourceManifest, contexts ...*structuredSuccessorValidation) (*Global, error) {
	p := m.Adoption
	raw, err := sourcestorage.ReadHistory(root, p.Scope)
	if err != nil {
		return nil, err
	}
	var g Global
	if err := StrictJSON(raw, &g); err != nil {
		return nil, err
	}
	if err := ValidateGlobal(g); err != nil {
		return nil, err
	}
	if g.UpstreamCommit == UpstreamCommit || g.UpstreamCommit != m.Commit || g.SnapshotSHA256 != m.Legacy.SHA256 || p.PageRegistry.Path != PageRegistryPath {
		return nil, fmt.Errorf("adopted Content Scope differs from the frozen source manifest")
	}
	if _, err := readRegularReference(root, p.PageRegistry); err != nil {
		return nil, err
	}
	files := make(map[string]FrozenSourceFile, len(m.Files))
	for _, f := range m.Files {
		files[f.Path] = f
	}
	var guard *structuredSuccessorValidation
	if len(contexts) != 0 && contexts[0] != nil {
		guard = contexts[0]
		for _, name := range []string{SourceManifestPath, sourcestorage.MigrationLock, p.Scope.Path, p.PageRegistry.Path} {
			if err := guard.guard.optional(name); err != nil {
				return nil, err
			}
		}
	}
	check := func(name, sha string, presentation bool) error {
		if guard != nil {
			if err := guard.observeSourcePath(name); err != nil {
				return err
			}
		}
		if f, ok := files[name]; ok {
			return checkAdoptedScopeFile(root, f, sha, presentation)
		}
		_, err := readRegularReference(root, Reference{Path: name, SHA256: sha})
		return err
	}
	for _, s := range g.Sources {
		r := currentSourceReference(s)
		if err := check(r.Path, r.SHA256, adoptedScopePresentation(s, files[r.Path])); err != nil {
			return nil, err
		}
		for _, dep := range s.Dependencies {
			name := dep.Path
			if _, ok := files[name]; !ok {
				if _, frozen := files[adoptedSourcePath(name)]; frozen {
					name = adoptedSourcePath(name)
				}
			}
			if err := check(name, dep.SHA256, false); err != nil {
				return nil, err
			}
		}
	}
	return &g, nil
}

// Repository presentation is owned by the current Surface and delivery
// readers. Pages, examples, frozen upstream assets and source dependencies
// retain their exact source authority even when they share a package.
func adoptedScopePresentation(s Source, f FrozenSourceFile) bool {
	if s.Body != nil || s.Kind != "asset" || s.Origin != "repository" {
		return false
	}
	return tourSurfaceRuntime(s) || (f.Role == "project-runtime" &&
		(f.Classification == "project-override" || f.Classification == "project-owned"))
}

func checkAdoptedScopeFile(root string, f FrozenSourceFile, sha string, presentation bool) error {
	projectRuntime := presentation && (f.Classification == "project-override" || f.Classification == "project-owned")
	if f.SHA256 != sha && !projectRuntime {
		return fmt.Errorf("source manifest/Content Scope mismatch: %s", f.Path)
	}
	if !presentation {
		_, err := readAdoptedSource(root, f)
		return err
	}
	// The recorded SHA is provenance for the enrolled presentation version.
	// Require the registered regular path and safe mode, while the caller's
	// observation guard binds the actual bytes for this invocation.
	if _, err := readRegular(root, f.Path); err != nil {
		return err
	}
	info, err := os.Lstat(pathJoin(root, f.Path))
	if err != nil || !sourcestorage.EquivalentRepositoryFileModes(os.FileMode(f.LocalMode), info.Mode()) {
		return fmt.Errorf("registered presentation mode changed: %s", f.Path)
	}
	return nil
}

func legacyAdoptedManifest(root string) (*FrozenSourceManifest, Reference, error) {
	m, err := loadSourceManifest(root)
	if err != nil {
		return nil, Reference{}, err
	}
	ref := Reference{Path: SourceManifestPath}
	if m.Adoption == nil {
		ref, err = ReferenceFile(root, SourceManifestPath)
		return m, ref, err
	}
	raw, err := sourcestorage.ReadHistory(root, m.Adoption.LegacyManifest)
	if err != nil {
		return nil, Reference{}, err
	}
	legacy, err := sourcestorage.ParseManifest(raw)
	if err != nil {
		return nil, Reference{}, err
	}
	if legacy.Adoption != nil || legacy.Legacy.SHA256 != m.Legacy.SHA256 {
		return nil, Reference{}, fmt.Errorf("registered legacy manifest is not the original frozen source")
	}
	ref.SHA256 = digest(raw)
	return legacy, ref, nil
}

// CurrentSourceScopeReference supplies the projection used by runtime and
// publication consumers. The old physical Global continues to serve its
// original references after the first adopted source version.
func CurrentSourceScopeReference(root string, g *Global) (Reference, error) {
	return currentSourceScopeReference(root, g, nil)
}

// Rebuild the effective projection for the equality check. Only immutable
// successor proofs may share the enclosing observation. Standalone callers
// (including both sides of release input capture) still start independently.
func currentSourceScopeReference(root string, g *Global, owner *structuredSuccessorValidation) (Reference, error) {
	if owner != nil && (!owner.readonlyOwner || owner.guard.root != root) {
		return Reference{}, fmt.Errorf("invalid source scope observation")
	}
	if g.UpstreamCommit == UpstreamCommit {
		return ReferenceFile(root, GlobalPath)
	}
	m, err := loadSourceManifest(root)
	if err != nil {
		return Reference{}, err
	}
	if m.Adoption == nil || m.Commit != g.UpstreamCommit {
		return Reference{}, fmt.Errorf("adopted source projection changed during observation")
	}
	b, err := Encode(g)
	if err != nil {
		return Reference{}, err
	}
	if sourcestorage.HistoryReference(b) != m.Adoption.Scope {
		current, err := LoadCurrent(root, owner)
		if err != nil || !reflect.DeepEqual(current, g) {
			return Reference{}, fmt.Errorf("adopted source scope changed during observation: %v", err)
		}
	}
	return m.Adoption.Scope, nil
}

func adoptedPackageDocuments(root string, g *Global, id string) ([]Document, map[string][]byte, error) {
	raw := map[string][]byte{}
	docs := []Document{}
	for _, s := range g.Sources {
		if s.Package != id || (s.Kind != "page" && s.Kind != "data") {
			continue
		}
		b, err := readRegularReference(root, currentSourceReference(s))
		if err != nil {
			return nil, nil, err
		}
		d, err := ParseDocument(s, b)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.Path, err)
		}
		raw[s.Path] = b
		docs = append(docs, *d)
	}
	return docs, raw, nil
}
