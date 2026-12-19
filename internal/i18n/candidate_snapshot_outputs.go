package i18n

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
)

// Reuse the existing process projection/authority boundary, not a second
// comment parser or cache. Only this Snapshot invocation owns these outputs.
func prepareSnapshotRevisionOutputs(root string, c *Catalog, locale string, g *Glossary, latest *latestRetranslationUnits, members ...map[string]*Catalog) (map[string]protectedTranslation, []func() error, error) {
	return prepareSnapshotRevisionOutputsWithAuthority(root, c, locale, g, latest, nil, members...)
}

func prepareSnapshotRevisionOutputsWithAuthority(root string, c *Catalog, locale string, g *Glossary, latest *latestRetranslationUnits, consumed *consumedFreshPrepared, members ...map[string]*Catalog) (map[string]protectedTranslation, []func() error, error) {
	scopes := map[string]*Catalog{}
	if len(members) > 0 {
		scopes = members[0]
	}
	outputs := map[string]protectedTranslation{}
	checks := []func() error{}
	seen := map[string]bool{}
	bound := map[string]bool{}
	freshSurfaceBatches := map[string]map[string]protectedTranslation{}
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		v, refs, err := snapshotBoundCurrentValidationCandidate(root, c, locale, u, choice)
		if err != nil {
			return nil, nil, err
		}
		if v == nil {
			continue
		}
		bound[u.ID] = true
		review, err := RequireUnifiedGlossaryReview(root, locale)
		if err != nil {
			return nil, nil, err
		}
		authority, err := currentTranslationAuthority(root, u, locale)
		if err != nil {
			return nil, nil, err
		}
		checks = append(checks, func() error {
			fresh, freshRefs, err := snapshotBoundCurrentValidationCandidate(root, c, locale, u, choice)
			if err != nil || fresh == nil || !reflect.DeepEqual(v, fresh) || !reflect.DeepEqual(refs, freshRefs) {
				return fmt.Errorf("Snapshot current validated candidate changed: %v", err)
			}
			got, err := currentTranslationAuthority(root, u, locale)
			if err != nil || got != authority {
				return fmt.Errorf("Snapshot current validator authority changed")
			}
			freshReview, err := RequireUnifiedGlossaryReview(root, locale)
			if err != nil || !reflect.DeepEqual(review, freshReview) {
				return fmt.Errorf("Snapshot current full glossary Review changed")
			}
			return nil
		})
	}
	// Ordinary successors retain their selected ancestor's response decoder,
	// while their QC authority remains the new Snapshot's independent finding.
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		if choice.machine != nil || choice.manifest.RepresentationBridge != nil || !hasInheritedBridgePredecessor(choice.manifest) {
			continue
		}
		if consumed != nil && choice.batchID == consumed.proof.BatchID {
			outputs[u.ID] = consumed.outputs[u.ID]
			continue
		}
		if prepared := freshSurfaceBatches[choice.batchID]; prepared != nil {
			outputs[u.ID] = prepared[u.ID]
			continue
		}
		m, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
		if err != nil {
			return nil, nil, err
		}
		if m.ProtectionMode == currentRevisionProtection {
			prepared, check, err := prepareCurrentRevisionSnapshotOutputs(root, c, g, m, latest)
			if err != nil {
				return nil, nil, err
			}
			freshSurfaceBatches[choice.batchID] = prepared
			outputs[u.ID] = prepared[u.ID]
			checks = append(checks, check)
			seen[choice.batchID] = true
			continue
		}
		freshOutputs, check, err := prepareFreshSurfaceOutputContext(root, c, g, m, true)
		if err != nil {
			return nil, nil, err
		}
		if check != nil {
			freshSurfaceBatches[choice.batchID] = freshOutputs
			outputs[u.ID] = freshOutputs[u.ID]
			if !seen[choice.batchID] {
				checks = append(checks, check)
				seen[choice.batchID] = true
			}
			continue
		}
		evidenceCatalog := snapshotEvidenceCatalog(scopes, c, u.ID)
		decoder, lineage, err := surfaceTransportOutput(root, evidenceCatalog, locale, choice.manifest)
		ownSurface := lineage != nil
		if err == nil && lineage == nil {
			// Fresh predecessor identity belongs to the complete current package.
			// The inherited reader resolves its exact historical member evidence.
			decoder, lineage, err = inheritedBridgeOutput(root, c, g, locale, choice.manifest, choice.batchID)
		}
		if err != nil {
			return nil, nil, err
		}
		if lineage == nil {
			continue
		}
		if ownSurface {
			outputs[u.ID] = decoder
		}
		base, err := repositoryRelativePath(root, choice.batchDir)
		if err != nil {
			return nil, nil, err
		}
		vb, err := readSnapshotReferencedFile(root, base+"/"+choice.result.ValidationPath)
		if err != nil {
			return nil, nil, err
		}
		v, err := decodeRetranslationValidation(vb, u)
		if err != nil {
			return nil, nil, err
		}
		rawPath := base + "/" + v.RawResponsePath
		raw, err := readSnapshotReferencedFile(root, rawPath)
		if err != nil {
			return nil, nil, err
		}
		identity, err := currentTranslationAuthority(root, u, locale)
		if err != nil {
			return nil, nil, err
		}
		checks = append(checks, func() error {
			if err := lineage.check(root, locale); err != nil {
				return err
			}
			got, err := readSnapshotReferencedFile(root, rawPath)
			if err != nil || !bytes.Equal(raw, got) {
				return fmt.Errorf("Snapshot inherited selected raw drift")
			}
			got, err = readSnapshotReferencedFile(root, base+"/"+choice.result.ValidationPath)
			if err != nil || !bytes.Equal(vb, got) {
				return fmt.Errorf("Snapshot inherited selected validation drift")
			}
			authority, err := currentTranslationAuthority(root, u, locale)
			if err != nil || authority != identity {
				return fmt.Errorf("Snapshot inherited current authority drift")
			}
			return nil
		})
	}
	// Capture the validation-owned response before validation begins. Retried
	// Units may select a retries/ path rather than the original raw response;
	// the reused process context intentionally binds only the original input.
	selectedResponses := map[string][]byte{}
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		if choice.machine != nil || (choice.manifest.RevisionFeedbackSource != CurrentValidationRevisionFeedback && choice.manifest.RepresentationBridge == nil) {
			continue
		}
		base, err := repositoryRelativePath(root, choice.batchDir)
		if err != nil {
			return nil, nil, err
		}
		path := base + "/" + choice.result.ValidationPath
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			return nil, nil, err
		}
		v, err := decodeRetranslationValidation(b, u)
		if err != nil {
			return nil, nil, err
		}
		selectedResponses[path] = bytes.Clone(b)
		path = base + "/" + v.RawResponsePath
		b, err = readSnapshotReferencedFile(root, path)
		if err != nil {
			return nil, nil, err
		}
		selectedResponses[path] = bytes.Clone(b)
	}
	if len(selectedResponses) > 0 {
		checks = append(checks, func() error {
			for path, want := range selectedResponses {
				got, err := readSnapshotReferencedFile(root, path)
				if err != nil || !bytes.Equal(got, want) {
					return fmt.Errorf("Snapshot selected response changed: %s", path)
				}
			}
			return nil
		})
	}
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		if bound[u.ID] || choice.machine != nil || (choice.manifest.RevisionFeedbackSource != CurrentValidationRevisionFeedback && choice.manifest.RepresentationBridge == nil) || seen[choice.batchID] {
			continue
		}
		if choice.manifest.RevisionFeedbackSource == CurrentValidationRevisionFeedback {
			// Validate the caller's scope before projecting the frozen decoder
			// package. That historical projection must not repair invalid scope.
			pkg, _, _, _, err := translationAuthorizationScope(c)
			if err != nil {
				return nil, nil, err
			}
			if _, err := SelectCurrentValidationReopenPackage(c, pkg); err != nil {
				return nil, nil, err
			}
		}
		seen[choice.batchID] = true
		evidenceCatalog := snapshotEvidenceCatalog(scopes, c, u.ID)
		m, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
		if err != nil {
			return nil, nil, err
		}
		evidenceCatalog, err = snapshotRevisionEvidenceCatalog(root, c, locale, choice, evidenceCatalog, &checks)
		if err != nil {
			return nil, nil, err
		}
		if choice.manifest.RepresentationBridge != nil {
			for _, record := range m.Units {
				selected, ok := latest.selectedByID[record.UnitID]
				if !ok || selected.batchID != choice.batchID {
					continue
				}
				if !reflect.DeepEqual(record, selected.manifest) {
					return nil, nil, fmt.Errorf("Snapshot bridge manifest drift")
				}
				if record.RepresentationBridge == nil {
					continue // The ordinary successor reader owns this sibling.
				}
				ref := *record.RepresentationBridge
				r, err := readFrozenSameUnitBridge(root, locale, ref)
				if err != nil {
					return nil, nil, err
				}
				bridgeCatalog, err := snapshotFrozenBridgeCatalog(root, c, evidenceCatalog, locale, consumed, r, record)
				if err != nil {
					return nil, nil, err
				}
				p, err := frozenBridgeOutput(root, bridgeCatalog, g, locale, record)
				if err != nil {
					return nil, nil, err
				}
				outputs[record.UnitID] = p
				u, err := c.Unit(record.UnitID)
				if err != nil {
					return nil, nil, err
				}
				identity, err := currentTranslationAuthority(root, u, locale)
				if err != nil {
					return nil, nil, err
				}
				checks = append(checks, func() error {
					fresh, err := readFrozenSameUnitBridge(root, locale, ref)
					if err != nil || !reflect.DeepEqual(r, fresh) {
						return fmt.Errorf("Snapshot frozen bridge drift: %v", err)
					}
					got, err := currentTranslationAuthority(root, u, locale)
					if err != nil || identity != got {
						return fmt.Errorf("Snapshot current bridge validator drift")
					}
					return nil
				})
			}
			continue
		}
		projections, check, err := prepareSnapshotOutputContext(choice.batchDir, c, evidenceCatalog, g, m, latest.selectedByID)
		if err != nil {
			return nil, nil, err
		}
		for _, record := range m.Units {
			selected, ok := latest.selectedByID[record.UnitID]
			if !ok || selected.batchID != choice.batchID {
				continue
			}
			if !reflect.DeepEqual(record, selected.manifest) {
				return nil, nil, fmt.Errorf("Snapshot revision manifest changed during selection")
			}
			if p := projections[record.UnitID]; p.Adapter != nil {
				outputs[record.UnitID] = p
			} else if m.TransportRecovery != nil {
				// R includes ordinary siblings. Their decoder is ordinary, while
				// the verified context remains the complete imported approved
				// invocation; do not rebuild that context without its selection.
				u, err := evidenceCatalog.Unit(record.UnitID)
				if err != nil {
					return nil, nil, err
				}
				p, err := prepareTranslationUnitInput(u, g)
				if err != nil {
					return nil, nil, err
				}
				outputs[record.UnitID] = p
			}
		}
		if check != nil {
			checks = append(checks, check)
		}
	}
	return outputs, checks, nil
}

