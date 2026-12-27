package sitecontent

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

type SourceSuccessorOptions struct {
	WebsiteRoot    string
	Target         string
	Prior          string
	Expected       string
	Paths          []string
	Apply          bool
	ProjectBase    string
	CorpusOnly     bool
	PriorCorpus    string
	ExpectedCorpus string
}

type SourceUnitChange struct {
	Package string `json:"package"`
	Route   string `json:"route"`
	Index   int    `json:"stable_index"`
	Before  string `json:"previous_unit"`
	After   string `json:"current_unit"`
	OldSHA  string `json:"previous_source_sha256"`
	NewSHA  string `json:"current_source_sha256"`
}

type SourceSuccessorResult struct {
	Predecessor Reference          `json:"predecessor_manifest"`
	Target      string             `json:"target"`
	Paths       []string           `json:"paths"`
	Scope       Reference          `json:"current_content_scope"`
	Manifest    string             `json:"manifest_identity"`
	Units       []SourceUnitChange `json:"source_changed_units"`
	Overrides   []string           `json:"retained_project_overrides"`
	Mutation    string             `json:"mutation"`
	ProjectBase string             `json:"project_base,omitempty"`
	PriorCorpus string             `json:"prior_corpus_sha256,omitempty"`
	CorpusSHA   string             `json:"corpus_sha256,omitempty"`
}

type sourceUpdate struct {
	name string
	old  []byte
	next []byte
	mode fs.FileMode
}

func existingSourceUpdate(root, name string, next []byte) (sourceUpdate, error) {
	p := sourceUpdate{name: name, next: next}
	raw, err := readRegular(root, name)
	if err != nil {
		return p, err
	}
	info, err := os.Lstat(pathJoin(root, name))
	if err != nil {
		return p, err
	}
	_, err = sourcestorage.RepositoryFileMode(info.Mode())
	p.old, p.mode = raw, info.Mode().Perm()
	return p, err
}

