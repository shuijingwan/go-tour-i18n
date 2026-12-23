package sitecontent

import (
	"fmt"
	"io/fs"
)

func LocaleOrigin(root, locale string) (string, error) {
	profiles, err := liveProfiles(root)
	if err != nil {
		return "", err
	}
	for _, p := range profiles {
		if p.Locale == locale {
			return p.PublicURL, nil
		}
	}
	return "", fs.ErrNotExist
}

// RedirectContracts returns the frozen upstream exact/subtree handler map plus
// redirect-only source aliases. Subtrees have fixed destinations, never suffix
// concatenation. Runtime consumers must still require covered local targets.
func RedirectContracts(root string, g *Global) (map[string]string, error) {
	const contract = "internal/redirect/redirect.go"
	if g.UpstreamCommit != UpstreamCommit {
		m, err := loadSourceManifest(root)
		if err != nil {
			return nil, err
		}
		for _, f := range m.Files {
			if f.Path == adoptedSourcePath(contract) {
				raw, err := readAdoptedSource(root, f)
				if err != nil {
					return nil, err
				}
				return projectRedirectContracts(root, g, raw)
			}
		}
		return nil, fmt.Errorf("current redirect source is missing from the adopted projection")
	}
	b, err := ReadSourceSnapshot(root)
	if err != nil {
		return nil, err
	}
	f, err := snapshotFS(b)
	if err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(f, contract)
	if err != nil {
		return nil, err
	}
	return projectRedirectContracts(root, g, raw)
}

func projectRedirectContracts(root string, g *Global, raw []byte) (map[string]string, error) {
	all, err := redirectsFromSource(raw)
	if err != nil {
		return nil, err
	}
	// The upstream welcome article still links to the four community Tour
	// roots without a trailing slash. Preserve that exact entry point when
	// the local canonical Tour root is covered; other invalid paths stay 404.
	result := map[string]string{"/tour": "/tour/"}
	for alias, target := range all {
		if alias == "/security" || len(alias) >= 10 && alias[:10] == "/security/" {
			result[alias] = target
		}
	}
	for _, s := range g.Sources {
		if s.Kind == "redirect" {
			result[s.Alias] = s.ResolvedRedirect
		}
	}
	for _, ref := range g.PackageAdoptions {
		a, err := CheckPagePackageAdoption(root, ref)
		if err != nil {
			return nil, err
		}
		for _, alias := range a.Aliases {
			if prior, ok := result[alias.Alias]; ok && prior != alias.Target {
				return nil, fmt.Errorf("adopted canonical index alias conflicts with frozen redirect")
			}
			result[alias.Alias] = alias.Target
		}
	}
	return result, nil
}

// LocalCoverage admits only current evidence, not a caller-provided completion
// boolean. Sparse missing packages stay incomplete.
func LocalCoverage(root, locale string) (*Global, *Locale, error) {
	g, l, _, err := loadLocalCoverage(root, locale, false)
	return g, l, err
}

// Source and closure work share one readonly observation. Both guards close
// before any result escapes to a caller or a publication phase.
func (v *closureValidation) withClosureObservation(work func() error) error {
	return withReadonlyStructuredValidation(v.root, func(owner *structuredSuccessorValidation) error {
		owner.sharedSourceObservation, owner.currentSourcePhase = true, true
		v.readonlySuccessors = owner
		defer func() {
			v.readonlySuccessors = nil
			owner.sharedSourceObservation, owner.currentSourcePhase = false, false
		}()
		if err := work(); err != nil {
			return err
		}
		return v.verify()
	})
}

func (v *closureValidation) localCoverage(root, locale string) (*Global, *Locale, error) {
	g, err := v.loadCurrent(root)
	if err != nil {
		return nil, nil, err
	}
	l, err := v.checkLocale(root, g, locale)
	return g, l, err
}
