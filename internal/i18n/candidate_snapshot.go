package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const QualityCheckSnapshotSchemaVersion = 1

type QualityCheckSnapshotOptions struct {
	Locale             string
	SnapshotID         string
	ContentPackage     string
	SourcePredecessor  string
	FullRereview       bool
	PreviousSnapshotID string
}

type QualityCheckPageSectionIdentity struct {
	Article       string `json:"article"`
	SectionNumber int    `json:"section_number"`
	SourceTitle   string `json:"source_title"`
	Route         string `json:"route"`
}

type QualityCheckSnapshotUnit struct {
	RepresentationReconciliation *GlossaryArchiveReference        `json:"representation_reconciliation,omitempty"`
	Index                        int                              `json:"index"`
	UnitID                       string                           `json:"unit_id"`
	UnitKind                     UnitKind                         `json:"unit_kind"`
	SelectedBatchID              string                           `json:"selected_batch_id"`
	SourcePath                   string                           `json:"source_path"`
	SourceSHA256                 string                           `json:"source_sha256"`
	PageSection                  *QualityCheckPageSectionIdentity `json:"page_section,omitempty"`
	CandidatePath                string                           `json:"candidate_path"`
	CandidateSHA256              string                           `json:"candidate_sha256"`
	ValidationPath               string                           `json:"validation_path"`
	ValidationSHA256             string                           `json:"validation_sha256"`
	Attempt                      int                              `json:"attempt"`
}

type QualityCheckSnapshotManifest struct {
	SchemaVersion  int                        `json:"schema_version"`
	SnapshotID     string                     `json:"snapshot_id"`
	Locale         string                     `json:"locale"`
	GlossaryPath   string                     `json:"glossary_path"`
	GlossarySHA256 string                     `json:"glossary_sha256"`
	UnitCount      int                        `json:"unit_count"`
	PageCount      int                        `json:"page_count"`
	ExampleCount   int                        `json:"example_count"`
	Units          []QualityCheckSnapshotUnit `json:"units"`
	// A mechanical assessment may contain affected units, so it is not a
	// complete current authorization and supplies no new Reviewer judgment.
	CurrentReattestation          *CurrentTranslationAuthorization `json:"current_reattestation,omitempty"`
	CurrentRevision               *QualityCheckSnapshotRevision    `json:"current_revision,omitempty"`
	ContentPackage                *QualityCheckSnapshotPackage     `json:"content_package,omitempty"`
	ConsumedFreshSurfaceAuthority *GlossaryArchiveReference        `json:"consumed_fresh_surface_authority,omitempty"`
}

// PrepareQualityCheckCandidateSnapshot performs the same selection/currentness
// checks without creating a directory or any evidence. Existing IDs still fail.
func PrepareQualityCheckCandidateSnapshot(root string, catalog *Catalog, options QualityCheckSnapshotOptions) (*QualityCheckSnapshotManifest, error) {
	return prepareQualityCheckCandidateSnapshot(root, catalog, options)
}

// CreateQualityCheckCandidateSnapshot freezes the complete current locale
// workflow candidate set after automatic validation and before Quality Check.
// It writes only a manifest whose paths refer to existing repository files.
func CreateQualityCheckCandidateSnapshot(root string, catalog *Catalog, options QualityCheckSnapshotOptions) (*QualityCheckSnapshotManifest, string, error) {
	var checks []func() error
	manifest, err := prepareQualityCheckCandidateSnapshot(root, catalog, options, &checks)
	if err != nil {
		return nil, "", err
	}
	return writeQualityCheckCandidateSnapshot(root, options, manifest, checks...)
}

