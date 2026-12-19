package i18n

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// RetranslationTermination records an explicit decision to abandon a whole
// branch. Finalization proves the alternative A coverage at issuance only.
type RetranslationTermination struct {
	SchemaVersion      int                        `json:"schema_version"`
	Locale             string                     `json:"locale"`
	BatchID            string                     `json:"batch_id"`
	SnapshotID         string                     `json:"snapshot_id"`
	ContentPackage     string                     `json:"content_package"`
	FinalizationSHA256 string                     `json:"finalization_sha256"`
	InventorySHA256    string                     `json:"inventory_sha256"`
	UnitCount          int                        `json:"unit_count"`
	SurfaceWithdrawal  *surfaceRevisionWithdrawal `json:"surface_withdrawal,omitempty"`
}

func retranslationTerminationPath(locale, batchID string) string {
	return "data/retranslation-terminations/" + locale + "/" + batchID + ".json"
}

func retranslationBranchPath(locale, batchID string) string {
	return "data/retranslation-runs/" + locale + "/" + batchID
}

func readRetranslationTermination(root, locale, batchID string) (*RetranslationTermination, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	if err := validateBatchID(batchID); err != nil {
		return nil, err
	}
	data, err := readCompatibilityFile(root, retranslationTerminationPath(locale, batchID))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var record RetranslationTermination
	if err := contentidentity.StrictJSON(data, &record); err != nil {
		return nil, fmt.Errorf("invalid retranslation termination for %s: %w", batchID, err)
	}
	if record.SchemaVersion != 1 || record.Locale != locale || record.BatchID != batchID ||
		validateSnapshotID(record.SnapshotID) != nil || !validSHA256(record.FinalizationSHA256) ||
		!validSHA256(record.InventorySHA256) || record.UnitCount < 1 || record.ContentPackage == "" {
		return nil, fmt.Errorf("invalid retranslation termination identity for %s", batchID)
	}
	packageID, err := retranslationTerminationPackage(root, locale, record.SnapshotID, record.FinalizationSHA256)
	if err != nil || (packageID != record.ContentPackage && (packageID != "" || record.SurfaceWithdrawal != nil)) {
		return nil, fmt.Errorf("retranslation termination finalization mismatch for %s: %v", batchID, err)
	}
	dir := filepath.Join(root, filepath.FromSlash(retranslationBranchPath(locale, batchID)))
	manifest, err := readRetranslationManifestIdentity(dir, locale, batchID)
	if err != nil || manifest.UnitCount != record.UnitCount {
		return nil, fmt.Errorf("retranslation termination manifest mismatch for %s: %v", batchID, err)
	}
	inventory, err := retranslationBranchInventory(root, locale, batchID)
	if err != nil || inventory != record.InventorySHA256 {
		return nil, fmt.Errorf("retranslation termination inventory mismatch for %s: %v", batchID, err)
	}
	if record.SurfaceWithdrawal != nil {
		if err := verifySurfaceWithdrawalTermination(root, &record, manifest); err != nil {
			return nil, err
		}
	} else {
		for _, row := range manifest.Units {
			if row.RevisionFeedbackSource == "surface_review" {
				return nil, fmt.Errorf("Surface branch termination requires an exact withdrawal authority")
			}
		}
	}
	return &record, nil
}

func requireActiveRetranslationBranch(root, locale, batchID string) error {
	record, err := readRetranslationTermination(root, locale, batchID)
	if err != nil {
		return err
	}
	if record != nil {
		return fmt.Errorf("retranslation batch %s is terminated", batchID)
	}
	return nil
}

