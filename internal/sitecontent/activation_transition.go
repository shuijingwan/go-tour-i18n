package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Bind the CAS bytes to the same locale state whose gates were checked. A
// concurrent activation in this reviewed scope must not silently drop a
// completion by combining an earlier Locale with a later prior SHA.
func checkActivationPreflightState(checked *Locale, prior []byte, missing bool) error {
	if missing {
		if len(checked.Packages) == 0 {
			return nil
		}
		return fmt.Errorf("activation preflight state changed")
	}
	var captured Locale
	if err := StrictJSON(prior, &captured); err != nil {
		return err
	}
	if !reflect.DeepEqual(*checked, captured) {
		return fmt.Errorf("activation preflight state changed")
	}
	return nil
}

// Prove append or exact baseline replacement: retained coverage stays exact,
// and each prospective slot binds this receipt or its sealed predecessor.
// Closure contents are fully revalidated by the surrounding activation/scope
// gates. This non-recursive proof checks their immutable bindings, never grants
// language authority and never substitutes for CheckPackageClosure.
func proveReviewedActivationTransition(root string, gate Reference, r IntegratedSurfaceReceipt) error {
	_, _, err := readReviewedActivationTransition(root, gate, r)
	return err
}

func readReviewedActivationTransition(root string, gate Reference, r IntegratedSurfaceReceipt, owners ...*structuredSuccessorValidation) ([]byte, []byte, error) {
	owner := readonlyReviewedActivationOwner(owners)
	global, err := reviewedActivationGlobal(root, owner)
	if err != nil {
		return nil, nil, err
	}
	state, err := readLocaleAuthority(root, global, r.Scope.Locale)
	if err != nil {
		return nil, nil, err
	}
	actual, actualErr := readRegular(root, LocalePath(r.Scope.Locale))
	if actualErr != nil && !os.IsNotExist(actualErr) {
		return nil, nil, actualErr
	}
	baseline, err := reviewedActivationStateBaseline(root, gate, r, global, *state, actual, false, owner)
	if err != nil {
		return nil, nil, err
	}
	if err := checkActivationCoverageBytes(root, r.Scope.Locale, actual); err != nil {
		return nil, nil, err
	}
	return baseline, actual, nil
}

func checkActivationCoverageBytes(root, locale string, expected []byte) error {
	after, err := readRegular(root, LocalePath(locale))
	if os.IsNotExist(err) && expected == nil {
		return nil
	}
	if err != nil || expected == nil || !bytes.Equal(after, expected) {
		return fmt.Errorf("activation content scope changed during proof")
	}
	return nil
}

// The current reader supplies live bytes. Historical traversal may supply only
// predecessor bytes reconstructed by an already proven parent transition.
// Both validate the sealed receipt and language evidence. Historical traversal
// treats its runtime implementation hashes as facts about the reviewed build.
func proveReviewedActivationState(root string, gate Reference, r IntegratedSurfaceReceipt, global *Global, state Locale, actual []byte, historical bool, owners ...*structuredSuccessorValidation) error {
	_, err := reviewedActivationStateBaseline(root, gate, r, global, state, actual, historical, owners...)
	return err
}

