package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const IntegratedSurfaceSchema = "go-learning/integrated-locale-surface/v1"

type SurfaceAsset struct {
	SourcePath         string                          `json:"source_path,omitempty"`
	UnitID             string                          `json:"unit_id,omitempty"`
	CandidateArtifacts []i18n.SurfaceCandidateArtifact `json:"candidate_artifacts,omitempty"`
	ID                 string                          `json:"id"`
	Package            string                          `json:"package"`
	State              string                          `json:"state"`
	SourceSHA          string                          `json:"source_sha256"`
	TargetSHA          string                          `json:"target_sha256"`
	Evidence           []Reference                     `json:"evidence"`
}
type IntegratedSurfaceScope struct {
	FullRereview     bool           `json:"full_rereview,omitempty"`
	TourReviewID     string         `json:"tour_review_id,omitempty"`
	Schema           string         `json:"schema"`
	Locale           string         `json:"locale"`
	GlossarySHA      string         `json:"glossary_sha256"`
	UnifiedReview    Reference      `json:"unified_glossary_review"`
	ExistingCoverage Locale         `json:"existing_coverage"`
	Closures         []Reference    `json:"package_closures"`
	Carried          []SurfaceAsset `json:"carried"`
	Reviewed         []SurfaceAsset `json:"review_required"`
	Runtime          []Reference    `json:"runtime_public_context"`
	Routes           []string       `json:"canonical_routes"`
	Identity         string         `json:"identity_sha256"`
}

// This plan never presents mechanical carry as a fresh language rating.
func (validation *closureValidation) buildIntegratedSurfaceScope(root, locale string, closures []Reference) (*IntegratedSurfaceScope, error) {
	return validation.buildIntegratedSurfaceScopeWithClosures(root, locale, closures, validation.checkPackageClosure)
}