// The projection owns source publication only. Existing localization, review,
// closure and release evidence is never selected or advanced here.
func SourceSuccessor(root string, o SourceSuccessorOptions) (*SourceSuccessorResult, error) {
	if o.ProjectBase != "" {
		return projectSourceSuccessor(root, o)
	}
	if o.CorpusOnly || o.PriorCorpus != "" || o.ExpectedCorpus != "" {
		return nil, fmt.Errorf("project corpus pins require --project-base")
	}
	if !validSHA(o.Prior) || !gitObjectID(o.Target) || len(o.Paths) == 0 || !filepath.IsAbs(o.WebsiteRoot) {
		return nil, fmt.Errorf("exact predecessor manifest SHA, target commit, absolute website root and paths are required")
	}
	if (o.Apply && !validSHA(o.Expected)) || (!o.Apply && o.Expected != "") {
		return nil, fmt.Errorf("--apply requires the exact manifest identity from preflight")
	}
	before, err := readRegularReference(root, Reference{Path: SourceManifestPath, SHA256: o.Prior})
	if err != nil {
		return nil, fmt.Errorf("source predecessor CAS: %w", err)
	}
	m, err := loadSourceManifest(root)
	if err != nil {
		return nil, err
	}
	if m.Commit == o.Target {
		return nil, fmt.Errorf("target is already the current official input")
	}
	object, err := sourceGit(o.WebsiteRoot, "cat-file", "-t", o.Target)
	if err != nil || string(object) != "commit\n" {
		return nil, fmt.Errorf("target is not an exact local upstream commit: %v", err)
	}
	if _, err := sourceGit(o.WebsiteRoot, "merge-base", "--is-ancestor", m.Commit, o.Target); err != nil {
		return nil, fmt.Errorf("target must descend from the current official input: %w", err)
	}
	original, err := LoadCurrent(root)
	if err != nil {
		return nil, err
	}
	registryRef, err := ReferenceFile(root, PageRegistryPath)
	if err != nil {
		return nil, err
	}
	registry, err := LoadPageRegistry(root, original)
	if err != nil {
		return nil, err
	}
	paths := append([]string(nil), o.Paths...)
	sort.Strings(paths)
	changes := make(map[string]sourceUpdate, len(paths))
	for i, name := range paths {
		if !validPath(name) || (i > 0 && name == paths[i-1]) {
			return nil, fmt.Errorf("invalid or duplicate adopted path: %s", name)
		}
		if name == "_content/images/logos/x.png" {
			return nil, fmt.Errorf("shared asset remains required by existing releases: %s", name)
		}
		var row *FrozenSourceFile
		for j := range m.Files {
			if m.Files[j].Path == name {
				row = &m.Files[j]
				break
			}
		}
		if row == nil || row.Classification != "upstream-exact" || row.UpstreamPath != name {
			return nil, fmt.Errorf("successor requires a registered exact source path: %s", name)
		}
		current, err := readAdoptedSource(root, *row)
		if err != nil {
			return nil, err
		}
		next, mode, blob, err := sourceSuccessorBlob(o.WebsiteRoot, o.Target, name)
		if err != nil {
			return nil, err
		}
		if bytes.Equal(current, next) || (next != nil && mode != row.GitMode) {
			return nil, fmt.Errorf("source path is unchanged or changes mode: %s", name)
		}
		if next == nil && !strings.HasPrefix(name, "_content/solutions/") {
			return nil, fmt.Errorf("removal requires explicit source membership authority: %s", name)
		}
		if err := checkSourceSuccessorPath(original, name); err != nil {
			return nil, err
		}
		change, err := existingSourceUpdate(root, name, next)
		if err != nil || !bytes.Equal(change.old, current) {
			return nil, fmt.Errorf("source changed during successor planning: %s: %v", name, err)
		}
		changes[name] = change
		if next != nil {
			row.Size, row.SHA256, row.UpstreamSHA256 = int64(len(next)), digest(next), digest(next)
			row.UpstreamBlob, row.UpstreamCommit = blob, o.Target
			row.LocalMode = uint32(change.mode)
			row.Provenance = "Exact upstream Git blob from source_commit"
		}
	}
	kept := m.Files[:0]
	for _, row := range m.Files {
		if change, ok := changes[row.Path]; !ok || change.next != nil {
			kept = append(kept, row)
		}
	}
	m.Files = kept

	next := *original
	next.UpstreamCommit = o.Target
	next.Sources = append([]Source(nil), original.Sources...)
	next.Packages = append([]Package(nil), original.Packages...)
	next.HistoricalPackages = append([]Package(nil), original.HistoricalPackages...)
	changedPackages := map[string]bool{}
	overrides, err := retainTourRuntimeOverrides(root, m, &next, changedPackages)
	if err != nil {
		return nil, err
	}
	units := []SourceUnitChange{}
	var contributors []i18n.LanguageContributor
	for i, s := range next.Sources {
		change, ok := changes[s.Path]
		if !ok {
			continue
		}
		changedPackages[s.Package] = true
		next.Sources[i].SHA256 = digest(change.next)
		if s.Package != "learn-docs-v1" {
			continue
		}
		redirect, err := redirectMetadata(change.next)
		if err != nil || redirect != "" || !reflect.DeepEqual(dependencyPaths(s.Path, change.old), dependencyPaths(s.Path, change.next)) {
			return nil, fmt.Errorf("Page successor changes registered route or dependency scope: %s", s.Path)
		}
		index := 0
		for _, page := range registry.Pages {
			if page.Path == s.Path && !page.Retired && page.Surface == s.Surface {
				index = page.Index
			}
		}
		if index == 0 {
			return nil, fmt.Errorf("no stable Page registered for %s", s.Path)
		}
		oldPage, err := ParseWorkflowDocument(s, change.old, index)
		if err != nil {
			return nil, err
		}
		newPage, err := ParseWorkflowDocument(next.Sources[i], change.next, index)
		if err != nil {
			return nil, err
		}
		units = append(units, SourceUnitChange{s.Package, s.Route, index, oldPage.Units[0].ID, newPage.Units[0].ID, s.SHA256, next.Sources[i].SHA256})
		parsed, err := ParseDocument(next.Sources[i], change.next)
		if err != nil {
			return nil, err
		}
		contributor, err := projectedDocumentContributor(*parsed, s.Package)
		if err != nil {
			return nil, err
		}
		contributors = append(contributors, contributor)
	}
	for i := range next.Packages {
		if changedPackages[next.Packages[i].ID] {
			next.HistoricalPackages = append(next.HistoricalPackages, next.Packages[i])
			bindGlobalPackageSources(&next.Packages[i], next.Sources)
		}
	}
	next.Identity = ""
	next.Identity = identity(next)
	if err := ValidateGlobal(next); err != nil {
		return nil, err
	}
	history := map[string][]byte{}
	if changedPackages["learn-docs-v1"] {
		p, err := packageByID(original, "learn-docs-v1")
		if err != nil {
			return nil, err
		}
		raw, err := Encode(original)
		if err != nil {
			return nil, err
		}
		history[historicalSourcePackagePath(p.ID, p.Identity)] = raw
	}
	addHistory := func(b []byte) Reference {
		ref := sourcestorage.HistoryReference(b)
		history[ref.Path] = b
		return ref
	}
	predecessor := addHistory(before)
	scopeBytes, err := Encode(next)
	if err != nil {
		return nil, err
	}
	scope := addHistory(scopeBytes)
	if m.Adoption == nil {
		snapshot, err := ReadSourceSnapshot(root)
		if err != nil {
			return nil, err
		}
		addHistory(snapshot)
		baseScope, err := ReferenceFile(root, GlobalPath)
		if err != nil {
			return nil, err
		}
		m.Adoption = &sourcestorage.AdoptedProjection{LegacyManifest: predecessor, LegacyScope: baseScope}
	}
	m.Adoption.Scope, m.Adoption.PredecessorManifest, m.Adoption.PageRegistry = scope, predecessor, registryRef
	m.Commit = o.Target

	catalogUpdates, tourUnits, tourContributors, err := prepareTourSourceSuccessor(root, changes, addHistory)
	if err != nil {
		return nil, err
	}
	units = append(units, tourUnits...)
	contributors = append(contributors, tourContributors...)
	sort.Slice(units, func(i, j int) bool {
		if units[i].Package == units[j].Package {
			return units[i].Index < units[j].Index
		}
		return units[i].Package < units[j].Package
	})
	for _, change := range catalogUpdates {
		changes[change.name] = change
	}
	for _, change := range changes {
		addHistory(change.old)
	}
	corpus, err := prepareSourceSuccessorCorpus(root, scope, changes, contributors)
	if err != nil {
		return nil, err
	}
	if corpus != nil {
		changes[corpus.name] = *corpus
		history["data/glossary-corpus-history/"+digest(corpus.old)+".json"] = corpus.old
		addHistory(corpus.old)
	}
	// The version's source mappings are returned by the existing projection.
	// They are also included in its manifest identity for exact later readers.
	m.Adoption.Units = make([]sourcestorage.SourceUnitChange, 0, len(units))
	for _, unit := range units {
		m.Adoption.Units = append(m.Adoption.Units, sourcestorage.SourceUnitChange(unit))
	}
	sealSourceManifest(m)
	if err := validateSourceManifest(*m); err != nil {
		return nil, err
	}
	result := &SourceSuccessorResult{Predecessor: predecessor, Target: o.Target, Paths: paths, Scope: scope, Manifest: m.Identity, Units: units, Overrides: overrides, Mutation: "none"}
	if !o.Apply {
		return result, nil
	}
	if m.Identity != o.Expected {
		return nil, fmt.Errorf("planned source successor identity changed; mutation=none")
	}
	manifest, err := Encode(m)
	if err != nil {
		return nil, err
	}
	changes[SourceManifestPath], err = existingSourceUpdate(root, SourceManifestPath, manifest)
	if err != nil || !bytes.Equal(changes[SourceManifestPath].old, before) {
		return nil, fmt.Errorf("source manifest changed before publication: %v", err)
	}
	if err := publishSourceProjection(root, changes, history, m); err != nil {
		return nil, err
	}
	result.Mutation = "applied"
	return result, nil
}

