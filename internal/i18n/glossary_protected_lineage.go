package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func compatibleHistoricalProtectedInput(root string, catalog *Catalog, locale string, unit *TranslationUnit, record RetranslationBatchUnit, input, candidate []byte, prepared *PreparedGlossaryCompatibility) (protectedTranslation, error) {
	current, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if prepared != nil && prepared.historicalSHA != "" {
		current, err = readArchivedGlossary(root, locale, prepared.historicalSHA)
	}
	if err != nil {
		return protectedTranslation{}, err
	}
	entries, err := os.ReadDir(filepath.Join(root, "data", "quality-check-snapshots", locale))
	if err != nil {
		return protectedTranslation{}, err
	}
	candidateSHA := sum(candidate)
	matches := func(s QualityCheckSnapshotUnit) bool {
		return s.UnitID == unit.ID && s.SourceSHA256 == unit.SourceSHA256 && s.CandidateSHA256 == candidateSHA
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// Route by the exact historical Unit selection before opening any
		// dependent evidence. A different package's historical Snapshot cannot
		// prove this input, and its mutable context must not block the lookup.
		// The preliminary manifest is only a selector, never proof authority.
		data, err := readQualityCheckSnapshotManifest(root, locale, entry.Name())
		if err != nil {
			return protectedTranslation{}, err
		}
		var selection QualityCheckSnapshotManifest
		if err := json.Unmarshal(data, &selection); err != nil {
			return protectedTranslation{}, fmt.Errorf("parse quality-check snapshot %q: %w", entry.Name(), err)
		}
		relevant := false
		for _, s := range selection.Units {
			if matches(s) {
				relevant = true
				break
			}
		}
		if !relevant {
			continue
		}
		// Validate the exact same manifest bytes with the unchanged full
		// historical reader; do not fall back when relevant evidence fails.
		snapshot, _, err := decodeQualityCheckSnapshot(root, locale, entry.Name(), data, false, nil, nil)
		if err != nil {
			return protectedTranslation{}, err
		}
		for _, s := range snapshot.Units {
			if !matches(s) {
				continue
			}
			// The actual repository evidence proves batch/source/input/validation
			// provenance; a merely matching candidate hash is insufficient.
			evidence, err := readSnapshotUnitRepositoryEvidence(root, catalog, locale, s)
			if err != nil || evidence.record.InputSHA256 != record.InputSHA256 || evidence.record.InputPath != record.InputPath {
				continue
			}
			resolution := prepared.Resolve(snapshot.GlossarySHA256, sum(current), "tu:"+unit.ID)
			if resolution.Status != "exact" && resolution.Status != "compatible" {
				continue
			}
			if prepared != nil && prepared.historicalEvidenceRefs != nil {
				// A frozen event's explicit binding set may be empty. Later
				// current reassessment cannot supply missing historical authority.
				bound := true
				for _, ref := range resolution.Chain {
					bound = bound && prepared.historicalEvidenceRefs[ref.Path] == ref.SHA256
				}
				if !bound {
					continue
				}
			}
			data, err := readArchivedGlossary(root, locale, snapshot.GlossarySHA256)
			if err != nil {
				continue
			}
			normalized, err := normalizeCompatibilityGlossary(locale, data)
			if err != nil {
				continue
			}
			g := &Glossary{Locale: locale, Mandatory: map[string]string{}, Preferred: map[string]string{}}
			for _, e := range normalized {
				switch e.Category {
				case "mandatory":
					g.Mandatory[e.Term] = e.Value
				case "preferred":
					g.Preferred[e.Term] = e.Value
				case "keep":
					g.Keep = append(g.Keep, e.Term)
				case "forbidden":
					g.Forbidden = append(g.Forbidden, e.Term)
				}
			}
			protected, err := prepareTranslationUnitInput(unit, g)
			if err != nil {
				continue
			}
			if len(protected.Tokens) == record.ProtectedTokenCount && (bytes.Equal(input, []byte(protected.Text)) || bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(protected.Text)))) {
				return protected, nil
			}
		}
	}
	return protectedTranslation{}, fmt.Errorf("no exact historical protected-input compatibility proof")
}
