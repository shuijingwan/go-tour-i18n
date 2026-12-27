package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

type QualityCheckPreflightOptions struct {
	Locale, SnapshotID, PreviousSnapshotID string
	FullRereview                           bool
}

type QualityCheckPreflight struct {
	Locale                    string                  `json:"locale"`
	SnapshotID                string                  `json:"snapshot_id"`
	Mode                      string                  `json:"mode"`
	ResultsStarted            bool                    `json:"results_started"`
	PersistedPreviousSnapshot string                  `json:"persisted_previous_snapshot_id,omitempty"`
	SelectedPreviousSnapshot  string                  `json:"selected_previous_snapshot_id,omitempty"`
	FinalizedSnapshots        []string                `json:"finalized_snapshots"`
	CarryForwardCount         int                     `json:"carry_forward_count"`
	QualityCheckRequiredCount int                     `json:"quality_check_required_count"`
	RevisionRequiredCount     int                     `json:"revision_required_count"`
	EstimatedReviewerUnits    int                     `json:"estimated_reviewer_units"`
	IntentionalRepeatedReview bool                    `json:"intentional_repeated_review"`
	Pending                   []QualityCheckScopeUnit `json:"pending_units"`
}

func BuildQualityCheckPreflight(root string, catalog *Catalog, options QualityCheckPreflightOptions) (*QualityCheckPreflight, error) {
	if options.FullRereview && options.PreviousSnapshotID != "" {
		return nil, fmt.Errorf("previous_snapshot_id and full_rereview are mutually exclusive")
	}
	scope, err := BuildQualityCheckScope(root, catalog, QualityCheckScopeOptions{
		Locale: options.Locale, SnapshotID: options.SnapshotID, PreviousSnapshotID: options.PreviousSnapshotID,
		FullRereview: options.FullRereview,
	})
	if err != nil {
		return nil, err
	}
	snapshot, err := readQualityCheckSnapshotForReview(root, options.Locale, options.SnapshotID, catalog)
	if err != nil {
		return nil, err
	}
	results, err := readQualityCheckResults(root, options.Locale, snapshot)
	if err != nil {
		return nil, err
	}
	if options.FullRereview && results != nil {
		return nil, fmt.Errorf("full_rereview may only be selected before results start")
	}
	finalized, err := qualityCheckFinalizedSnapshotIDs(root, options.Locale, catalog)
	if err != nil {
		return nil, err
	}
	report := &QualityCheckPreflight{
		Locale: options.Locale, SnapshotID: options.SnapshotID,
		ResultsStarted: results != nil, SelectedPreviousSnapshot: scope.PreviousSnapshotID,
		FinalizedSnapshots: finalized, CarryForwardCount: scope.CarryForwardCount,
		Pending: append([]QualityCheckScopeUnit(nil), scope.Pending...),
	}
	if results != nil {
		report.PersistedPreviousSnapshot = results.PreviousSnapshotID
	}
	switch {
	case scope.PreviousSnapshotID != "":
		report.Mode = "incremental"
	case len(finalized) == 0:
		report.Mode = "initial"
	case scope.fullRereview:
		report.Mode = "full-rereview"
		report.IntentionalRepeatedReview = true
	default:
		report.Mode = "predecessor-required"
	}
	for _, pending := range scope.Pending {
		switch pending.RequiredAction {
		case QualityCheckActionRequired:
			report.QualityCheckRequiredCount++
		case QualityCheckActionRevisionRequired:
			report.RevisionRequiredCount++
		}
	}
	report.EstimatedReviewerUnits = report.QualityCheckRequiredCount + report.RevisionRequiredCount
	return report, nil
}

// Discovery is routing only. Each consuming operation still authenticates
// the selected A and its exact inputs. IDs are not chronological.
type finalizedSnapshotCandidate struct {
	finalization QualityCheckFinalization
	ref          GlossaryArchiveReference
	when         time.Time
}

func readFinalizedSnapshotCandidate(root, locale, id string) (finalizedSnapshotCandidate, error) {
	var candidate finalizedSnapshotCandidate
	path := filepath.ToSlash(qualityCheckFinalizationPath("", locale, id))
	data, err := readCompatibilityFile(root, path)
	if err != nil {
		return candidate, err
	}
	f := &candidate.finalization
	if err := contentidentity.StrictJSON(data, f); err != nil {
		return candidate, fmt.Errorf("quality-check finalization %s has incompatible identity: %w", id, err)
	}
	if validateSnapshotID(id) != nil || f.SchemaVersion != QualityCheckFinalizationSchemaVersion || f.EvidenceType != QualityCheckFinalizationEvidenceType || f.Locale != locale || f.SnapshotID != id {
		return candidate, fmt.Errorf("quality-check finalization %s has incompatible identity", id)
	}
	candidate.when, err = time.Parse(time.RFC3339Nano, f.FinalizedAt)
	if err != nil {
		return candidate, fmt.Errorf("quality-check finalization %s invalid finalized_at: %w", id, err)
	}
	candidate.ref = GlossaryArchiveReference{path, sum(data)}
	return candidate, nil
}

func finalizedSnapshotCandidates(root, locale string, catalogs ...*Catalog) ([]finalizedSnapshotCandidate, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	probe, err := compatibilityPath(root, "data/quality-check-snapshots/"+locale+"/.inventory", false)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Dir(probe))
	if err != nil {
		return nil, err
	}
	var candidates []finalizedSnapshotCandidate
next:
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("unsafe quality-check snapshot member: %s", entry.Name())
		}
		if !entry.IsDir() {
			continue
		}
		candidate, err := readFinalizedSnapshotCandidate(root, locale, entry.Name())
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if len(catalogs) > 0 && catalogs[0] != nil && len(catalogs[0].TranslationScope) > 0 {
			if len(candidate.finalization.Units) != len(catalogs[0].TranslationScope) {
				continue
			}
			for _, u := range candidate.finalization.Units {
				if !catalogs[0].inTranslationScope(u.UnitID) {
					continue next
				}
			}
		}
		candidates = append(candidates, candidate)
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].when.After(candidates[j].when) })
	return candidates, nil
}

func qualityCheckFinalizedSnapshotIDs(root, locale string, catalogs ...*Catalog) ([]string, error) {
	candidates, err := finalizedSnapshotCandidates(root, locale, catalogs...)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(candidates))
	for i := range candidates {
		ids[i] = candidates[i].finalization.SnapshotID
	}
	sort.Strings(ids) // retain the public inventory order
	return ids, nil
}
