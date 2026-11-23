package sitecontent

import (
	"bytes"
	"fmt"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// References to existing immutable evidence, on the existing frozen Page input.
// This is source representation provenance, never a language authorization.
// The Bundle supplies complete event-time Documents; no old parser is run.
type PageRepresentationComposition struct {
	Adoption          Reference `json:"adoption"`
	PredecessorReopen Reference `json:"predecessor_reopen"`
	Bundle            Reference `json:"representation_bundle"`
	Membership        Reference `json:"membership"`
}

type pageComposition struct {
	frozen HistoricalPageRepresentations
	old    HistoricalPageRepresentations
	event  i18n.TranslationPackageDescriptor
	refs   []i18n.GlossaryArchiveReference
}

// Explicit inputs only. This bounded bridge composes a Page adoption, one
// already-recorded QC replacement and its complete frozen event inventory,
// then projects their coordinates through the existing membership authority.
// It neither scans for successors nor reads a candidate to discover mappings.
func composePageRepresentations(root string, c *i18n.Catalog, p PageRepresentationComposition) (*pageComposition, error) {
	a, err := CheckPagePackageAdoption(root, p.Adoption)
	if err != nil {
		return nil, err
	}
	var membership PackageMembership
	if err := readReference(root, p.Membership, &membership); err != nil {
		return nil, err
	}
	currentMembership, err := readPackageMembership(root)
	if err != nil || currentMembership == nil || !reflect.DeepEqual(currentMembership, &membership) {
		return nil, fmt.Errorf("Page composition requires exact canonical membership")
	}
	if p.Membership.Path != "data/content-package-memberships/receipts/"+membership.Identity+".json" {
		return nil, fmt.Errorf("Page composition membership reference mismatch")
	}
	var descriptor *i18n.TranslationPackageDescriptor
	for i := range c.TranslationPackages {
		d := &c.TranslationPackages[i]
		if d.ID == membership.Package {
			if descriptor != nil || d.Membership == nil {
				return nil, fmt.Errorf("Page composition ambiguous/missing package membership")
			}
			descriptor = d
		}
	}
	if descriptor == nil || len(c.TranslationScope) != len(descriptor.Units) {
		return nil, fmt.Errorf("Page composition requires complete registered package")
	}
	bound := false
	for _, ref := range descriptor.Membership.References {
		if ref.Path == p.Membership.Path && ref.SHA256 == p.Membership.SHA256 {
			bound = true
		}
	}
	if !bound {
		return nil, fmt.Errorf("Page composition membership not bound by descriptor")
	}
	var bundleRaw []byte
	bundleRaw, err = readRegular(root, p.Bundle.Path)
	if err != nil || digest(bundleRaw) != p.Bundle.SHA256 || !validSHA(p.Bundle.SHA256) {
		return nil, fmt.Errorf("Page composition frozen Bundle hash mismatch")
	}
	bundle, files, err := readIntegratedSurfaceReviewerBundle(bundleRaw)
	if err != nil {
		return nil, err
	}
	closureBound := false
	var closureRef Reference
	for _, ref := range bundle.Closures {
		var closure PackageClosure
		if err := readReference(root, ref, &closure); err != nil {
			return nil, err
		}
		if closure.Package != membership.Package {
			continue
		}
		copy := closure
		copy.Identity = ""
		if closureBound || closure.Schema != ClosureSchema || closure.Identity != identity(copy) || closure.Locale != bundle.Locale || closure.PackageSHA != descriptor.AuthoritySHA256 || closure.Membership == nil || *closure.Membership != p.Membership || ref.Path != "data/site-workflow/"+bundle.Locale+"/"+closure.Package+"/closure/"+closure.Identity+".json" {
			return nil, fmt.Errorf("Page composition frozen Bundle package/membership mismatch")
		}
		closureBound, closureRef = true, ref
	}
	if !closureBound {
		return nil, fmt.Errorf("Page composition Bundle lacks exact package authority")
	}
	// These payloads are historical source storage, not Surface findings or A.
	docs := map[string]Document{}
	owners := map[string]string{}
	wanted := map[string]bool{}
	for _, predecessor := range membership.Predecessors {
		for _, source := range predecessor.Sources {
			wanted[source.Path] = true
		}
	}
	for _, payload := range append(append([]IntegratedSurfaceReviewerPayload{}, bundle.Fresh...), bundle.Carried...) {
		if !wanted[payload.Asset.ID] || payload.Representation == nil {
			continue
		}
		var d Document
		if err := StrictJSON(files[payload.Representation.BundlePath], &d); err != nil {
			return nil, err
		}
		if d.Kind != "page" || d.Contract != UnitContract {
			continue
		}
		if _, exists := docs[d.Path]; exists || d.Path != payload.Asset.ID || payload.Asset.SourcePath != d.Path || digest(files[payload.Source.BundlePath]) != d.SourceSHA || digest(files[payload.Representation.BundlePath]) != payload.Representation.SHA256 {
			return nil, fmt.Errorf("Page composition frozen payload/source binding mismatch: %s (%s)", d.Path, payload.Asset.ID)
		}
		if d.UnitScope == "" {
			if err := verifyFrozenStructuredRepresentation(d, files[payload.Source.BundlePath]); err != nil {
				return nil, err
			}
		} else if err := validateDocumentRepresentations([]Document{d}, false); err != nil {
			return nil, err
		}
		docs[d.Path], owners[d.Path] = d, payload.Asset.Package
	}
	result := &pageComposition{old: HistoricalPageRepresentations{Package: a.Package.ID, PackageSHA256: a.Package.Identity, Documents: a.Documents}, event: i18n.TranslationPackageDescriptor{ID: a.Package.ID, AuthoritySHA256: a.Package.Identity}}
	result.frozen = HistoricalPageRepresentations{Package: descriptor.ID, PackageSHA256: descriptor.AuthoritySHA256, Documents: []Document{}, Composition: &p}
	// The immutable membership supplies both source order and the sole allowed
	// local-index -> merged-index projection. Routes and protected IDs stay exact.
	position := 0
	adoptionFound := false
	for _, predecessor := range membership.Predecessors {
		if predecessor.Package == a.Package.ID {
			if adoptionFound || predecessor.Authority != a.Package.Identity || len(predecessor.Sources) != len(a.Documents) {
				return nil, fmt.Errorf("Page composition adoption/membership mismatch")
			}
			adoptionFound = true
		}
		for index, source := range predecessor.Sources {
			if position >= len(descriptor.Units) {
				return nil, fmt.Errorf("Page composition membership overflow")
			}
			d, ok := docs[source.Path]
			if ok && d.UnitScope == "" {
				raw, e := readRegular(root, d.Path)
				if e != nil || digest(raw) != d.SourceSHA {
					return nil, fmt.Errorf("Page composition frozen source drift")
				}
				d, err = FormalPage(d, raw, index+1)
				if err != nil {
					return nil, err
				}
			}
			u := descriptor.Units[position]
			page, e := replacementPageAdapter(u.Adapter)
			if !ok || e != nil || owners[d.Path] != membership.Package || d.SourceSHA != source.SHA256 || d.StableIndex != index+1 || u.Unit.SourcePath != d.Path || u.Unit.SourceSHA256 != d.SourceSHA || digest(u.Unit.Source) != d.SourceSHA || !bytes.Equal(u.Unit.Source, page.Source) || u.Route != d.Route || u.StableIndex != position+1 || page.Document.StableIndex != u.StableIndex || page.Document.Route != u.Route || !reflect.DeepEqual(d.Dependencies, page.Document.Dependencies) || c.TranslationScope[position] != u.Unit.ID {
				return nil, fmt.Errorf("Page composition exact source/path/route/index mismatch: %s", source.Path)
			}
			if predecessor.Package == a.Package.ID {
				old := a.Documents[index]
				if old.Path != d.Path || old.Route != d.Route || old.StableIndex != d.StableIndex || old.SourceSHA != d.SourceSHA || !reflect.DeepEqual(old.Dependencies, d.Dependencies) {
					return nil, fmt.Errorf("Page composition frozen adoption coordinates mismatch")
				}
				binding := u
				binding.Unit.ID, binding.StableIndex = d.Units[0].ID, d.StableIndex
				binding.Adapter = PageAdapter{d, bytes.Clone(u.Unit.Source)}
				result.event.Units = append(result.event.Units, binding)
			}
			d.StableIndex = u.StableIndex
			result.frozen.Documents = append(result.frozen.Documents, d)
			position++
		}
	}
	if !adoptionFound || position != len(descriptor.Units) {
		return nil, fmt.Errorf("Page composition complete membership required")
	}
	// Reproduce the immutable A->B replacement using the two frozen sides.
	// Today's parser is deliberately not an oracle for either side of this edge.
	projection, err := frozenPageProjection(&result.old, &result.event)
	if err != nil {
		return nil, err
	}
	var reopen i18n.QualityCheckSurfaceReopen
	if err := readReference(root, p.PredecessorReopen, &reopen); err != nil {
		return nil, err
	}
	context := reopen.ReplacementContext
	if reopen.SchemaVersion != 1 || reopen.EvidenceType != "quality_check_surface_reopen" || reopen.Locale != bundle.Locale || p.PredecessorReopen.Path != "data/quality-check-reopens/"+reopen.Locale+"/"+reopen.ReopenID+".json" || reopen.AuthoritySource != "quality-check" || reopen.UnitCount != 1 || len(reopen.Units) != 1 || context == nil || context.QualityCheck == nil || context.Machine != nil || context.PredecessorReopen != (i18n.GlossaryArchiveReference{}) {
		return nil, fmt.Errorf("Page composition requires exclusive immutable QC replacement")
	}
	var original HistoricalPageRepresentations
	if err := readReference(root, Reference{context.HistoricalDocuments.Path, context.HistoricalDocuments.SHA256}, &original); err != nil || !reflect.DeepEqual(original, result.old) {
		return nil, fmt.Errorf("Page composition original inventory/adoption mismatch: %v", err)
	}
	row := reopen.Units[0]
	mapping, ok := projection.Units[row.Snapshot.UnitID]
	if !ok || row.Replacement == nil || !reflect.DeepEqual(mapping, *row.Replacement) || mapping.OldUnitID == mapping.CurrentUnitID || row.UnitID != mapping.CurrentUnitID || row.Index != mapping.StableIndex || row.Snapshot.SourcePath != mapping.SourcePath || row.Snapshot.SourceSHA256 != mapping.SourceSHA256 {
		return nil, fmt.Errorf("Page composition predecessor replacement mapping mismatch")
	}
	changed := 0
	for _, m := range projection.Units {
		if m.OldUnitID != m.CurrentUnitID {
			changed++
		}
	}
	if changed != 1 {
		return nil, fmt.Errorf("Page composition predecessor exact affected set mismatch")
	}
	var proof i18n.RepresentationNecessityProof
	authority := context.QualityCheck
	if err := readReference(root, Reference{authority.EngineeringProof.Path, authority.EngineeringProof.SHA256}, &proof); err != nil {
		return nil, err
	}
	if proof.Reason != "protected-natural-language-unrepresentable" || len(proof.Units) != 1 || !reflect.DeepEqual(proof.Units[0].Replacement, mapping) || proof.Units[0].Rating != row.PreviousRating || proof.Units[0].FindingSHA256 != digest([]byte(row.Finding)) {
		return nil, fmt.Errorf("Page composition predecessor engineering proof mismatch")
	}
	for _, ref := range []Reference{p.Adoption, p.PredecessorReopen, p.Bundle, p.Membership, closureRef, {context.HistoricalDocuments.Path, context.HistoricalDocuments.SHA256}, {authority.Snapshot.Path, authority.Snapshot.SHA256}, {authority.Results.Path, authority.Results.SHA256}, {authority.EngineeringProof.Path, authority.EngineeringProof.SHA256}} {
		b, err := readRegular(root, ref.Path)
		if err != nil || !validSHA(ref.SHA256) || digest(b) != ref.SHA256 {
			return nil, fmt.Errorf("Page composition immutable dependency drift: %s", ref.Path)
		}
		result.refs = append(result.refs, i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: ref.SHA256})
	}
	return result, nil
}