func reviewedActivationStateBaseline(root string, gate Reference, r IntegratedSurfaceReceipt, global *Global, state Locale, actual []byte, historical bool, owners ...*structuredSuccessorValidation) ([]byte, error) {
	owner := readonlyReviewedActivationOwner(owners)
	bound, err := readReviewedActivationReceipt(root, gate, owner)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(r, bound.receipt) {
		return nil, fmt.Errorf("activation Surface receipt binding changed")
	}
	if r.Scope.Schema != IntegratedSurfaceSchema || r.Decision != "passed" || len(r.Findings) != 0 || len(r.ExactFindings) != 0 || len(r.Scope.Closures) == 0 {
		return nil, fmt.Errorf("activation transition requires an exact complete Surface PASS")
	}
	if err := validateDecodedHistoricalIntegratedSurface(root, r.Scope.Locale, gate, r.Scope.Closures[0], r, bound.identityMatches); err != nil {
		return nil, err
	}
	globalBound := false
	activeSource, err := currentSourceScopeReference(root, global, owner)
	if err != nil {
		return nil, err
	}
	for _, ref := range r.Scope.Runtime {
		globalBound = globalBound || ref == activeSource || (historical && ref.Path == GlobalPath)
		if historical && !globalBound && ref.Path == sourcestorage.HistoryRoot+ref.SHA256 {
			raw, err := sourcestorage.ReadHistory(root, ref)
			if err != nil {
				return nil, err
			}
			var frozen Global
			if err := StrictJSON(raw, &frozen); err != nil || ValidateGlobal(frozen) != nil {
				return nil, fmt.Errorf("historical activation Content Scope is invalid")
			}
			globalBound = true
		}
	}
	if !globalBound {
		return nil, fmt.Errorf("activation Surface global context missing")
	}
	// The global authority is also an exact runtime/public-context reference.
	if err := ValidateLocale(global, r.Scope.ExistingCoverage); err != nil {
		return nil, err
	}
	if state.Locale != r.Scope.Locale || r.Scope.ExistingCoverage.Locale != r.Scope.Locale || state.Schema != r.Scope.ExistingCoverage.Schema || state.Packages == nil {
		return nil, fmt.Errorf("activation baseline coverage changed")
	}
	closures, err := readReviewedActivationClosures(root, r.Scope)
	if err != nil {
		return nil, err
	}
	baseline, err := reconstructReviewedActivationBaseline(root, global, r.Scope, state, closures, owner)
	if err != nil {
		return nil, err
	}
	context := r.Scope
	if historical {
		// Filter only the runtime role before collecting references. A file
		// independently bound as language evidence still needs its exact bytes.
		context.Runtime = slices.DeleteFunc(slices.Clone(context.Runtime), func(ref Reference) bool {
			switch ref.Path {
			case "internal/tour/project.go", "internal/tour/languages.go", "internal/tourpolicy/policy.go",
				"internal/site/content.go", "internal/site/render.go", "internal/site/page_seo.go":
				return validSHA(ref.SHA256)
			}
			return false
		})
	}
	for _, ref := range surfaceContextReferences(context) {
		if ref.Path == LocalePath(r.Scope.Locale) {
			// The slot proof has already checked the exact baseline SHA.
			continue
		}
		if owner != nil {
			if err := owner.guard.bind(Reference(ref)); err != nil {
				return nil, fmt.Errorf("Surface context changed: %s: %w", ref.Path, err)
			}
		} else if b, err := readRegular(root, ref.Path); err != nil || digest(b) != ref.SHA256 {
			return nil, fmt.Errorf("Surface context changed: %s", ref.Path)
		}
	}
	for _, c := range state.Packages {
		bound, ok := closures[c.Package]
		if !ok {
			continue // The slot proof has already checked retained completions.
		}
		p, err := packageByID(global, c.Package)
		if historical && (err != nil || p.Identity != bound.c.PackageSHA) {
			// Historical replay must use the sealed receipt's exact package
			// epoch, never promote an ancestor to current eligibility.
			for _, prior := range global.HistoricalPackages {
				if prior.ID == c.Package && prior.Identity == bound.c.PackageSHA {
					p, err = prior, nil
				}
			}
		}
		if err != nil || p.Identity != bound.c.PackageSHA {
			return nil, fmt.Errorf("activation package authority changed")
		}
		refs := []Reference{bound.ref, gate}
		exact := Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: bound.c.Identity}
		if !reflect.DeepEqual(c, exact) {
			if err := checkReviewedPredecessorCompletion(root, global, r.Scope.Locale, bound.c, c, owner); err != nil {
				return nil, fmt.Errorf("activation completion is not bound to the reviewed transaction: %w", err)
			}
		}
	}
	expected, err := Encode(state)
	if err != nil {
		return nil, err
	}
	if actual == nil && len(state.Packages) == 0 {
		return baseline, nil // Existing locale identity, first sparse activation.
	}
	if !bytes.Equal(actual, expected) {
		return nil, fmt.Errorf("activation content scope bytes changed")
	}
	return baseline, nil
}

