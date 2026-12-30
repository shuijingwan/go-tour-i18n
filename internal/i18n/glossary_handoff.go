package i18n

import (
	"fmt"
	"reflect"
	"strings"
)

// GlossaryHandoff reports the next operation on the immediate endpoint only.
// The ordinary resolver remains responsible for each consumer's full chain.
type GlossaryHandoff struct {
	Locale    string         `json:"locale"`
	Inventory map[string]int `json:"inventory"`
	Current   string         `json:"current_sha256"`
	Old       string         `json:"edge_old_sha256,omitempty"`
	Next      string         `json:"next"`
	Evidence  string         `json:"evidence,omitempty"`
	Affected  []string       `json:"affected_scopes,omitempty"`
}

func InspectGlossaryHandoff(root, locale, prior string, c *Catalog) (*GlossaryHandoff, error) {
	if !validSHA256(prior) {
		return nil, fmt.Errorf("exact pre-refresh glossary SHA required")
	}
	if _, err := RequireUnifiedGlossaryReview(root, locale); err != nil {
		return nil, err
	}
	b, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil {
		return nil, err
	}
	result := &GlossaryHandoff{Locale: locale, Current: sum(b), Next: "no_edge"}
	if _, err := readArchivedGlossary(root, locale, result.Current); err != nil {
		return nil, err
	}
	contexts, err := currentGlossaryCompatibilityContexts(root, locale, c)
	if err != nil {
		return nil, err
	}
	// Keep this presentation-only count outside the machine authority
	// files. Use the same observed contexts for both counts and evidence.
	result.Inventory = map[string]int{}
	for _, context := range contexts {
		kind, _, _ := strings.Cut(context.Scope, ":")
		result.Inventory[kind]++
	}
	all, err := readGlossaryCompatibilityEvidenceSet(root, locale)
	if err != nil {
		return nil, err
	}
	if prior != result.Current {
		result.Old = prior
	}
	// Even a byte-identical refresh can leave a previously consumed edge
	// stale after UI, Article, canonical, candidate or SEO publication.
	for _, e := range all {
		if e.NewGlossary.SHA256 != result.Current {
			continue
		}
		if result.Old != "" && result.Old != e.OldGlossary.SHA256 {
			return nil, fmt.Errorf("conflicting immediate glossary predecessor")
		}
		result.Old = e.OldGlossary.SHA256
	}
	if result.Old == "" {
		return result, nil
	}
	old, err := readArchivedGlossary(root, locale, result.Old)
	if err != nil {
		return nil, err
	}
	if _, err := normalizeCompatibilityGlossary(locale, old); err != nil {
		return nil, err
	}
	result.Next = "assess"
	for _, e := range all {
		if e.OldGlossary.SHA256 != result.Old {
			continue
		}
		if e.NewGlossary.SHA256 != result.Current {
			return nil, fmt.Errorf("ambiguous glossary successor")
		}
		if !reflect.DeepEqual(e.Contexts, contexts) {
			continue
		}
		if err := verifyGlossaryCompatibilityEvidence(root, locale, e, contexts, map[string]bool{}); err != nil {
			return nil, err
		}
		if result.Evidence != "" {
			return nil, fmt.Errorf("ambiguous current evidence")
		}
		result.Evidence, _ = glossaryCompatibilityEvidencePath(locale, e.Identity)
		// The set reader binds the exact path and self identity, the
		// endpoint and full current Review were checked above, and this is
		// the same context and lineage proof as the single-edge check.
		result.Next = "consume"
		for _, s := range e.Affected {
			result.Affected = append(result.Affected, s.ID)
		}
	}
	return result, nil
}
