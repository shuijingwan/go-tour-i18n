package sitecontent

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

// NativeCourseSourceInputs verifies the installed, registered predecessor
// before any language work. Re-use project publication's exact projection
// comparison on a private corpus, without publishing or changing any bytes.
func NativeCourseSourceInputs(root string) (*i18n.CourseSourceUpdate, error) {
	g, err := readAdoptedScope(root)
	if err != nil {
		return nil, err
	}
	if g == nil {
		return nil, fmt.Errorf("course source update requires an adopted source projection")
	}
	if _, err := LoadPageRegistry(root, g); err != nil {
		return nil, err
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		return nil, err
	}
	corpus, err := BuildUnifiedCorpus(root)
	if err != nil {
		return nil, err
	}
	path := i18n.PackageSEOSourcePath(cat)
	data, err := readRegular(root, path)
	if err != nil {
		return nil, err
	}
	return verifiedCoursePredecessor(root, cat, corpus, path, data)
}

// Read the registered English asset and corpus at HEAD. Only the English
// asset may be pending. Its exact installed bytes are checked by Revise.
func NativeCourseRevisionInputs(root, registeredSHA string) (*i18n.CourseSourceUpdate, error) {
	if !validSHA(registeredSHA) {
		return nil, fmt.Errorf("registered course source SHA required")
	}
	if err := replacementPublicationGuard(root); err != nil {
		return nil, err
	}
	m, err := loadSourceManifest(root)
	if err != nil {
		return nil, err
	}
	if m.Adoption == nil {
		return nil, fmt.Errorf("course source revision requires an adopted source projection")
	}
	g, err := readAdoptedScopeAt(root, m)
	if err != nil {
		return nil, err
	}
	if _, err := LoadPageRegistry(root, g); err != nil {
		return nil, err
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		return nil, err
	}
	head, err := sourceGit(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return nil, err
	}
	commit := strings.TrimSpace(string(head))
	path := i18n.PackageSEOSourcePath(cat)
	data, _, _, err := sourceSuccessorBlob(root, commit, path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || digest(data) != registeredSHA {
		return nil, fmt.Errorf("registered course source does not match HEAD")
	}
	raw, _, _, err := sourceSuccessorBlob(root, commit, i18n.GlossaryCorpusPath)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("missing registered corpus at HEAD")
	}
	corpus, err := projectPredecessorCorpus(root, digest(raw), map[string][]byte{path: data}, m.Adoption.Scope)
	if err != nil {
		return nil, err
	}
	plan, err := verifiedCoursePredecessor(root, cat, corpus, path, data)
	if err != nil {
		return nil, err
	}
	plan.CorpusSHA256 = digest(raw)
	return plan, nil
}

func projectPredecessorCorpus(root, priorSHA string, previous map[string][]byte, scope Reference) (*i18n.GlossarySourceCorpus, error) {
	corpus, err := i18n.LoadProjectSourcePredecessor(root, priorSHA, previous)
	if err != nil {
		return nil, err
	}
	foundScope := false
	for _, ref := range corpus.Sources {
		foundScope = foundScope || (ref.Path == scope.Path && ref.SHA256 == scope.SHA256)
	}
	if !foundScope {
		return nil, fmt.Errorf("project predecessor corpus does not bind current adopted Content Scope")
	}
	manifestExists, snapshotExists, err := terminologyAuthorityFilesExist(root)
	if err != nil || manifestExists != snapshotExists {
		return nil, fmt.Errorf("project predecessor terminology authority incomplete: %v", err)
	}
	var terminology *TerminologyDiscoveryAuthority
	var snapshot []byte
	if manifestExists {
		terminology, snapshot, err = LoadTerminologyAuthority(root)
		if err != nil {
			return nil, err
		}
	}
	if err := checkCorpusTerminologyBinding(root, corpus, terminology, snapshot); err != nil {
		return nil, err
	}
	return corpus, nil
}