// prepareQualityCheckCandidateSnapshot runs the complete selector and machine
// gates without creating a Snapshot or any other artifact.
func prepareQualityCheckCandidateSnapshot(root string, catalog *Catalog, options QualityCheckSnapshotOptions, commitChecks ...*[]func() error) (*QualityCheckSnapshotManifest, error) {
	if catalog == nil {
		return nil, errors.New("quality-check snapshot catalog is required")
	}
	if err := ValidateLocaleName(options.Locale); err != nil {
		return nil, err
	}
	if err := validateSnapshotID(options.SnapshotID); err != nil {
		return nil, err
	}
	if err := requireMissingSnapshotDirectory(filepath.Join(root, "data/quality-check-snapshots", options.Locale, options.SnapshotID)); err != nil {
		return nil, err
	}
	catalog, packageBinding, err := snapshotPackageCatalog(catalog, options.ContentPackage)
	if err != nil {
		return nil, err
	}
	var historicalProof consumedFreshPrepared
	// The private Catalog and its proof belong to this invocation, including
	// CREATE's final checks after staging. Those checks can resolve historical
	// predecessors again and must still see the verified continuation.
	if options.Locale == consumedFreshLocale && packageBinding != nil && packageBinding.ID == consumedFreshPackage {
		scoped := *catalog
		scoped.CandidateSnapshotConsumedFresh = &historicalProof
		catalog = &scoped
	}
	if err := RequireCurrentGlossaryReview(root, options.Locale); err != nil {
		return nil, err
	}
	if options.FullRereview {
		if options.SourcePredecessor != "" || options.PreviousSnapshotID == "" {
			return nil, errors.New("full rereview Snapshot requires an explicit finalized Snapshot and excludes a source predecessor")
		}
		return prepareRereviewSnapshot(root, catalog, options, packageBinding, commitChecks...)
	}
	if options.SourcePredecessor != "" {
		if options.PreviousSnapshotID != "" {
			return nil, errors.New("explicit previous Snapshot cannot be combined with a source predecessor")
		}
		return prepareSourceSuccessorSnapshot(root, catalog, options, packageBinding, commitChecks...)
	}
	if options.PreviousSnapshotID != "" {
		return prepareExplicitSnapshotRevision(root, catalog, options, packageBinding, commitChecks...)
	}
	glossaryPath := filepath.ToSlash(filepath.Join("locales", options.Locale, "glossary.yaml"))
	glossaryData, err := readSnapshotReferencedFile(root, glossaryPath)
	if err != nil {
		return nil, fmt.Errorf("read snapshot glossary: %w", err)
	}
	glossary, err := LoadGlossary(root, options.Locale)
	if err != nil {
		return nil, err
	}
	latest, err := selectLatestRetranslationUnits(root, catalog, options.Locale)
	if err != nil {
		return nil, err
	}
	members, membershipCheck, err := snapshotMembershipCatalogs(root, catalog)
	if err != nil {
		return nil, err
	}
	// An exact finalized set already owns the immutable invocation and
	// consumed operations. Only unmatched selections need fresh admission.
	assessment, err := selectedSnapshotAssessment(root, catalog, options.Locale, latest, nil)
	if err != nil {
		return nil, err
	}
	var outputs map[string]protectedTranslation
	var membershipAssessments map[*Catalog]*currentTranslationAssessment
	var reattestation *CurrentTranslationAuthorization
	var consumed *consumedFreshPrepared
	var consumedRef *GlossaryArchiveReference
	var revision *QualityCheckSnapshotRevision
	var mixed []QualityCheckSnapshotUnit
	var checks []func() error
	if assessment != nil {
		reattestation = assessment.authorization
		checks = append(checks, func() error { return verifySnapshotAssessment(root, catalog, latest, assessment) })
	} else {
		revision, mixed, checks, err = selectedRepresentationMixedSnapshot(root, catalog, options.Locale, latest)
		if err != nil {
			return nil, err
		}
	}
	if revision == nil && reattestation == nil {
		consumed, consumedRef, err = prepareSnapshotConsumedFreshAuthority(root, catalog, options.Locale, latest)
		if err != nil {
			return nil, err
		}
		if catalog.CandidateSnapshotConsumedFresh != nil && consumed != nil {
			historicalProof = *consumed
		}
		outputs, checks, err = prepareSnapshotRevisionOutputsWithAuthority(root, catalog, options.Locale, glossary, latest, consumed, members)
		if err != nil {
			return nil, err
		}
		var assessmentCheck func() error
		membershipAssessments, assessmentCheck, err = snapshotMembershipAssessments(root, options.Locale, catalog, members, latest)
		if err != nil {
			return nil, err
		}
		if membershipCheck != nil {
			checks = append(checks, assessmentCheck)
		}
		reattestation, revision, mixed, err = selectedMixedSnapshot(root, catalog, options.Locale, latest, outputs)
		if err != nil {
			return nil, err
		}
	}
	if membershipCheck != nil {
		checks = append(checks, membershipCheck)
	}
	var compatibility *PreparedGlossaryCompatibility
	var acceptedNative map[string]*validatedRetranslationCandidate
	if reattestation == nil && revision == nil {
		compatibility = PrepareGlossaryCompatibility(root, options.Locale, catalog)
		var check func() error
		acceptedNative, check, err = prepareSnapshotAcceptedNativeCandidates(root, catalog, options.Locale, glossary, latest)
		if err != nil {
			return nil, err
		}
		if check != nil {
			checks = append(checks, check)
		}
	}
	manifest := &QualityCheckSnapshotManifest{
		SchemaVersion: QualityCheckSnapshotSchemaVersion,
		SnapshotID:    options.SnapshotID, Locale: options.Locale,
		GlossaryPath: glossaryPath, GlossarySHA256: sum(glossaryData),
		UnitCount: len(latest.ordered), PageCount: latest.pageCount, ExampleCount: latest.exampleCount,
		Units:                         make([]QualityCheckSnapshotUnit, 0, len(latest.ordered)),
		CurrentReattestation:          reattestation,
		CurrentRevision:               revision,
		ContentPackage:                packageBinding,
		ConsumedFreshSurfaceAuthority: consumedRef,
	}
	for i, unit := range latest.ordered {
		choice, ok := latest.selectedByID[unit.ID]
		if !ok {
			return nil, fmt.Errorf("%s: no current-source retranslation candidate", unit.ID)
		}
		if revision != nil && reattestation == nil {
			manifest.Units = append(manifest.Units, mixed[i])
			continue
		}
		if assessment == nil && choice.machine != nil {
			if _, err := validateSnapshotMembershipCandidate(root, catalog, options.Locale, glossary, unit, choice, nil, members, membershipAssessments, compatibility); err != nil {
				return nil, err
			}
			manifest.Units = append(manifest.Units, choice.machine.snapshot(i+1))
			continue
		}
		if reattestation != nil {
			if err := validateSelectedArchivedInput(unit, choice, glossary); err != nil {
				return nil, err
			}
			// The complete exact selected set has original A proof and today's
			// validation. Affected is eligible for independent QC, never A carry.
			if revision != nil {
				manifest.Units = append(manifest.Units, mixed[i])
			} else {
				manifest.Units = append(manifest.Units, reattestation.Units[i].Snapshot)
			}
			continue
		}
		evidence := acceptedNative[unit.ID]
		if evidence == nil {
			evidence, err = validateSnapshotMembershipCandidate(root, catalog, options.Locale, glossary, unit, choice, snapshotPreparedOutput([]map[string]protectedTranslation{outputs}, unit.ID), members, membershipAssessments, compatibility)
			if err != nil {
				return nil, err
			}
		}
		sourceData, err := readTranslationUnitSource(root, unit)
		if err != nil {
			return nil, fmt.Errorf("%s: source_path: %w", unit.ID, err)
		}
		if err := validateSnapshotSourceIdentity(catalog, unit, sourceData); err != nil {
			return nil, err
		}
		candidatePath := filepath.ToSlash(filepath.Join("data", "retranslation-runs", options.Locale, choice.batchID, evidence.candidatePath))
		validationPath := filepath.ToSlash(filepath.Join("data", "retranslation-runs", options.Locale, choice.batchID, evidence.validationPath))
		record := QualityCheckSnapshotUnit{
			Index: i + 1, UnitID: unit.ID, UnitKind: unit.Kind, SelectedBatchID: choice.batchID,
			SourcePath: unit.SourcePath, SourceSHA256: unit.SourceSHA256,
			CandidatePath: candidatePath, CandidateSHA256: sum(evidence.candidate),
			ValidationPath: validationPath, ValidationSHA256: sum(evidence.validationData), Attempt: evidence.attempt,
		}
		if unit.Kind == UnitKindPage && unit.Adapter == nil {
			page, err := catalog.Page(unit.ID)
			if err != nil {
				return nil, err
			}
			record.PageSection = &QualityCheckPageSectionIdentity{
				Article: page.Article, SectionNumber: page.SectionNumber,
				SourceTitle: page.SourceTitle, Route: page.Route,
			}
		}
		manifest.Units = append(manifest.Units, record)
	}
	checks, err = bindSnapshotPackageAndConsumedAuthority(root, catalog, manifest, consumed, checks)
	if err != nil {
		return nil, err
	}
	if revision != nil && reattestation == nil {
		checks = append(checks, func() error { return checkSnapshotReattestation(root, catalog, manifest, true) })
	}
	if len(checks) > 0 {
		guard, err := snapshotSelectionCheck(root, catalog, options.Locale, latest, manifest)
		if err != nil {
			return nil, err
		}
		checks = append(checks, guard)
		if len(commitChecks) > 0 {
			*commitChecks[0] = append(*commitChecks[0], checks...)
		} else {
			for _, check := range checks {
				if err := check(); err != nil {
					return nil, err
				}
			}
		}
	}
	return manifest, nil
}