func snapshotFrozenBridgeCatalog(root string, current, historical *Catalog, locale string, consumed *consumedFreshPrepared, bridge *QualityCheckSurfaceReopen, record RetranslationBatchUnit) (*Catalog, error) {
	if consumed == nil || consumed.predecessor == nil {
		return historical, nil
	}
	for _, binding := range bridge.SameUnitBridge.Bindings {
		if binding.UnitID != record.UnitID || !strings.HasPrefix(binding.TransportMember, "formal/current-validation-predecessor-transport/") {
			continue
		}
		p := current.snapshotConsumedFresh()
		if p == nil || p.verifiedRoot != root || consumed.verifiedRoot != root || p.proof == nil || p.proof != consumed.proof ||
			p.verifiedRef != consumed.verifiedRef || p.predecessor != consumed.predecessor || p.proof.Locale != locale {
			return nil, fmt.Errorf("Snapshot frozen bridge continuation owner mismatch")
		}
		receipt, err := readConsumedFreshAuthority(root, p.verifiedRef)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(receipt, p.proof) {
			return nil, fmt.Errorf("Snapshot frozen bridge continuation receipt mismatch")
		}
		_, scope, err := snapshotPackageCatalog(current, receipt.Package.ID)
		if err != nil {
			return nil, err
		}
		if _, err := consumedFreshReplacementIndex(scope, receipt); err != nil {
			return nil, err
		}
		data, err := readCompatibilityReference(root, binding.OriginalManifest)
		if err != nil {
			return nil, err
		}
		manifest, err := decodeRetranslationManifest(data)
		if err != nil {
			return nil, err
		}
		var predecessor RetranslationBatchUnit
		for _, unit := range manifest.Units {
			if unit.UnitID == record.UnitID {
				if predecessor.UnitID != "" {
					return nil, fmt.Errorf("ambiguous frozen bridge predecessor")
				}
				predecessor = unit
			}
		}
		if manifest.Locale != locale || predecessor.UnitID == "" || predecessor.RevisionFeedbackSource != CurrentValidationRevisionFeedback ||
			binding.TransportMember != currentValidationBridgeMember(predecessor) {
			return nil, fmt.Errorf("Snapshot frozen bridge predecessor invocation mismatch")
		}
		reopen, err := readCurrentQualityCheckSurfaceReopen(root, historical, locale, predecessor.RevisionAuthorizationID)
		if err != nil {
			return nil, err
		}
		if reopen.CurrentValidation == nil || reopen.PreviousSnapshotID != predecessor.PreviousSnapshotID ||
			reopen.revisionEvidence() != (GlossaryArchiveReference{predecessor.PreviousReviewPath, predecessor.PreviousReviewSHA256}) {
			return nil, fmt.Errorf("Snapshot frozen bridge predecessor authority mismatch")
		}
		data, err = readCompatibilityReference(root, reopen.CurrentValidation.Snapshot)
		if err != nil {
			return nil, err
		}
		snapshot, _, err := decodeQualityCheckSnapshot(root, locale, reopen.PreviousSnapshotID, data, false, historical, nil)
		if err != nil {
			return nil, err
		}
		if snapshot.ContentPackage == nil || snapshot.ContentPackage.ID != reopen.CurrentValidation.Package {
			return nil, fmt.Errorf("Snapshot frozen bridge predecessor package mismatch")
		}
		return consumedFreshBridgeCatalog(historical, current, p, snapshot), nil
	}
	return historical, nil
}

