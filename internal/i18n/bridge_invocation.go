package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

// A command-owned extension of the existing Catalog projection reader. Only
// immutable reconstruction is reused; this layer always observes disk anew.
// Adapters must be privately owned by the resolver, never a cached PASS.
type SameUnitBridgeResolution struct {
	Receipt  *QualityCheckSurfaceReopen
	Adapters map[string]TranslationUnitAdapter
}
type SameUnitBridgeResolver func(string, *Catalog, string, GlossaryArchiveReference, func() (*SameUnitBridgeResolution, error)) (*SameUnitBridgeResolution, error)

// Supplies a private construction Catalog, not an authorization verdict. The
// source provider may share pure representation derivations and an explicit
// readonly proof lifetime; all current/frozen readers still run inside work.
type SameUnitBridgeConstructionContext func(string, *Catalog, func(*Catalog) (*SameUnitBridgeResolution, error)) (*SameUnitBridgeResolution, error)

func readSameUnitBridgeForInvocation(root string, c *Catalog, locale string, ref GlossaryArchiveReference, batches ...string) (*QualityCheckSurfaceReopen, map[string]protectedTranslation, error) {
	if len(batches) != 0 && batches[0] != "" {
		if err := validateBatchID(batches[0]); err != nil {
			return nil, nil, err
		}
		path := filepath.Join(root, "data/retranslation-runs", locale, batches[0], "result.json")
		if _, err := os.Lstat(path); err == nil {
			return readConsumedSameUnitBridge(root, c, locale, ref, batches[0])
		} else if !os.IsNotExist(err) {
			return nil, nil, err
		}
	}
	if c == nil || c.BridgeResolver == nil {
		return readSameUnitBridge(root, c, locale, ref)
	}
	r, err := readFrozenSameUnitBridge(root, locale, ref)
	if err != nil {
		return nil, nil, err
	}
	// These are fresh observations, including Review selection (new files can
	// change it), full package membership, and executable adapter/policy identity.
	check := func() error {
		if err := verifySameUnitBridgeDependencies(root, r); err != nil {
			return err
		}
		scoped, err := SelectCurrentValidationReopenPackage(c, r.SameUnitBridge.Options.ContentPackage)
		if err != nil {
			return err
		}
		_, identity, _, units, err := translationAuthorizationScope(scoped)
		if err != nil || identity != r.SameUnitBridge.PackageIdentity || len(units) != len(r.SameUnitBridge.OrderedUnits) {
			return fmt.Errorf("bridge current package drift")
		}
		for i, u := range units {
			if u.ID != r.SameUnitBridge.OrderedUnits[i] {
				return fmt.Errorf("bridge current ordered scope drift")
			}
			disk, err := readTranslationUnitSource(root, u)
			if err != nil || validateSnapshotSourceIdentity(scoped, u, disk) != nil {
				return fmt.Errorf("bridge current package source drift: %s", u.ID)
			}
		}
		if err := RequireCurrentGlossaryReview(root, locale); err != nil {
			return err
		}
		review, err := RequireUnifiedGlossaryReview(root, locale)
		if err != nil {
			return err
		}
		found := false
		for _, d := range r.SameUnitBridge.Dependencies {
			if d == review {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("bridge current Review selection drift")
		}
		for _, b := range r.SameUnitBridge.Bindings {
			u, err := scoped.Unit(b.UnitID)
			if err != nil {
				return err
			}
			got, err := currentTranslationAuthority(root, u, locale)
			if err != nil || got != b.CurrentAuthority {
				return fmt.Errorf("bridge current adapter/validator drift")
			}
		}
		return nil
	}
	if err := check(); err != nil {
		return nil, nil, err
	}
	result, err := c.BridgeResolver(root, c, "current", ref, func() (*SameUnitBridgeResolution, error) {
		work := func(construction *Catalog) (*SameUnitBridgeResolution, error) {
			receipt, outputs, err := readSameUnitBridge(root, construction, locale, ref)
			if err != nil {
				return nil, err
			}
			result := &SameUnitBridgeResolution{Receipt: receipt, Adapters: map[string]TranslationUnitAdapter{}}
			for id, p := range outputs {
				result.Adapters[id] = p.Adapter
			}
			return result, nil
		}
		if c.BridgeConstructionContext != nil {
			return c.BridgeConstructionContext(root, c, work)
		}
		return work(c)
	})
	if err != nil {
		return nil, nil, err
	}
	if result == nil || !reflect.DeepEqual(result.Receipt, r) || len(result.Adapters) != len(r.Units) {
		return nil, nil, fmt.Errorf("bridge reconstruction scope differs")
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, err
	}
	outputs := map[string]protectedTranslation{}
	for _, u := range r.Units {
		a := result.Adapters[u.UnitID]
		if a == nil {
			return nil, nil, fmt.Errorf("bridge decoder missing")
		}
		text, tokens, err := a.ProtectedInput(g)
		if err != nil {
			return nil, nil, err
		}
		outputs[u.UnitID] = protectedTranslation{Text: text, Tokens: tokens, Adapter: a}
	}
	if err := check(); err != nil {
		return nil, nil, err
	}
	// Receipt bytes themselves are not among their own dependency refs.
	fresh, err := readFrozenSameUnitBridge(root, locale, ref)
	if err != nil || !reflect.DeepEqual(fresh, r) {
		return nil, nil, fmt.Errorf("bridge receipt changed during reconstruction")
	}
	return r, outputs, nil
}

// The initial imported invocation has already consumed the bridge admission.
// Retry and historical response readers need its frozen mapping and current
// source eligibility, not a new opportunity to export the predecessor again.
func readConsumedSameUnitBridge(root string, c *Catalog, locale string, ref GlossaryArchiveReference, batchID string) (*QualityCheckSurfaceReopen, map[string]protectedTranslation, error) {
	base := "data/retranslation-runs/" + locale + "/" + batchID + "/"
	dir := filepath.Join(root, filepath.FromSlash(base))
	m, err := readRetranslationProcessManifest(dir, locale, batchID)
	if err != nil {
		return nil, nil, err
	}
	data, err := readSnapshotReferencedFile(root, base+"result.json")
	if err != nil {
		return nil, nil, err
	}
	if _, err := verifyRetryBatchResult(dir, c, m, data, false); err != nil {
		return nil, nil, err
	}
	receiptPath := base + "generation-imports/initial-manifest.json"
	b, err := readSnapshotReferencedFile(root, receiptPath)
	var receipt GenerationResultBundleManifest
	if err != nil || decodeStrictBundleJSON(b, &receipt) != nil || !validSHA256(receipt.GenerationBundleSHA256) {
		return nil, nil, fmt.Errorf("consumed bridge has no exact initial import")
	}
	archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
	archive, err := readSnapshotReferencedFile(root, archivePath)
	if err != nil {
		return nil, nil, err
	}
	gm, files, err := readGenerationBundle(archive)
	if err != nil || gm.Locale != locale || gm.BatchID != batchID || gm.Attempt != 1 || gm.TaskKind != "translation-unit-revision" || len(gm.ExpectedOutputs) != m.UnitCount {
		return nil, nil, fmt.Errorf("consumed bridge initial invocation scope mismatch")
	}
	if _, err := VerifyImportedTranslationUnitGenerationBundle(root, archive); err != nil {
		return nil, nil, err
	}
	inputs, err := snapshotPassedBridgeInputs(root, c, m, ref)
	if err != nil {
		return nil, nil, err
	}
	for _, in := range inputs {
		if !bytes.Equal(files[in.path], in.data) {
			return nil, nil, fmt.Errorf("consumed bridge initial input drift: %s", in.path)
		}
	}
	r, err := readFrozenSameUnitBridge(root, locale, ref)
	if err != nil {
		return nil, nil, err
	}
	_, identity, _, units, err := translationAuthorizationScope(c)
	if err != nil || identity != r.SameUnitBridge.PackageIdentity || len(units) != len(r.SameUnitBridge.OrderedUnits) {
		return nil, nil, fmt.Errorf("consumed bridge current package drift")
	}
	for i, u := range units {
		if u.ID != r.SameUnitBridge.OrderedUnits[i] {
			return nil, nil, fmt.Errorf("consumed bridge current ordered scope drift")
		}
		disk, err := readTranslationUnitSource(root, u)
		if err != nil || validateSnapshotSourceIdentity(c, u, disk) != nil {
			return nil, nil, fmt.Errorf("consumed bridge current source drift: %s", u.ID)
		}
	}
	if err := RequireNewLanguageGlossaryReview(root, locale); err != nil {
		return nil, nil, err
	}
	glossary, err := readSnapshotReferencedFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil || !bytes.Equal(glossary, files["formal/glossary.yaml"]) {
		return nil, nil, fmt.Errorf("consumed bridge current glossary drift")
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, err
	}
	for _, binding := range r.SameUnitBridge.Bindings {
		u, err := c.Unit(binding.UnitID)
		if err != nil {
			return nil, nil, err
		}
		authority, err := currentTranslationAuthority(root, u, locale)
		if err != nil || authority != binding.CurrentAuthority {
			return nil, nil, fmt.Errorf("consumed bridge current adapter/validator drift: %s", binding.UnitID)
		}
	}
	outputs := map[string]protectedTranslation{}
	for _, record := range m.Units {
		if record.RepresentationBridge == nil || *record.RepresentationBridge != ref {
			continue
		}
		p, err := frozenBridgeOutput(root, c, g, locale, record)
		if err != nil {
			return nil, nil, err
		}
		name := filepath.Base(record.InputPath)
		restored, failures := p.restore(string(files["formal/protected-candidates/"+name]))
		if len(failures) != 0 || !bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(restored)), files["formal/candidates/"+name]) {
			return nil, nil, fmt.Errorf("consumed bridge exact ordinary inverse changed: %s", record.UnitID)
		}
		outputs[record.UnitID] = p
	}
	if len(outputs) != r.UnitCount {
		return nil, nil, fmt.Errorf("consumed bridge decoder scope mismatch")
	}
	if err := checkFrozenRepresentationReferences(root, []GlossaryArchiveReference{{base + "result.json", sum(data)}, {base + "manifest.json", sum(files["formal/manifest.json"])}, {receiptPath, sum(b)}, {archivePath, receipt.GenerationBundleSHA256}, ref}); err != nil {
		return nil, nil, err
	}
	return r, outputs, nil
}

