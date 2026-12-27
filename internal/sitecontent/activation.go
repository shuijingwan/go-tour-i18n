package sitecontent

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
)

const PackageCompletionKind = "independent-package-closure/v1"

func routeFamilies(pkg string) []string {
	if pkg == "site-v2-shell" {
		return []string{"/", "/translation/"}
	}
	return []string{"/learn/**", "/doc/tutorial/**", "/doc/database/**", "/doc/modules/**", "/doc/security/**"}
}

func packageRouteFamilies(p Package) []string {
	if packageWorkflow(p.ID) {
		return routeFamilies(p.ID)
	}
	// Future descriptors carry only their explicit registered canonical routes;
	// never inherit Learn/Docs' historical wildcard families by default.
	return append([]string{}, p.Routes...)
}

func (v *closureValidation) packageCompletion(g *Global, f *PackageClosure, ref Reference) (Completion, error) {
	p, err := packageByID(g, f.Package)
	if err != nil {
		return Completion{}, err
	}
	if f.PackageSHA != p.Identity {
		return Completion{}, fmt.Errorf("package authority stale")
	}
	gate, err := v.requireCurrentSurface(f.Locale, ref, v.activationSurfaceScope)
	if err != nil {
		return Completion{}, err
	}
	refs := []Reference{ref, gate}
	return Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: f.Identity}, nil
}

// Reuse the prospective closure's observed dependencies, never a persisted
// PASS. The scope builder still checks every selected and retained package.
func (v *closureValidation) activationSurfaceScope(r IntegratedSurfaceReceipt, gate Reference) (*IntegratedSurfaceScope, error) {
	return checkedReviewedScope(v.root, r, gate, v.readonlySuccessors, func() (*IntegratedSurfaceScope, error) {
		s := r.Scope
		if err := v.currentInputs(s.Locale); err != nil {
			return nil, err
		}
		if s.FullRereview {
			v.tourReviewID, v.reviewedActivation = s.TourReviewID, true
			defer func() { v.tourReviewID, v.reviewedActivation = "", false }()
		}
		return v.buildIntegratedSurfaceScopeWithClosures(v.root, s.Locale, s.Closures, v.checkPackageClosure, s.FullRereview)
	})
}

func checkPackageCompletion(root string, g *Global, locale string, c Completion) error {
	v := newClosureValidation(root)
	if err := v.checkPackageCompletion(root, g, locale, c); err != nil {
		return err
	}
	return v.verify()
}

func (v *closureValidation) checkPackageCompletion(root string, g *Global, locale string, c Completion) error {
	p, err := packageByID(g, c.Package)
	if err != nil {
		return err
	}
	// A retained completion is a current eligibility claim. A registered
	// historical package epoch can be read as history, but cannot supply
	// retained coverage. Reject it before materializing its old closure.
	if c.PackageIdentity != p.Identity || c.SourceIdentity != p.SourceIdentity {
		return fmt.Errorf("package completion is not current: %s; current prospective closure required", c.Package)
	}
	if len(c.Evidence) != 2 {
		return fmt.Errorf("closure + integrated Surface evidence required")
	}
	f, _, err := v.checkedPackageClosure(root, c.Evidence[0])
	if err != nil {
		return err
	}
	if f.Locale != locale || f.Package != c.Package || f.PackageSHA != p.Identity {
		return fmt.Errorf("completion/closure current package or locale mismatch: %s", c.Package)
	}
	if err := v.validateHistoricalIntegratedSurface(root, locale, c.Evidence[1], c.Evidence[0]); err != nil {
		return err
	}
	want := Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: c.Evidence, EvidenceIdentity: identity(c.Evidence), ContextIdentity: f.Identity}
	if !reflect.DeepEqual(c, want) {
		return fmt.Errorf("package completion identity mismatch")
	}
	return nil
}

type ActivationPlan struct {
	Locale        string     `json:"locale"`
	Package       string     `json:"package"`
	PriorSHA      string     `json:"prior_sha256"`
	Completion    Completion `json:"completion"`
	ResultSHA     string     `json:"result_sha256"`
	AlreadyActive bool       `json:"already_active"`
	result        []byte
}

// ActivationPreflight verifies full package gates before any coverage mutation.
func ActivationPreflight(root string, ref Reference) (*ActivationPlan, error) {
	return newClosureValidation(root).activationPreflight(ref)
}

func (v *closureValidation) activationPreflight(ref Reference) (*ActivationPlan, error) {
	var plan *ActivationPlan
	if err := v.withClosureObservation(func() error {
		var err error
		plan, err = v.buildActivationPlan(ref)
		return err
	}); err != nil {
		return nil, err
	}
	return plan, nil
}