func snapshotPreparedOutput(outputs []map[string]protectedTranslation, id string) *protectedTranslation {
	if len(outputs) > 0 {
		if p, ok := outputs[0][id]; ok {
			return &p
		}
	}
	return nil
}

// The manifest refers to bytes, not cached PASS. Bind the selected current
// evidence and reselect from disk immediately before the write-once commit.
func snapshotSelectionCheck(root string, c *Catalog, locale string, latest *latestRetranslationUnits, s *QualityCheckSnapshotManifest) (func() error, error) {
	refs := map[string][]byte{}
	bind := func(path, sha string) error {
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil || (sha != "" && sum(b) != sha) {
			return fmt.Errorf("Snapshot evidence changed before commit: %s", path)
		}
		refs[path] = bytes.Clone(b)
		return nil
	}
	if err := bind(s.GlossaryPath, s.GlossarySHA256); err != nil {
		return nil, err
	}
	for _, u := range s.Units {
		if err := bind(u.CandidatePath, u.CandidateSHA256); err != nil {
			return nil, err
		}
		if err := bind(u.ValidationPath, u.ValidationSHA256); err != nil {
			return nil, err
		}
		unit, err := c.Unit(u.UnitID)
		if err != nil {
			return nil, err
		}
		b, err := readTranslationUnitSource(root, unit)
		if err != nil {
			return nil, err
		}
		if err := validateSnapshotSourceIdentity(c, unit, b); err != nil {
			return nil, err
		}
		if err := bind(u.SourcePath, sum(b)); err != nil {
			return nil, err
		}
		choice := latest.selectedByID[u.UnitID]
		if choice.machine == nil {
			base, err := repositoryRelativePath(root, choice.batchDir)
			if err != nil {
				return nil, err
			}
			for _, path := range []string{base + "/manifest.json", base + "/result.json", base + "/" + choice.manifest.InputPath} {
				if err := bind(path, ""); err != nil {
					return nil, err
				}
			}
		}
	}
	scope := append([]string(nil), c.TranslationScope...)
	return func() error {
		if !reflect.DeepEqual(scope, c.TranslationScope) {
			return fmt.Errorf("Snapshot package scope changed before commit")
		}
		for path, want := range refs {
			got, err := readSnapshotReferencedFile(root, path)
			if err != nil || !bytes.Equal(got, want) {
				return fmt.Errorf("Snapshot dependency changed before commit: %s", path)
			}
		}
		fresh, err := selectLatestRetranslationUnits(root, c, locale)
		if err != nil {
			return err
		}
		if len(fresh.ordered) != len(latest.ordered) || fresh.pageCount != latest.pageCount || fresh.exampleCount != latest.exampleCount {
			return fmt.Errorf("Snapshot selected exact set changed")
		}
		for i, u := range latest.ordered {
			other := fresh.ordered[i]
			if u.ID != other.ID || u.Kind != other.Kind || u.SourcePath != other.SourcePath || u.SourceSHA256 != other.SourceSHA256 {
				return fmt.Errorf("Snapshot selected source/order changed")
			}
			a, b := latest.selectedByID[u.ID], fresh.selectedByID[u.ID]
			if a.batchID != b.batchID || a.artifactEOF != b.artifactEOF || !reflect.DeepEqual(a.manifest, b.manifest) || !reflect.DeepEqual(a.result, b.result) || (a.machine == nil) != (b.machine == nil) {
				return fmt.Errorf("Snapshot latest candidate changed: %s", u.ID)
			}
			if a.machine != nil && (!reflect.DeepEqual(a.machine.unit, b.machine.unit) || a.machine.ref != b.machine.ref) {
				return fmt.Errorf("Snapshot machine successor changed: %s", u.ID)
			}
		}
		return nil
	}, nil
}

