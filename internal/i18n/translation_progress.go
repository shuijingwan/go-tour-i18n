package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// TranslationUnitProgress is a read-only projection of existing lifecycle
// evidence. It is not persisted and does not add another state machine.
type TranslationUnitProgress struct {
	Total            int                       `json:"unit_count"`
	Passed           int                       `json:"passed"`
	RestoreFailed    int                       `json:"restore_failed"`
	ValidationFailed int                       `json:"validation_failed"`
	Missing          int                       `json:"missing"`
	Stale            int                       `json:"stale"`
	Units            []RetranslationUnitResult `json:"units"`
	// Work inventory only. Never serialized as a current authorization receipt.
	Authorization         *CurrentTranslationAuthorization `json:"-"`
	AuthorizationEvidence GlossaryArchiveReference         `json:"-"`
	Canonical             bool                             `json:"-"`
}

func BuildTranslationUnitProgress(root string, catalog *Catalog, locale string, campaign ...bool) (*TranslationUnitProgress, error) {
	if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
		return nil, err
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, locale)
	if err != nil {
		return nil, err
	}
	glossary, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, err
	}
	compatibility := PrepareGlossaryCompatibility(root, locale, catalog)
	r := &TranslationUnitProgress{Total: len(latest.ordered), Units: []RetranslationUnitResult{}}
	accepted := map[string]CurrentTranslationAssessmentUnit{}
	if len(campaign) > 0 && campaign[0] {
		a, ref, canonical, err := campaignScopeAssessment(root, catalog, locale, latest)
		if err != nil {
			return nil, err
		}
		r.Authorization, r.AuthorizationEvidence, r.Canonical = a, ref, canonical
		if a != nil {
			for _, x := range a.Units {
				accepted[x.Snapshot.UnitID] = x
			}
		}
	}
	for _, unit := range latest.ordered {
		choice, ok := latest.selectedByID[unit.ID]
		row := RetranslationUnitResult{UnitID: unit.ID, UnitKind: unit.Kind, Status: "missing"}
		if !ok {
			r.Missing++
			r.Units = append(r.Units, row)
			continue
		}
		row = choice.result
		base := filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, choice.batchID))
		if choice.machine != nil {
			base = ""
		}
		if base != "" {
			row.ValidationPath = base + "/" + row.ValidationPath
			if row.CandidatePath != "" {
				row.CandidatePath = base + "/" + row.CandidatePath
			}
		}
		switch row.Status {
		case "restore_failed":
			r.RestoreFailed++
		case "validation_failed":
			r.ValidationFailed++
		case "passed":
			// The accepted current assessment has already checked this exact
			// selected candidate, validation, original A and physical inputs.
			if x, ok := accepted[unit.ID]; ok && campaignSelectedUnit(latest, x.Snapshot) {
				if x.Classification == "compatible" {
					r.Passed++
				} else {
					row.Status, row.Error = "stale", strings.Join(x.Reasons, "; ")
					r.Stale++
				}
				break
			}
			if _, err := validateSelectedRetranslationCandidate(root, catalog, locale, glossary, unit, choice, compatibility); err != nil {
				row.Status = "stale"
				row.Error = err.Error()
				r.Stale++
			} else {
				r.Passed++
			}
		default:
			return nil, fmt.Errorf("unknown shared lifecycle status %q", row.Status)
		}
		r.Units = append(r.Units, row)
	}
	return r, nil
}

// Selection uses the same latest batch inventory as ordinary progress. A
// receipt for a different candidate or attempt cannot justify work carry.
func campaignSelectedUnit(latest *latestRetranslationUnits, u QualityCheckSnapshotUnit) bool {
	choice, ok := latest.selectedByID[u.UnitID]
	if !ok || choice.result.Status != "passed" || choice.batchID != u.SelectedBatchID {
		return false
	}
	if choice.machine == nil && (choice.manifest.SourcePath != u.SourcePath || choice.manifest.SourceSHA256 != u.SourceSHA256 || choice.manifest.UnitKind != u.UnitKind || choice.manifest.UnitID != u.UnitID) {
		return false
	}
	base := ""
	// Ordinary selected paths are relative to the actual batch directory.
	if choice.machine == nil {
		base = filepath.ToSlash(filepath.Join("data/retranslation-runs", filepath.Base(filepath.Dir(choice.batchDir)), choice.batchID)) + "/"
	}
	return base+choice.result.CandidatePath == u.CandidatePath && base+choice.result.ValidationPath == u.ValidationPath
}

