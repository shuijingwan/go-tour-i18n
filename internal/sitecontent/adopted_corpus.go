package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"sort"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Reuses the existing corpus-successor CAS/archive/pending marker. Adoption is
// source governance; it deliberately makes the old full Review non-current.
func BuildAdoptedCorpusSuccessor(root string) (*CorpusSuccessor, error) {
	v := successorValidation(root, nil)
	const lock = "data/.glossary-corpus.lock"
	if err := v.guard.optional(lock); err != nil || !v.guard.absent[lock] {
		return nil, fmt.Errorf("mutation=unknown: corpus publication lock present/unsafe: %s", lock)
	}
	return buildCurrentAdoptedCorpus(root, v)
}

// The publisher invokes the same preflight while holding the corpus lock.
func buildCurrentAdoptedCorpus(root string, v *structuredSuccessorValidation) (*CorpusSuccessor, error) {
	for _, name := range []string{"data/.corpus-successor-pending", StructuredSourceReplacementPending, sourceMigrationLock, SharedRepresentationPending, SharedReattestationPending} {
		if err := v.guard.optional(name); err != nil || !v.guard.absent[name] {
			return nil, fmt.Errorf("mutation=unknown: publication lock or marker present/unsafe: %s", name)
		}
	}
	b, err := v.guard.readRegular(root, i18n.GlossaryCorpusPath)
	if err != nil {
		return nil, err
	}
	old, err := decodeProjectionCorpus(b)
	if err != nil {
		return nil, err
	}
	// A failed ordinary currentness check can only enter the projection
	// through an exact, published replacement of this corpus basis.
	_, currentErr := i18n.LoadUnifiedGlossaryCorpus(root)
	p, err := buildAdoptedCorpusSuccessorFrom(root, old, b, currentErr, v)
	if err != nil {
		return nil, err
	}
	if err := v.verifyObserved(); err != nil {
		return nil, err
	}
	return p, nil
}

func buildAdoptedCorpusSuccessorFrom(root string, old *i18n.GlossarySourceCorpus, oldBytes []byte, currentErr error, contexts ...*structuredSuccessorValidation) (*CorpusSuccessor, error) {
	canonical, err := Encode(old)
	if err != nil || !bytes.Equal(canonical, oldBytes) {
		return nil, fmt.Errorf("predecessor corpus non-canonical")
	}
	v := successorValidation(root, contexts)
	g, err := loadSourceCurrent(root, v)
	if err != nil {
		return nil, err
	}
	heads := g.StructuredSuccessors
	if g.UpstreamCommit != UpstreamCommit {
		// The merged adopted Scope fixes the upstream source epoch. Its
		// structured receipt list is a snapshot, while the existing current
		// pointer registry owns later repository-owned source replacements.
		currentHeads, err := readStructuredSourceHeads(root, v)
		if err != nil {
			return nil, err
		}
		heads = []Reference{}
		for _, head := range currentHeads {
			heads = append(heads, head.ref)
		}
	}
	refs := append(append([]Reference{}, g.PackageAdoptions...), heads...)
	if len(refs) == 0 {
		return nil, fmt.Errorf("explicit current source adoption required")
	}
	current, err := projectAdoptedCorpusAtHeads(root, g, old, heads, digest(oldBytes), currentErr, v)
	if err != nil {
		return nil, err
	}
	return describeAdoptedCorpusSuccessor(refs, old, digest(oldBytes), current)
}

// Describe the exact delta between two already validated corpus projections.
// Historical receipts can be checked against their published bytes without
// running the source projection again.
func describeAdoptedCorpusSuccessor(refs []Reference, old *i18n.GlossarySourceCorpus, oldSHA string, current *i18n.GlossarySourceCorpus) (*CorpusSuccessor, error) {
	p := &CorpusSuccessor{Schema: CorpusSuccessorSchema, State: "pending", ProjectionAuthorities: refs, Predecessor: Reference{i18n.GlossaryCorpusPath, oldSHA}, PredecessorIdentity: old.Identity,
		Additions: []i18n.LanguageContributor{}, Retirements: []i18n.LanguageContributor{}, NotPresent: []string{}, Result: *current}
	before, after := map[string]i18n.LanguageContributor{}, map[string]i18n.LanguageContributor{}
	for _, c := range old.Contributors {
		before[c.ID] = c
	}
	for _, c := range current.Contributors {
		after[c.ID] = c
	}
	unchanged := []i18n.LanguageContributor{}
	for _, c := range old.Contributors {
		if next, ok := after[c.ID]; ok && reflect.DeepEqual(c, next) {
			unchanged = append(unchanged, c)
		} else {
			p.Retirements = append(p.Retirements, c)
		}
	}
	for _, c := range current.Contributors {
		if previous, ok := before[c.ID]; !ok || !reflect.DeepEqual(previous, c) {
			p.Additions = append(p.Additions, c)
			p.ProposedContexts += len(c.Contexts)
		}
		p.NetContexts += len(c.Contexts)
	}
	for _, c := range old.Contributors {
		p.NetContexts -= len(c.Contexts)
	}
	p.UnchangedCount, p.UnchangedIdentity = len(unchanged), identity(unchanged)
	p.Changed = current.Identity != old.Identity
	if !p.Changed {
		return nil, fmt.Errorf("source adoption corpus has no delta")
	}
	b, err := Encode(current)
	if err != nil {
		return nil, err
	}
	p.ResultSHA = digest(b)
	p.Identity = identity(*p)
	return p, nil
}