// The ordinary scope always uses the current closure gate. A revision-only
// predecessor projection supplies its separately verified closure materializer;
// it is never recorded or exposed as a current Surface scope/closure verdict.
func (validation *closureValidation) buildIntegratedSurfaceScopeWithClosures(root, locale string, closures []Reference, check func(string, Reference) (*PackageClosure, map[string][]byte, error), fullRereview ...bool) (*IntegratedSurfaceScope, error) {
	full := len(fullRereview) > 0 && fullRereview[0]
	if err := validation.requireUnifiedReview(root, locale); err != nil {
		return nil, err
	}
	g, err := validation.loadCurrent(root)
	if err != nil {
		return nil, err
	}
	endCoverage := validation.phase("current-locale-coverage")
	state, err := readLocaleAuthority(root, g, locale)
	endCoverage()
	if err != nil {
		return nil, err
	}
	pending := map[string]bool{}
	checkedClosures := map[Reference]*PackageClosure{}
	endClosures := validation.phase("prospective-closures")
	for _, ref := range closures {
		c, _, err := check(root, ref)
		if err != nil {
			return nil, err
		}
		if err := validateCurrentCompletedPackage(g, c); err != nil {
			return nil, err
		}
		pending[c.Package] = true
		checkedClosures[ref] = c
	}
	if full {
		// Every current registered package needs a prospective closure. Even
		// unchanged content can obtain one by carrying its existing machine
		// proofs through the normal closure builder. This keeps the exact
		// activation predecessor and reviewer successor contract intact.
		for _, completion := range state.Packages {
			if completion.Package == "tour-v1" {
				continue
			}
			if !pending[completion.Package] {
				return nil, fmt.Errorf("full integrated rereview requires a prospective closure for %s", completion.Package)
			}
			if !validation.reviewedActivation && len(completion.Evidence) > 0 && checkedClosures[completion.Evidence[0]] != nil {
				return nil, fmt.Errorf("full integrated rereview requires a new prospective closure for %s", completion.Package)
			}
		}
		closures = append([]Reference(nil), closures...)
		sort.Slice(closures, func(i, j int) bool { return closures[i].Path < closures[j].Path })
	}
	endClosures()
	l := &Locale{Schema: state.Schema, Locale: state.Locale, Packages: []Completion{}}
	for _, c := range state.Packages {
		if !pending[c.Package] {
			l.Packages = append(l.Packages, c)
		}
	}
	for _, c := range l.Packages {
		if c.Package != "tour-v1" {
			if err := validation.checkPackageCompletion(root, g, locale, c); err != nil {
				return nil, err
			}
		}
	}
	glossary, err := readRegular(root, "locales/"+locale+"/glossary.yaml")
	if err != nil {
		return nil, err
	}
	review, err := validation.unifiedReview(locale)
	if err != nil {
		return nil, err
	}
	s := &IntegratedSurfaceScope{FullRereview: full, Schema: IntegratedSurfaceSchema, Locale: locale, GlossarySHA: digest(glossary), UnifiedReview: Reference{review.Path, review.SHA256}, ExistingCoverage: *l, Closures: closures, Carried: []SurfaceAsset{}, Reviewed: []SurfaceAsset{}, Runtime: []Reference{}, Routes: []string{}}
	if full {
		s.TourReviewID = validation.tourReviewID
	}
	seen := map[string]bool{}
	endExisting := validation.phase("existing-package-loop")
	for _, c := range l.Packages {
		seen[c.Package] = true
		s.Routes = append(s.Routes, c.Routes...)
		if c.Package == "tour-v1" {
			if full && !component(s.TourReviewID) {
				return nil, fmt.Errorf("full integrated rereview requires explicit current Tour Stage A review ID")
			}
			endPlan := validation.phase("tour-plan")
			plan, err := planTourSurfaceLanguage(root, locale, validation)
			endPlan()
			if err != nil {
				return nil, err
			}
			catalog, err := validation.inventoryCatalog()
			if err != nil {
				return nil, err
			}
			for _, w := range plan.Work {
				if w.Package != "tour-v1" {
					continue
				}
				if full && (w.State != "carry" || w.Reason != tourCheckpointReason) {
					return nil, fmt.Errorf("full integrated rereview requires current independent Tour Surface A: %s", w.ID)
				}
				a := SurfaceAsset{ID: w.ID, Package: w.Package, State: w.State, SourceSHA: w.SourceSHA, TargetSHA: w.TargetSHA, Evidence: w.Evidence}
				// Legacy Tour context labels are decoded here, never in reopen.
				if strings.HasPrefix(w.ID, "tu:") {
					id := strings.TrimPrefix(w.ID, "tu:")
					if unit, err := catalog.Unit(id); err == nil {
						a.SourcePath, a.UnitID = unit.SourcePath, unit.ID
					}
				}
				if w.State == "carry" {
					s.Carried = append(s.Carried, a)
				} else {
					s.Reviewed = append(s.Reviewed, a)
				}
			}
			endTourBinding := validation.phase("tour-finalization-candidate-binding")
			if f, _, err := i18n.RequireCurrentCanonicalQualityCheck(root, locale, catalog); err == nil {
				if err := validation.bindIntegratedSurfaceCandidates(catalog, s, f); err != nil {
					return nil, err
				}
			}
			endTourBinding()
			continue
		}

		s.Carried = append(s.Carried, SurfaceAsset{ID: c.Package, Package: c.Package, State: "carry", SourceSHA: c.SourceIdentity, TargetSHA: c.ContextIdentity, Evidence: c.Evidence})
	}
	endExisting()
	if full && s.TourReviewID != "" && !seen["tour-v1"] {
		return nil, fmt.Errorf("Tour Stage A review ID requires Tour coverage")
	}
	hasPageSEO := false
	for _, ref := range closures {
		c := checkedClosures[ref]
		if c.Locale != locale || seen[c.Package] {
			return nil, fmt.Errorf("duplicate/wrong prospective coverage")
		}
		seen[c.Package] = true
		p, err := packageByID(g, c.Package)
		if err != nil {
			return nil, err
		}
		s.Routes = append(s.Routes, p.Routes...)
		var carriedFiles map[string]bool
		var carryProof []Reference
		if !full {
			endCarry := validation.phase("structuredSurfaceCarrySet:" + c.Package)
			carriedFiles, carryProof, err = validation.structuredSurfaceCarrySet(root, c)
			endCarry()
			if err != nil {
				return nil, fmt.Errorf("%s Surface carry: %w", c.Package, err)
			}
		}
		for _, f := range c.Files {
			a := SurfaceAsset{ID: f.Path, Package: c.Package, State: "review-required", SourceSHA: p.SourceIdentity, TargetSHA: f.SHA256, Evidence: []Reference{ref}}
			if g.ShellAdoption != nil && f.Path == "_content/index.md" && c.PageFinalization != nil {
				a.State = "context-review-required"
			}
			if carriedFiles[f.Path] {
				a.State = "carry"
				a.Evidence = append(a.Evidence, carryProof...)
				s.Carried = append(s.Carried, a)
			} else {
				s.Reviewed = append(s.Reviewed, a)
			}
		}
		if err := validation.addPageSEOSurfaceAssets(root, g, s, c, ref); err != nil {
			return nil, err
		}
		hasPageSEO = hasPageSEO || c.PageSEO != nil
		finalizations := []*i18n.QualityCheckFinalization{}
		for _, page := range closurePageFinalizations(c) {
			if !strings.HasPrefix(page.Path, "data/quality-check-snapshots/") {
				continue
			}
			var f i18n.QualityCheckFinalization
			if err := readReference(root, page, &f); err != nil {
				return nil, err
			}
			finalizations = append(finalizations, &f)
		}
		if len(finalizations) > 0 {
			// The closure above proves current eligibility. Bind the exact union
			// of its predecessor finalizations to today's complete package, while
			// each artifact keeps its own frozen representation/QC world.
			catalog, err := validation.packageCatalog(c.Package)
			if err != nil {
				return nil, err
			}
			endBinding := validation.phase("candidate-binding:" + c.Package)
			if err := validation.bindIntegratedSurfaceCandidates(catalog, s, finalizations...); err != nil {
				return nil, fmt.Errorf("%s Surface candidate binding: %w", c.Package, err)
			}
			endBinding()
		}
	}
	if full {
		for i := range s.Reviewed {
			if len(s.Reviewed[i].CandidateArtifacts) > 0 {
				s.Reviewed[i].State = "context-review-required"
			}
		}
		if len(s.Reviewed) == 0 && len(s.Carried) == 0 {
			return nil, fmt.Errorf("full integrated rereview requires complete current language coverage")
		}
	}
	endRuntime := validation.phase("runtime-references")
	scopeRef, err := currentSourceScopeReference(root, g, validation.readonlySuccessors)
	if err != nil {
		return nil, err
	}
	runtimePaths := []string{"production/identity.json", "internal/tour/project.go", "internal/tour/languages.go", "internal/tourpolicy/policy.go", scopeRef.Path}
	if !seen["tour-v1"] {
		// Tour checkpoints already bind prior coverage. Every registered-only
		// replacement needs the same CAS proof, including an ordinary delta
		// with no retained package or newly translated asset.
		for _, c := range checkedClosures {
			if c.StructuredBaseline != nil {
				runtimePaths = append(runtimePaths, LocalePath(locale))
				break
			}
		}
	}
	if hasPageSEO {
		runtimePaths = append(runtimePaths, "internal/site/content.go", "internal/site/render.go", "internal/site/page_seo.go")
	}
	for _, path := range runtimePaths {
		r, err := ReferenceFile(root, path)
		if err != nil {
			return nil, err
		}
		if path == LocalePath(locale) {
			b, err := Encode(state)
			if err != nil || digest(b) != r.SHA256 {
				return nil, fmt.Errorf("Surface prior coverage changed")
			}
		}
		if err := validation.bind(r); err != nil {
			return nil, err
		}
		s.Runtime = append(s.Runtime, r)
	}
	endRuntime()
	endIdentity := validation.phase("final-scope-identity")
	sort.Strings(s.Routes)
	sort.Slice(s.Carried, func(i, j int) bool { return s.Carried[i].ID < s.Carried[j].ID })
	sort.Slice(s.Reviewed, func(i, j int) bool { return s.Reviewed[i].ID < s.Reviewed[j].ID })
	s.Identity = identity(*s)
	endIdentity()
	return s, nil
}