// Read receipt identities to locate the best matching accepted selection.
// Only that Snapshot's sealed A proof and current assessment are consumed.
// Unrelated historical attempts do not replay their invocation graphs.
func campaignScopeAssessment(root string, c *Catalog, locale string, latest *latestRetranslationUnits) (*CurrentTranslationAuthorization, GlossaryArchiveReference, bool, error) {
	var empty GlossaryArchiveReference
	receipts, err := scopeAuthorizationReceipts(root, c, locale)
	if err != nil {
		return nil, empty, false, err
	}
	var best *CurrentTranslationAuthorization
	var bestRef GlossaryArchiveReference
	bestScore := 0
	var epochs []CurrentTranslationAuthorization
	// Receipts are ordered by finalized invocation, newest first.
	for _, receipt := range receipts {
		a := receipt.authorization
		score := 0
		for _, x := range a.Units {
			if campaignSelectedUnit(latest, x.Snapshot) {
				score++
			}
		}
		if score == 0 {
			continue
		}
		if score > bestScore {
			best, bestRef, bestScore = &a, receipt.ref, score
			epochs = []CurrentTranslationAuthorization{a}
		} else if best != nil && a.Historical.Finalization.SnapshotID == best.Historical.Finalization.SnapshotID {
			epochs = append(epochs, a)
		}
	}
	// A complete independently finalized Snapshot may precede explicit
	// checkpoint recording. Reuse the existing historical assessment route
	// for a better matching original A; never require a new language judgment.
	snapshot := ""
	if best != nil {
		snapshot = best.Historical.Finalization.SnapshotID
	}
	if bestScore < len(latest.ordered) && len(latest.selectedByID) > 0 {
		ids, err := qualityCheckFinalizedSnapshotIDs(root, locale, c)
		if err != nil {
			return nil, empty, false, err
		}
		var when time.Time
		for _, id := range ids {
			path := filepath.ToSlash(qualityCheckFinalizationPath("", locale, id))
			b, err := readCompatibilityFile(root, path)
			if err != nil {
				return nil, empty, false, err
			}
			var f QualityCheckFinalization
			if err := contentidentity.StrictJSON(b, &f); err != nil {
				return nil, empty, false, err
			}
			if len(f.Units) != len(latest.ordered) {
				continue
			}
			score := 0
			for i, x := range f.Units {
				if x.UnitID != latest.ordered[i].ID {
					score = 0
					break
				}
				if campaignSelectedUnit(latest, x.Snapshot) {
					score++
				}
			}
			if score == 0 || score < bestScore || (score == bestScore && len(epochs) > 0) {
				continue
			}
			finalized, err := time.Parse(time.RFC3339Nano, f.FinalizedAt)
			if err != nil {
				return nil, empty, false, err
			}
			if score > bestScore || finalized.After(when) {
				snapshot, bestScore, when = id, score, finalized
				bestRef = GlossaryArchiveReference{path, sum(b)}
				epochs = nil
			}
		}
	}
	if snapshot == "" {
		return nil, empty, false, nil
	}
	fresh, err := AssessCurrentTranslation(root, c, locale, snapshot)
	if err != nil {
		return nil, empty, false, err
	}
	// Actual product carry still needs a checked canonical checkpoint. Assess
	// installed targets only when an exact complete current epoch could qualify.
	canonical := false
	for _, a := range epochs {
		if len(a.Canonical) == 0 || !fresh.Ready() || bestScore != len(fresh.Units) {
			continue
		}
		want := *fresh
		want.Historical = a.Historical
		want.UnifiedReview = a.UnifiedReview
		want.Canonical = a.Canonical
		want.Identity = authorizationIdentity(want)
		if !reflect.DeepEqual(a, want) {
			continue
		}
		installed := true
		for _, ref := range a.Canonical {
			b, err := readCompatibilityFile(root, ref.Path)
			if os.IsNotExist(err) {
				installed = false
				continue
			}
			if err != nil {
				return nil, empty, false, err
			}
			installed = installed && sum(b) == ref.SHA256
		}
		if !installed {
			continue
		}
		refs, err := currentAuthorizationCanonicalTargets(root, c, fresh)
		if err != nil {
			return nil, empty, false, err
		}
		if !reflect.DeepEqual(refs, a.Canonical) {
			return nil, empty, false, fmt.Errorf("canonical checkpoint exact-set mismatch")
		}
		canonical = true
	}
	if _, err := readCompatibilityReference(root, bestRef); err != nil {
		return nil, empty, false, err
	}
	return fresh, bestRef, canonical, nil
}