// Inspect or record one complete, unselected ordinary QC revision branch.
// Recording is serial with formal batch publication and never edits the batch.
func TerminateRetranslationBranch(root string, c *Catalog, locale, batchID, snapshotID string, record bool) (*RetranslationTermination, bool, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, false, err
	}
	if err := validateBatchID(batchID); err != nil {
		return nil, false, err
	}
	if err := validateSnapshotID(snapshotID); err != nil {
		return nil, false, err
	}
	unlock, err := lockRetranslationBatchNamespace(root)
	if err != nil {
		return nil, false, err
	}
	defer unlock()
	existing, err := readRetranslationTermination(root, locale, batchID)
	if err != nil {
		return nil, false, err
	}
	dir := filepath.Join(root, filepath.FromSlash(retranslationBranchPath(locale, batchID)))
	manifest, err := readRetranslationProcessManifest(dir, locale, batchID)
	if err != nil {
		return nil, false, err
	}
	packageID, _, _, scopeUnits, err := translationAuthorizationScope(c)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		if existing.SnapshotID != snapshotID || existing.ContentPackage != packageID {
			return nil, false, fmt.Errorf("branch termination already exists with different identity")
		}
		return existing, false, nil
	}
	inventory, err := retranslationBranchInventory(root, locale, batchID)
	if err != nil {
		return nil, false, err
	}
	proof, err := ReadHistoricalTranslationIntegrity(root, c, locale, snapshotID)
	if err != nil {
		return nil, false, err
	}
	if err := verifyRetranslationTermination(root, c, manifest, proof); err != nil {
		return nil, false, err
	}
	finalPath := filepath.ToSlash(qualityCheckFinalizationPath("", locale, snapshotID))
	final, err := successorReference(root, finalPath)
	if err != nil || !hasTerminationReference(proof, final) {
		return nil, false, fmt.Errorf("termination finalization changed: %v", err)
	}
	boundPackage, err := retranslationTerminationPackage(root, locale, snapshotID, final.SHA256)
	if err != nil || (boundPackage != "" && boundPackage != packageID) {
		return nil, false, fmt.Errorf("termination requires the explicitly selected finalization package: %v", err)
	}
	if boundPackage == "" {
		if len(scopeUnits) != len(proof.Finalization.Units) {
			return nil, false, fmt.Errorf("termination requires complete finalization scope")
		}
		for i, unit := range scopeUnits {
			accepted := proof.Finalization.Units[i].Snapshot
			if accepted.UnitKind != unit.Kind || accepted.SourcePath != unit.SourcePath || accepted.SourceSHA256 != unit.SourceSHA256 {
				return nil, false, fmt.Errorf("termination requires exact finalization scope for %s", unit.ID)
			}
		}
	}
	fresh, err := retranslationBranchInventory(root, locale, batchID)
	if err != nil || fresh != inventory {
		return nil, false, fmt.Errorf("branch changed during termination: %v", err)
	}
	termination := &RetranslationTermination{
		SchemaVersion: 1, Locale: locale, BatchID: batchID, SnapshotID: snapshotID,
		ContentPackage: packageID, FinalizationSHA256: final.SHA256, InventorySHA256: inventory, UnitCount: manifest.UnitCount,
	}
	if !record {
		return termination, false, nil
	}
	path, err := compatibilityPath(root, retranslationTerminationPath(locale, batchID), true)
	if err != nil {
		return nil, false, err
	}
	if err := writeNewGenerationFile(path, append(mustJSON(termination), '\n')); err != nil {
		return nil, false, fmt.Errorf("termination publication failed; inspect termination before rerunning: %w", err)
	}
	return termination, true, nil
}

func retranslationTerminationPackage(root, locale, snapshot, finalSHA string) (string, error) {
	path := filepath.ToSlash(qualityCheckFinalizationPath("", locale, snapshot))
	data, err := readCompatibilityReference(root, GlossaryArchiveReference{path, finalSHA})
	if err != nil {
		return "", err
	}
	var f QualityCheckFinalization
	if err := contentidentity.StrictJSON(data, &f); err != nil || f.Locale != locale || f.SnapshotID != snapshot ||
		f.SchemaVersion != QualityCheckFinalizationSchemaVersion || f.EvidenceType != QualityCheckFinalizationEvidenceType {
		return "", fmt.Errorf("invalid termination anchor: %v", err)
	}
	path = filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, snapshot))
	if f.SnapshotManifestPath != path {
		return "", fmt.Errorf("invalid termination Snapshot path")
	}
	data, err = readCompatibilityReference(root, GlossaryArchiveReference{path, f.SnapshotManifestSHA256})
	if err != nil {
		return "", err
	}
	var s QualityCheckSnapshotManifest
	if err := contentidentity.StrictJSON(data, &s); err != nil {
		return "", err
	}
	if s.ContentPackage != nil {
		return s.ContentPackage.ID, nil
	}
	return "", nil // Legacy Snapshots use complete ordered source identity.
}

func hasTerminationReference(proof *HistoricalFinalizationIntegrity, ref GlossaryArchiveReference) bool {
	for _, bound := range proof.References {
		if bound == ref {
			return true
		}
	}
	return false
}