// A historical current-editor batch may have other members with later source
// successors. Verify immutable invocation identity and current selected
// responses only. Publication re-observes those exact current identities;
// there is no process-time admission of a consumed predecessor.
func prepareCurrentRevisionSnapshotOutputs(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, latest *latestRetranslationUnits) (map[string]protectedTranslation, func() error, error) {
	outputs := map[string]protectedTranslation{}
	selection, files, err := importedApprovedIntervalSelection(root, c, m)
	if err != nil || selection != nil || files == nil {
		return nil, nil, fmt.Errorf("selected current revision invocation unavailable: %v", err)
	}
	if err := checkImportedSurfaceOutputHashes(root, m); err != nil {
		return nil, nil, err
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	observed := map[string][]byte{}
	read := func(path string) ([]byte, error) {
		b, err := readSnapshotReferencedFile(root, path)
		if err == nil {
			observed[path] = b
		}
		return b, err
	}
	for _, path := range []string{base + "manifest.json", base + "generation-imports/initial-manifest.json"} {
		if _, err := read(path); err != nil {
			return nil, nil, err
		}
	}
	identities := map[string]string{}
	selected := map[string]bool{}
	for _, u := range latest.ordered {
		selected[u.ID] = true
	}
	for _, r := range m.Units {
		if !selected[r.UnitID] {
			continue
		}
		choice, ok := latest.selectedByID[r.UnitID]
		if !ok || choice.batchID != m.BatchID || choice.machine != nil {
			continue
		}
		if !reflect.DeepEqual(choice.manifest, r) {
			return nil, nil, fmt.Errorf("selected current revision row drift")
		}
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, nil, err
		}
		disk, err := read(u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, disk) != nil {
			return nil, nil, fmt.Errorf("selected current editor source mismatch")
		}
		vb, err := read(base + choice.result.ValidationPath)
		if err != nil {
			return nil, nil, err
		}
		v, err := decodeRetranslationValidation(vb, u)
		if err != nil {
			return nil, nil, err
		}
		if _, err := read(base + v.RawResponsePath); err != nil {
			return nil, nil, err
		}
		decoder, err := readCurrentRevisionDecoder(c, g, r, files)
		if err != nil {
			return nil, nil, err
		}
		outputs[u.ID] = decoder
		identities[u.ID], err = currentTranslationAuthority(root, u, m.Locale)
		if err != nil {
			return nil, nil, err
		}
	}
	check := func() error {
		if err := checkImportedSurfaceOutputHashes(root, m); err != nil {
			return err
		}
		for path, want := range observed {
			b, err := readSnapshotReferencedFile(root, path)
			if err != nil || !bytes.Equal(b, want) {
				return fmt.Errorf("selected current revision evidence changed: %s", path)
			}
		}
		for id, want := range identities {
			u, err := c.Unit(id)
			if err != nil {
				return err
			}
			got, err := currentTranslationAuthority(root, u, m.Locale)
			if err != nil || got != want {
				return fmt.Errorf("selected current revision authority changed: %s", id)
			}
		}
		return nil
	}
	return outputs, check, nil
}