func (v *closureValidation) buildActivationPlan(ref Reference) (*ActivationPlan, error) {
	root := v.root
	f, _, err := v.checkedPackageClosure(root, ref)
	if err != nil {
		return nil, err
	}
	g, err := v.loadCurrent(root)
	if err != nil {
		return nil, err
	}
	l, err := readLocaleAuthority(root, g, f.Locale)
	if err != nil {
		return nil, err
	}
	old, err := readRegular(root, LocalePath(f.Locale))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err := checkActivationPreflightState(l, old, os.IsNotExist(err)); err != nil {
		return nil, err
	}
	// The current integrated gate validates every prospective closure and all
	// retained coverage against the same sparse bytes used by the CAS plan.
	c, err := v.packageCompletion(g, f, ref)
	if err != nil {
		return nil, err
	}
	plan, err := planActivation(root, g, *f, c, *l, old)
	if err != nil {
		return nil, err
	}
	if err := checkActivationCoverageBytes(root, f.Locale, old); err != nil {
		return nil, err
	}
	return plan, nil
}

func planActivation(root string, g *Global, f PackageClosure, c Completion, l Locale, old []byte) (*ActivationPlan, error) {
	plan := &ActivationPlan{Locale: f.Locale, Package: f.Package, PriorSHA: digest(old), Completion: c}
	if old == nil {
		plan.PriorSHA = ""
	}
	l.Packages = slices.Clone(l.Packages)
	replaced := false
	for i, existing := range l.Packages {
		if existing.Package == f.Package {
			if !reflect.DeepEqual(existing, c) {
				if err := checkReviewedPredecessorCompletion(root, g, f.Locale, f, existing); err != nil {
					return nil, err
				}
				l.Packages[i] = c
				replaced = true
				break
			}
			plan.AlreadyActive = true
			plan.result = old
			plan.ResultSHA = digest(old)
			return plan, nil
		}
	}
	if !replaced {
		l.Packages = append(l.Packages, c)
	}
	if err := ValidateLocale(g, l); err != nil {
		return nil, err
	}
	b, err := Encode(l)
	if err != nil {
		return nil, err
	}
	plan.result = b
	plan.ResultSHA = digest(b)
	return plan, nil
}

// ApplyActivation is the only intentional update to sparse locale authority.
// Historical artifacts and existing completion records remain byte-identical.
// The lock and expected prior hash prevent replay over an unexpected state.
func ApplyActivation(root string, ref Reference, expectedPriorSHA string) (*ActivationPlan, error) {
	plan, err := ActivationPreflight(root, ref)
	if err != nil {
		return nil, err
	}
	return applyActivationPlan(root, plan, expectedPriorSHA)
}

func applyActivationPlan(root string, plan *ActivationPlan, expectedPriorSHA string) (*ActivationPlan, error) {
	if plan.PriorSHA != expectedPriorSHA {
		return nil, fmt.Errorf("activation prior state changed")
	}
	if plan.AlreadyActive {
		if err := checkActivationCoverageBytes(root, plan.Locale, plan.result); err != nil {
			return nil, err
		}
		return plan, nil
	}
	name := LocalePath(plan.Locale)
	dir := filepath.Dir(filepath.Join(root, name))
	lock, err := os.OpenFile(filepath.Join(dir, ".site-activation.lock"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	if err := lock.Close(); err != nil {
		return nil, err
	}
	defer os.Remove(lock.Name())
	old, err := readRegular(root, name)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	missing := os.IsNotExist(err)
	if (missing && expectedPriorSHA != "") || (!missing && digest(old) != expectedPriorSHA) {
		return nil, fmt.Errorf("activation concurrent mutation")
	}
	f, err := os.CreateTemp(dir, ".site-activation-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0644); err != nil {
		f.Close()
		return nil, err
	}
	if _, err := f.Write(plan.result); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if missing {
		// Hard-link creation is atomic and cannot overwrite a concurrently created
		// sparse authority. Existing locale identity is never reinitialized.
		if err := os.Link(f.Name(), filepath.Join(root, name)); err != nil {
			return nil, err
		}
		return plan, nil
	}
	if err := os.Rename(f.Name(), filepath.Join(root, name)); err != nil {
		return nil, err
	}
	return plan, nil
}

// CompletedPackageFiles reconstructs validated targets for an opt-in runtime or
// later projection. It cannot consume arbitrary translated directories.
func CompletedPackageFiles(root, locale, pkg string) (map[string][]byte, error) {
	g, l, err := LocalCoverage(root, locale)
	if err != nil {
		return nil, err
	}
	for _, c := range l.Packages {
		if c.Package != pkg {
			continue
		}
		if err := checkPackageCompletion(root, g, locale, c); err != nil {
			return nil, err
		}
		_, files, err := CheckPackageClosure(root, c.Evidence[0])
		if err != nil {
			return nil, err
		}
		return files, nil
	}
	return nil, fmt.Errorf("package incomplete")
}