// A prospective closure may replace only its exact sealed structured baseline.
// This non-recursive proof binds historical identities. Full historical content
// integrity and current eligibility are checked by the prospective closure in
// currentReviewedScope's builder, including its sealed structured baseline.
func checkReviewedPredecessorCompletion(root string, g *Global, locale string, successor PackageClosure, old Completion, owners ...*structuredSuccessorValidation) error {
	if successor.StructuredBaseline == nil || old.Package != successor.Package || len(old.Evidence) != 2 || old.Evidence[0] != *successor.StructuredBaseline {
		return fmt.Errorf("completion is not the exact reviewed closure baseline")
	}
	var baseline PackageClosure
	if err := readReference(root, *successor.StructuredBaseline, &baseline); err != nil {
		return err
	}
	copy := baseline
	copy.Identity = ""
	if baseline.Schema != ClosureSchema || baseline.Identity != identity(copy) || successor.StructuredBaseline.Path != workflowPath(locale, successor.Package, "closure", baseline.Identity) || baseline.Locale != locale || baseline.Package != successor.Package || baseline.PackageSHA != old.PackageIdentity || baseline.Identity != old.ContextIdentity {
		return fmt.Errorf("predecessor completion/closure identity mismatch")
	}
	if err := ValidateLocale(g, Locale{Schema: LocaleSchema, Locale: locale, Packages: []Completion{old}}); err != nil {
		return err
	}
	return validateReviewedActivationSurface(root, locale, old.Evidence[1], old.Evidence[0], readonlyReviewedActivationOwner(owners))
}

type reviewedActivationReceipt struct {
	receipt         IntegratedSurfaceReceipt
	identityMatches bool
}

func readonlyReviewedActivationOwner(owners []*structuredSuccessorValidation) *structuredSuccessorValidation {
	if len(owners) > 0 && owners[0] != nil && owners[0].readonlyOwner {
		return owners[0]
	}
	return nil
}

// The decoded receipt and its internal identities depend only on its exact
// bytes. Re-observe those bytes and mode even on a hit. Role separation,
// Markdown evidence and activation lineage are still checked on each proof.
func readReviewedActivationReceipt(root string, ref Reference, owner *structuredSuccessorValidation) (reviewedActivationReceipt, error) {
	var out reviewedActivationReceipt
	read := readReference
	if owner != nil {
		if root != owner.guard.root {
			return out, fmt.Errorf("reviewed activation observation root changed")
		}
		if cached, ok := owner.reviewedActivationReceipts[ref]; ok {
			owner.countHistorical("reviewed-activation-receipt-reuse")
			return cached, owner.guard.bind(ref)
		}
		read = owner.guard.readReference
	}
	if err := read(root, ref, &out.receipt); err != nil {
		return out, err
	}
	out.identityMatches = historicalIntegratedSurfaceIdentityMatches(out.receipt)
	if owner != nil && owner.guard.verifiedBytes[ref.Path] != nil {
		owner.countHistorical("reviewed-activation-receipt-decode")
		if owner.reviewedActivationReceipts == nil {
			owner.reviewedActivationReceipts = map[Reference]reviewedActivationReceipt{}
		}
		owner.reviewedActivationReceipts[ref] = out
	}
	return out, nil
}

func validateReviewedActivationSurface(root, locale string, gate, closure Reference, owner *structuredSuccessorValidation) error {
	bound, err := readReviewedActivationReceipt(root, gate, owner)
	if err != nil {
		return err
	}
	return validateDecodedHistoricalIntegratedSurface(root, locale, gate, closure, bound.receipt, bound.identityMatches)
}

type reviewedActivationClosure struct {
	ref Reference
	c   PackageClosure
}

func readReviewedActivationClosures(root string, scope IntegratedSurfaceScope) (map[string]reviewedActivationClosure, error) {
	closures := make(map[string]reviewedActivationClosure, len(scope.Closures))
	for _, ref := range scope.Closures {
		var c PackageClosure
		if err := readReference(root, ref, &c); err != nil {
			return nil, err
		}
		copy := c
		copy.Identity = ""
		if c.Schema != ClosureSchema || c.Identity != identity(copy) || c.Locale != scope.Locale || ref.Path != workflowPath(c.Locale, c.Package, "closure", c.Identity) {
			return nil, fmt.Errorf("activation closure binding changed")
		}
		if _, exists := closures[c.Package]; exists {
			return nil, fmt.Errorf("duplicate activation closure package")
		}
		closures[c.Package] = reviewedActivationClosure{ref, c}
	}
	return closures, nil
}

