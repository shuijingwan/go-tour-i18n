package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

func compatibleHistoricalProtectedInput(root string, catalog *Catalog, locale string, unit *TranslationUnit, record RetranslationBatchUnit, input, candidate []byte, prepared *PreparedGlossaryCompatibility) (protectedTranslation, error) {
	return historicalProtectedInput(root, catalog, locale, unit, record, input, candidate, prepared, nil)
}

type revisionProtectionProof struct {
	selected QualityCheckSnapshotUnit
	chain    []GlossaryArchiveReference
	glossary *Glossary
}

func historicalProtectedInput(root string, catalog *Catalog, locale string, unit *TranslationUnit, record RetranslationBatchUnit, input, candidate []byte, prepared *PreparedGlossaryCompatibility, proof *revisionProtectionProof) (protectedTranslation, error) {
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
		return s.UnitID == unit.ID && s.SourceSHA256 == unit.SourceSHA256 && s.CandidateSHA256 == candidateSHA &&
			(proof == nil || qualityCheckSnapshotIdentityMatches(s, proof.selected))
	}
	for _, entry := range entries {
		// The Snapshot writer rechecks revision inputs while its unpublished
		// directory exists. Dot names are never legal Snapshot IDs.
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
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
				if proof != nil {
					proof.chain = resolution.Chain
					proof.glossary = g
				}
				return protected, nil
			}
		}
	}
	return protectedTranslation{}, fmt.Errorf("no exact historical protected-input compatibility proof")
}

const revisionCompatibilityPrefix = "formal/glossary-compatibility/"

// The first import freezes the exact evidence references. A failed attempt
// already replaces the latest candidate, so retry cannot reassess that
// inventory. Re-open only this invocation's TU evidence, never use this
// historical view for fresh admission, current eligibility or rating carry.
func installedRevisionCompatibility(root string, c *Catalog, locale, id string) (*selectedImportedInvocation, *PreparedGlossaryCompatibility, error) {
	dir := filepath.Join(root, "data", "retranslation-runs", locale, id)
	if _, err := os.Lstat(filepath.Join(dir, "generation-imports")); id == "" || os.IsNotExist(err) {
		return nil, nil, nil
	}
	m, err := readRetranslationProcessManifest(dir, locale, id)
	if err != nil {
		return nil, nil, err
	}
	inv, err := readImportedBatchInvocation(root, m)
	if err != nil {
		return nil, nil, err
	}
	g, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil || !bytes.Equal(g, inv.files["formal/glossary.yaml"]) {
		return nil, nil, fmt.Errorf("revision invocation glossary changed")
	}
	p := PrepareGlossaryCompatibility(root, locale, c)
	p.tuOnly, p.disableSuccessor = true, true
	p.historicalEvidenceRefs = map[string]string{}
	for path, b := range inv.files {
		if !strings.HasPrefix(path, revisionCompatibilityPrefix) {
			continue
		}
		var chain []GlossaryArchiveReference
		if decodeStrictBundleJSON(b, &chain) != nil || len(chain) == 0 {
			return nil, nil, fmt.Errorf("invalid revision compatibility binding")
		}
		for _, ref := range chain {
			p.historicalEvidenceRefs[ref.Path] = ref.SHA256
		}
	}
	// verifyHistoricalTUCompatibilityContexts takes the target and its
	// immutable path from each bound edge and checks the complete source set.
	units, _, _, err := localeWorkflowUnitList(c)
	if err != nil {
		return nil, nil, err
	}
	for _, u := range units {
		b, err := readCompatibilityFile(root, u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, b) != nil {
			return nil, nil, fmt.Errorf("revision compatibility source changed: %s", u.ID)
		}
		parser := "present-visible/v1"
		if u.Kind == UnitKindExample {
			parser = "go-comment-visible/v1"
		}
		p.historicalContexts = append(p.historicalContexts, GlossaryCompatibilityContext{
			Scope: "tu:" + u.ID, Parser: parser, Source: string(u.Source),
			References: []GlossaryArchiveReference{{u.SourcePath, sum(b)}},
		})
	}
	sort.Slice(p.historicalContexts, func(i, j int) bool { return p.historicalContexts[i].Scope < p.historicalContexts[j].Scope })
	return inv, p, nil
}

// Only a native ordinary response can use this inverse. The caller has
// already selected the exact Snapshot attempt and its independent QC finding.
func compatibleRevisionBaseline(root string, c *Catalog, compatibility *PreparedGlossaryCompatibility, batch *RetranslationBatchManifest, proof *revisionProtectionProof, e *snapshotUnitRepositoryEvidence, glossary *Glossary, current protectedTranslation, raw []byte) ([]byte, error) {
	s := proof.selected
	r := e.record
	if batch.ProtectionMode != "default" || batch.TransportRecovery != nil || r.GenerationOrigin != nil ||
		r.RepresentationBridge != nil || (r.RevisionFeedbackSource != "" && r.RevisionFeedbackSource != "quality_check") ||
		sum(e.unit.Source) != s.SourceSHA256 || sum(e.candidate) != s.CandidateSHA256 {
		return nil, fmt.Errorf("not an ordinary native predecessor")
	}
	attempt, err := verifySelectedValidationAttempt(e.batchDir, r.UnitID, r, e.validation)
	if err != nil || attempt != s.Attempt {
		return nil, fmt.Errorf("invalid predecessor attempt: %v", err)
	}
	input, err := readCompatibilityReference(e.batchDir, GlossaryArchiveReference{r.InputPath, r.InputSHA256})
	if err != nil {
		return nil, err
	}
	old, err := historicalProtectedInput(root, c, batch.Locale, e.unit, r, input, e.candidate, compatibility, proof)
	if err != nil {
		return nil, err
	}
	// Legacy manual batches have no import. Never downgrade an installed
	// invocation to that case when the receipt or its archive is damaged.
	if _, err := os.Lstat(filepath.Join(e.batchDir, "generation-imports")); !os.IsNotExist(err) {
		if _, _, _, err := whitespaceInvocation(root, batch, r, attempt, e.validation.RawResponsePath, raw); err != nil {
			return nil, err
		}
	}
	restored, failures := old.restore(string(raw))
	b := []byte(restored)
	if batch.ArtifactEOF == retranslationArtifactEOFSingleLF {
		b = canonicalizeRetranslationArtifactEOF(b)
	}
	if len(failures) != 0 || !bytes.Equal(b, e.candidate) {
		return nil, fmt.Errorf("historical raw does not restore the reviewed candidate")
	}
	return releaseGlossaryKeeps(e.unit, proof.glossary, glossary, old, current, raw)
}