func finalizedRevisionLineage(root string, proof *HistoricalFinalizationIntegrity, machine ...bool) (map[string]*QualityCheckSnapshotManifest, error) {
	locale := proof.Finalization.Locale
	refs := map[string]string{}
	for _, ref := range proof.References {
		refs[ref.Path] = ref.SHA256
	}
	readBound := func(path string) ([]byte, error) {
		return readCompatibilityReference(root, GlossaryArchiveReference{path, refs[path]})
	}
	lineage := map[string]*QualityCheckSnapshotManifest{}
	includeMachine := len(machine) > 0 && machine[0]
	visiting := map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if id == "" {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("finalized revision lineage cycle")
		}
		if lineage[id] != nil {
			return nil
		}
		visiting[id] = true
		defer delete(visiting, id)
		path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", locale, id))
		data, err := readBound(path)
		if err != nil {
			return err
		}
		var snapshot *QualityCheckSnapshotManifest
		if includeMachine {
			snapshot, err = parseQualityCheckSnapshotManifest(locale, id, data)
			if err == nil {
				err = checkSnapshotPackageBinding(root, nil, snapshot, false)
			}
		} else {
			snapshot, _, err = decodeQualityCheckSnapshot(root, locale, id, data, false, nil, nil)
		}
		if err != nil {
			return err
		}
		lineage[id] = snapshot
		// Language carry stops at full rereview. Its already sealed machine
		// baseline remains relevant when classifying consumed export branches.
		// Read the exact bound manifests, without re-executing old eligibility.
		if includeMachine && snapshot.CurrentReattestation != nil && snapshot.CurrentRevision != nil {
			f := snapshot.CurrentReattestation.Historical.Finalization
			if f.Locale != locale || refs[f.SnapshotManifestPath] != f.SnapshotManifestSHA256 || !validSHA256(f.SnapshotManifestSHA256) {
				return fmt.Errorf("finalized machine lineage baseline identity mismatch")
			}
			if err := visit(f.SnapshotID); err != nil {
				return err
			}
		}
		path = filepath.ToSlash(qualityCheckResultsPath("", locale, id))
		if _, ok := refs[path]; !ok {
			path = filepath.ToSlash(qualityCheckFinalizationPath("", locale, id))
			if _, err := readBound(path); err != nil {
				return err
			}
			previous, err := finalizedCarryPredecessor(root, locale, id)
			if err != nil {
				return err
			}
			return visit(previous)
		}
		data, err = readBound(path)
		if err != nil {
			return err
		}
		var results QualityCheckResults
		if err := contentidentity.StrictJSON(data, &results); err != nil {
			return err
		}
		return visit(results.PreviousSnapshotID)
	}
	if err := visit(proof.Finalization.SnapshotID); err != nil {
		return nil, err
	}
	return lineage, nil
}

func verifyRetranslationTermination(root string, c *Catalog, manifest *RetranslationBatchManifest, proof *HistoricalFinalizationIntegrity) error {
	base := retranslationBranchPath(manifest.Locale, manifest.BatchID)
	data, err := readCompatibilityFile(root, base+"/manifest.json")
	if err != nil {
		return err
	}
	var strict RetranslationBatchManifest
	if err := contentidentity.StrictJSON(data, &strict); err != nil || !reflect.DeepEqual(&strict, manifest) {
		return fmt.Errorf("termination requires exact ordinary revision wire provenance: %v", err)
	}
	lineage, err := finalizedRevisionLineage(root, proof)
	if err != nil {
		return err
	}
	for _, snapshot := range lineage {
		for _, unit := range snapshot.Units {
			if unit.SelectedBatchID == manifest.BatchID {
				return fmt.Errorf("termination cannot abandon a selected branch: %s", manifest.BatchID)
			}
		}
	}
	if manifest.TransportRecovery != nil {
		return fmt.Errorf("termination requires an ordinary QC revision branch")
	}
	if err := requireUnfinalizedRetranslationBranch(root, manifest.Locale, manifest.BatchID); err != nil {
		return err
	}
	judgments := map[string]*QualityCheckResults{}
	bridges := map[GlossaryArchiveReference]bool{}
	seen := map[string]bool{}
	for _, branch := range manifest.Units {
		if seen[branch.UnitID] {
			return fmt.Errorf("duplicate branch Unit %s", branch.UnitID)
		}
		seen[branch.UnitID] = true
		old := lineage[branch.PreviousSnapshotID]
		if old == nil || old.SnapshotID == proof.Finalization.SnapshotID {
			return fmt.Errorf("termination requires strict finalized predecessor ancestry for %s", branch.UnitID)
		}
		results := judgments[old.SnapshotID]
		if results == nil {
			results, err = readOriginalQualityCheckResults(root, manifest.Locale, old)
			if err != nil || results == nil || results.Rubric != TranslationQualityRubric {
				return fmt.Errorf("missing original Quality Check feedback for termination: %v", err)
			}
			judgments[old.SnapshotID] = results
		}
		if ref := branch.RepresentationBridge; ref != nil {
			if !bridges[*ref] {
				if err := verifyFrozenQCBridgeExport(root, c, manifest, old, results, *ref); err != nil {
					return err
				}
				bridges[*ref] = true
			}
		} else if err := verifyOrdinaryTerminationExport(root, c, manifest.Locale, branch, old, results); err != nil {
			return err
		}
		// A replacement representation can preserve the exact source while
		// having a new Unit ID. This proves coverage, not candidate equivalence.
		exact, representationMatches := false, 0
		for _, accepted := range proof.Finalization.Units {
			u := accepted.Snapshot
			if u.UnitKind == branch.UnitKind && u.SourcePath == branch.SourcePath && u.SourceSHA256 == branch.SourceSHA256 {
				exact = exact || u.UnitID == branch.UnitID
				if validSHA256(u.UnitID) {
					representationMatches++
				}
			}
		}
		if !exact && (!validSHA256(branch.UnitID) || representationMatches != 1) {
			return fmt.Errorf("termination requires unique finalized A coverage for %s", branch.UnitID)
		}
		if _, err := readCompatibilityReference(root, GlossaryArchiveReference{base + "/" + branch.InputPath, branch.InputSHA256}); err != nil {
			return err
		}
	}
	return verifyRetranslationTerminationState(root, manifest)
}