// Retained completions are an ordered subsequence of the prior coverage.
// Replacing a slot preserves its position. Newly activated packages are the
// only entries omitted from the reconstructed prior, and must be a suffix.
func reconstructReviewedActivationBaseline(root string, g *Global, scope IntegratedSurfaceScope, state Locale, closures map[string]reviewedActivationClosure, owner *structuredSuccessorValidation) ([]byte, error) {
	retained := scope.ExistingCoverage.Packages
	baseline := scope.ExistingCoverage
	baseline.Packages = make([]Completion, 0, len(state.Packages))
	retainedIndex := 0
	appending := false
	for _, current := range state.Packages {
		bound, prospective := closures[current.Package]
		if prospective && bound.c.StructuredBaseline == nil {
			appending = true
			continue
		}
		if appending {
			return nil, fmt.Errorf("first activation must append after all prior package slots")
		}
		if prospective {
			prior, err := reviewedActivationPredecessor(root, g, bound.c, owner)
			if err != nil {
				return nil, err
			}
			baseline.Packages = append(baseline.Packages, prior)
			continue
		}
		if retainedIndex == len(retained) || !reflect.DeepEqual(current, retained[retainedIndex]) {
			return nil, fmt.Errorf("activation baseline completion changed or outside reviewed closures")
		}
		baseline.Packages = append(baseline.Packages, current)
		retainedIndex++
	}
	if retainedIndex != len(retained) {
		return nil, fmt.Errorf("activation baseline coverage changed")
	}
	b, err := Encode(baseline)
	if err != nil {
		return nil, err
	}
	for _, ref := range surfaceContextReferences(scope) {
		if ref.Path == LocalePath(scope.Locale) {
			if ref.SHA256 != digest(b) {
				return nil, fmt.Errorf("Surface baseline bytes cannot be reconstructed")
			}
			return b, nil
		}
	}
	for _, bound := range closures {
		if bound.c.StructuredBaseline != nil {
			return nil, fmt.Errorf("replacement requires the reviewed prior coverage SHA")
		}
	}
	return b, nil
}

func reviewedActivationPredecessor(root string, g *Global, successor PackageClosure, owner *structuredSuccessorValidation) (Completion, error) {
	ref := *successor.StructuredBaseline
	var old PackageClosure
	if err := readReference(root, ref, &old); err != nil {
		return Completion{}, err
	}
	copy := old
	copy.Identity = ""
	if old.Schema != ClosureSchema || old.Identity != identity(copy) || old.Locale != successor.Locale || old.Package != successor.Package || ref.Path != workflowPath(old.Locale, old.Package, "closure", old.Identity) {
		return Completion{}, fmt.Errorf("predecessor closure binding changed")
	}
	var p Package
	for _, candidate := range append(append([]Package{}, g.Packages...), g.HistoricalPackages...) {
		if candidate.ID == old.Package && candidate.Identity == old.PackageSHA {
			p = candidate
		}
	}
	if p.ID == "" {
		return Completion{}, fmt.Errorf("unknown reviewed predecessor package")
	}
	dir := "data/locale-language/" + old.Locale + "/surface"
	names, err := reviewedSurfaceNames(root, dir, owner)
	if err != nil {
		return Completion{}, err
	}
	var match *Completion
	for _, name := range names {
		if !strings.HasSuffix(name, ".json") {
			return Completion{}, fmt.Errorf("unsafe predecessor Surface receipt")
		}
		gate, candidates, err := reviewedSurfaceCandidates(root, dir+"/"+name, owner)
		if err != nil {
			return Completion{}, err
		}
		if !slices.Contains(candidates, ref) {
			continue
		}
		if err := validateReviewedActivationSurface(root, old.Locale, gate, ref, owner); err != nil {
			return Completion{}, err
		}
		refs := []Reference{ref, gate}
		v := Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: old.Identity}
		if match != nil && !reflect.DeepEqual(*match, v) {
			return Completion{}, fmt.Errorf("ambiguous reviewed predecessor completion")
		}
		match = &v
	}
	if match == nil {
		return Completion{}, fmt.Errorf("reviewed predecessor Surface PASS missing")
	}
	return *match, nil
}

func reviewedSurfaceNames(root, dir string, owner *structuredSuccessorValidation) ([]string, error) {
	if owner != nil {
		if root != owner.guard.root {
			return nil, fmt.Errorf("reviewed Surface observation root changed")
		}
		observe := owner.guard.directory
		if _, seen := owner.guard.dirs[dir]; seen {
			// The scan below re-observes each candidate's bytes and mode.
			// Recheck membership here without reading the entire inventory
			// twice. The closing aggregate check still re-reads all members.
			observe = owner.guard.observeDirectoryMembers
		}
		if err := observe(dir); err != nil {
			return nil, err
		}
		return owner.guard.dirs[dir], nil
	}
	entries, err := os.ReadDir(pathJoin(root, dir))
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("unsafe predecessor Surface receipt")
		}
		names = append(names, entry.Name())
	}
	return names, nil
}