func frozenPageProjection(old *HistoricalPageRepresentations, event *i18n.TranslationPackageDescriptor) (*historicalPageProjection, error) {
	next := []PageAdapter{}
	docs := []Document{}
	for _, u := range event.Units {
		a, err := replacementPageAdapter(u.Adapter)
		if err != nil {
			return nil, err
		}
		if len(a.Document.Units) != 1 || u.Unit.ID != a.Document.Units[0].ID || u.Unit.Kind != i18n.UnitKindPage || u.Unit.SourcePath != a.Document.Path || u.Unit.SourceSHA256 != a.Document.SourceSHA || digest(u.Unit.Source) != a.Document.SourceSHA || !bytes.Equal(u.Unit.Source, a.Source) || u.Route != a.Document.Route || u.StableIndex != a.Document.StableIndex {
			return nil, fmt.Errorf("frozen Page event descriptor identity mismatch")
		}
		next, docs = append(next, a), append(docs, a.Document)
	}
	if err := validateDocumentRepresentations(old.Documents, false); err != nil {
		return nil, err
	}
	if err := validateDocumentRepresentations(docs, false); err != nil {
		return nil, err
	}
	if old.Package != event.ID || old.PackageSHA256 != event.AuthoritySHA256 || len(docs) != len(old.Documents) {
		return nil, fmt.Errorf("frozen Page event package mismatch")
	}
	for i, a := range old.Documents {
		b := docs[i]
		if a.Path != b.Path || a.SourceSHA != b.SourceSHA || a.Route != b.Route || a.StableIndex != b.StableIndex || !reflect.DeepEqual(a.Dependencies, b.Dependencies) {
			return nil, fmt.Errorf("frozen Page event source coordinates mismatch")
		}
	}
	return historicalPageProjectionFromReconciliation(old, event, next, reconcileDocuments(old.Documents, docs))
}