func checkSourceSuccessorPath(g *Global, name string) error {
	for _, s := range g.Sources {
		if s.Path != name {
			continue
		}
		if s.Package == "learn-docs-v1" && s.Kind == "page" && strings.HasSuffix(name, ".md") {
			return nil
		}
		if s.Package == "tour-v1" && (strings.HasSuffix(name, ".article") || strings.HasSuffix(name, ".go")) {
			return nil
		}
	}
	if strings.HasPrefix(name, "_content/solutions/") && strings.HasSuffix(name, ".md") {
		return nil
	}
	return fmt.Errorf("source path requires a different membership, dependency or runtime contract: %s", name)
}

// Older storage adoption deliberately left Tour runtime validation with
// Surface/release. Enrol already committed overrides at their actual installed
// bytes without attributing any of those bytes to the upstream target.
func retainTourRuntimeOverrides(root string, m *FrozenSourceManifest, g *Global, changed map[string]bool) ([]string, error) {
	files := make(map[string]*FrozenSourceFile, len(m.Files))
	for i := range m.Files {
		files[m.Files[i].Path] = &m.Files[i]
	}
	retained := []string{}
	for i, s := range g.Sources {
		if !tourRuntimeScript(s) {
			continue
		}
		row := files[s.Path]
		if row == nil || row.Classification != "project-override" {
			continue
		}
		if _, err := readAdoptedSource(root, *row); err == nil {
			continue
		}
		local, err := existingSourceUpdate(root, s.Path, nil)
		if err != nil || !sourcestorage.EquivalentRepositoryFileModes(local.mode, fs.FileMode(row.LocalMode)) {
			return nil, fmt.Errorf("project override path or mode changed: %s", s.Path)
		}
		head, err := sourceGit(root, "rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return nil, err
		}
		commit := strings.TrimSpace(string(head))
		committed, _, blob, err := sourceSuccessorBlob(root, commit, s.Path)
		if err != nil || !bytes.Equal(committed, local.old) || !gitObjectID(blob) {
			return nil, fmt.Errorf("uncommitted runtime override differs from registered source: %s", s.Path)
		}
		row.SHA256, row.Size, row.ProjectCommit, row.ProjectBlob = digest(local.old), int64(len(local.old)), commit, blob
		g.Sources[i].SHA256 = row.SHA256
		changed[s.Package] = true
		retained = append(retained, s.Path)
	}
	sort.Strings(retained)
	return retained, nil
}