type IntegratedSurfaceReceipt struct {
	Schema        string                 `json:"schema"`
	Scope         IntegratedSurfaceScope `json:"scope"`
	ReviewID      string                 `json:"review_id"`
	Reviewer      string                 `json:"reviewer_session"`
	Decision      string                 `json:"decision"`
	Findings      []string               `json:"findings"`
	ExactFindings []SurfaceFinding       `json:"exact_findings"`
	Evidence      Reference              `json:"reviewer_markdown"`
	Identity      string                 `json:"identity_sha256"`
}

// Older, sealed receipts retain their wire representation and exact digest.
// The new submission checks below are stricter than historical decoding.
func validIntegratedDecision(r IntegratedSurfaceReceipt) bool {
	switch r.Decision {
	case "passed":
		return len(r.Findings) == 0 && len(r.ExactFindings) == 0
	case "failed":
		for _, summary := range r.Findings {
			if strings.TrimSpace(summary) == "" || strings.ContainsRune(summary, 0) {
				return false
			}
		}
		return len(r.Findings) > 0
	default:
		return false
	}
}

func validHistoricalSurfaceEvidence(b []byte) bool {
	return textBytes(b) == nil && len(bytes.TrimSpace(b)) != 0
}

func RecordIntegratedSurface(root string, b []byte) (*IntegratedSurfaceReceipt, string, error) {
	return recordIntegratedSurface(root, b, nil, BuildIntegratedSurfaceScope)
}
func recordIntegratedSurface(root string, b []byte, catalog *i18n.Catalog, build integratedScopeBuilder) (*IntegratedSurfaceReceipt, string, error) {
	v := newClosureValidation(root)
	r, path, err := v.prepareIntegratedSurfaceRecord(b, catalog, nil, func(scope IntegratedSurfaceScope) (*IntegratedSurfaceScope, error) {
		return rebuildIntegratedSurfaceScope(root, scope, build)
	})
	if err != nil {
		return nil, "", err
	}
	if err := v.verify(); err != nil {
		return nil, "", err
	}
	return r, path, saveImmutable(root, path, r)
}

