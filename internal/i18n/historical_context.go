package i18n

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// HistoricalContextReader reconstructs exact frozen context bytes through a
// representation-owned lifecycle proof. Consumers must supply the reference
// from immutable evidence; it is never used to create new/current authority.
type HistoricalContextReader func(root, locale string, ref GlossaryArchiveReference) ([]byte, error)

// A flat checkpoint retains its original spelling, including inherited
// references from older glossary epochs. Only its own paired archive can
// explain a mutable glossary reference. Never rewrite or extend the proof.
func (p *HistoricalFinalizationIntegrity) readMember(root string, c *Catalog, ref GlossaryArchiveReference) ([]byte, error) {
	locale := p.Finalization.Locale
	if ref.Path == glossaryReviewGlossaryPath(locale) {
		path, err := glossaryArchivePath(locale, ref.SHA256)
		if err != nil || !slices.Contains(p.References, GlossaryArchiveReference{path, ref.SHA256}) {
			return nil, fmt.Errorf("unbound historical glossary archive: %s", ref.Path)
		}
	}
	return readHistoricalFinalizationReference(root, c, locale, ref)
}

// The immutable Finalization reader also rebinds inherited evidence when
// constructing a new proof. Other context readers retain their own gates.
func readHistoricalFinalizationReference(root string, c *Catalog, locale string, ref GlossaryArchiveReference) ([]byte, error) {
	if isHistoricalGlossaryPath(ref.Path) {
		_, data, err := readHistoricalGlossaryReference(root, locale, ref)
		return data, err
	}
	return readHistoricalContextReference(root, c, locale, ref)
}

func readHistoricalContextReference(root string, c *Catalog, locale string, ref GlossaryArchiveReference) ([]byte, error) {
	data, err := readCompatibilityFile(root, ref.Path)
	if err == nil && sum(data) == ref.SHA256 {
		return data, nil
	}
	// Canonical Snapshot manifests are immutable. A representation reader
	// can recover an old mutable context pointer, never these manifest bytes.
	parts := strings.Split(ref.Path, "/")
	if len(parts) == 5 && parts[0] == "data" && parts[1] == "quality-check-snapshots" && parts[4] == "manifest.json" {
		return nil, fmt.Errorf("historical Snapshot manifest reference changed: %s", ref.Path)
	}
	if frozen, err := sourcestorage.ReadHistoricalSource(root, contentidentity.Reference{Path: ref.Path, SHA256: ref.SHA256}); err == nil {
		return frozen, nil
	}
	if c != nil && c.HistoricalContextReader != nil {
		frozen, err := c.HistoricalContextReader(root, locale, ref)
		if err == nil && sum(frozen) == ref.SHA256 {
			return frozen, nil
		}
	}
	return nil, fmt.Errorf("historical context reference changed: %s", ref.Path)
}

// ReadHistoricalTourCandidate verifies the exact checkpoint and candidate
// artifact named by a sealed Surface scope. The checkpoint's historical
// integrity is read without refreshing its current authorization.
func ReadHistoricalTourCandidate(root string, c *Catalog, locale string, checkpoint, target GlossaryArchiveReference, artifact SurfaceCandidateArtifact) ([]byte, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	if err := validateSnapshotID(artifact.SnapshotID); err != nil {
		return nil, err
	}
	u := artifact.Unit
	if c == nil || u.UnitKind != UnitKindPage || u.PageSection == nil {
		return nil, fmt.Errorf("exact historical Tour Page candidate required")
	}
	native := *c
	native.TranslationScope = nil
	source, err := native.ExactSourceTranslationUnit(u.SourcePath, u.UnitKind, u.SourceSHA256)
	if err != nil || source.ID != u.UnitID || source.Adapter != nil {
		return nil, fmt.Errorf("historical Tour candidate source identity mismatch: %s", u.UnitID)
	}
	path, err := canonicalTranslationUnitCandidatePath(locale, source)
	if err != nil || path != target.Path {
		return nil, fmt.Errorf("historical Tour candidate canonical path mismatch")
	}
	b, err := readCompatibilityReference(root, checkpoint)
	if err != nil {
		return nil, err
	}
	var saved CurrentTranslationAuthorization
	if err := contentidentity.StrictJSON(b, &saved); err != nil {
		return nil, err
	}
	f := &saved.Historical.Finalization
	if saved.Schema != CurrentTranslationAuthorizationSchema || saved.Locale != locale ||
		f.Locale != locale || f.SnapshotID != artifact.SnapshotID ||
		len(saved.Units) != len(f.Units) || len(saved.Canonical) != len(f.Units) ||
		!saved.Ready() || saved.Identity != authorizationIdentity(saved) || checkpoint.Path != CurrentTranslationAuthorizationPath(&saved) {
		return nil, fmt.Errorf("historical Tour checkpoint identity/scope mismatch")
	}
	if !slices.Contains(saved.Canonical, target) || u.Index < 1 || u.Index > len(f.Units) {
		return nil, fmt.Errorf("historical Tour checkpoint has no exact candidate binding")
	}
	row, assessment := f.Units[u.Index-1], saved.Units[u.Index-1]
	if row.Index != u.Index || row.UnitID != u.UnitID || row.Rating != "A" || !reflect.DeepEqual(row.Snapshot, u) ||
		!reflect.DeepEqual(assessment.Snapshot, u) || assessment.CurrentSourceSHA != u.SourceSHA256 ||
		assessment.Classification != "compatible" || assessment.Validation != "passed" {
		return nil, fmt.Errorf("historical Tour checkpoint Unit/A mismatch")
	}
	if err := checkFlatHistoricalIntegrity(root, &native, &saved.Historical); err != nil {
		return nil, err
	}
	if err := validateCompatibilityReview(root, locale, saved.Glossary.SHA256, saved.UnifiedReview); err != nil {
		return nil, err
	}
	s, err := readQualityCheckSnapshot(root, locale, artifact.SnapshotID, false)
	if err != nil {
		return nil, err
	}
	// The historical checkpoint owns its complete native source inventory.
	// A later source successor can change a sibling without changing this Page.
	frozen, err := historicalNativeSourceCatalog(root, &native, s)
	if err != nil {
		return nil, err
	}
	pkg, authority, scope, ordered, err := translationAuthorizationScope(frozen)
	if err != nil || saved.Package != pkg || saved.PackageAuthoritySHA != authority || saved.ScopeIdentity != scope || len(f.Units) != len(ordered) {
		return nil, fmt.Errorf("historical Tour checkpoint identity/scope mismatch")
	}
	if !surfaceSnapshotContainsArtifact(s, artifact) {
		return nil, fmt.Errorf("historical Tour checkpoint Snapshot membership mismatch")
	}
	evidence, err := readSnapshotUnitRepositoryEvidence(root, frozen, locale, u)
	if err != nil {
		return nil, err
	}
	// The original Snapshot binds raw restored bytes. The checkpoint's
	// canonical reference can bind their existing single-LF projection.
	if sum(evidence.candidate) == target.SHA256 {
		return evidence.candidate, nil
	}
	candidate := canonicalizeCandidateEOF(evidence.candidate)
	if sum(candidate) != target.SHA256 {
		return nil, fmt.Errorf("historical Tour candidate bytes differ from Surface context")
	}
	return candidate, nil
}