// Read and observe the actual receipt on every access. Retain only the small
// discovery projection of a successful strict decode. Matching receipts still
// go through the full historical Surface and activation lineage validators.
func reviewedSurfaceCandidates(root, name string, owner *structuredSuccessorValidation) (Reference, []Reference, error) {
	var receipt IntegratedSurfaceReceipt
	var ref Reference
	if owner == nil {
		var err error
		ref, err = ReferenceFile(root, name)
		if err != nil {
			return Reference{}, nil, err
		}
		if err := readReference(root, ref, &receipt); err != nil {
			return Reference{}, nil, err
		}
	} else {
		b, err := owner.guard.readRegular(root, name)
		if err != nil {
			return Reference{}, nil, err
		}
		ref = Reference{Path: name, SHA256: owner.guard.deps[name]}
		if candidates, ok := owner.reviewedSurfaceClosures[ref]; ok {
			return ref, candidates, nil
		}
		if err := StrictJSON(b, &receipt); err != nil {
			return Reference{}, nil, err
		}
	}
	var candidates []Reference
	if receipt.Decision == "passed" {
		candidates = receipt.Scope.Closures
	}
	if owner != nil {
		if owner.reviewedSurfaceClosures == nil {
			owner.reviewedSurfaceClosures = map[Reference][]Reference{}
		}
		owner.reviewedSurfaceClosures[ref] = candidates
	}
	return ref, candidates, nil
}

// A consumed failed Surface remains a historical replacement proof only when
// a completed package binds an immutable PASS whose exact baseline has this
// original SHA. No new/current reopen can use this predecessor exception.
func verifyHistoricalActivationContext(root, locale string, ref i18n.GlossaryArchiveReference) error {
	_, err := readHistoricalActivationContext(root, locale, ref)
	return err
}

func readHistoricalActivationContext(root, locale string, ref i18n.GlossaryArchiveReference, owners ...*structuredSuccessorValidation) ([]byte, error) {
	if ref.Path != LocalePath(locale) {
		return nil, fmt.Errorf("not a reviewed activation context")
	}
	b, err := readRegular(root, ref.Path)
	if err != nil {
		return nil, err
	}
	g, err := reviewedActivationGlobal(root, owners...)
	if err != nil {
		return nil, err
	}
	baseline, err := readReviewedActivationAncestor(root, locale, ref, g, b, map[string]bool{}, owners...)
	if err != nil {
		return nil, err
	}
	after, err := readRegular(root, ref.Path)
	if err != nil || !bytes.Equal(after, b) {
		return nil, fmt.Errorf("activation content scope changed during historical proof")
	}
	return baseline, nil
}

// An installed historical consumer can span several independently reviewed
// replacements. A receipt from an older completion cannot validate today's
// mixed state directly: first prove the newer transaction, then descend into
// its exact sealed baseline. No state is written and no old PASS is made current.
func readReviewedActivationAncestor(root, locale string, ref i18n.GlossaryArchiveReference, g *Global, current []byte, visited map[string]bool, owners ...*structuredSuccessorValidation) ([]byte, error) {
	key := digest(current)
	if visited[key] {
		return nil, fmt.Errorf("cyclic reviewed activation history")
	}
	visited[key] = true
	var state Locale
	if err := StrictJSON(current, &state); err != nil {
		return nil, err
	}
	if state.Locale != locale {
		return nil, fmt.Errorf("historical activation locale mismatch")
	}
	if err := ValidateLocale(g, state); err != nil {
		return nil, err
	}
	seen := map[Reference]bool{}
	for _, c := range state.Packages {
		if c.EvidenceKind != PackageCompletionKind || len(c.Evidence) != 2 || seen[c.Evidence[1]] {
			continue
		}
		gate := c.Evidence[1]
		seen[gate] = true
		bound, err := readReviewedActivationReceipt(root, gate, readonlyReviewedActivationOwner(owners))
		if err != nil {
			return nil, err
		}
		r := bound.receipt
		baseline, err := reviewedActivationStateBaseline(root, gate, r, g, state, current, true, owners...)
		if err != nil {
			continue // Another active receipt may prove the newer transaction.
		}
		retained, err := Encode(r.Scope.ExistingCoverage)
		if err == nil && digest(retained) == ref.SHA256 {
			return retained, nil
		}
		if digest(baseline) == ref.SHA256 {
			return baseline, nil
		}
		if ancestor, err := readReviewedActivationAncestor(root, locale, ref, g, baseline, visited, owners...); err == nil {
			// Descending is another validation stage. Recheck the parent, rather
			// than reusing a PASS after reading the older transaction's inputs.
			if err := proveReviewedActivationState(root, gate, r, g, state, current, true, owners...); err != nil {
				return nil, err
			}
			return ancestor, nil
		}
	}
	return nil, fmt.Errorf("no exact reviewed activation predecessor")
}

