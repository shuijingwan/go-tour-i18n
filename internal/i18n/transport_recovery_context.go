package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

var transportRecoveryImplementationPaths = []string{
	"internal/i18n/transport_recovery_origins.go",
	"internal/i18n/transport_recovery_response.go", "internal/i18n/transport_recovery_integrity.go",
	"internal/i18n/transport_recovery_language.go",
	"internal/i18n/retranslation_export_lock.go",
	"internal/i18n/transport_recovery_drift.go",
	"internal/i18n/transport_recovery_schema.go", "internal/i18n/transport_recovery_construction.go", "internal/i18n/transport_recovery_preflight.go", "internal/i18n/transport_recovery_record.go", "internal/i18n/transport_recovery_child.go", "internal/i18n/transport_recovery_export.go", "internal/i18n/transport_recovery_execution.go", "internal/i18n/transport_recovery_context.go", "internal/i18n/transport_recovery_inventory.go", "internal/sitecontent/transport_recovery_codec.go",
}

func currentRecoveryInvocationAuthority(root string, c *Catalog, m *RetranslationBatchManifest) (*InstalledDerivedTransportRecovery, map[string][]byte, error) {
	if err := ensureNoGenerationImportPending(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)); err != nil {
		return nil, nil, err
	}
	if m.TransportRecovery == nil {
		return nil, nil, fmt.Errorf("recovery manifest authority missing")
	}
	a, members, err := readRecoveryExactAuthority(root, *m.TransportRecovery)
	if err != nil {
		return nil, nil, err
	}
	if err = validateRecoveryChildManifest(a, m); err != nil {
		return nil, nil, err
	}
	if err = recoveryRequireAbsent(root, recoveryRecordPending(a)); err != nil {
		return nil, nil, err
	}
	if err = recoveryRequireAbsent(root, transportRecoveryDirectory(a.Locale, a.Identity)+"/.export.pending"); err != nil {
		return nil, nil, err
	}
	if err = recoveryRequireAbsent(root, recoveryRootDirectory(a.Locale)+"/supersessions/"+a.Identity+".json"); err != nil {
		return nil, nil, fmt.Errorf("recovery authority superseded")
	}
	// After this complete child passed, later independent QC/Surface revisions
	// may replace some latest selections. Reading its still-current full decoder
	// does not renew export rights or grant candidate eligibility; each consumer
	// retains its own exact Snapshot/latest/active-validation gates.
	var recordedSelections []RecoveryDependency
	for _, r := range a.CurrentEpoch {
		if r.Role == "latest-selection" {
			recordedSelections = append(recordedSelections, r)
		}
	}
	fresh, _, err := prepareTransportRecovery(root, c, TransportRecoveryOptions{Locale: a.Locale, ContentPackage: a.ContentPackage.ID, PredecessorBatch: a.Predecessor.BatchID, Supersedes: a.Supersedes, decoderContext: recoveryChildAllPassed(root, m), contextEpoch: recordedSelections}, m.BatchID)
	if err != nil || fresh == nil || fresh.Identity != a.Identity {
		return nil, nil, fmt.Errorf("recovery invocation construction/authority epoch stale: %v", err)
	}
	return a, members, nil
}

// A stack-owned evaluation is shared only by consumers of the same exact
// invocation. It never escapes into a Catalog, global cache or persisted state.
// Independent operations (including publication CAS) construct their own facts.
type recoveryInvocationEvaluation struct {
	root      string
	catalog   *Catalog
	manifest  []byte
	authority *InstalledDerivedTransportRecovery
	members   map[string][]byte
	selection string
}

func recoveryInvocationSelection(root string, c *Catalog, locale string) (string, error) {
	latest, err := selectLatestRetranslationUnits(root, c, locale)
	if err != nil {
		return "", err
	}
	return recoverySelectionIdentity(latest), nil
}

