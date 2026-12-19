package i18n

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
)

// The selection is an explicit representation grant on the existing independent
// QC receipt, not a new feedback mode or a generic Surface editor.
type QCTeachingBridgeAdapter interface {
	BridgeQCTeachingProjection(TranslationUnitAdapter, []byte, []byte, []string) (SurfaceTransportProjection, TranslationUnitAdapter, error)
}

type qcTeachingProjectionDecoder interface {
	QCTeachingProjectionIdentity() (string, error)
}

var qcTeachingProjectionPaths = []string{
	"internal/i18n/qc_teaching_bridge.go",
	"internal/i18n/generation_revision_capability.go",
	"internal/sitecontent/qc_teaching_occurrence.go",
	"internal/sitecontent/surface_transport_comments.go",
	"internal/sitecontent/whitespace_same_unit_bridge.go",
	"internal/i18n/whitespace_same_unit_bridge.go",
	"docs/TRANSLATION_UNIT_REPLACEMENT.md",
}

func normalizeQCTeachingRegions(ids []string, input map[string][]string) (map[string][]string, error) {
	if len(input) == 0 {
		return nil, nil
	}
	out := map[string][]string{}
	for id, rs := range input {
		if !slices.Contains(ids, id) || len(rs) == 0 {
			return nil, fmt.Errorf("QC teaching selection outside exact Unit set")
		}
		rs = append([]string(nil), rs...)
		sort.Strings(rs)
		for i, r := range rs {
			if !validSHA256(r) || (i > 0 && rs[i-1] == r) {
				return nil, fmt.Errorf("invalid/duplicate QC teaching region identity")
			}
		}
		out[id] = rs
	}
	return out, nil
}

func applyQCTeachingProjection(u *TranslationUnit, old TranslationUnitAdapter, template, reviewed []byte, regions []string) (TranslationUnitAdapter, []byte, string, error) {
	if len(regions) == 0 {
		return old, template, "", nil
	}
	a, ok := u.Adapter.(QCTeachingBridgeAdapter)
	if !ok || old == nil {
		return nil, nil, "", fmt.Errorf("QC teaching source factory unavailable")
	}
	p, d, err := a.BridgeQCTeachingProjection(old, template, reviewed, regions)
	if err != nil {
		return nil, nil, "", err
	}
	if !reflect.DeepEqual(p.Editable, regions) || p.Kind != "surface-source-region-projection" || len(p.Codec) == 0 || d == nil {
		return nil, nil, "", fmt.Errorf("QC teaching exact projection mismatch")
	}
	sha := sum(p.Codec)
	if err := checkQCTeachingDecoder(d, sha); err != nil {
		return nil, nil, "", err
	}
	raw := canonicalizeRetranslationArtifactEOF([]byte(p.Template))
	got, err := d.Restore(string(raw))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), reviewed) {
		return nil, nil, "", fmt.Errorf("QC teaching baseline mismatch: %v", err)
	}
	return d, raw, sha, nil
}

func checkQCTeachingDecoder(d TranslationUnitAdapter, sha string) error {
	p, ok := d.(qcTeachingProjectionDecoder)
	if !ok || !validSHA256(sha) {
		return fmt.Errorf("explicit QC teaching decoder unavailable")
	}
	if unrestricted, ok := d.(interface{ UnrestrictedRevisionTransport() bool }); !ok || unrestricted.UnrestrictedRevisionTransport() {
		return fmt.Errorf("QC teaching decoder must stay bounded")
	}
	got, err := p.QCTeachingProjectionIdentity()
	if err != nil || got != sha {
		return fmt.Errorf("QC teaching codec identity mismatch: %v", err)
	}
	return nil
}

func restoreQCTeachingProjection(u *TranslationUnit, old TranslationUnitAdapter, template, reviewed []byte, b SameUnitBridgeBinding) (TranslationUnitAdapter, []byte, error) {
	d, raw, sha, err := applyQCTeachingProjection(u, old, template, reviewed, b.TeachingRegions)
	if err != nil || sha != b.TeachingProjectionSHA256 {
		return nil, nil, fmt.Errorf("frozen QC teaching reconstruction mismatch: %v", err)
	}
	return d, raw, nil
}

func checkQCTeachingBindings(r *QualityCheckSurfaceReopen) error {
	a := r.SameUnitBridge
	normalized, err := normalizeQCTeachingRegions(a.Options.UnitIDs, a.Options.TeachingRegions)
	if err != nil || !reflect.DeepEqual(normalized, a.Options.TeachingRegions) {
		return fmt.Errorf("invalid canonical QC teaching selection")
	}
	seen := map[string]bool{}
	for _, b := range a.Bindings {
		rs := normalized[b.UnitID]
		if !reflect.DeepEqual(rs, b.TeachingRegions) || (len(rs) > 0) != validSHA256(b.TeachingProjectionSHA256) || (len(rs) == 0 && b.TeachingProjectionSHA256 != "") {
			return fmt.Errorf("QC teaching binding/selection mismatch")
		}
		if len(rs) > 0 {
			if seen[b.UnitID] || (b.TransportMember != surfaceBridgeMember(b.UnitID) && b.TransportMember != attemptWhitespaceMember && b.TransportMember != qcTeachingBridgeMember(b.UnitID)) {
				return fmt.Errorf("invalid QC teaching ancestor")
			}
			seen[b.UnitID] = true
		}
	}
	if len(seen) != len(normalized) {
		return fmt.Errorf("QC teaching exact selection missing")
	}
	return nil
}