// A parallel finalized Snapshot may share the same QC predecessor. Its
// selected branch remains ineligible for abandonment regardless of anchor.
func requireUnfinalizedRetranslationBranch(root, locale, batchID string) error {
	base := "data/quality-check-snapshots/" + locale
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(base)))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := base + "/" + entry.Name() + "/finalization.json"
		data, err := readCompatibilityFile(root, path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		var f QualityCheckFinalization
		if err := contentidentity.StrictJSON(data, &f); err != nil {
			return fmt.Errorf("inspect branch selections in %s: %w", path, err)
		}
		for _, unit := range f.Units {
			if unit.Snapshot.SelectedBatchID == batchID {
				return fmt.Errorf("termination cannot abandon a branch selected by %s", path)
			}
		}
	}
	return nil
}

func verifyOrdinaryTerminationExport(root string, c *Catalog, locale string, record RetranslationBatchUnit, snapshot *QualityCheckSnapshotManifest, results *QualityCheckResults) error {
	for _, result := range results.Results {
		if result.UnitID != record.UnitID {
			continue
		}
		old := snapshot.Units[result.Index-1]
		var evidence *snapshotUnitRepositoryEvidence
		var err error
		if old.RepresentationReconciliation == nil {
			evidence, err = readOrdinarySnapshotUnitRepositoryEvidence(root, locale, old)
		} else {
			evidence, err = readSnapshotUnitRepositoryEvidence(root, c, locale, old)
		}
		if err != nil {
			return err
		}
		unit := &TranslationUnit{ID: old.UnitID, Kind: old.UnitKind, SourcePath: old.SourcePath, SourceSHA256: old.SourceSHA256}
		if matchesOrdinaryQCExportProvenance(record, unit, snapshot.SnapshotID, result, evidence.record) {
			input := retranslationBranchPath(locale, old.SelectedBatchID) + "/" + evidence.record.InputPath
			_, err := readCompatibilityReference(root, GlossaryArchiveReference{input, evidence.record.InputSHA256})
			return err
		}
	}
	return fmt.Errorf("termination requires exact original QC export provenance for %s", record.UnitID)
}

