package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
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
	global, err := reviewedActivationGlobal(root)
	if err != nil {
		return err
	}
	state, err := readLocaleAuthority(root, global, r.Scope.Locale)
	if err != nil {
		return err
	}
	actual, actualErr := readRegular(root, LocalePath(r.Scope.Locale))
	if actualErr != nil && !os.IsNotExist(actualErr) {
		return actualErr
	}
	if err := proveReviewedActivationState(root, gate, r, global, *state, actual, false); err != nil {
		return err
	}
	after, afterErr := readRegular(root, LocalePath(r.Scope.Locale))
	if (afterErr != nil && !os.IsNotExist(afterErr)) || os.IsNotExist(afterErr) != os.IsNotExist(actualErr) || !bytes.Equal(after, actual) {
		return fmt.Errorf("activation content scope changed during proof")
	}
	return nil
}

// The current reader supplies live bytes. Historical traversal may supply only
// predecessor bytes reconstructed by an already proven parent transition.
// All receipt, closure, baseline and public-context checks remain identical.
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
	baseline, err := reviewedActivationBaseline(root, global, r, state, owners...)
	if err != nil {
		return nil, err
	}
	globalBound := false
	for _, ref := range r.Scope.Runtime {
		globalBound = globalBound || ref.Path == GlobalPath
	}
	if !globalBound {
		return nil, fmt.Errorf("activation Surface global context missing")
	}
	for _, ref := range surfaceContextReferences(r.Scope) {
		if ref.Path == LocalePath(r.Scope.Locale) {
			if ref.SHA256 != digest(baseline) {
				return nil, fmt.Errorf("Surface baseline bytes cannot be reconstructed")
			}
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
	// The global authority is also an exact runtime/public-context reference.
	if err := ValidateLocale(global, r.Scope.ExistingCoverage); err != nil {
		return nil, err
	}
	if state.Locale != r.Scope.Locale || r.Scope.ExistingCoverage.Locale != r.Scope.Locale || len(state.Packages) < len(r.Scope.ExistingCoverage.Packages) {
		return nil, fmt.Errorf("activation baseline coverage changed")
	}
	want := r.Scope.ExistingCoverage
	want.Packages = append([]Completion{}, want.Packages...)
	if !reflect.DeepEqual(state.Packages[:len(want.Packages)], want.Packages) {
		return nil, fmt.Errorf("activation baseline completion changed")
	}
	closures := map[string]struct {
		ref Reference
		c   PackageClosure
	}{}
	for _, ref := range r.Scope.Closures {
		var c PackageClosure
		if err := readReference(root, ref, &c); err != nil {
			return nil, err
		}
		copy := c
		copy.Identity = ""
		if c.Schema != ClosureSchema || c.Identity != identity(copy) || c.Locale != r.Scope.Locale || ref.Path != workflowPath(c.Locale, c.Package, "closure", c.Identity) {
			return nil, fmt.Errorf("activation closure binding changed")
		}
		if _, exists := closures[c.Package]; exists {
			return nil, fmt.Errorf("duplicate activation closure package")
		}
		closures[c.Package] = struct {
			ref Reference
			c   PackageClosure
		}{ref, c}
	}
	for _, c := range state.Packages[len(want.Packages):] {
		bound, ok := closures[c.Package]
		if !ok {
			return nil, fmt.Errorf("activation outside reviewed closures")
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
		want.Packages = append(want.Packages, c)
	}
	expected, err := Encode(want)
	if err != nil {
		return nil, err
	}
	if actual == nil && len(want.Packages) == 0 {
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

// existing_coverage omits prospective packages. Reconstruct their exact old
// completions from sealed baseline closures and independent historical PASS,
// retaining the current slot order across replacement. No current old-TU
// eligibility or mutable projection participates in this byte proof.
func reviewedActivationBaseline(root string, g *Global, r IntegratedSurfaceReceipt, state Locale, owners ...*structuredSuccessorValidation) ([]byte, error) {
	owner := readonlyReviewedActivationOwner(owners)
	baseline := r.Scope.ExistingCoverage
	baseline.Packages = append([]Completion{}, baseline.Packages...)
	closures := map[string]PackageClosure{}
	for _, ref := range r.Scope.Closures {
		var c PackageClosure
		if err := readReference(root, ref, &c); err != nil {
			return nil, err
		}
		closures[c.Package] = c
	}
	if len(state.Packages) < len(baseline.Packages) {
		return nil, fmt.Errorf("activation baseline coverage changed")
	}
	for _, current := range state.Packages[len(baseline.Packages):] {
		c, ok := closures[current.Package]
		if !ok {
			return nil, fmt.Errorf("activation outside reviewed closures")
		}
		if c.StructuredBaseline == nil {
			continue
		}
		var old PackageClosure
		if err := readReference(root, *c.StructuredBaseline, &old); err != nil {
			return nil, err
		}
		var p Package
		for _, candidate := range append(append([]Package{}, g.Packages...), g.HistoricalPackages...) {
			if candidate.ID == old.Package && candidate.Identity == old.PackageSHA {
				p = candidate
			}
		}
		if p.ID == "" {
			return nil, fmt.Errorf("unknown reviewed predecessor package")
		}
		dir := "data/locale-language/" + r.Scope.Locale + "/surface"
		names, err := reviewedSurfaceNames(root, dir, owner)
		if err != nil {
			return nil, err
		}
		var match *Completion
		for _, name := range names {
			if !strings.HasSuffix(name, ".json") {
				return nil, fmt.Errorf("unsafe predecessor Surface receipt")
			}
			gate, candidates, err := reviewedSurfaceCandidates(root, dir+"/"+name, owner)
			if err != nil {
				return nil, err
			}
			if !slices.Contains(candidates, *c.StructuredBaseline) {
				continue
			}
			if err := validateReviewedActivationSurface(root, r.Scope.Locale, gate, *c.StructuredBaseline, owner); err != nil {
				return nil, err
			}
			refs := []Reference{*c.StructuredBaseline, gate}
			v := Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: old.Identity}
			if match != nil && !reflect.DeepEqual(*match, v) {
				return nil, fmt.Errorf("ambiguous reviewed predecessor completion")
			}
			match = &v
		}
		if match == nil {
			return nil, fmt.Errorf("reviewed predecessor Surface PASS missing")
		}
		baseline.Packages = append(baseline.Packages, *match)
	}
	return Encode(baseline)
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
	if err := proveReviewedActivationTransition(root, gate, r); err != nil {
		return nil, err
	}
	want, err := build(root, r.Scope.Locale, r.Scope.Closures)
	if err != nil {
		return nil, err
	}
	actual, actualErr := readRegular(root, LocalePath(r.Scope.Locale))
	if actualErr != nil && !os.IsNotExist(actualErr) {
		return nil, actualErr
	}
	// Only the mechanically proven coverage reference may retain its frozen
	// baseline SHA. All other scope fields and language/public context stay exact.
	g, err := reviewedActivationGlobal(root)
	if err != nil {
		return nil, err
	}
	state, err := readLocaleAuthority(root, g, r.Scope.Locale)
	if err != nil {
		return nil, err
	}
	baseline, err := reviewedActivationBaseline(root, g, r, *state)
	if err != nil {
		return nil, err
	}
	for _, assets := range [][]SurfaceAsset{want.Carried, want.Reviewed} {
		for i := range assets {
			for j := range assets[i].Evidence {
				if assets[i].Evidence[j].Path == LocalePath(r.Scope.Locale) {
					// Current Tour checkpoints already retain the exact frozen
					// baseline reference. The transition proof above authenticates
					// those original bytes as well as the current coverage bytes.
					if assets[i].Evidence[j].SHA256 == digest(baseline) {
						continue
					}
					if actualErr != nil || assets[i].Evidence[j].SHA256 != digest(actual) {
						return nil, fmt.Errorf("unproven coverage reference: %s asset=%s sha256=%s", assets[i].Evidence[j].Path, assets[i].ID, assets[i].Evidence[j].SHA256)
					}
					assets[i].Evidence[j].SHA256 = digest(baseline)
				}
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