func verifiedCoursePredecessor(root string, cat *i18n.Catalog, corpus *i18n.GlossarySourceCorpus, path string, data []byte) (*i18n.CourseSourceUpdate, error) {
	plan, rows, err := i18n.PrepareCourseSourceUpdate(root, cat, data)
	if err != nil {
		return nil, err
	}
	if err := replaceProjectContributors(corpus, path, "seo:", data, data, rows, rows); err != nil {
		return nil, err
	}
	return plan, nil
}

// Project source maintenance uses the same source publication owner, but the
// upstream commit, Tour TU membership and Content Scope are unchanged. Only
// already committed presentation, English UI and reviewed native Course
// inputs may be enrolled. Current readers never accept unregistered bytes.
func projectSourceSuccessor(root string, o SourceSuccessorOptions) (*SourceSuccessorResult, error) {
	if o.WebsiteRoot != "" || !gitObjectID(o.ProjectBase) || !gitObjectID(o.Target) || o.ProjectBase == o.Target ||
		!validSHA(o.Prior) || !validSHA(o.PriorCorpus) || len(o.Paths) == 0 {
		return nil, fmt.Errorf("project source successor requires distinct exact project commits, manifest and corpus SHA pins, explicit paths, and no website root")
	}
	if (o.Apply && (!validSHA(o.Expected) || !validSHA(o.ExpectedCorpus))) || (!o.Apply && (o.Expected != "" || o.ExpectedCorpus != "")) {
		return nil, fmt.Errorf("project source apply requires both expected manifest identity and corpus SHA from preflight")
	}
	if err := sharedRepresentationPublicationGuard(root); err != nil {
		return nil, err
	}
	if err := replacementPublicationGuard(root); err != nil {
		return nil, err
	}
	before, err := readRegularReference(root, Reference{Path: SourceManifestPath, SHA256: o.Prior})
	if err != nil {
		return nil, fmt.Errorf("project manifest predecessor CAS: %w", err)
	}
	m, err := loadSourceManifest(root)
	if err != nil {
		return nil, err
	}
	if m.Adoption == nil {
		return nil, fmt.Errorf("project source maintenance requires the adopted repo-local source projection")
	}
	if head, err := sourceGit(root, "rev-parse", "--verify", "HEAD^{commit}"); err != nil || strings.TrimSpace(string(head)) != o.Target {
		return nil, fmt.Errorf("project target must be the exact committed HEAD")
	}
	if kind, err := sourceGit(root, "cat-file", "-t", o.ProjectBase); err != nil || string(kind) != "commit\n" {
		return nil, fmt.Errorf("project predecessor is not a commit")
	}
	if _, err := sourceGit(root, "merge-base", "--is-ancestor", o.ProjectBase, o.Target); err != nil {
		return nil, fmt.Errorf("project target must descend from its predecessor: %w", err)
	}
	corpusBytes, err := readRegularReference(root, Reference{Path: i18n.GlossaryCorpusPath, SHA256: o.PriorCorpus})
	if err != nil {
		return nil, fmt.Errorf("project corpus predecessor CAS: %w", err)
	}

	coursePath := i18n.PackageSEOSourcePath(nil)
	paths := append([]string(nil), o.Paths...)
	sort.Strings(paths)
	diff, err := sourceGit(root, "diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", o.ProjectBase, o.Target,
		"--", "_content/tour", "_content/js/playground.js", i18n.TourUISourcePath, coursePath)
	if err != nil {
		return nil, err
	}
	committedPaths := strings.Split(strings.TrimSuffix(string(diff), "\x00"), "\x00")
	sort.Strings(committedPaths)
	if !reflect.DeepEqual(paths, committedPaths) {
		return nil, fmt.Errorf("project Tour source paths must exactly match the committed source diff")
	}
	changes := make(map[string]sourceUpdate, len(paths)+2)
	history := map[string][]byte{}
	archive := func(b []byte) Reference {
		ref := sourcestorage.HistoryReference(b)
		history[ref.Path] = b
		return ref
	}
	predecessor := archive(before)
	rows := make(map[string]*FrozenSourceFile, len(m.Files))
	for i := range m.Files {
		rows[m.Files[i].Path] = &m.Files[i]
	}
	previous := map[string][]byte{}
	overrides := []string{}
	for i, name := range paths {
		if !validPath(name) || (i > 0 && paths[i-1] == name) {
			return nil, fmt.Errorf("invalid or duplicate project source path: %s", name)
		}
		contributor := name == i18n.TourUISourcePath || name == coursePath
		if !contributor && o.CorpusOnly {
			return nil, fmt.Errorf("corpus-only maintenance cannot enroll presentation or other sources: %s", name)
		}
		if !contributor && !projectTourRuntimePath(name) {
			return nil, fmt.Errorf("project successor path is outside Tour presentation, English UI and native Course descriptions: %s", name)
		}
		old, oldMode, _, err := sourceSuccessorBlob(root, o.ProjectBase, name)
		if err != nil || old == nil {
			return nil, fmt.Errorf("missing project predecessor blob: %s: %v", name, err)
		}
		change, mode, blob, err := committedProjectInput(root, o.Target, name)
		if err != nil {
			return nil, err
		}
		if oldMode != mode || bytes.Equal(old, change.next) {
			return nil, fmt.Errorf("project source unchanged, missing or mode changed: %s", name)
		}
		// Already installed source bytes are CAS inputs, never overwritten by
		// this publication. The original committed bytes are immutable history.
		changes[name] = change
		archive(old)
		if contributor {
			previous[name] = old
			continue
		}
		row := rows[name]
		if row == nil || row.GitMode != mode || !sourcestorage.EquivalentRepositoryFileModes(fs.FileMode(row.LocalMode), change.mode) ||
			row.SHA256 != digest(old) || row.Size != int64(len(old)) {
			return nil, fmt.Errorf("project predecessor does not match registered source: %s", name)
		}
		if row.Classification != "project-owned" {
			provenance := sourcestorage.OverrideProvenance(name)
			if provenance == "" || row.UpstreamPath != name {
				return nil, fmt.Errorf("project runtime override lacks registered source policy: %s", name)
			}
			row.Classification, row.Role, row.Provenance = "project-override", "project-runtime", provenance
		}
		row.SHA256, row.Size = digest(change.next), int64(len(change.next))
		row.ProjectCommit, row.ProjectBlob = o.Target, blob
		row.LocalMode = uint32(change.mode)
		overrides = append(overrides, name)
	}

	// A contributor-only change keeps the original manifest byte for byte.
	// It neither approves nor reclassifies any presentation file.
	manifest := before
	if !o.CorpusOnly {
		m.Adoption.PredecessorManifest = predecessor
		sealSourceManifest(m)
		if err := validateSourceManifest(*m); err != nil {
			return nil, err
		}
		manifest, err = Encode(m)
		if err != nil {
			return nil, err
		}
	}
	tourFiles, err := listFiles(os.DirFS(root), "_content/tour")
	if err != nil {
		return nil, err
	}
	for _, name := range tourFiles {
		if rows[name] == nil {
			return nil, fmt.Errorf("unregistered Tour source path: %s", name)
		}
	}
	g, err := readAdoptedScopeAt(root, m)
	if err != nil {
		return nil, err
	}
	// In corpus-only mode a previously committed presentation version may
	// differ from its provenance. Bind all such assets to the exact target
	// and CAS the observed bytes without publishing them. Keep strict frozen
	// checks for all other sources and for presentation maintenance.
	if o.CorpusOnly {
		for _, source := range g.Sources {
			name := currentSourceReference(source).Path
			if row := rows[name]; row != nil && adoptedScopePresentation(source, *row) {
				change, _, _, err := committedProjectInput(root, o.Target, name)
				if err != nil {
					return nil, err
				}
				changes[name] = change
			}
		}
	}
	for _, row := range m.Files {
		if _, bound := changes[row.Path]; projectTourRuntimePath(row.Path) && !(o.CorpusOnly && bound) {
			if _, err := readAdoptedSource(root, row); err != nil {
				return nil, err
			}
		}
	}
	if _, err := LoadPageRegistry(root, g); err != nil {
		return nil, err
	}
	catalog, err := checkedCatalog(root)
	if err != nil {
		return nil, err
	}

	scope := m.Adoption.Scope
	corpus, err := projectPredecessorCorpus(root, o.PriorCorpus, previous, scope)
	if err != nil {
		return nil, err
	}
	if prior, ok := previous[i18n.TourUISourcePath]; ok {
		if err := updateProjectUICorpus(corpus, prior, changes[i18n.TourUISourcePath].next); err != nil {
			return nil, err
		}
	}
	if prior, ok := previous[coursePath]; ok {
		next := changes[coursePath].next
		oldRows, newRows, err := i18n.ProjectCourseContributors(root, catalog, prior, next)
		if err != nil {
			return nil, err
		}
		if err := replaceProjectContributors(corpus, coursePath, "seo:", prior, next, oldRows, newRows); err != nil {
			return nil, err
		}
	}
	// Adopted corpus normally binds the unchanged scope, not the current
	// manifest. If it also binds the manifest, carry forward that exact ref.
	for i, ref := range corpus.Sources {
		if ref.Path == SourceManifestPath {
			corpus.Sources[i].SHA256 = digest(manifest)
		}
	}
	if err := i18n.ValidateGlossaryCorpus(corpus); err != nil {
		return nil, err
	}
	nextCorpus, err := Encode(corpus)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(corpusBytes, nextCorpus) {
		archive(corpusBytes)
		history["data/glossary-corpus-history/"+digest(corpusBytes)+".json"] = corpusBytes
	}
	result := &SourceSuccessorResult{
		Predecessor: predecessor, Target: o.Target, Paths: paths, Scope: scope,
		Manifest: m.Identity, Units: []SourceUnitChange{}, Overrides: overrides, Mutation: "none",
		ProjectBase: o.ProjectBase, PriorCorpus: o.PriorCorpus, CorpusSHA: digest(nextCorpus),
	}
	if !o.Apply {
		return result, nil
	}
	if result.Manifest != o.Expected || result.CorpusSHA != o.ExpectedCorpus {
		return nil, fmt.Errorf("project source successor plan changed; mutation=none")
	}
	for name, payload := range map[string][]byte{SourceManifestPath: manifest, i18n.GlossaryCorpusPath: nextCorpus} {
		change, err := existingSourceUpdate(root, name, payload)
		if err != nil {
			return nil, err
		}
		expected := before
		if name == i18n.GlossaryCorpusPath {
			expected = corpusBytes
		}
		if !bytes.Equal(change.old, expected) {
			return nil, fmt.Errorf("project source authority changed before publication: %s", name)
		}
		changes[name] = change
	}
	if err := publishSourceProjection(root, changes, history, m); err != nil {
		return nil, err
	}
	result.Mutation = "applied"
	return result, nil
}