func bindSnapshotPackageAndConsumedAuthority(root string, catalog *Catalog, manifest *QualityCheckSnapshotManifest, consumed *consumedFreshPrepared, checks []func() error) ([]func() error, error) {
	if manifest.ContentPackage != nil {
		check, err := snapshotPackageCommitCheck(root, manifest.Locale, catalog, manifest.ContentPackage)
		if err != nil {
			return nil, err
		}
		checks = append(checks, check)
	}
	if consumed != nil {
		if err := checkConsumedFreshSnapshotSelection(root, catalog, manifest, consumed.proof); err != nil {
			return nil, err
		}
		checks = append(checks, consumed.check)
		refs, err := verifyConsumedFreshSnapshotSuccessors(root, catalog, manifest, consumed.proof)
		if err != nil {
			return nil, err
		}
		if len(refs) > 0 {
			checks = append(checks, func() error { return checkFrozenRepresentationReferences(root, refs) })
		}
	}
	return checks, nil
}

func writeQualityCheckCandidateSnapshot(root string, options QualityCheckSnapshotOptions, manifest *QualityCheckSnapshotManifest, checks ...func() error) (*QualityCheckSnapshotManifest, string, error) {
	// Validate every existing ancestor before creating a staging directory.
	probe, err := compatibilityPath(root, "data/quality-check-snapshots/"+options.Locale+"/.inventory", true)
	if err != nil {
		return nil, "", err
	}
	base := filepath.Dir(probe)
	finalDir := filepath.Join(base, options.SnapshotID)
	if err := requireMissingSnapshotDirectory(finalDir); err != nil {
		return nil, "", err
	}
	staging, err := os.MkdirTemp(base, "."+options.SnapshotID+".staging-")
	if err != nil {
		return nil, "", fmt.Errorf("create quality-check snapshot staging directory: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(staging)
		}
	}()
	if err := writeTranslationJSON(filepath.Join(staging, "manifest.json"), manifest); err != nil {
		return nil, "", fmt.Errorf("write quality-check snapshot manifest: %w", err)
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return nil, "", err
		}
	}
	if err := requireMissingSnapshotDirectory(finalDir); err != nil {
		return nil, "", err
	}
	if err := renameGenerationDirNoReplace(staging, finalDir); err != nil {
		return nil, "", fmt.Errorf("commit quality-check snapshot: %w", err)
	}
	committed = true
	manifestPath, err := repositoryRelativePath(root, filepath.Join(finalDir, "manifest.json"))
	if err != nil {
		return nil, "", err
	}
	return manifest, manifestPath, nil
}