// Incremental source governance preserves the frozen unaffected projection,
// rather than silently re-extracting the historical corpus with a new parser.
// Every old and new physical source reference is still checked afresh.
func projectAdoptedCorpus(root string, g *Global, old *i18n.GlossarySourceCorpus) (*i18n.GlossarySourceCorpus, error) {
	return projectAdoptedCorpusAtSources(root, g, old)
}

func projectAdoptedCorpusAtSources(root string, g *Global, old *i18n.GlossarySourceCorpus, contexts ...*structuredSuccessorValidation) (*i18n.GlossarySourceCorpus, error) {
	b, err := Encode(old)
	if err != nil {
		return nil, err
	}
	return projectAdoptedCorpusAtHeads(root, g, old, g.StructuredSuccessors, digest(b), nil, successorValidation(root, contexts))
}

func projectAdoptedCorpusAtHeads(root string, g *Global, old *i18n.GlossarySourceCorpus, heads []Reference, oldSHA string, currentErr error, v *structuredSuccessorValidation) (*i18n.GlossarySourceCorpus, error) {
	current := *old
	current.Contributors = append([]i18n.LanguageContributor{}, old.Contributors...)
	current.PackageAuthorities = append([]i18n.GlossaryCorpusPackageAuthority(nil), old.PackageAuthorities...)
	refs := map[string]string{}
	add := func(ref Reference) error {
		if prior, ok := refs[ref.Path]; ok && prior != ref.SHA256 {
			return fmt.Errorf("source projection reference conflict: %s", ref.Path)
		}
		refs[ref.Path] = ref.SHA256
		return nil
	}
	for _, ref := range old.Sources {
		refs[ref.Path] = ref.SHA256
	}
	manifest, err := loadSourceManifest(root)
	adopted := err == nil && manifest.Adoption != nil
	if adopted {
		if !corpusContainsReference(old, manifest.Adoption.Scope) {
			return nil, fmt.Errorf("corpus does not bind the current adopted Content Scope")
		}
		if err := v.guard.directory(PagePackageAdoptionRoot + "current"); err != nil {
			return nil, err
		}
		if len(v.guard.dirs[PagePackageAdoptionRoot+"current"]) != len(g.PackageAdoptions) || len(old.PackageAuthorities) != len(g.PackageAdoptions) {
			return nil, fmt.Errorf("adopted corpus Page package authority set changed")
		}
	} else if err == nil {
		delete(refs, SnapshotPath)
		ref, err := ReferenceFile(root, SourceManifestPath)
		if err != nil {
			return nil, err
		}
		if err = add(ref); err != nil {
			return nil, err
		}
		for _, name := range manifest.Legacy.Paths {
			ref, err = ReferenceFile(root, adoptedSourcePath(name))
			if err != nil {
				return nil, err
			}
			if err = add(ref); err != nil {
				return nil, err
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	for _, ref := range g.PackageAdoptions {
		if adopted {
			// C1 has already enrolled this Page package in its exact
			// merged scope/corpus. Retain those current references instead
			// of reintroducing the historical manifest or frozen Page SHA.
			bound := false
			for _, binding := range old.PackageAuthorities {
				if binding.Authority == (i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: ref.SHA256}) {
					pointer, _ := Encode(ref)
					bound = corpusContainsReference(old, ref) && corpusContainsReference(old, Reference{pagePackageCurrent(binding.Package), digest(pointer)})
				}
			}
			if !bound {
				return nil, fmt.Errorf("adopted corpus missing exact Page package authority")
			}
			continue
		}
		a, err := CheckPagePackageAdoption(root, ref, v)
		if err != nil {
			return nil, err
		}
		exists := false
		for _, binding := range current.PackageAuthorities {
			if binding.Package == a.Package.ID {
				if binding.Authority != (i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: ref.SHA256}) {
					return nil, fmt.Errorf("registered corpus package authority conflict")
				}
				exists = true
			}
		}
		binding := i18n.GlossaryCorpusPackageAuthority{Package: a.Package.ID, Authority: i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: ref.SHA256}, SourcePaths: []string{}}
		for _, d := range a.Documents {
			binding.SourcePaths = append(binding.SourcePaths, d.Path)
			if exists {
				continue
			}
			c, err := projectedDocumentContributor(d, a.Package.ID)
			if err != nil {
				return nil, err
			}
			if current.Schema == i18n.GlossaryCorpusSchemaV2 {
				c.Purpose = i18n.ContributorPurposeActiveContent
				c.SourceSHA = i18n.ContributorIdentity(c)
			}
			current.Contributors = append(current.Contributors, c)
		}
		if !exists {
			sort.Strings(binding.SourcePaths)
			current.PackageAuthorities = append(current.PackageAuthorities, binding)
		}
		if err = add(a.FrozenManifest); err != nil {
			return nil, err
		}
		for _, name := range []string{ref.Path, pagePackageCurrent(a.Package.ID), a.Proposal.Path} {
			r, err := ReferenceFile(root, name)
			if err != nil {
				return nil, err
			}
			if err = add(r); err != nil {
				return nil, err
			}
		}
		for _, s := range a.Sources {
			if err = add(Reference{s.Path, s.SHA256}); err != nil {
				return nil, err
			}
		}
	}
	var replacement *StructuredSourceSuccessor
	var replacementRef Reference
	priorHeads := map[string][]Reference{}
	for _, ref := range heads {
		a, err := checkStructuredSourceSuccessor(root, ref, 0, v)
		if err != nil {
			return nil, err
		}
		id := "source:" + a.Previous.Path
		index := -1
		for i, c := range current.Contributors {
			if c.ID == id {
				index = i
			}
		}
		if index < 0 {
			return nil, fmt.Errorf("source successor corpus predecessor missing")
		}
		c := current.Contributors[index]
		if c.Package != a.Package || c.Path != a.Previous.Path || c.Parser != UnitContract || !c.Structured || c.Route != a.Old.Route {
			return nil, fmt.Errorf("source successor corpus predecessor binding mismatch")
		}
		// An already registered exact source authority is retained, not replayed.
		if _, registered := refs[ref.Path]; !registered {
			if a.Replacement != nil {
				r := a.Replacement
				if replacement != nil || r.CorpusSHA != oldSHA || r.CorpusIdentity != old.Identity || !corpusContainsReference(old, r.PriorPointer) || !corpusContainsReference(old, r.Predecessor) {
					return nil, fmt.Errorf("replacement requires exact prior corpus basis and pointer")
				}
				replacement, replacementRef = a, ref
				projection, err := projectedDocumentContributor(a.Current, a.Package)
				if err != nil {
					return nil, err
				}
				projection.Purpose = c.Purpose
				// A consumed replacement establishes a new semantic projection
				// even when a reordering leaves terminology text unchanged.
				for i := range projection.Contexts {
					projection.Contexts[i].ID = a.Identity + "/" + projection.Contexts[i].ID
				}
				projection.SourceSHA = i18n.ContributorIdentity(projection)
				current.Contributors[index] = projection
			} else {
				inserted := a.Current
				inserted.Units = nil
				wanted := map[string]bool{}
				for _, id := range a.AddedIDs {
					wanted[id] = true
				}
				for _, u := range a.Current.Units {
					if wanted[u.ID] {
						inserted.Units = append(inserted.Units, u)
					}
				}
				addition, err := projectedDocumentContributor(inserted, a.Package)
				if err != nil {
					return nil, err
				}
				c.Contexts = append([]i18n.LanguageContext{}, c.Contexts...)
				seen := map[string]bool{}
				for _, ctx := range c.Contexts {
					seen[ctx.ID] = true
				}
				for _, ctx := range addition.Contexts {
					for seen[ctx.ID] {
						ctx.ID += "x"
					}
					seen[ctx.ID] = true
					c.Contexts = append(c.Contexts, ctx)
				}
				sort.Slice(c.Contexts, func(i, j int) bool { return c.Contexts[i].ID < c.Contexts[j].ID })
				c.SourceSHA = i18n.ContributorIdentity(c)
				current.Contributors[index] = c
			}
		}
		pointerName := structuredSourceCurrent(a.Previous.Path)
		pointerBytes, _ := Encode(ref)
		priorHead := ref
		if prior, ok := refs[pointerName]; ok && prior != digest(pointerBytes) {
			if replacementRef != ref || prior != a.Replacement.PriorPointer.SHA256 {
				return nil, fmt.Errorf("source projection prior pointer mismatch")
			}
			priorHead = a.Replacement.Predecessor
			delete(refs, pointerName)
		}
		priorHeads[a.Package] = append(priorHeads[a.Package], priorHead)
		if err := add(Reference{pointerName, digest(pointerBytes)}); err != nil {
			return nil, err
		}
		for _, name := range []string{ref.Path, a.Proposal.Path, a.Body.Path} {
			r, err := ReferenceFile(root, name)
			if err != nil {
				return nil, err
			}
			if err = add(r); err != nil {
				return nil, err
			}
		}
	}
	if replacement == nil && currentErr != nil {
		return nil, currentErr
	}
	if replacement != nil {
		peers := priorHeads[replacement.Package]
		sort.Slice(peers, func(i, j int) bool { return peers[i].Path < peers[j].Path })
		if !reflect.DeepEqual(peers, replacement.Replacement.PredecessorHeads) {
			return nil, fmt.Errorf("replacement package source heads changed")
		}
		if err := checkReplacementProjection(old, &current, refs, replacementRef, replacement); err != nil {
			return nil, err
		}
	}
	sort.Slice(current.Contributors, func(i, j int) bool { return current.Contributors[i].ID < current.Contributors[j].ID })
	sort.Slice(current.PackageAuthorities, func(i, j int) bool {
		return current.PackageAuthorities[i].Package < current.PackageAuthorities[j].Package
	})
	current.Sources = []i18n.GlossaryArchiveReference{}
	for name, sha := range refs {
		if err := v.guard.bind(Reference{name, sha}); err != nil {
			return nil, fmt.Errorf("source projection dependency drift: %s: %w", name, err)
		}
		current.Sources = append(current.Sources, i18n.GlossaryArchiveReference{Path: name, SHA256: sha})
	}
	sort.Slice(current.Sources, func(i, j int) bool { return current.Sources[i].Path < current.Sources[j].Path })
	current.Identity = i18n.CorpusIdentity(current)
	return &current, i18n.ValidateGlossaryCorpus(&current)
}