func prepareRecoveryInvocationEvaluation(root string, c *Catalog, m *RetranslationBatchManifest) (*recoveryInvocationEvaluation, error) {
	selection, err := recoveryInvocationSelection(root, c, m.Locale)
	if err != nil {
		return nil, err
	}
	a, members, err := currentRecoveryInvocationAuthority(root, c, m)
	if err != nil {
		return nil, err
	}
	return &recoveryInvocationEvaluation{filepath.Clean(root), c, mustJSON(m), a, members, selection}, nil
}

func (e *recoveryInvocationEvaluation) check(root string, c *Catalog, m *RetranslationBatchManifest) error {
	if filepath.Clean(root) != e.root || c != e.catalog || !bytes.Equal(mustJSON(m), e.manifest) {
		return fmt.Errorf("recovery evaluation invocation scope mismatch")
	}
	manifest, err := readCompatibilityFile(root, "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/manifest.json")
	if err != nil || !bytes.Equal(manifest, e.manifest) {
		return fmt.Errorf("recovery evaluation manifest changed")
	}
	return recheckRecoveryInvocationAuthority(root, c, m, e.authority, e.selection)
}

// Reuse is limited to selector/construction consumers within one output
// evaluation. Disk facts are never memoized: immutable authority/member bytes,
// the complete current epoch, historical evidence and selection inventory are
// read again before returning. Publication CAS still does its own fresh build.
func recheckRecoveryInvocationAuthority(root string, c *Catalog, m *RetranslationBatchManifest, a *InstalledDerivedTransportRecovery, selection string) error {
	fresh, _, err := readRecoveryExactAuthority(root, *m.TransportRecovery)
	if err != nil || fresh.Identity != a.Identity {
		return fmt.Errorf("recovery invocation authority changed: %v", err)
	}
	if err := validateRecoveryChildManifest(fresh, m); err != nil {
		return err
	}
	if err := ensureNoGenerationImportPending(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)); err != nil {
		return err
	}
	for _, path := range []string{recoveryRecordPending(a), transportRecoveryDirectory(a.Locale, a.Identity) + "/.export.pending", recoveryRootDirectory(a.Locale) + "/supersessions/" + a.Identity + ".json"} {
		if err := recoveryRequireAbsent(root, path); err != nil {
			return err
		}
	}
	var refs []RecoveryFileReference
	for _, dep := range a.CurrentEpoch {
		refs = append(refs, dep.Ref)
	}
	for _, unit := range a.ContentPackage.Units {
		refs = append(refs, unit.Source)
	}
	if err := verifyRecoveryByteReferences(root, refs); err != nil {
		return err
	}
	if err := verifyRecoveryHistoricalBytes(root, a); err != nil {
		return err
	}
	latest, err := selectLatestRetranslationUnits(root, c, m.Locale)
	if err != nil {
		return err
	}
	if recoverySelectionIdentity(latest) != selection {
		return fmt.Errorf("recovery selection changed during output evaluation")
	}
	return nil
}

// Reconstruct the immutable predecessor assessment directly under the
// importer's own pending marker. This is not a pending-export override.
func checkRecoveryInstallCAS(root string, c *Catalog, m *RetranslationBatchManifest) error {
	if m.TransportRecovery == nil {
		return fmt.Errorf("recovery import authority missing")
	}
	a, _, err := readRecoveryExactAuthority(root, *m.TransportRecovery)
	if err != nil {
		return err
	}
	if err = recoveryRequireAbsent(root, recoveryRecordPending(a)); err != nil {
		return err
	}
	if err = recoveryRequireAbsent(root, recoveryRootDirectory(a.Locale)+"/supersessions/"+a.Identity+".json"); err != nil {
		return err
	}
	if err = recoveryRequireAbsent(root, transportRecoveryDirectory(a.Locale, a.Identity)+"/.export.pending"); err != nil {
		return err
	}
	fresh, _, err := prepareTransportRecovery(root, c, TransportRecoveryOptions{Locale: a.Locale, ContentPackage: a.ContentPackage.ID, PredecessorBatch: a.Predecessor.BatchID, Supersedes: a.Supersedes}, m.BatchID)
	if err != nil || fresh == nil || fresh.Identity != a.Identity {
		return fmt.Errorf("recovery import publication CAS changed: %v", err)
	}
	return nil
}