func sourceSuccessorBlob(root, commit, name string) ([]byte, string, string, error) {
	tree, err := sourceGit(root, "ls-tree", "-z", commit, "--", name)
	if err != nil || len(tree) == 0 {
		return nil, "", "", err
	}
	row, path, ok := strings.Cut(strings.TrimSuffix(string(tree), "\x00"), "\t")
	fields := strings.Fields(row)
	if !ok || path != name || len(fields) != 3 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") || !gitObjectID(fields[2]) {
		return nil, "", "", fmt.Errorf("unsafe TARGET tree entry: %s", name)
	}
	size, err := sourceGit(root, "cat-file", "-s", fields[2])
	var length int64
	if err != nil {
		return nil, "", "", err
	}
	if _, err := fmt.Sscan(string(size), &length); err != nil || length < 0 || length > 32<<20 {
		return nil, "", "", fmt.Errorf("TARGET source size outside supported range: %s", name)
	}
	raw, err := sourceGit(root, "cat-file", "blob", fields[2])
	if err != nil {
		return nil, "", "", err
	}
	blob := sha1.New()
	fmt.Fprintf(blob, "blob %d\x00", len(raw))
	blob.Write(raw)
	if int64(len(raw)) != length || hex.EncodeToString(blob.Sum(nil)) != fields[2] {
		return nil, "", "", fmt.Errorf("TARGET Git blob mismatch: %s", name)
	}
	return append([]byte{}, raw...), fields[0], fields[2], nil
}