// Receipt discovery requires dedicated JSON-only directories. Evidence is
// an immutable repository-relative file, stored outside those directories.
func ValidateIntegratedSurfaceEvidencePath(name string) error {
	if !validPath(name) {
		return fmt.Errorf("invalid Integrated Surface evidence path")
	}
	parts := strings.Split(name, "/")
	if len(parts) >= 4 && parts[0] == "data" && parts[1] == "locale-language" && parts[3] == "surface" {
		return fmt.Errorf("Integrated Surface Markdown evidence must be outside Surface receipt directories")
	}
	return nil
}

func (v *closureValidation) prepareIntegratedSurfaceRecord(b []byte, catalog *i18n.Catalog, saveEvidence func(Reference) error, currentScope func(IntegratedSurfaceScope) (*IntegratedSurfaceScope, error)) (*IntegratedSurfaceReceipt, string, error) {
	root := v.root
	// JSON omission must not act as the explicit empty identity in the
	// Reviewer template. StrictJSON rejects null scalars.
	r := IntegratedSurfaceReceipt{Identity: "missing"}
	if err := StrictJSON(b, &r); err != nil {
		return nil, "", err
	}
	if r.Identity != "" || r.Schema != IntegratedSurfaceSchema || !i18n.ValidReviewID(r.ReviewID) || !component(r.Reviewer) {
		return nil, "", fmt.Errorf("invalid integrated review identity")
	}
	if err := ValidateIntegratedSurfaceEvidencePath(r.Evidence.Path); err != nil {
		return nil, "", err
	}
	if r.Findings == nil || r.ExactFindings == nil || !validIntegratedDecision(r) {
		return nil, "", fmt.Errorf("invalid Surface decision or missing findings arrays")
	}
	if len(r.ExactFindings) > 0 {
		// For new findings the array may be omitted, but not set to null.
		// StrictJSON has already checked every field and type. Only inspect
		// presence here because []T decodes both forms as a nil slice.
		var wire struct {
			Findings []struct {
				Artifacts json.RawMessage `json:"artifacts"`
			} `json:"exact_findings"`
		}
		if err := json.Unmarshal(b, &wire); err != nil {
			return nil, "", err
		}
		for _, finding := range wire.Findings {
			if bytes.Equal(finding.Artifacts, []byte("null")) {
				return nil, "", fmt.Errorf("Surface finding artifacts must be an array or omitted")
			}
		}
	}
	if err := v.checkNewIntegratedSurfaceDecision(r); err != nil {
		return nil, "", err
	}
	want, err := currentScope(r.Scope)
	if err != nil {
		return nil, "", err
	}
	if !reflect.DeepEqual(r.Scope, *want) {
		return nil, "", fmt.Errorf("integrated scope stale")
	}
	for _, a := range r.Scope.Reviewed {
		if r.Decision == "passed" && a.Package == "tour-v1" && strings.HasPrefix(a.ID, "tu:") && a.State != "carry" {
			return nil, "", fmt.Errorf("affected Tour TU requires formal revision + independent re-QC before integrated Surface PASS: %s", a.ID)
		}
	}
	for _, finding := range r.ExactFindings {
		if finding.Class != i18n.SurfaceTranslationUnitLanguage {
			continue
		}
		if catalog == nil {
			catalog, err = checkedCatalog(root)
			if err != nil {
				return nil, "", err
			}
			if err := AttachRegisteredTranslationPackages(root, catalog); err != nil {
				return nil, "", err
			}
		}
		break
	}
	if err := validateIntegratedTUFindings(root, catalog, r); err != nil {
		return nil, "", err
	}
	if err := requireIndependentSession(root, r.Scope.Locale, r.Reviewer, "reviewer"); err != nil {
		return nil, "", err
	}
	if saveEvidence != nil {
		if err := saveEvidence(r.Evidence); err != nil {
			return nil, "", err
		}
	}
	e, err := v.readRegular(root, r.Evidence.Path)
	if err != nil || v.deps[r.Evidence.Path] != r.Evidence.SHA256 {
		return nil, "", fmt.Errorf("Surface evidence hash mismatch")
	}
	if err := i18n.ValidateReviewerMarkdown(r.Evidence.Path, e); err != nil {
		return nil, "", err
	}
	r.Identity = identity(r)
	p := "data/locale-language/" + r.Scope.Locale + "/surface/" + r.ReviewID + ".json"
	return &r, p, nil
}