func derivedRecoverySelection(root string, c *Catalog, m *RetranslationBatchManifest) (*ApprovedIntervalSelection, error) {
	a, _, err := currentRecoveryInvocationAuthority(root, c, m)
	if err != nil {
		return nil, err
	}
	return derivedRecoverySelectionFromAuthority(root, c, m, a)
}

// The caller owns one fresh, exact invocation authority evaluation. Both the
// selector and construction assembly consume that same typed authority.
func derivedRecoverySelectionFromAuthority(root string, c *Catalog, m *RetranslationBatchManifest, a *InstalledDerivedTransportRecovery) (*ApprovedIntervalSelection, error) {
	ab, err := readCompatibilityFile(root, a.Predecessor.Archive.Path)
	if err != nil {
		return nil, err
	}
	_, files, err := readGenerationBundle(ab)
	if err != nil {
		return nil, err
	}
	var prior ApprovedIntervalSelection
	if err = contentidentity.StrictJSON(files[approvedIntervalSelectionMember], &prior); err != nil {
		return nil, err
	}
	prior.BatchID = m.BatchID
	b := mustJSON(prior)
	return parseApprovedIntervalSelectionBytes(root, b, c, m)
}

func recoveryGenerationImportCatalog(root string, c *Catalog, bundle []byte) (*Catalog, error) {
	gm, files, err := readGenerationBundle(bundle)
	if err != nil {
		return nil, err
	}
	var m RetranslationBatchManifest
	if err = contentidentity.StrictJSON(files["formal/manifest.json"], &m); err != nil {
		return nil, err
	}
	if m.TransportRecovery == nil {
		return nil, fmt.Errorf("execution import requires recovery manifest")
	}
	a, _, err := readRecoveryExactAuthority(root, *m.TransportRecovery)
	if err != nil {
		return nil, err
	}
	if gm.BatchID != m.BatchID || gm.Locale != m.Locale {
		return nil, fmt.Errorf("recovery imported manifest identity mismatch")
	}
	if err = validateRecoveryChildManifest(a, &m); err != nil {
		return nil, err
	}
	return recoveryPackageCatalog(c, a.ContentPackage.ID)
}

func recoveryGenerationInputs(root string, c *Catalog, m *RetranslationBatchManifest, inputs []generationBundleInput) ([]generationBundleInput, error) {
	a, members, err := currentRecoveryInvocationAuthority(root, c, m)
	if err != nil {
		return nil, err
	}
	return recoveryGenerationInputsFromAuthority(root, c, m, inputs, a, members)
}

