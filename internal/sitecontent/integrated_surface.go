package sitecontent

import (
	"fmt"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"os"
	"reflect"
	"sort"
	"strings"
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
			plan, err := planLocaleLanguage(root, locale, true, validation)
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
	scopeRef, err := CurrentSourceScopeReference(root, g)
	if err != nil {
		return nil, err
	}
	runtimePaths := []string{"production/identity.json", "internal/tour/project.go", "internal/tour/languages.go", "internal/tourpolicy/policy.go", scopeRef.Path}
	if full && !seen["tour-v1"] {
		// Tour checkpoints already bind exact prior coverage. A full review
		// of registered-only replacements needs that same existing CAS proof,
		// even if every active package is prospective and none is retained.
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
			if err := validation.bind(r); err != nil {
				return nil, err
			}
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

func RecordIntegratedSurface(root string, b []byte) (*IntegratedSurfaceReceipt, string, error) {
	return recordIntegratedSurface(root, b, nil, BuildIntegratedSurfaceScope)
}
func recordIntegratedSurface(root string, b []byte, catalog *i18n.Catalog, build integratedScopeBuilder) (*IntegratedSurfaceReceipt, string, error) {
	r, path, err := prepareIntegratedSurfaceRecord(root, b, catalog, func(scope IntegratedSurfaceScope) (*IntegratedSurfaceScope, error) {
		return rebuildIntegratedSurfaceScope(root, scope, build)
	})
	if err != nil {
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

func prepareIntegratedSurfaceRecord(root string, b []byte, catalog *i18n.Catalog, currentScope func(IntegratedSurfaceScope) (*IntegratedSurfaceScope, error)) (*IntegratedSurfaceReceipt, string, error) {
	var r IntegratedSurfaceReceipt
	if err := StrictJSON(b, &r); err != nil {
		return nil, "", err
	}
	if r.Identity != "" || r.Schema != IntegratedSurfaceSchema || !component(r.ReviewID) || !component(r.Reviewer) {
		return nil, "", fmt.Errorf("invalid integrated review identity")
	}
	if err := ValidateIntegratedSurfaceEvidencePath(r.Evidence.Path); err != nil {
		return nil, "", err
	}
	if r.Decision == "passed" && len(r.ExactFindings) != 0 {
		return nil, "", fmt.Errorf("passed Surface has unresolved exact finding")
	}
	want, err := currentScope(r.Scope)
	if err != nil {
		return nil, "", err
	}
	if !reflect.DeepEqual(r.Scope, *want) {
		return nil, "", fmt.Errorf("integrated scope stale")
	}
	if (r.Decision != "passed" && r.Decision != "failed") || (r.Decision == "passed" && len(r.Findings) > 0) || (r.Decision == "failed" && len(r.Findings) == 0) {
		return nil, "", fmt.Errorf("invalid Surface decision")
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
	e, err := readRegular(root, r.Evidence.Path)
	if err != nil || digest(e) != r.Evidence.SHA256 {
		return nil, "", fmt.Errorf("Surface evidence hash mismatch")
	}
	if err := textBytes(e); err != nil {
		return nil, "", err
	}
	r.Identity = identity(r)
	p := "data/locale-language/" + r.Scope.Locale + "/surface/" + r.ReviewID + ".json"
	return &r, p, nil
}
func RequireIntegratedSurface(root, locale string, closure Reference) (Reference, error) {
	return requireIntegratedSurface(root, locale, closure, BuildIntegratedSurfaceScope)
}
func requireIntegratedSurface(root, locale string, closure Reference, build integratedScopeBuilder) (Reference, error) {
	dir := "data/locale-language/" + locale + "/surface"
	entries, err := os.ReadDir(pathJoin(root, dir))
	if err != nil {
		return Reference{}, err
	}
	matches := []Reference{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".json") {
			return Reference{}, fmt.Errorf("unsafe Surface receipt")
		}
		ref, err := ReferenceFile(root, dir+"/"+entry.Name())
		if err != nil {
			return Reference{}, err
		}
		var r IntegratedSurfaceReceipt
		if err := readReference(root, ref, &r); err != nil {
			return Reference{}, err
		}
		copy := r
		copy.Identity = ""
		scope := r.Scope
		scope.Identity = ""
		if r.Schema != IntegratedSurfaceSchema || r.Identity != identity(copy) || entry.Name() != r.ReviewID+".json" || r.Scope.Schema != IntegratedSurfaceSchema || r.Scope.Locale != locale || r.Scope.Identity != identity(scope) {
			return Reference{}, fmt.Errorf("Surface receipt identity mismatch")
		}
		if (r.Decision != "passed" && r.Decision != "failed") || (r.Decision == "failed" && len(r.Findings) == 0) || (r.Decision == "passed" && (len(r.Findings) > 0 || len(r.ExactFindings) > 0)) {
			return Reference{}, fmt.Errorf("Surface decision/finding mismatch")
		}
		// Failed judgments remain immutable reopen evidence, never current PASS
		// candidates. Rebuilding their superseded closures cannot authorize this
		// activation and would incorrectly revoke a later complete reviewed PASS.
		if r.Decision != "passed" {
			continue
		}
		included := false
		for _, c := range r.Scope.Closures {
			if c == closure {
				included = true
			}
		}
		if !included {
			continue
		}
		want, err := currentReviewedScope(root, r, ref, build)
		if err != nil {
			return Reference{}, err
		}
		matchesScope, err := activationScopeMatches(root, r.Scope, *want)
		if err != nil {
			return Reference{}, err
		}
		if !matchesScope {
			return Reference{}, fmt.Errorf("integrated gate stale")
		}
		b, err := readRegular(root, r.Evidence.Path)
		if err != nil || digest(b) != r.Evidence.SHA256 {
			return Reference{}, fmt.Errorf("Surface historical evidence changed")
		}
		if r.Decision == "passed" && len(r.Findings) == 0 {
			matches = append(matches, ref)
		}
	}
	if len(matches) != 1 {
		return Reference{}, fmt.Errorf("integrated current Surface PASS missing/ambiguous")
	}
	return matches[0], nil
}
func verifyCarriedLocale(root string, g *Global, l Locale) error {
	legacy := Locale{Schema: l.Schema, Locale: l.Locale, Packages: []Completion{}}
	for _, c := range l.Packages {
		if c.Package == "tour-v1" {
			legacy.Packages = append(legacy.Packages, c)
		} else {
			if err := checkPackageCompletion(root, g, l.Locale, c); err != nil {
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
	if _, current, err := currentTourCheckpoint(root, g, cat, legacy); err != nil {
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
				return compatibleLegacyCompletion(root, g, cat, p, legacy, *want)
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
	if r.Schema != IntegratedSurfaceSchema || !identityMatches || r.Scope.Locale != locale || r.Decision != "passed" || len(r.Findings) != 0 || ref.Path != "data/locale-language/"+locale+"/surface/"+r.ReviewID+".json" {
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
	if err != nil || digest(b) != r.Evidence.SHA256 {
		return fmt.Errorf("historical Surface Markdown changed")
	}
	return requireIndependentSession(root, locale, r.Reviewer, "reviewer")
}