func currentReviewedScope(root string, r IntegratedSurfaceReceipt, gate Reference, build integratedScopeBuilder) (*IntegratedSurfaceScope, error) {
	return checkedReviewedScope(root, r, gate, nil, func() (*IntegratedSurfaceScope, error) {
		if r.Scope.FullRereview {
			return buildCurrentIntegratedSurfaceScope(root, r.Scope.Locale, r.Scope.Closures, true, r.Scope.TourReviewID, true)
		}
		return build(root, r.Scope.Locale, r.Scope.Closures)
	})
}

// Rebuild only after the immutable transition has been proven. Both the
// standalone reader and activation use the same narrow coverage rebinding.
func checkedReviewedScope(root string, r IntegratedSurfaceReceipt, gate Reference, owner *structuredSuccessorValidation, build func() (*IntegratedSurfaceScope, error)) (*IntegratedSurfaceScope, error) {
	baseline, actual, err := readReviewedActivationTransition(root, gate, r, owner)
	if err != nil {
		return nil, err
	}
	want, err := build()
	if err != nil {
		return nil, err
	}
	if err := checkActivationCoverageBytes(root, r.Scope.Locale, actual); err != nil {
		return nil, err
	}
	// Only the mechanically proven coverage reference may retain its frozen
	// baseline SHA. All other scope fields and language/public context stay exact.
	baselineSHA := digest(baseline)
	actualSHA := digest(actual)
	rebindCoverage := func(refs []Reference, context string) error {
		for i := range refs {
			if refs[i].Path != LocalePath(r.Scope.Locale) || refs[i].SHA256 == baselineSHA {
				continue
			}
			if actual == nil || refs[i].SHA256 != actualSHA {
				return fmt.Errorf("unproven coverage reference: %s context=%s sha256=%s", refs[i].Path, context, refs[i].SHA256)
			}
			refs[i].SHA256 = baselineSHA
		}
		return nil
	}
	if err := rebindCoverage(want.Runtime, "runtime"); err != nil {
		return nil, err
	}
	for _, assets := range [][]SurfaceAsset{want.Carried, want.Reviewed} {
		for i := range assets {
			if err := rebindCoverage(assets[i].Evidence, assets[i].ID); err != nil {
				return nil, err
			}
		}
	}
	want.Identity = ""
	want.Identity = identity(want)
	return want, nil
}

// Transition proof binds the registry bytes; surrounding closure validation
// performs the full source inventory gate. Reuse the current source and package
// projections without re-entering full language/corpus validation from a
// historical context reader.
func reviewedActivationGlobal(root string, owners ...*structuredSuccessorValidation) (*Global, error) {
	if g, err := readAdoptedScope(root, owners...); g != nil || err != nil {
		if err != nil {
			return nil, err
		}
		v := successorValidation(root, owners)
		g, err = applyStructuredSourceSuccessors(root, g, v)
		if err != nil {
			return nil, err
		}
		return applyShellRepresentationAuthority(root, g, v)
	}
	var owner *structuredSuccessorValidation
	if len(owners) > 0 {
		owner = owners[0]
	}
	read := readRegular
	if owner != nil {
		read = owner.guard.readRegular
	}
	b, err := read(root, GlobalPath)
	if err != nil {
		return nil, err
	}
	var g Global
	if err := StrictJSON(b, &g); err != nil {
		return nil, err
	}
	if err := ValidateGlobal(g); err != nil {
		return nil, err
	}
	if err := sharedRepresentationPublicationGuard(root); err != nil {
		return nil, err
	}
	if owner != nil {
		// The enclosing readonly scope rechecks the source observations at
		// exit. Rebuild package authority for each lineage check as before.
		source, err := owner.projectCurrentSource(root, &g)
		if err != nil {
			return nil, err
		}
		return projectCurrentPackageAuthority(root, source, owner)
	}
	var projected *Global
	err = withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		source, err := rebuildCurrentSource(root, &g, v)
		if err != nil {
			return err
		}
		projected, err = projectCurrentPackageAuthority(root, source, v)
		return err
	})
	return projected, err
}