// Scan only the immutable receipt envelopes. In particular, never rebuild
// superseded FAILED closures during discovery. Current scope, evidence and
// role checks remain with the consumer of the selected receipt.
func (v *closureValidation) visitIntegratedSurfacePasses(locale string, visit func(Reference, IntegratedSurfaceReceipt) error) error {
	if err := i18n.ValidateLocaleName(locale); err != nil {
		return err
	}
	dir := "data/locale-language/" + locale + "/surface"
	if err := v.observeDirectoryMembers(dir); err != nil {
		return err
	}
	for _, entry := range v.dirs[dir] {
		if !strings.HasSuffix(entry, ".json") {
			return fmt.Errorf("unsafe Surface receipt")
		}
		name := dir + "/" + entry
		b, err := v.readRegular(v.root, name)
		if err != nil {
			return err
		}
		var r IntegratedSurfaceReceipt
		if err := StrictJSON(b, &r); err != nil {
			return err
		}
		if r.Schema != IntegratedSurfaceSchema || r.Scope.Schema != IntegratedSurfaceSchema || r.Scope.Locale != locale ||
			!component(r.ReviewID) || entry != r.ReviewID+".json" || !historicalIntegratedSurfaceIdentityMatches(r) {
			return fmt.Errorf("Surface receipt identity mismatch")
		}
		if !validIntegratedDecision(r) {
			return fmt.Errorf("Surface decision/finding mismatch")
		}
		if r.Decision == "passed" {
			if err := visit(Reference{Path: name, SHA256: v.deps[name]}, r); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkNewIntegratedSurfaceDecision protects the same one-PASS-per-closure
// invariant used by activation and predecessor reconstruction. Both writers
// reject an occupied slot before a new receipt or its Markdown can be saved.
func (v *closureValidation) checkNewIntegratedSurfaceDecision(r IntegratedSurfaceReceipt) error {
	if r.Decision != "passed" || len(r.Scope.Closures) == 0 {
		return nil
	}
	return v.visitIntegratedSurfacePasses(r.Scope.Locale, func(ref Reference, existing IntegratedSurfaceReceipt) error {
		if existing.ReviewID == r.ReviewID {
			return nil // saveImmutable still requires byte-for-byte equality.
		}
		for _, closure := range r.Scope.Closures {
			if slices.Contains(existing.Scope.Closures, closure) {
				return fmt.Errorf("closure %s already has an Integrated Surface PASS: %s", closure.Path, ref.Path)
			}
		}
		return nil
	})
}

func RequireIntegratedSurface(root, locale string, closure Reference) (Reference, error) {
	return requireIntegratedSurface(root, locale, closure, BuildIntegratedSurfaceScope)
}
func requireIntegratedSurface(root, locale string, closure Reference, build integratedScopeBuilder) (Reference, error) {
	v := newClosureValidation(root)
	gate, err := v.requireCurrentSurface(locale, closure, func(r IntegratedSurfaceReceipt, ref Reference) (*IntegratedSurfaceScope, error) {
		return currentReviewedScope(root, r, ref, build)
	})
	if err != nil {
		return Reference{}, err
	}
	if err := v.verify(); err != nil {
		return Reference{}, err
	}
	return gate, nil
}

func (v *closureValidation) requireCurrentSurface(locale string, closure Reference, rebuild func(IntegratedSurfaceReceipt, Reference) (*IntegratedSurfaceScope, error)) (Reference, error) {
	var gate Reference
	var receipt IntegratedSurfaceReceipt
	err := v.visitIntegratedSurfacePasses(locale, func(ref Reference, r IntegratedSurfaceReceipt) error {
		if slices.Contains(r.Scope.Closures, closure) {
			if gate.Path != "" {
				return fmt.Errorf("integrated current Surface PASS missing/ambiguous")
			}
			gate, receipt = ref, r
		}
		return nil
	})
	if err != nil {
		return Reference{}, err
	}
	if gate.Path == "" {
		return Reference{}, fmt.Errorf("integrated current Surface PASS missing/ambiguous")
	}
	want, err := rebuild(receipt, gate)
	if err != nil {
		return Reference{}, err
	}
	matches, err := activationScopeMatches(v.root, receipt.Scope, *want)
	if err != nil {
		return Reference{}, err
	}
	if !matches {
		return Reference{}, fmt.Errorf("integrated gate stale")
	}
	if err := v.bind(receipt.Evidence); err != nil {
		return Reference{}, fmt.Errorf("Surface historical evidence changed: %w", err)
	}
	return gate, nil
}

// All retained completions belong to one observation. In particular, Tour
// registration uses the same successor graph as the other package closures.
// Neither a decoded current pointer nor a PASS escapes this call's owner.
func (v *closureValidation) verifyCarriedLocale(root string, g *Global, l Locale) error {
	if root != v.root {
		return fmt.Errorf("validation root changed")
	}
	legacy := Locale{Schema: l.Schema, Locale: l.Locale, Packages: []Completion{}}
	for _, c := range l.Packages {
		if c.Package == "tour-v1" {
			legacy.Packages = append(legacy.Packages, c)
		} else {
			if err := v.checkPackageCompletion(root, g, l.Locale, c); err != nil {
				return err
			}
		}
	}
	if len(legacy.Packages) == 0 {
		return nil
	}
	profiles, err := liveProfiles(root)
	if err != nil {
		return err
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		return err
	}
	if _, current, err := currentTourCheckpoint(root, g, cat, legacy, v); err != nil {
		return err
	} else if current {
		return nil
	}
	for _, p := range profiles {
		if p.Locale == l.Locale {
			want, err := legacyLocale(root, g, cat, p)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(legacy, *want) {
				if err := compatibleLegacyCompletion(root, g, cat, p, legacy, *want); err != nil {
					return fmt.Errorf("%s content completion STALE: %w", l.Locale, err)
				}
			}
			return nil
		}
	}
	return fmt.Errorf("unproven carried Tour identity")
}

// A previous integrated judgment remains immutable evidence for its own exact
// language closure. A new expansion needs a new complete integrated gate, but
// cannot make an unchanged package's previous language judgment disappear.
func validateHistoricalIntegratedSurface(root, locale string, ref, closure Reference) error {
	var r IntegratedSurfaceReceipt
	if err := readReference(root, ref, &r); err != nil {
		return err
	}
	return validateDecodedHistoricalIntegratedSurface(root, locale, ref, closure, r, historicalIntegratedSurfaceIdentityMatches(r))
}

func historicalIntegratedSurfaceIdentityMatches(r IntegratedSurfaceReceipt) bool {
	copy := r
	copy.Identity = ""
	s := r.Scope
	s.Identity = ""
	return r.Identity == identity(copy) && r.Scope.Identity == identity(s)
}

func validateDecodedHistoricalIntegratedSurface(root, locale string, ref, closure Reference, r IntegratedSurfaceReceipt, identityMatches bool) error {
	if r.Schema != IntegratedSurfaceSchema || r.Scope.Schema != IntegratedSurfaceSchema || !identityMatches || r.Scope.Locale != locale ||
		!component(r.ReviewID) || !component(r.Reviewer) || r.Decision != "passed" || len(r.Findings) != 0 || len(r.ExactFindings) != 0 ||
		ref.Path != "data/locale-language/"+locale+"/surface/"+r.ReviewID+".json" {
		return fmt.Errorf("invalid historical integrated Surface PASS")
	}
	included := false
	for _, c := range r.Scope.Closures {
		if c == closure {
			included = true
		}
	}
	if !included {
		return fmt.Errorf("historical Surface does not bind package closure")
	}
	b, err := readRegular(root, r.Evidence.Path)
	if err != nil || digest(b) != r.Evidence.SHA256 || !validHistoricalSurfaceEvidence(b) {
		return fmt.Errorf("historical Surface Markdown changed")
	}
	return requireIndependentSession(root, locale, r.Reviewer, "reviewer")
}
