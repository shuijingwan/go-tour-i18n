package i18n

import (
	"fmt"
	"path/filepath"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// An explicit replacement reopen can supply the review's original inventory.
// The owner's later applied reconciliation proves the event-to-current edges;
// its predecessor Snapshot is independent of this review's Snapshot.
func historicalSurfaceReplayInventory(root, locale string, reopen *QualityCheckSurfaceReopen, resolution *TranslationUnitReplacementResolution, bind func(string, string) ([]byte, error)) (*Catalog, error) {
	if resolution == nil || resolution.HistoricalCatalog.sameUnitProvenanceCatalog == nil {
		return nil, nil
	}
	events := map[string]QualityCheckSurfaceReopenUnit{}
	for _, u := range reopen.Units {
		if _, duplicate := events[u.Snapshot.UnitID]; duplicate {
			return nil, fmt.Errorf("duplicate historical Surface replacement Unit: %s", u.Snapshot.UnitID)
		}
		events[u.Snapshot.UnitID] = u
	}
	// Other receipts can contain findings outside a single replacement reopen.
	// Those still use the existing reviewed-artifact reader for their owner.
	artifacts := map[string]bool{}
	for _, f := range reopen.IntegratedAuthority.Findings {
		for _, a := range f.Artifacts {
			event, ok := events[a.Unit.UnitID]
			if a.SnapshotID != reopen.PreviousSnapshotID || !ok || !reflect.DeepEqual(event.Snapshot, a.Unit) {
				return nil, nil
			}
			if artifacts[a.Unit.UnitID] {
				return nil, fmt.Errorf("duplicate historical Surface artifact: %s", a.Unit.UnitID)
			}
			artifacts[a.Unit.UnitID] = true
		}
	}
	if len(artifacts) != len(events) {
		return nil, nil
	}
	frozen := *resolution.HistoricalCatalog
	owner := frozen.sameUnitProvenanceCatalog
	if len(owner.TranslationScope) == 0 {
		return nil, fmt.Errorf("historical Surface successor requires its explicit current package")
	}
	// The Surface read below is in the proved event world. Current membership
	// and native successor evidence are checked independently against owner.
	frozen.sameUnitProvenanceCatalog = nil
	snapshot, err := readQualityCheckSnapshot(root, locale, reopen.PreviousSnapshotID, false, &frozen)
	if err != nil {
		return nil, err
	}
	pkg, oldAuthority, _, ordered, err := translationAuthorizationScope(&frozen)
	if err != nil || len(frozen.TranslationScope) == 0 || len(ordered) != len(snapshot.Units) || len(resolution.Units) != len(ordered) {
		return nil, fmt.Errorf("historical Surface replacement requires its complete original inventory")
	}
	if _, _, err := snapshotPackageCatalog(owner, pkg); err != nil {
		return nil, err
	}
	currentRefs, err := snapshotPackageReferences(root, locale, owner)
	if err != nil {
		return nil, err
	}
	for i, prior := range snapshot.Units {
		p, ok := resolution.Units[prior.UnitID]
		u := ordered[i]
		current, err := owner.ExactSourceTranslationUnit(prior.SourcePath, prior.UnitKind, prior.SourceSHA256)
		if !ok || u.ID != prior.UnitID || u.Kind != prior.UnitKind || u.SourcePath != prior.SourcePath || u.SourceSHA256 != prior.SourceSHA256 ||
			p.OldUnitID != prior.UnitID || p.Package != pkg || p.PackageSHA256 != oldAuthority ||
			p.SourcePath != prior.SourcePath || p.SourceSHA256 != prior.SourceSHA256 ||
			err != nil || current.ID != p.CurrentUnitID || !owner.inTranslationScope(current.ID) {
			return nil, fmt.Errorf("historical Surface inventory/source mismatch at %d: %s", prior.Index, prior.UnitID)
		}
		if _, err := bind(prior.SourcePath, prior.SourceSHA256); err != nil {
			return nil, err
		}
	}
	for _, ref := range currentRefs {
		if _, err := bind(ref.Path, ref.SHA256); err != nil {
			return nil, err
		}
	}
	history, err := VerifyHistoricalQualityCheckFinalization(root, locale, snapshot.SnapshotID, &frozen)
	if err != nil {
		return nil, err
	}
	for _, ref := range history.References {
		if _, err := bind(ref.Path, ref.SHA256); err != nil {
			return nil, err
		}
	}
	native := NewRepresentationSuccessorVerifier(root, owner, locale)
	for _, event := range reopen.Units {
		p := resolution.Units[event.Snapshot.UnitID]
		edge, refs, err := native.VerifyHistorical(event.UnitID, p.CurrentUnitID)
		if err != nil {
			return nil, err
		}
		eventInput := p.OldInputSHA256
		if r := event.Replacement; r != nil {
			if r.OldUnitID != p.OldUnitID || r.CurrentUnitID != event.UnitID || r.SourcePath != p.SourcePath || r.SourceSHA256 != p.SourceSHA256 ||
				r.Package != p.Package || r.PackageSHA256 != p.PackageSHA256 || r.Route != p.Route || r.StableIndex != p.StableIndex ||
				r.OldInputSHA256 != p.OldInputSHA256 || r.CurrentInputSHA256 == r.OldInputSHA256 || !validSHA256(r.ReconciliationSHA256) {
				return nil, fmt.Errorf("historical Surface event mapping changed: %s", event.UnitID)
			}
			eventInput = r.CurrentInputSHA256
		} else if event.UnitID != p.OldUnitID {
			return nil, fmt.Errorf("historical Surface event lacks replacement: %s", event.UnitID)
		}
		if (edge == nil && eventInput != p.CurrentInputSHA256) ||
			(edge != nil && (edge.SourcePath != p.SourcePath || edge.SourceSHA256 != p.SourceSHA256 || edge.Package != p.Package || edge.PackageSHA256 != p.PackageSHA256 ||
				edge.Route != p.Route || edge.StableIndex != p.StableIndex || edge.OldInputSHA256 != eventInput || edge.CurrentInputSHA256 != p.CurrentInputSHA256)) {
			return nil, fmt.Errorf("historical Surface successor/input mismatch: %s", event.UnitID)
		}
		for _, ref := range refs {
			if _, err := bind(ref.Path, ref.SHA256); err != nil {
				return nil, err
			}
		}
	}
	return &frozen, nil
}

// A successor reopen copies its predecessor verbatim except for its explicit
// ID/context and per-Unit mapping. Today's resolver cannot redefine that event.
func verifyHistoricalReopenPredecessor(locale string, reopen *QualityCheckSurfaceReopen, data []byte) error {
	var prior QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(data, &prior); err != nil {
		return err
	}
	if prior.Locale != locale || prior.ReplacementContext != nil || prior.ReopenID == reopen.ReopenID || reopen.ReplacementContext.PredecessorReopen.Path != "data/quality-check-reopens/"+locale+"/"+prior.ReopenID+".json" || len(prior.Units) != len(reopen.Units) {
		return fmt.Errorf("historical replacement predecessor identity mismatch")
	}
	want := prior
	want.ReopenID, want.ReplacementContext = reopen.ReopenID, reopen.ReplacementContext
	want.Units = append([]QualityCheckSurfaceReopenUnit(nil), prior.Units...)
	changed := 0
	for i, u := range reopen.Units {
		want.Units[i].UnitID, want.Units[i].Replacement = u.UnitID, u.Replacement
		if u.Replacement != nil {
			changed++
		}
	}
	if changed == 0 || !reflect.DeepEqual(&want, reopen) {
		return fmt.Errorf("historical replacement event differs from frozen predecessor")
	}
	return nil
}

// HistoricalCatalog is the frozen old side. resolution.Units is old -> today,
// not old -> event time. Check the recorded event against its frozen source and
// saved formal input; any later edge must already have passed machine successor
// verification in the enclosing finalization reader. No mapping is guessed.
func verifyHistoricalSurfaceMapping(root, locale string, record RetranslationBatchUnit, reopen *QualityCheckSurfaceReopen, resolution *TranslationUnitReplacementResolution, currentSuccessor *TranslationUnitReplacement, bind func(string, string) ([]byte, error)) error {
	for _, u := range reopen.Units {
		if u.UnitID != record.UnitID {
			continue
		}
		p, ok := resolution.Units[u.Snapshot.UnitID]
		if !ok || p.OldUnitID != u.Snapshot.UnitID || p.SourcePath != record.SourcePath || p.SourceSHA256 != record.SourceSHA256 || u.Snapshot.SourcePath != record.SourcePath || u.Snapshot.SourceSHA256 != record.SourceSHA256 || record.UnitKind != UnitKindPage || u.Snapshot.UnitKind != UnitKindPage || u.Index != p.StableIndex {
			return fmt.Errorf("historical mapping source/descriptor mismatch: %s", u.UnitID)
		}
		e, err := readSnapshotUnitRepositoryEvidence(root, resolution.HistoricalCatalog, locale, u.Snapshot)
		if err != nil || e.record.InputSHA256 != p.OldInputSHA256 {
			return fmt.Errorf("historical mapping reviewed input mismatch: %s: %v", u.UnitID, err)
		}
		base := filepath.ToSlash(filepath.Join("data/retranslation-runs", locale, u.Snapshot.SelectedBatchID))
		for _, ref := range []GlossaryArchiveReference{
			{u.Snapshot.CandidatePath, u.Snapshot.CandidateSHA256},
			{u.Snapshot.ValidationPath, u.Snapshot.ValidationSHA256},
			{base + "/" + e.record.InputPath, p.OldInputSHA256},
			{base + "/manifest.json", ""}, {base + "/result.json", ""},
		} {
			if _, err := bind(ref.Path, ref.SHA256); err != nil {
				return err
			}
		}
		eventInput := p.OldInputSHA256
		if old := u.Replacement; old == nil {
			if u.UnitID != p.OldUnitID || record.InputSHA256 != eventInput {
				return fmt.Errorf("historical unchanged mapping changed: %s", u.UnitID)
			}
		} else {
			if old.OldUnitID != p.OldUnitID || old.CurrentUnitID != u.UnitID || old.OldUnitID == old.CurrentUnitID || old.SourcePath != p.SourcePath || old.SourceSHA256 != p.SourceSHA256 || old.OldInputSHA256 != p.OldInputSHA256 || old.CurrentInputSHA256 != record.InputSHA256 || old.OldInputSHA256 == old.CurrentInputSHA256 || old.Package != p.Package || old.StableIndex != p.StableIndex || old.Route != p.Route || !validSHA256(old.ReconciliationSHA256) {
				return fmt.Errorf("historical replacement mapping changed: %s", u.UnitID)
			}
			eventInput = old.CurrentInputSHA256
		}
		if p.CurrentUnitID != u.UnitID || p.CurrentInputSHA256 != eventInput {
			s := currentSuccessor
			if s == nil || s.OldUnitID != u.UnitID || s.CurrentUnitID != p.CurrentUnitID || s.OldInputSHA256 != eventInput || s.CurrentInputSHA256 != p.CurrentInputSHA256 || s.SourcePath != p.SourcePath || s.SourceSHA256 != p.SourceSHA256 || s.Package != p.Package || s.StableIndex != p.StableIndex || s.Route != p.Route || !validSHA256(s.ReconciliationSHA256) {
				return fmt.Errorf("historical mapping lacks verified current successor: %s", u.UnitID)
			}
		}
		return nil
	}
	return fmt.Errorf("historical mapping missing exact revision Unit: %s", record.UnitID)
}