func committedProjectInput(root, target, name string) (sourceUpdate, string, string, error) {
	next, mode, blob, err := sourceSuccessorBlob(root, target, name)
	if err != nil || next == nil {
		return sourceUpdate{}, "", "", fmt.Errorf("missing project target blob: %s: %v", name, err)
	}
	change, err := existingSourceUpdate(root, name, next)
	if err != nil || !bytes.Equal(change.old, next) {
		return sourceUpdate{}, "", "", fmt.Errorf("working-tree project source differs from committed target: %s: %v", name, err)
	}
	actualMode, err := sourcestorage.RepositoryFileMode(change.mode)
	if err != nil || fmt.Sprintf("100%03o", actualMode) != mode {
		return sourceUpdate{}, "", "", fmt.Errorf("project source mode differs from committed target: %s", name)
	}
	return change, mode, blob, nil
}

func projectTourRuntimePath(name string) bool {
	return name == "_content/js/playground.js" || tourSurfaceRuntimePath(name)
}

// Replace only the English UI contributors, proving their entire predecessor
// set with the same parser used by the normal unified corpus builder. All
// unrelated contributor identities and physical references are carried.
func updateProjectUICorpus(c *i18n.GlossarySourceCorpus, oldBytes, newBytes []byte) error {
	oldUI, err := ui.ParseEnglishSource(oldBytes)
	if err != nil {
		return err
	}
	newUI, err := ui.ParseEnglishSource(newBytes)
	if err != nil {
		return err
	}
	for key, old := range oldUI.Messages {
		next, ok := newUI.Messages[key]
		if !ok || next.Kind != old.Kind {
			return fmt.Errorf("project UI source removal or kind change requires separate authority: %s", key)
		}
		if next == old {
			continue
		}
		if old.Kind == "rich" && !ui.SameRichMarkup(old, next) {
			return fmt.Errorf("project UI source markup changed: %s", key)
		}
		if _, err := i18n.ProjectTourUIMessageAudit("ui:"+key, key, next, old); err != nil {
			return fmt.Errorf("project UI source %s: %w", key, err)
		}
	}
	old, err := i18n.TourUIContributors(oldUI)
	if err != nil {
		return err
	}
	next, err := i18n.TourUIContributors(newUI)
	if err != nil {
		return err
	}
	return replaceProjectContributors(c, i18n.TourUISourcePath, "ui:", oldBytes, newBytes, old, next)
}

