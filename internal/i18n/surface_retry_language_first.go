package i18n

import (
	"errors"
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

const surfaceLanguageFirstInstruction = "Language-first ordinary Page retry. "

func isSurfaceLanguageFirst(context generationContext) bool {
	return strings.HasPrefix(context.Instruction, surfaceLanguageFirstInstruction)
}

type ordinaryRetrySpacingProver interface {
	ProveOrdinaryRetrySpacing(raw, restored, candidate []byte, defects []languageaudit.Diagnostic) ([]byte, error)
}

// New invocations choose their editor only after checking the current prose.
// A frozen comment member still uses the original projection constructor.
func selectSurfaceCommentRetry(root string, c *Catalog, g *Glossary, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, raw []byte, frozen *bool) (*CommentRevisionTransport, string, error) {
	projection, err := buildSurfaceCommentRetry(root, c, g, m, r, v, raw)
	if err != nil || (frozen != nil && *frozen) {
		return projection, "", err
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, "", err
	}
	candidate, err := readCompatibilityFile(root, path.Join("data/retranslation-runs", m.Locale, m.BatchID, v.CandidatePath))
	if err != nil || sum(candidate) != projection.CandidateSHA256 {
		return nil, "", fmt.Errorf("language-first predecessor candidate mismatch: %v", err)
	}
	audit, err := TranslationUnitLanguageAudit(root, c, u, m.Locale, candidate, g)
	if err != nil {
		return nil, "", fmt.Errorf("comment retry predecessor language audit: %w", err)
	}
	blocking := languageaudit.Blocking(audit)
	if blocking == nil {
		return projection, "", nil
	}
	var defects *languageaudit.DefectError
	prover, ok := u.Adapter.(ordinaryRetrySpacingProver)
	if !ok || !errors.As(blocking, &defects) {
		return nil, "", fmt.Errorf("ordinary Page retry lacks language edit proof: %w", blocking)
	}
	restored, err := u.Adapter.Restore(string(raw))
	if err != nil {
		return nil, "", err
	}
	witness, err := prover.ProveOrdinaryRetrySpacing(raw, restored, candidate, defects.Diagnostics)
	if err != nil {
		return nil, "", fmt.Errorf("ordinary Page retry cannot express the blocking language defects: %w", err)
	}
	witness = canonicalizeRetranslationArtifactEOF(witness)
	if err := validateRetranslationCandidateArtifact(witness); err != nil {
		return nil, "", err
	}
	if err := validateTranslationUnitRepresentation(root, c, u, m.Locale, witness, g); err != nil {
		return nil, "", err
	}
	before, beforeErr := ValidateTranslationUnitCommentCoverage(root, c, u, m.Locale, candidate)
	after, afterErr := ValidateTranslationUnitCommentCoverage(root, c, u, m.Locale, witness)
	if beforeErr == nil || beforeErr.Error() != v.Error || afterErr == nil || afterErr.Error() != v.Error || !reflect.DeepEqual(before, after) {
		return nil, "", fmt.Errorf("ordinary spacing proof changed the teaching-comment failure")
	}
	repaired, err := TranslationUnitLanguageAudit(root, c, u, m.Locale, witness, g)
	if err != nil {
		return nil, "", err
	}
	if err := languageaudit.Blocking(repaired); err != nil {
		return nil, "", fmt.Errorf("ordinary spacing proof did not clear the blocking language defects: %w", err)
	}
	instruction := surfaceLanguageFirstInstruction +
		"Edit ONLY formal/retry/predecessor-response" + path.Ext(r.InputPath) +
		". Repair only the listed deterministic prose spacing findings, preserving all other bytes and all ordinary protected tokens exactly and uniquely. Write only the expected UTF-8 protected response with exactly one final LF. Leave the opaque teaching comments intact for a later attempt. Keep the original Surface scope and the bound Page candidate byte policy. Normal Restore, active validation and independent re-QC remain mandatory. Follow these exact language audit findings.\n" +
		string(mustJSON(defects.Diagnostics))
	return nil, instruction, nil
}
