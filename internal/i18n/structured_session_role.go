package i18n

import (
	"encoding/json"
	"fmt"
	"os"
)

// Read only the explicit role declarations in existing receipts. These
// projections can reject a collision; the owning readers still establish
// receipt integrity, provenance, and current language eligibility. The i18n
// package cannot depend on sitecontent's full wire types.
func checkStructuredSessionRole(root, locale, session, role string) error {
	dir := "data/locale-language/" + locale + "/structured-generation"
	if role == "generation" {
		dir = "data/locale-language/" + locale + "/surface"
	}
	entries, err := readCompatibilityDir(root, dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		p := dir + "/" + entry.Name()
		b, err := readCompatibilityFile(root, p)
		if err != nil {
			return err
		}
		var evidence struct {
			Schema string `json:"schema"`
			Plan   struct {
				Locale string `json:"locale"`
			} `json:"plan"`
			Generation struct {
				Session string `json:"session"`
			} `json:"generation"`
			Scope struct {
				Locale string `json:"locale"`
			} `json:"scope"`
			Reviewer string `json:"reviewer_session"`
			ReviewID string `json:"review_id"`
			Identity string `json:"identity_sha256"`
		}
		if err := json.Unmarshal(b, &evidence); err != nil {
			return err
		}
		other := evidence.Generation.Session
		valid := evidence.Schema == "go-learning/locale-structured-assets/v1" && evidence.Plan.Locale == locale && entry.Name() == evidence.Identity+".json"
		if role == "generation" {
			other = evidence.Reviewer
			valid = evidence.Schema == "go-learning/integrated-locale-surface/v1" && evidence.Scope.Locale == locale && entry.Name() == evidence.ReviewID+".json"
		}
		if !valid || !validSHA256(evidence.Identity) || other == "" {
			return fmt.Errorf("invalid locale language role evidence: %s", p)
		}
		if other == session {
			return fmt.Errorf("locale language role/session collision: %s", p)
		}
	}
	if role != "generation" {
		return nil
	}
	// Native Tour Stage A can be the first evidence of a separate Reviewer.
	// Its identity remains reserved even after its inputs become stale.
	ids, err := localeSurfaceReviewIDs(root, locale)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, id := range ids {
		gate, _, err := readLocaleSurfaceReviewGate(root, locale, id)
		if err != nil {
			return err
		}
		if gate.Reviewer == session {
			return fmt.Errorf("locale language role/session collision: Tour Stage A %s", id)
		}
	}
	// The current shared TU lifecycle records ReviewerSession independently
	// of glossary review. A QC reviewer cannot become a Structured generator.
	dir = "data/quality-check-snapshots/" + locale
	entries, err = readCompatibilityDir(root, dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p := dir + "/" + entry.Name() + "/quality-check-results.json"
		b, err := readCompatibilityFile(root, p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		var evidence QualityCheckResults
		if err := json.Unmarshal(b, &evidence); err != nil {
			return err
		}
		if evidence.Locale != locale || evidence.SnapshotID != entry.Name() || evidence.EvidenceType != QualityCheckResultsEvidenceType {
			return fmt.Errorf("invalid locale language role evidence: %s", p)
		}
		if evidence.ReviewerSession != "" && evidence.ReviewerSession == session {
			return fmt.Errorf("locale language role/session collision: %s", p)
		}
	}
	return nil
}