func bridgeOutputForInvocation(root string, c *Catalog, g *Glossary, locale string, record RetranslationBatchUnit, batches ...string) (protectedTranslation, error) {
	if record.RepresentationBridge == nil {
		return protectedTranslation{}, fmt.Errorf("explicit bridge required")
	}
	r, outputs, err := readSameUnitBridgeForInvocation(root, c, locale, *record.RepresentationBridge, batches...)
	if err != nil {
		return protectedTranslation{}, err
	}
	for _, q := range r.Units {
		if q.UnitID == record.UnitID && record.RevisionFeedbackSource == "quality_check" && record.PreviousSnapshotID == r.PreviousSnapshotID && record.PreviousRating == q.PreviousRating && record.PreviousFinding == q.Finding {
			return outputs[q.UnitID], nil
		}
	}
	return protectedTranslation{}, fmt.Errorf("bridge per-Unit QC feedback mismatch")
}
func prepareInvocationRetranslationOutput(root string, c *Catalog, g *Glossary, locale string, selected []RetranslationBatchUnit, record RetranslationBatchUnit, batches ...string) (protectedTranslation, error) {
	if len(batches) > 0 && record.RevisionFeedbackSource == "quality_check" {
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, batches[0]), locale, batches[0])
		if err != nil {
			return protectedTranslation{}, err
		}
		if m.ProtectionMode == currentRevisionProtection {
			if !reflect.DeepEqual(m.Units, selected) {
				return protectedTranslation{}, fmt.Errorf("current revision invocation scope mismatch")
			}
			projections := map[string]protectedTranslation{}
			if _, err := installedCurrentRevisionInputs(root, c, g, m, projections); err != nil {
				return protectedTranslation{}, err
			}
			return projections[record.UnitID], nil
		}
	}
	if len(batches) > 0 && record.RevisionFeedbackSource == CurrentValidationRevisionFeedback {
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", locale, batches[0]), locale, batches[0])
		if err != nil {
			return protectedTranslation{}, err
		}
		if !reflect.DeepEqual(m.Units, selected) {
			return protectedTranslation{}, fmt.Errorf("approved interval invocation scope mismatch")
		}
		s, _, err := importedApprovedIntervalSelection(root, c, m)
		if err != nil {
			return protectedTranslation{}, err
		}
		if s != nil {
			outputs := map[string]protectedTranslation{}
			if _, err = approvedResponseInputs(root, c, m, outputs); err != nil {
				return protectedTranslation{}, err
			}
			if p, ok := outputs[record.UnitID]; ok {
				return p, nil
			}
			if s.entry(record.UnitID) != nil {
				return protectedTranslation{}, fmt.Errorf("approved interval decoder missing")
			}
			// The complete imported context has already reconstructed every
			// derived variant. A sibling without a projection keeps its ordinary
			// decoder; do not rebuild the batch with an empty approved selection.
			u, err := c.Unit(record.UnitID)
			if err != nil {
				return protectedTranslation{}, err
			}
			return prepareTranslationUnitInput(u, g)
		}
	}
	if p, lineage, err := surfaceTransportOutput(root, c, locale, record); err != nil || lineage != nil {
		return p, err
	}
	if record.RepresentationBridge != nil {
		return bridgeOutputForInvocation(root, c, g, locale, record, batches...)
	}
	p, lineage, err := inheritedBridgeOutput(root, c, g, locale, record, batches...)
	if err != nil || lineage != nil {
		return p, err
	}
	return prepareRetranslationOutput(root, c, g, locale, selected, record)
}