func retranslationBranchInventory(root, locale, batchID string) (string, error) {
	base := retranslationBranchPath(locale, batchID)
	dir := filepath.Join(root, filepath.FromSlash(base))
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == dir {
			if !entry.IsDir() {
				return fmt.Errorf("unsafe retranslation branch directory")
			}
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(entry.Name(), ".") || entry.Name() == "import.pending" {
			return fmt.Errorf("unknown or pending batch state: %s", rel)
		}
		identity := "directory"
		if !entry.IsDir() {
			b, err := readCompatibilityFile(root, base+"/"+rel)
			if err != nil {
				return err
			}
			identity = sum(b)
		}
		fmt.Fprintf(h, "%s\x00%s\n", rel, identity)
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

func verifyRetranslationTerminationState(root string, manifest *RetranslationBatchManifest) error {
	base := retranslationBranchPath(manifest.Locale, manifest.BatchID)
	dir := filepath.Join(root, filepath.FromSlash(base))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	resultData, err := readCompatibilityFile(root, base+"/result.json")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		switch entry.Name() {
		case "manifest.json", "inputs":
			continue
		case "result.json", "raw-responses", "candidates", "validation", "generation-imports", "retries", "revalidation-history":
			if resultData != nil {
				continue
			}
		}
		return fmt.Errorf("termination requires export-only or fully processed state: %s", entry.Name())
	}
	if resultData == nil {
		inputs, err := os.ReadDir(filepath.Join(dir, "inputs"))
		if err != nil || len(inputs) != manifest.UnitCount {
			return fmt.Errorf("export-only input inventory mismatch: %v", err)
		}
		return nil
	}
	var result RetranslationProcessResult
	if err := contentidentity.StrictJSON(resultData, &result); err != nil {
		return err
	}
	if result.SchemaVersion != retranslationProcessSchemaVersion || result.Locale != manifest.Locale ||
		result.BatchID != manifest.BatchID || result.UnitCount != manifest.UnitCount ||
		len(result.Units) != manifest.UnitCount || result.NoPendingBatches {
		return fmt.Errorf("termination requires complete process result")
	}
	importNames := map[string]bool{"initial-manifest.json": true}
	var imported *GenerationResultBundleManifest
	receipt, err := readCompatibilityFile(root, base+"/generation-imports/initial-manifest.json")
	if err == nil {
		imported = new(GenerationResultBundleManifest)
		if err := contentidentity.StrictJSON(receipt, imported); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	for i, unit := range manifest.Units {
		item := result.Units[i]
		name := filepath.Base(unit.InputPath)
		ext := filepath.Ext(name)
		flat := strings.TrimSuffix(name, ext)
		if item.UnitID != unit.UnitID || item.UnitKind != unit.UnitKind || item.ValidationPath != "validation/"+flat+".json" {
			return fmt.Errorf("termination process result identity mismatch for %s", unit.UnitID)
		}
		v, err := readPromotionValidation(dir, manifest.BatchID, manifest.Locale, unit, item)
		if err != nil {
			return err
		}
		attempt, err := retryValidationAttemptForExtension(v.RawResponsePath, flat, ext)
		if err != nil || v.Attempt != attempt || v.Error != item.Error {
			return fmt.Errorf("termination process validation identity mismatch for %s", unit.UnitID)
		}
		if _, err := readCompatibilityFile(root, base+"/"+v.RawResponsePath); err != nil {
			return err
		}
		if imported != nil {
			initialPath := "raw-responses/" + name
			raw, err := readCompatibilityFile(root, base+"/"+initialPath)
			if err != nil {
				return err
			}
			if err := verifyNativeAcceptedImport(manifest, unit, RetranslationValidation{Attempt: 1, RawResponsePath: initialPath}, raw, *imported); err != nil {
				return err
			}
		}
		retryDir := filepath.Join(dir, "retries", flat)
		if _, err := os.Lstat(retryDir); err == nil || attempt > 1 {
			if err := validateRetryAttemptSequenceForExtension(retryDir, attempt, attempt, ext); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		for n := 2; n <= attempt; n++ {
			importNames[fmt.Sprintf("%s-attempt-%03d-manifest.json", flat, n)] = true
		}
		switch v.Status {
		case "passed", "validation_failed":
			if v.CandidatePath != "candidates/"+name {
				return fmt.Errorf("termination candidate path mismatch for %s", unit.UnitID)
			}
			candidate, err := readCompatibilityFile(root, base+"/"+v.CandidatePath)
			if err != nil || (v.Status == "passed" && sum(candidate) != v.CandidateSHA256) {
				return fmt.Errorf("termination candidate identity mismatch for %s: %v", unit.UnitID, err)
			}
		case "restore_failed":
			if v.CandidatePath != "" {
				return fmt.Errorf("restore failure has candidate for %s", unit.UnitID)
			}
		default:
			return fmt.Errorf("unknown termination process status for %s", unit.UnitID)
		}
	}
	imports, err := os.ReadDir(filepath.Join(dir, "generation-imports"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range imports {
		if !entry.Type().IsRegular() || !importNames[entry.Name()] {
			return fmt.Errorf("unknown or pending import evidence: %s", entry.Name())
		}
	}
	recounted := result
	recountRetranslationResult(&recounted)
	if !reflect.DeepEqual(result, recounted) {
		return fmt.Errorf("termination process result counts mismatch")
	}
	return nil
}