func attachPageRepresentationComposition(root string, current *i18n.Catalog, frozen *HistoricalPageRepresentations, resolution *i18n.TranslationUnitReplacementResolution) error {
	composition, err := composePageRepresentations(root, current, *frozen.Composition)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(*frozen, composition.frozen) {
		return fmt.Errorf("Page composition differs from exact frozen event inventory")
	}
	resolution.SuccessorReferences = append(resolution.SuccessorReferences, composition.refs...)
	resolution.ExactImpact = true
	h := resolution.HistoricalCatalog
	// Preserve the original package's local coordinates in its discovery
	// descriptor, alongside the merged package's explicitly projected indices.
	for i, d := range h.HistoricalTranslationPackages {
		if d.ID == composition.event.ID && d.AuthoritySHA256 == composition.event.AuthoritySHA256 {
			h.HistoricalTranslationPackages[i] = composition.event
		}
	}
	delegate := h.ReplacementResolver
	h.ReplacementResolver = func(root string, c *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
		// Every use revalidates immutable bytes, including missing/tampered
		// predecessor receipt. Never let a cached frozen projection become PASS.
		fresh, err := composePageRepresentations(root, current, *frozen.Composition)
		if err != nil {
			return nil, err
		}
		var reopen i18n.QualityCheckSurfaceReopen
		if err := readReference(root, frozen.Composition.PredecessorReopen, &reopen); err != nil {
			return nil, err
		}
		if ref != reopen.ReplacementContext.HistoricalDocuments {
			return delegate(root, c, ref)
		}
		projection, err := frozenPageProjection(&fresh.old, &fresh.event)
		if err != nil {
			return nil, err
		}
		old := *c
		old.TranslationPackages, old.Adapted, old.TranslationScope = nil, nil, nil
		if err := old.RegisterTranslationPackage(projection.Descriptor); err != nil {
			return nil, err
		}
		if err := old.UseTranslationPackage(projection.Descriptor.ID); err != nil {
			return nil, err
		}
		return &i18n.TranslationUnitReplacementResolution{HistoricalCatalog: &old, Units: projection.Units, SuccessorReferences: fresh.refs}, nil
	}
	return nil
}

