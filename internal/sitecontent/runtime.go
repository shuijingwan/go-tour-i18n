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
	b, err := ReadSourceSnapshot(root)
	if err != nil {
		return nil, err
	}
	f, err := snapshotFS(b)
	if err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(f, "internal/redirect/redirect.go")
	if err != nil {
		return nil, err
	}
	all, err := redirectsFromSource(raw)
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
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

// Coverage and optional payload projection are one readonly observation. The
// existing source owner closes its aggregate guard after the closure guard,
// before any result can escape to a caller or a publication phase.
func (v *closureValidation) withCoverageObservation(work func() error) error {
	return withReadonlyStructuredValidation(v.root, func(owner *structuredSuccessorValidation) error {
		owner.sharedSourceObservation, owner.currentSourcePhase = true, true
		v.readonlySuccessors = owner
		defer func() { v.readonlySuccessors = nil }()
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