// Change only the selected family's rows after proving its exact previous
// projection. Artifact bytes and contributor identity are separate pins.
func replaceProjectContributors(c *i18n.GlossarySourceCorpus, path, prefix string, oldBytes, newBytes []byte, before, after []i18n.LanguageContributor) error {
	index := func(contributors []i18n.LanguageContributor) (map[string]i18n.LanguageContributor, error) {
		result := make(map[string]i18n.LanguageContributor, len(contributors))
		for _, contributor := range contributors {
			if _, present := result[contributor.ID]; present || contributor.Path != path || !strings.HasPrefix(contributor.ID, prefix) {
				return nil, fmt.Errorf("invalid or duplicate project contributor: %s", contributor.ID)
			}
			if c.Schema == i18n.GlossaryCorpusSchemaV2 {
				contributor.Purpose = i18n.ContributorPurposeActiveContent
				contributor.SourceSHA = i18n.ContributorIdentity(contributor)
			}
			result[contributor.ID] = contributor
		}
		return result, nil
	}
	old, err := index(before)
	if err != nil {
		return err
	}
	next, err := index(after)
	if err != nil {
		return err
	}
	var contributors []i18n.LanguageContributor
	for _, existing := range c.Contributors {
		if existing.Path != path && !strings.HasPrefix(existing.ID, prefix) {
			contributors = append(contributors, existing)
			continue
		}
		if prior, ok := old[existing.ID]; !ok || !reflect.DeepEqual(prior, existing) {
			return fmt.Errorf("predecessor corpus projection mismatch: %s", existing.ID)
		}
		delete(old, existing.ID)
	}
	if len(old) != 0 {
		return fmt.Errorf("predecessor corpus projection incomplete: %s", path)
	}
	for _, value := range next {
		contributors = append(contributors, value)
	}
	sort.Slice(contributors, func(i, j int) bool { return contributors[i].ID < contributors[j].ID })
	c.Contributors = contributors
	for i, ref := range c.Sources {
		if ref.Path == path && ref.SHA256 == digest(oldBytes) {
			c.Sources[i].SHA256 = digest(newBytes)
			c.Identity = i18n.CorpusIdentity(*c)
			return i18n.ValidateGlossaryCorpus(c)
		}
	}
	return fmt.Errorf("predecessor corpus reference mismatch: %s", path)
}
