package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"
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
	// Ordinary Tour progress and campaign planning consume the same accepted
	// selection. Registered export/adoption probes can have partial scopes.
	plan := len(campaign) > 0 && campaign[0]
	if plan || len(catalog.TranslationScope) == 0 {
		a, ref, canonical, err := progressScopeAssessment(root, catalog, locale, latest)
		if err != nil {
			return nil, err
		}
		if plan {
			r.Authorization, r.AuthorizationEvidence, r.Canonical = a, ref, canonical
		}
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
			if x, ok := accepted[unit.ID]; ok && selectedAcceptedUnit(locale, latest, x.Snapshot) {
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
func selectedAcceptedUnit(locale string, latest *latestRetranslationUnits, u QualityCheckSnapshotUnit) bool {
	choice, ok := latest.selectedByID[u.UnitID]
	if !ok || choice.result.Status != "passed" || choice.batchID != u.SelectedBatchID {
		return false
	}
	if choice.machine == nil && (choice.manifest.SourcePath != u.SourcePath || choice.manifest.SourceSHA256 != u.SourceSHA256 || choice.manifest.UnitKind != u.UnitKind || choice.manifest.UnitID != u.UnitID) {
		return false
	}
	return choiceMatchesSnapshot(locale, choice, u)
}

// Read receipt identities to locate the best matching accepted selection.
// Only that Snapshot's sealed A proof and current assessment are consumed.
// Unrelated historical attempts do not replay their invocation graphs.
func progressScopeAssessment(root string, c *Catalog, locale string, latest *latestRetranslationUnits) (*CurrentTranslationAuthorization, GlossaryArchiveReference, bool, error) {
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
			if selectedAcceptedUnit(locale, latest, x.Snapshot) {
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
		candidates, err := finalizedSnapshotCandidates(root, locale, c)
		if err != nil {
			return nil, empty, false, err
		}
		var when time.Time
		for _, candidate := range candidates {
			f := candidate.finalization
			if len(f.Units) != len(latest.ordered) {
				continue
			}
			score := 0
			for i, x := range f.Units {
				if x.UnitID != latest.ordered[i].ID {
					score = 0
					break
				}
				if selectedAcceptedUnit(locale, latest, x.Snapshot) {
					score++
				}
			}
			if score == 0 || score < bestScore || (score == bestScore && len(epochs) > 0) {
				continue
			}
			if score > bestScore || candidate.when.After(when) {
				snapshot, bestScore, when = f.SnapshotID, score, candidate.when
				bestRef = candidate.ref
				epochs = nil
			}
		}
	}
	if snapshot == "" {
		return nil, empty, false, nil
	}
	prepared, err := prepareCurrentTranslationForSnapshot(root, c, locale, snapshot, nil)
	if err != nil {
		return nil, empty, false, err
	}
	fresh := prepared.authorization
	if len(c.TranslationScope) == 0 {
		if err := verifyAcceptedSelection(root, c, latest, prepared, false); err != nil {
			return nil, empty, false, err
		}
	}
	// Actual product carry still needs a checked canonical checkpoint. Assess
	// installed targets only when an exact complete current epoch could qualify.
	canonical := false
	var installedNative []GlossaryArchiveReference
	for _, a := range epochs {
		if len(a.Canonical) == 0 || bestScore != len(fresh.Units) {
			continue
		}
		// A recorded native installation of the exact selected set must
		// still match that successor even when its glossary epoch is old.
		if len(c.TranslationScope) == 0 {
			if installedNative == nil {
				installedNative, err = currentAuthorizationCanonicalTargets(root, c, fresh)
				if err != nil {
					return nil, empty, false, err
				}
			}
			if !reflect.DeepEqual(installedNative, a.Canonical) {
				return nil, empty, false, fmt.Errorf("canonical checkpoint exact-set mismatch")
			}
		}
		if !fresh.Ready() {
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
		if installedNative != nil {
			canonical = true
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

// A sealed attempt cannot exclude a later retry or a pending import.
// Check today's selection without replaying predecessor admission.
func verifyAcceptedSelection(root string, c *Catalog, latest *latestRetranslationUnits, prepared *currentTranslationAssessment, includeAffected bool) error {
	a := prepared.authorization
	for _, x := range a.Units {
		s := x.Snapshot
		if s.RepresentationReconciliation != nil || (!includeAffected && x.Classification != "compatible") || !selectedAcceptedUnit(a.Locale, latest, s) {
			continue
		}
		choice := latest.selectedByID[s.UnitID]
		if err := ensureNoGenerationImportPending(choice.batchDir); err != nil {
			return err
		}
		v, err := readPromotionValidation(choice.batchDir, choice.batchID, a.Locale, choice.manifest, choice.result)
		if err != nil {
			return err
		}
		if attempt, err := verifySelectedValidationAttempt(choice.batchDir, s.UnitID, choice.manifest, v); err != nil || attempt != s.Attempt {
			return fmt.Errorf("accepted selection attempt mismatch: %s: %v", s.UnitID, err)
		}
	}
	// Machine re-attestation seals the original A core. Like ordinary
	// assessment, progress also authenticates surviving import facts and
	// operation-specific transports, without adding them to the checkpoint.
	if prepared.machineBound && len(c.TranslationScope) == 0 {
		bound, err := bindHistoricalInvocationProvenance(root, c, &a.Historical)
		if err != nil {
			return err
		}
		return checkFlatHistoricalIntegrity(root, c, bound.proof)
	}
	return nil
}
