package i18n

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
)

var whitespaceBridgeImplementationPaths = []string{
	"internal/i18n/whitespace_same_unit_bridge.go", "internal/sitecontent/whitespace_same_unit_bridge.go",
	"internal/i18n/attempt_whitespace_codec.go", "internal/i18n/attempt_whitespace_workflow.go", "internal/sitecontent/attempt_whitespace.go",
	"internal/sitecontent/page_replacement.go", "internal/sitecontent/comment_revision_transport.go", "internal/sitecontent/semantic_role.go", "internal/languageview/semantic_role.go",
}

func observeWhitespaceBridgeImplementation(read func(string) ([]byte, error)) error {
	for _, path := range whitespaceBridgeImplementationPaths {
		if _, err := read(path); err != nil {
			return err
		}
	}
	return nil
}

// The existing exact-attempt reader supplies the historical decoder. The
// independent QC bridge, never WS1, owns the new ordinary editing capability.
func whitespaceSameUnitBridgeOutput(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw, reviewed []byte, files map[string][]byte, observe func(string) ([]byte, error)) (TranslationUnitAdapter, []byte, []byte, error) {
	if err := sameUnitBridgeRepresentationUnambiguous(files, r); err != nil {
		return nil, nil, nil, err
	}
	return whitespaceRevisionOrigin(root, c, m, r, attempt, rawPath, raw, reviewed, files[attemptWhitespaceMember], observe)
}

// Shared source-owned construction, without QC or Surface semantic authority.
// The caller independently verifies its revision authority and editing scope.
func whitespaceRevisionOrigin(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw, reviewed, expectedCodec []byte, observe func(string) ([]byte, error)) (TranslationUnitAdapter, []byte, []byte, error) {
	if attempt <= 1 || r.UnitKind != UnitKindPage {
		return nil, nil, nil, fmt.Errorf("WS1 origin requires passed retry Page")
	}
	imported, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
	if err != nil {
		return nil, nil, nil, err
	}
	if !bytes.Equal(imported[attemptWhitespaceMember], expectedCodec) {
		return nil, nil, nil, fmt.Errorf("WS1 bridge unrelated invocation")
	}
	if err := sameUnitBridgeRepresentationUnambiguous(imported, r); err != nil {
		return nil, nil, nil, err
	}
	p, err := whitespaceAttemptFromFiles(root, c, m, r, attempt, imported)
	if err != nil || p == nil {
		return nil, nil, nil, fmt.Errorf("WS1 bridge codec unavailable: %v", err)
	}
	got, err := p.Restore(string(raw))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), reviewed) || sum(reviewed) != p.codec.RepairedCandidateSHA256 {
		return nil, nil, nil, fmt.Errorf("WS1 bridge passed raw/candidate mismatch: %v", err)
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	for _, ref := range []GlossaryArchiveReference{receipt, archive, p.codec.OriginImport, p.codec.OriginArchive, p.codec.PreviousImport, p.codec.PreviousArchive,
		{Path: base + "manifest.json", SHA256: p.codec.ManifestSHA256}, {Path: base + r.InputPath, SHA256: r.InputSHA256}, {Path: r.SourcePath, SHA256: r.SourceSHA256}} {
		b, err := observe(ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return nil, nil, nil, fmt.Errorf("WS1 bridge dependency drift: %s", ref.Path)
		}
	}
	// Bind the immutable validation histories used by the existing codec reader.
	name := filepath.Base(r.InputPath)
	flat := strings.TrimSuffix(name, filepath.Ext(name))
	for _, name := range []string{"origin-validation.json", "previous-validation.json"} {
		var v RetranslationValidation
		if err := decodeStrictBundleJSON(imported[attemptWhitespacePrefix+name], &v); err != nil {
			return nil, nil, nil, err
		}
		path := base + "retries/" + flat + fmt.Sprintf("/attempt-%03d-validation.json", v.Attempt)
		b, err := observe(path)
		if err != nil || !bytes.Equal(b, imported[attemptWhitespacePrefix+name]) {
			return nil, nil, nil, fmt.Errorf("WS1 bridge validation history drift")
		}
	}
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, nil, nil, err
	}
	if u.Kind != r.UnitKind || u.SourcePath != r.SourcePath || u.SourceSHA256 != r.SourceSHA256 {
		return nil, nil, nil, fmt.Errorf("WS1 bridge source adapter mismatch")
	}
	origin := imported[attemptWhitespacePrefix+"origin-raw.article"]
	owner := u.Adapter
	if m.ProtectionMode == currentRevisionProtection {
		var original RetranslationValidation
		if err := decodeStrictBundleJSON(imported[attemptWhitespacePrefix+"origin-validation.json"], &original); err != nil {
			return nil, nil, nil, err
		}
		originalFiles, _, _, err := whitespaceInvocation(root, m, r, original.Attempt, original.RawResponsePath, origin)
		if err != nil {
			return nil, nil, nil, err
		}
		g, err := LoadGlossary(root, m.Locale)
		if err != nil {
			return nil, nil, nil, err
		}
		p, err := readCurrentRevisionDecoder(c, g, r, originalFiles)
		if err != nil {
			return nil, nil, nil, err
		}
		owner = p.Adapter
	} else if r.RevisionFeedbackSource == "surface_review" {
		// The WS1 origin is a sealed bounded Surface response. Compose
		// its private ordinary mapping before applying the proved deletion.
		var original RetranslationValidation
		if err := decodeStrictBundleJSON(imported[attemptWhitespacePrefix+"origin-validation.json"], &original); err != nil {
			return nil, nil, nil, err
		}
		originalFiles, _, _, err := whitespaceInvocation(root, m, r, original.Attempt, original.RawResponsePath, origin)
		if err != nil {
			return nil, nil, nil, err
		}
		owner, origin, _, err = surfaceSameUnitBridgeOutput(root, c, m.Locale, r, origin, imported[attemptWhitespacePrefix+"origin-candidate.article"], originalFiles, observe)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	factory, ok := owner.(WhitespaceSameUnitBridgeAdapter)
	if !ok {
		return nil, nil, nil, fmt.Errorf("WS1 bridge ordinary source adapter unavailable")
	}
	decoder, template, err := factory.BridgeWhitespaceRevision(origin, reviewed, p.codec.Repairs)
	if err != nil || decoder == nil {
		return nil, nil, nil, fmt.Errorf("WS1 ordinary source composition unavailable: %v", err)
	}
	got, err = decoder.Restore(string(template))
	if err != nil || !bytes.Equal(canonicalizeRetranslationArtifactEOF(got), reviewed) {
		return nil, nil, nil, fmt.Errorf("WS1 ordinary source composition changed reviewed candidate: %v", err)
	}
	return decoder, template, origin, err
}