func prepareTourSourceSuccessor(root string, changes map[string]sourceUpdate, archive func([]byte) Reference) ([]sourceUpdate, []SourceUnitChange, []i18n.LanguageContributor, error) {
	tourChanged := false
	for name := range changes {
		tourChanged = tourChanged || strings.HasPrefix(name, "_content/tour/")
	}
	if !tourChanged {
		return nil, nil, nil, nil
	}
	before, err := checkedCatalog(root)
	if err != nil {
		return nil, nil, nil, err
	}
	dir, err := os.MkdirTemp("", "tour-source-projection-*")
	if err != nil {
		return nil, nil, nil, err
	}
	defer os.RemoveAll(dir)
	err = filepath.WalkDir(pathJoin(root, "_content/tour"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		name, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		raw, err := readRegular(root, filepath.ToSlash(name))
		if err != nil {
			return err
		}
		if change, ok := changes[name]; ok {
			if strings.HasSuffix(name, ".article") {
				beforeHeader, _, _ := bytes.Cut(change.old, []byte("\n* "))
				afterHeader, _, _ := bytes.Cut(change.next, []byte("\n* "))
				if !bytes.Equal(beforeHeader, afterHeader) {
					return fmt.Errorf("Tour article header change requires its own language scope: %s", name)
				}
			}
			raw = change.next
		}
		return SaveArtifact(dir, filepath.ToSlash(name), raw)
	})
	if err != nil {
		return nil, nil, nil, err
	}
	const upstreamManifest = "UPSTREAM_MANIFEST.tsv"
	tsv, err := readRegular(root, upstreamManifest)
	if err != nil {
		return nil, nil, nil, err
	}
	rows := strings.Split(string(tsv), "\n")
	count := 0
	for i, row := range rows {
		fields := strings.Split(row, "\t")
		change, ok := changes[fields[0]]
		if !ok {
			continue
		}
		if len(fields) != 6 || fields[0] != fields[1] || fields[2] != "exact" || fields[3] != digest(change.old) || fields[4] != digest(change.old) {
			return nil, nil, nil, fmt.Errorf("wrong predecessor Tour manifest row: %s", fields[0])
		}
		fields[3], fields[4] = digest(change.next), digest(change.next)
		rows[i] = strings.Join(fields, "\t")
		count++
	}
	for name := range changes {
		if strings.HasPrefix(name, "_content/tour/") {
			count--
		}
	}
	if count != 0 {
		return nil, nil, nil, fmt.Errorf("Tour manifest adoption path set mismatch")
	}
	projectedManifest := []byte(strings.Join(rows, "\n"))
	if err := SaveArtifact(dir, upstreamManifest, projectedManifest); err != nil {
		return nil, nil, nil, err
	}
	current, err := i18n.BuildSourceCatalog(dir)
	if err != nil {
		return nil, nil, nil, err
	}
	reconciled, err := i18n.ReconcileCatalogAfterSourceChange(before, current)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(before.Examples) != len(current.Examples) {
		return nil, nil, nil, fmt.Errorf("Tour Example membership changed")
	}
	for i, old := range before.Examples {
		example := current.Examples[i]
		if old.ID != example.ID || old.EligibleTranslation != example.EligibleTranslation || !reflect.DeepEqual(old.ReferencedBy, example.ReferencedBy) {
			return nil, nil, nil, fmt.Errorf("Tour Example membership changed: %s", old.ID)
		}
		if old.EligibleTranslation && old.SourceSHA256 != example.SourceSHA256 {
			return nil, nil, nil, fmt.Errorf("eligible Example source change requires explicit Example mapping: %s", old.ID)
		}
	}
	var units []SourceUnitChange
	var contributors []i18n.LanguageContributor
	for i, old := range before.Pages {
		p := reconciled.Pages[i]
		if p.ID != old.ID {
			return nil, nil, nil, fmt.Errorf("Tour stable Page index changed")
		}
		if p.SourceSHA256 != old.SourceSHA256 {
			if archive(old.Source).SHA256 != old.SourceSHA256 {
				return nil, nil, nil, fmt.Errorf("historic Tour section identity mismatch: %s", old.ID)
			}
			units = append(units, SourceUnitChange{"tour-v1", "/tour" + old.Route, i + 1, old.ID, p.ID, old.SourceSHA256, p.SourceSHA256})
			contributor, err := i18n.TourPageContributor(p, "")
			if err != nil {
				return nil, nil, nil, err
			}
			contributors = append(contributors, contributor)
		}
	}
	pages, conditional, err := i18n.CatalogBytes(reconciled)
	if err != nil {
		return nil, nil, nil, err
	}
	examples, err := i18n.ExampleCatalogBytes(current)
	if err != nil {
		return nil, nil, nil, err
	}
	outputs := []struct {
		name string
		data []byte
	}{{upstreamManifest, projectedManifest}, {"data/tour-pages.tsv", pages}, {"data/tour-conditional-pages.tsv", conditional}, {"data/tour-examples.tsv", examples}}
	var updates []sourceUpdate
	for _, out := range outputs {
		p, err := existingSourceUpdate(root, out.name, out.data)
		if err != nil {
			return nil, nil, nil, err
		}
		if !bytes.Equal(p.old, p.next) {
			updates = append(updates, p)
		}
	}
	return updates, units, contributors, nil
}