// A source-before-corpus transition consumes one replacement against its
// actual frozen basis. No unrelated source addition or projection is admitted
// by the temporary pointer mismatch.
func checkReplacementProjection(old, current *i18n.GlossarySourceCorpus, refs map[string]string, receipt Reference, a *StructuredSourceSuccessor) error {
	want := make(map[string]string, len(old.Sources)+3)
	for _, ref := range old.Sources {
		want[ref.Path] = ref.SHA256
	}
	pointer, _ := Encode(receipt)
	want[a.Replacement.PriorPointer.Path] = digest(pointer)
	for _, ref := range []Reference{receipt, a.Body, a.Proposal} {
		if prior, ok := want[ref.Path]; ok && prior != ref.SHA256 {
			return fmt.Errorf("replacement reference conflicts with corpus basis: %s", ref.Path)
		}
		want[ref.Path] = ref.SHA256
	}
	if !reflect.DeepEqual(want, refs) || !reflect.DeepEqual(old.PackageAuthorities, current.PackageAuthorities) || len(old.Contributors) != len(current.Contributors) {
		return fmt.Errorf("replacement corpus projection changed unrelated authority")
	}
	for i, contributor := range old.Contributors {
		if contributor.ID != "source:"+a.Previous.Path && !reflect.DeepEqual(contributor, current.Contributors[i]) {
			return fmt.Errorf("replacement corpus projection changed unrelated contributor: %s", contributor.ID)
		}
	}
	return nil
}

func AdoptCorpusProjection(root, prior string, apply bool) (*CorpusSuccessor, error) {
	if !validSHA(prior) {
		return nil, fmt.Errorf("exact predecessor corpus CAS required")
	}
	p, err := BuildAdoptedCorpusSuccessor(root)
	if err != nil {
		return nil, err
	}
	if prior != p.Predecessor.SHA256 {
		return nil, fmt.Errorf("exact predecessor corpus CAS required")
	}
	if apply {
		if err := installCorpusSuccessor(root, p, prior); err != nil {
			return nil, err
		}
	}
	return p, nil
}