func frozenWhitespaceBridgeOutput(root string, c *Catalog, g *Glossary, locale string, record RetranslationBatchUnit, s QualityCheckSnapshotUnit, binding SameUnitBridgeBinding, files map[string][]byte) (protectedTranslation, error) {
	read := func(path string) ([]byte, error) { return readSnapshotReferencedFile(root, path) }
	mb, err := read(binding.OriginalManifest.Path)
	if err != nil || sum(mb) != binding.OriginalManifest.SHA256 || !bytes.Equal(mb, files["formal/manifest.json"]) || sum(files[attemptWhitespaceMember]) != binding.TransportSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge manifest/codec drift")
	}
	m, err := decodeRetranslationManifest(mb)
	if err != nil {
		return protectedTranslation{}, err
	}
	var predecessor RetranslationBatchUnit
	for _, r := range m.Units {
		if r.UnitID == record.UnitID {
			predecessor = r
		}
	}
	if m.Locale != locale || m.BatchID != s.SelectedBatchID || predecessor.InputSHA256 != binding.FormalInputSHA256 || predecessor.InputSHA256 != record.InputSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge invocation mismatch")
	}
	raw, err := read(binding.Raw.Path)
	if err != nil || sum(raw) != binding.Raw.SHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge raw drift")
	}
	reviewed, err := read(s.CandidatePath)
	if err != nil || sum(reviewed) != s.CandidateSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge candidate drift")
	}
	vb, err := read(s.ValidationPath)
	if err != nil || sum(vb) != s.ValidationSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge validation drift")
	}
	u, err := c.Unit(record.UnitID)
	if err != nil {
		return protectedTranslation{}, err
	}
	v, err := decodeRetranslationValidation(vb, u)
	if err != nil || v.Status != "passed" || v.Attempt != s.Attempt || binding.Raw.Path != "data/retranslation-runs/"+locale+"/"+m.BatchID+"/"+v.RawResponsePath {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge selected attempt mismatch")
	}
	decoder, template, ancestor, err := whitespaceSameUnitBridgeOutput(root, c, m, predecessor, s.Attempt, v.RawResponsePath, raw, reviewed, files, read)
	if err == nil {
		decoder, template, err = restoreQCTeachingProjection(u, decoder, template, reviewed, binding)
	}
	if err != nil || !bytes.Equal(template, []byte(binding.Template)) || sum(template) != binding.TemplateSHA256 || sum(ancestor) != binding.OrdinaryAncestorSHA256 {
		return protectedTranslation{}, fmt.Errorf("frozen WS1 bridge reconstruction mismatch: %v", err)
	}
	text, tokens, err := decoder.ProtectedInput(g)
	return protectedTranslation{Text: text, Tokens: tokens, Adapter: decoder}, err
}