// Prove that the current delta adds only the source-owned CopyPaste aria-label
// slots. All old slots (including lexical protection), source bytes, routes and
// dependencies must remain exact. This is not a language judgment.
func copyPasteRepresentationDelta(old, current Document, raw []byte, count int) error {
	if err := validateDocumentRepresentations([]Document{old}, false); err != nil {
		return err
	}
	if err := validateDocumentRepresentations([]Document{current}, true); err != nil {
		return err
	}
	if digest(raw) != old.SourceSHA || old.Path != current.Path || old.SourceSHA != current.SourceSHA || old.Route != current.Route || old.StableIndex != current.StableIndex || !reflect.DeepEqual(old.Dependencies, current.Dependencies) {
		return fmt.Errorf("CopyPaste delta source/coordinates mismatch")
	}
	// The bounded control reader, not language text, owns released coordinates.
	labels := []span{}
	for at := 0; at < len(raw); {
		i := bytes.Index(raw[at:], []byte(`<pre class="CopyPaste">`))
		if i < 0 {
			break
		}
		i += at
		z := bytes.Index(raw[i:], []byte("</pre>"))
		if z < 0 {
			return fmt.Errorf("CopyPaste source control incomplete")
		}
		z += i + len("</pre>")
		spans, err := copyPasteAttributeSpans(raw[i:z])
		if err != nil || len(spans) != 1 {
			return fmt.Errorf("CopyPaste source control invalid: %v", err)
		}
		for _, s := range spans {
			s.start += i
			s.end += i
			labels = append(labels, s)
		}
		at = z
	}
	if len(labels) != count {
		return fmt.Errorf("CopyPaste delta exact control count mismatch")
	}
	before, err := protectionPieces(old.Units[0])
	if err != nil {
		return err
	}
	after, err := protectionPieces(current.Units[0])
	if err != nil {
		return err
	}
	visible := func(pieces []protectedPiece) []bool {
		v := make([]bool, len(raw))
		for _, p := range pieces {
			if p.token == nil {
				for i := p.start; i < p.end; i++ {
					v[i] = true
				}
			}
		}
		return v
	}
	a, b := visible(before), visible(after)
	release := make([]bool, len(raw))
	for _, s := range labels {
		for i := s.start; i < s.end; i++ {
			release[i] = true
		}
	}
	for i := range a {
		if (release[i] && (a[i] || !b[i])) || (!release[i] && a[i] != b[i]) {
			return fmt.Errorf("unrelated Page language/protection delta at source byte %d", i)
		}
	}
	containsLabel := func(p protectedPiece) bool {
		for _, s := range labels {
			if p.start <= s.start && p.end >= s.end {
				return true
			}
		}
		return false
	}
	// All unaffected atoms retain their coordinates, raw bytes, role and typed
	// binding. Newly split atoms may only subdivide an old opaque control owner.
	for _, p := range before {
		if p.token == nil || containsLabel(p) {
			continue
		}
		found := false
		for _, q := range after {
			if q.token != nil && p.start == q.start && p.end == q.end && p.token.Raw == q.token.Raw && p.token.Role == q.token.Role && reflect.DeepEqual(p.token.Binding, q.token.Binding) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unrelated Page protected binding drift")
		}
	}
	for _, q := range after {
		if q.token == nil {
			continue
		}
		found := false
		for _, p := range before {
			if p.token != nil && ((p.start == q.start && p.end == q.end && p.token.Raw == q.token.Raw && p.token.Role == q.token.Role && reflect.DeepEqual(p.token.Binding, q.token.Binding)) || (containsLabel(p) && p.start <= q.start && p.end >= q.end)) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unrelated Page new protected binding")
		}
	}
	return nil
}