func recoveryGenerationInputsFromAuthority(root string, c *Catalog, m *RetranslationBatchManifest, inputs []generationBundleInput, a *InstalledDerivedTransportRecovery, members map[string][]byte) ([]generationBundleInput, error) {
	var err error
	var recipe DerivedTransportConstruction
	var recipeV2 *DerivedTransportConstructionV2
	if a.Schema == transportRecoverySchemaV2 {
		recipeV2, err = decodeDerivedConstructionV2(c, members[a.Construction.Path])
		if err != nil {
			return nil, err
		}
		recipe.SemanticContext = recipeV2.SemanticContext
	} else {
		if err = contentidentity.StrictJSON(members[a.Construction.Path], &recipe); err != nil {
			return nil, err
		}
	}
	// The authority owns the complete original semantic context. Child batch
	// locators are independently frozen in the manifest and approved proof.
	files := map[string][]byte{}
	for _, in := range inputs {
		files[in.path] = in.data
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	for _, r := range m.Units {
		b, err := readCompatibilityFile(root, base+r.InputPath)
		if err != nil {
			return nil, err
		}
		files["formal/"+r.InputPath] = b
		p, err := recoveryProofFromFiles(files, r.UnitID)
		if err != nil {
			return nil, err
		}
		if p != nil {
			for _, ref := range p.Dependencies {
				b, err := readCompatibilityReference(root, ref)
				if err != nil {
					return nil, err
				}
				files["dependencies/"+ref.SHA256] = b
			}
		}
	}
	constructed, _, err := deriveRecoveryConstruction(root, c, m, files, recipe.SemanticContext, false)
	if err != nil {
		return nil, err
	}
	// Complete typed construction must be stable across invocation locators.
	if recipeV2 != nil {
		// The complete role epoch was independently reconstructed by
		// currentRecoveryInvocationAuthority above. Child locators cannot change
		// the immutable original semantic facts or the selected decoder payload.
		if !bytes.Equal(mustJSON(constructed.SemanticContext), mustJSON(recipeV2.SemanticContext)) || !bytes.Equal(mustJSON(constructed.Decoders), mustJSON(recipeV2.Decoders)) {
			return nil, fmt.Errorf("successor typed construction payload differs from role authority")
		}
		projection, proofs, err := readRoleAuthorityCurrentMembers(a, members)
		if err != nil {
			return nil, err
		}
		fresh, err := constructionFromRoleProjection(projection, constructed.SemanticContext, constructed.Decoders, proofs)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(mustJSON(fresh), members[a.Construction.Path]) {
			return nil, fmt.Errorf("successor role construction differs from authority")
		}
	} else if !bytes.Equal(mustJSON(constructed), members[a.Construction.Path]) {
		return nil, fmt.Errorf("successor construction differs from recovery authority recipe")
	}
	ab, err := readCompatibilityFile(root, m.TransportRecovery.Path)
	if err != nil {
		return nil, err
	}
	inputs = append(inputs, generationBundleInput{"formal/transport-recovery/authority.json", m.TransportRecovery.Path, ab})
	for _, ref := range a.Members {
		name := "formal/transport-recovery/authority-members/" + ref.Path
		if a.Schema == transportRecoverySchemaV2 && strings.HasPrefix(ref.Path, "roles/") {
			name = "formal/transport-recovery/" + ref.Path
		}
		if ref.Path == a.Construction.Path {
			name = transportRecoveryConstructionMember
		}
		inputs = append(inputs, generationBundleInput{name, filepath.ToSlash(filepath.Dir(m.TransportRecovery.Path)) + "/" + ref.Path, members[ref.Path]})
	}
	supplementalInputs, err := historicalBytesGenerationInputs(root, c, a)
	if err != nil {
		return nil, err
	}
	inputs = append(inputs, supplementalInputs...)
	for _, ref := range a.CurrentEpoch {
		if ref.Role != "recovery-implementation" && ref.Role != "role-source-current" && ref.Role != "role-extraction-implementation" {
			continue
		}
		b, err := readCompatibilityFile(root, ref.Ref.Path)
		if err != nil || sum(b) != ref.Ref.SHA256 || int64(len(b)) != ref.Ref.Size {
			return nil, fmt.Errorf("recovery construction reader implementation drift")
		}
		inputs = append(inputs, generationBundleInput{"authority/transport-recovery/" + ref.Ref.Path, ref.Ref.Path, b})
	}
	// The completed historical candidate is context, not the new model output
	// or a replacement finding baseline.
	for _, u := range a.Predecessor.FinalUnits {
		b, err := readCompatibilityFile(root, u.Candidate.Path)
		if err != nil || sum(b) != u.Candidate.SHA256 {
			return nil, fmt.Errorf("historical completed revision context drift")
		}
		inputs = append(inputs, generationBundleInput{"formal/transport-recovery/historical-completed-candidates/" + u.UnitID + filepath.Ext(u.Candidate.Path), u.Candidate.Path, b})
	}
	return inputs, nil
}

// Schema dispatch is explicit; a role-separated member is never decoded as a
// legacy producer merely because their semantic payload fields are shared.
func recoveryConstructionSchema(b []byte) (string, error) {
	var raw json.RawMessage
	if err := contentidentity.StrictJSON(b, &raw); err != nil {
		return "", err
	}
	var h struct {
		Schema string `json:"schema"`
	}
	if err := json.Unmarshal(raw, &h); err != nil {
		return "", err
	}
	return h.Schema, nil
}