// Called only after both the existing current decoder and the historical
// lineage reader have independently reconstructed the receipt. The exact
// record must select this bridge; a subsequent ordinary revision may not
// silently inherit a bounded grant from an earlier QC.
func requireExplicitQCTeachingProjection(root, locale string, r RetranslationBatchUnit, lineage *bridgeResponseLineage, current, historical TranslationUnitAdapter) error {
	if r.RevisionFeedbackSource != "quality_check" || r.RepresentationBridge == nil || lineage == nil || lineage.Bridge != *r.RepresentationBridge {
		return ErrRevisionTemplateIncapable
	}
	receipt, err := readFrozenSameUnitBridge(root, locale, *r.RepresentationBridge)
	if err != nil {
		return err
	}
	matched := 0
	for _, q := range receipt.Units {
		if q.UnitID == r.UnitID && q.PreviousRating == r.PreviousRating && q.Finding == r.PreviousFinding && receipt.PreviousSnapshotID == r.PreviousSnapshotID {
			matched++
		}
	}
	if matched != 1 {
		return ErrRevisionTemplateIncapable
	}
	for _, b := range receipt.SameUnitBridge.Bindings {
		if b.UnitID == r.UnitID && len(b.TeachingRegions) > 0 && b.FormalInputSHA256 == r.InputSHA256 {
			if err := checkQCTeachingDecoder(current, b.TeachingProjectionSHA256); err != nil {
				return err
			}
			return checkQCTeachingDecoder(historical, b.TeachingProjectionSHA256)
		}
	}
	return ErrRevisionTemplateIncapable
}

func qcTeachingBridgeMember(id string) string { return "formal/representation-bridge/" + id + ".json" }

func isQCTeachingBridgePredecessor(root, locale string, r RetranslationBatchUnit) (bool, error) {
	if r.RevisionFeedbackSource != "quality_check" || r.RepresentationBridge == nil {
		return false, nil
	}
	receipt, err := readFrozenSameUnitBridge(root, locale, *r.RepresentationBridge)
	if err != nil {
		return false, err
	}
	for _, b := range receipt.SameUnitBridge.Bindings {
		if b.UnitID == r.UnitID {
			return len(b.TeachingRegions) > 0, nil
		}
	}
	return false, fmt.Errorf("QC predecessor bridge member missing")
}

// A later independent QC may compose its own ordinary response from the
// exact passed bounded predecessor. The old receipt supplies no new grant.
func qcTeachingSuccessorOutput(root string, c *Catalog, g *Glossary, locale string, r RetranslationBatchUnit, raw, reviewed []byte, files map[string][]byte, observe func(string) ([]byte, error)) (TranslationUnitAdapter, []byte, []byte, error) {
	yes, err := isQCTeachingBridgePredecessor(root, locale, r)
	if err != nil || !yes {
		return nil, nil, nil, fmt.Errorf("not an exact QC teaching predecessor: %v", err)
	}
	if files[attemptWhitespaceMember] != nil || files[surfaceBridgeMember(r.UnitID)] != nil || files[commentTransportPath(r)] != nil || files[currentValidationBridgeMember(r)] != nil || files[approvedIntervalProofMember(r.UnitID)] != nil {
		return nil, nil, nil, fmt.Errorf("ambiguous QC teaching predecessor archive")
	}
	ref := *r.RepresentationBridge
	receipt, err := readFrozenSameUnitBridge(root, locale, ref)
	if err != nil || !bytes.Equal(files[qcTeachingBridgeMember(r.UnitID)], bridgeReceiptBytes(receipt)) {
		return nil, nil, nil, fmt.Errorf("QC teaching imported receipt mismatch: %v", err)
	}
	var binding *SameUnitBridgeBinding
	for i := range receipt.SameUnitBridge.Bindings {
		b := &receipt.SameUnitBridge.Bindings[i]
		if b.UnitID == r.UnitID {
			binding = b
		}
	}
	if binding == nil || binding.FormalInputSHA256 != r.InputSHA256 || !bytes.Equal([]byte(binding.Template), files["formal/protected-candidates/"+filepath.Base(r.InputPath)]) {
		return nil, nil, nil, fmt.Errorf("QC teaching predecessor template/input mismatch")
	}
	old, lineage, err := historicalBridgeDecoder(root, c, g, locale, r)
	if err != nil || lineage == nil || lineage.Bridge != ref {
		return nil, nil, nil, fmt.Errorf("QC teaching frozen lineage mismatch: %v", err)
	}
	if err := checkQCTeachingDecoder(old.Adapter, binding.TeachingProjectionSHA256); err != nil {
		return nil, nil, nil, err
	}
	for _, d := range lineage.Dependencies {
		resolved, frozen, err := readHistoricalBridgeReference(root, locale, d)
		if err != nil {
			return nil, nil, nil, err
		}
		b, err := observe(resolved.Path)
		if err != nil || !bytes.Equal(b, frozen) {
			return nil, nil, nil, fmt.Errorf("QC teaching predecessor frozen dependency drift: %s", d.Path)
		}
	}
	got, err := old.Adapter.Restore(string(raw))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), reviewed) {
		return nil, nil, nil, fmt.Errorf("QC teaching predecessor passed raw mismatch: %v", err)
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, nil, nil, err
	}
	a, ok := u.Adapter.(SurfaceSameUnitBridgeAdapter)
	if !ok || u.SourceSHA256 != r.SourceSHA256 || u.SourcePath != r.SourcePath || u.Kind != r.UnitKind {
		return nil, nil, nil, fmt.Errorf("QC teaching successor source mismatch")
	}
	return a.BridgeSurfaceRevision(old.Adapter, raw, reviewed)
}