// Recover disjoint source intervals from the native protected SOURCE. This
// requires a literal inverse, not normalized prose or target-side matching.
func literalSourceSpans(u *TranslationUnit, g *Glossary, p protectedTranslation) ([]protectedSpan, error) {
	if p.Adapter != nil || len(p.Tokens) != len(p.Values) || len(p.Tokens) != len(p.Kinds) || len(p.Tokens) != len(p.InlineBoundaries) {
		return nil, fmt.Errorf("incomplete native token inventory")
	}
	// A protected link label can restore to a mandatory translation. Ask
	// the same protector for its literal source value solely for measuring
	// intervals. The actual values are compared separately below.
	if u.Kind == UnitKindPage && len(g.Mandatory) != 0 {
		literal := &Glossary{Mandatory: map[string]string{}, Keep: g.Keep}
		for key := range g.Mandatory {
			literal.Mandatory[key] = key
		}
		q := prepareDefaultTranslationInput(u.Source, u.SourceSHA256, literal)
		if q.Text != p.Text || !slices.Equal(q.Tokens, p.Tokens) || !slices.Equal(q.Kinds, p.Kinds) {
			return nil, fmt.Errorf("ambiguous protected source inventory")
		}
		p.Values = q.Values
	}
	source := string(u.Source)
	text, pos := p.Text, 0
	spans := make([]protectedSpan, len(p.Tokens))
	for i, token := range p.Tokens {
		before, after, ok := strings.Cut(text, token)
		if !ok || translationTokenRE.MatchString(before) || p.Values[i] == "" || !strings.HasPrefix(source[pos:], before+p.Values[i]) {
			return nil, fmt.Errorf("ambiguous source binding at byte %d", pos)
		}
		pos += len(before)
		spans[i] = protectedSpan{start: pos, end: pos + len(p.Values[i]), kind: p.Kinds[i], inlineBoundaries: p.InlineBoundaries[i]}
		pos = spans[i].end
		text = after
	}
	if source[pos:] != text || translationTokenRE.MatchString(text) {
		return nil, fmt.Errorf("inexact source suffix")
	}
	return spans, nil
}

// Match by the protector's disjoint source intervals, never by target
// spelling or token number. Only an entire literal keep can become prose.
// A single substitution pass also handles overlapping old/new token names.
func releaseGlossaryKeeps(u *TranslationUnit, prior, now *Glossary, old, current protectedTranslation, raw []byte) ([]byte, error) {
	if len(old.Tokens) <= len(current.Tokens) {
		return nil, fmt.Errorf("expected a strict reduction in native keep spans")
	}
	// A mandatory label shares the same token kind with keep. Prove that
	// changing only Keep suffices, even for literal label translations.
	onlyKeep := *prior
	onlyKeep.Keep = now.Keep
	changed, err := prepareTranslationUnitInput(u, &onlyKeep)
	if err != nil || changed.Text != current.Text || !slices.Equal(changed.Values, current.Values) {
		return nil, fmt.Errorf("changes beyond keep protection")
	}
	before, err := literalSourceSpans(u, prior, old)
	if err != nil {
		return nil, err
	}
	after, err := literalSourceSpans(u, now, current)
	if err != nil {
		return nil, err
	}
	replacements := make(map[string]string, len(old.Tokens))
	j := 0
	for i, span := range before {
		switch {
		case j < len(after) && after[j].start < span.end:
			if span != after[j] || old.Values[i] != current.Values[j] {
				return nil, fmt.Errorf("changed protected binding at source byte %d", span.start)
			}
			replacements[old.Tokens[i]] = current.Tokens[j]
			j++
		case span.kind == protectedGlossaryOrKeep && slices.Contains(prior.Keep, old.Values[i]) &&
			!slices.Contains(now.Keep, old.Values[i]) && string(u.Source[span.start:span.end]) == old.Values[i]:
			replacements[old.Tokens[i]] = old.Values[i]
		default:
			return nil, fmt.Errorf("non-keep protection removed at source byte %d", span.start)
		}
	}
	unknown := false
	replace := func(token string) string {
		if value, ok := replacements[token]; ok {
			return value
		}
		unknown = true
		return token
	}
	if j != len(current.Tokens) || len(replacements) != len(old.Tokens) ||
		translationTokenRE.ReplaceAllStringFunc(old.Text, replace) != current.Text {
		return nil, fmt.Errorf("inexact current protected source mapping")
	}
	baseline := translationTokenRE.ReplaceAllStringFunc(string(raw), replace)
	if unknown {
		return nil, fmt.Errorf("unbound protected token")
	}
	return []byte(baseline), nil
}