func publishSourceProjection(root string, changes map[string]sourceUpdate, history map[string][]byte, m *FrozenSourceManifest) error {
	lock, err := os.OpenFile(pathJoin(root, sourcestorage.MigrationLock), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("cannot acquire source publication lock: %w", err)
	}
	if err := lock.Close(); err != nil {
		return fmt.Errorf("source lock close: %v; mutation=unknown", err)
	}
	var installed []sourceUpdate
	after := func(p sourceUpdate, old, next []byte) error {
		return replaceSourceBytes(root, p.name, old, next, p.mode)
	}
	stop := func(err error) error {
		for i := len(installed) - 1; i >= 0; i-- {
			p := installed[i]
			if rollback := after(p, p.next, p.old); rollback != nil {
				return fmt.Errorf("%v; source rollback failed: %v; mutation=unknown", err, rollback)
			}
		}
		if cleanup := os.Remove(lock.Name()); cleanup != nil {
			return fmt.Errorf("%v; source lock cleanup failed: %v; mutation=unknown", err, cleanup)
		}
		return fmt.Errorf("%w; active source mutation=none", err)
	}
	if _, err := readRegularReference(root, m.Adoption.PageRegistry); err != nil {
		return stop(err)
	}
	order := make([]string, 0, len(changes))
	for name, p := range changes {
		current, err := readRegular(root, name)
		if err != nil || !bytes.Equal(current, p.old) {
			return stop(fmt.Errorf("source CAS failed: %s: %v", name, err))
		}
		info, err := os.Lstat(pathJoin(root, name))
		if err != nil || info.Mode().Perm() != p.mode {
			return stop(fmt.Errorf("source CAS mode changed: %s: %v", name, err))
		}
		unchanged := p.old != nil && p.next != nil && bytes.Equal(p.old, p.next)
		if name != SourceManifestPath && !unchanged {
			order = append(order, name)
		}
	}
	for name, b := range history {
		if err := SaveArtifact(root, name, b); err != nil {
			return stop(err)
		}
	}
	sort.Strings(order)
	if p, ok := changes[SourceManifestPath]; !ok || p.old == nil || p.next == nil {
		return stop(fmt.Errorf("source publication missing manifest CAS"))
	} else if !bytes.Equal(p.old, p.next) {
		order = append(order, SourceManifestPath)
	}
	for _, name := range order {
		p := changes[name]
		if err := after(p, p.old, p.next); err != nil {
			return stop(err)
		}
		installed = append(installed, p)
	}
	if _, err := readAdoptedScopeAt(root, m); err != nil {
		return stop(err)
	}
	if _, err := checkedCatalog(root); err != nil {
		return stop(err)
	}
	for name, p := range changes {
		b, err := readRegular(root, name)
		if p.next == nil {
			if os.IsNotExist(err) {
				continue
			}
		} else if err == nil && bytes.Equal(b, p.next) {
			info, modeErr := os.Lstat(pathJoin(root, name))
			if modeErr == nil && info.Mode().Perm() == p.mode {
				continue
			}
		}
		return stop(fmt.Errorf("published source bytes mismatch: %s: %v", name, err))
	}
	if err := os.Remove(lock.Name()); err != nil {
		return fmt.Errorf("source published but lock cleanup failed: %v; mutation=unknown", err)
	}
	return nil
}

func replaceSourceBytes(root, name string, old, next []byte, mode fs.FileMode) error {
	b, err := readRegular(root, name)
	if old == nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("expected absent source path: %s", name)
		}
		return installSourceFile(root, name, next, mode)
	}
	if err != nil || !bytes.Equal(b, old) {
		return fmt.Errorf("source bytes changed before replacement: %s: %v", name, err)
	}
	dest := pathJoin(root, name)
	info, err := os.Lstat(dest)
	if err != nil || info.Mode().Perm() != mode {
		return fmt.Errorf("source file mode changed before replacement: %s", name)
	}
	if next == nil {
		return os.Remove(dest)
	}
	f, err := os.CreateTemp(filepath.Dir(dest), ".source-replacement-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(next); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), dest)
}