func validateSnapshotSourceIdentity(catalog *Catalog, unit *TranslationUnit, sourceData []byte) error {
	if unit.Kind == UnitKindExample || unit.Adapter != nil {
		if !bytes.Equal(sourceData, unit.Source) || sum(sourceData) != unit.SourceSHA256 {
			return fmt.Errorf("%s: source_path bytes do not match current Catalog source identity", unit.ID)
		}
		return nil
	}
	page, err := catalog.Page(unit.ID)
	if err != nil {
		return err
	}
	data := normalizeLF(sourceData)
	standaloneData := data
	if page.Article != "welcome.article" {
		standaloneData = projectStandaloneConditionalContent(data, "appengine")
	}
	standalone, _, err := splitArticle(standaloneData, page.Article)
	if err != nil {
		return fmt.Errorf("%s: split source article: %w", unit.ID, err)
	}
	var conditional [][]byte
	if page.Article == "welcome.article" {
		conditional, err = splitConditional(data)
		if err != nil {
			return fmt.Errorf("%s: split conditional source article: %w", unit.ID, err)
		}
	}
	published, err := projectPublishedSections(page.Article, data, standalone, conditional)
	if err != nil {
		return fmt.Errorf("%s: project source article: %w", unit.ID, err)
	}
	if page.SectionNumber < 1 || page.SectionNumber > len(published) ||
		!bytes.Equal(published[page.SectionNumber-1].Source, unit.Source) || sum(unit.Source) != unit.SourceSHA256 {
		return fmt.Errorf("%s: source_path section does not match current Catalog source identity", unit.ID)
	}
	return nil
}

func readTranslationUnitSource(root string, unit *TranslationUnit) ([]byte, error) {
	if unit.Adapter != nil {
		return append([]byte(nil), unit.Source...), nil
	}
	return readSnapshotReferencedFile(root, unit.SourcePath)
}

func validateSnapshotID(snapshotID string) error {
	if snapshotID == "" || strings.HasPrefix(snapshotID, ".") || filepath.Base(snapshotID) != snapshotID || snapshotID == "." || strings.ContainsAny(snapshotID, `/\\`) {
		return fmt.Errorf("invalid quality-check snapshot_id %q", snapshotID)
	}
	return nil
}

func readSnapshotReferencedFile(root, repositoryPath string) ([]byte, error) {
	return readCompatibilityFile(root, repositoryPath)
}

func requireMissingSnapshotDirectory(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("quality-check snapshot directory already exists: %s", filepath.ToSlash(path))
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect quality-check snapshot directory: %w", err)
	}
	return nil
}
