package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

var whitespaceFrozenMembers = []string{"origin-raw.article", "origin-candidate.article", "origin-validation.json", "previous-raw.article", "previous-validation.json"}

// Selected imported invocation material may be shared by Units in one current
// operation. It carries observed identities, not a currentness verdict.
type selectedImportedInvocation struct {
	receipt                GenerationResultBundleManifest
	manifest               GenerationBundleManifest
	files                  map[string][]byte
	receiptRef, archiveRef GlossaryArchiveReference
}

func readSelectedImportedInvocation(root, locale, path string) (*selectedImportedInvocation, error) {
	b, err := readCompatibilityFile(root, path)
	if err != nil {
		return nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := decodeStrictBundleJSON(b, &receipt); err != nil {
		return nil, err
	}
	if !validSHA256(receipt.GenerationBundleSHA256) {
		return nil, fmt.Errorf("invalid imported Generation archive identity")
	}
	archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
	archive, err := readCompatibilityFile(root, archivePath)
	if err != nil {
		return nil, err
	}
	gm, files, err := readGenerationBundle(archive)
	if err != nil {
		return nil, err
	}
	if err := checkImportedGenerationIdentity(receipt, gm, archive, files); err != nil {
		return nil, err
	}
	return &selectedImportedInvocation{receipt: receipt, manifest: gm, files: files,
		receiptRef: GlossaryArchiveReference{Path: path, SHA256: sum(b)},
		archiveRef: GlossaryArchiveReference{Path: archivePath, SHA256: sum(archive)}}, nil
}

func selectedInvocationReceiptPath(dir string, r RetranslationBatchUnit, attempt int) string {
	request := GenerationBundleManifest{Attempt: attempt}
	if attempt > 1 {
		request.TaskKind = "translation-unit-retry"
		request.ExpectedOutputs = []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}
	}
	return generationImportReceiptPath(dir, request)
}

// Exact invocation lookup, never latest state or marker-based authorization.
func whitespaceInvocation(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw []byte, shared ...map[string]*selectedImportedInvocation) (map[string][]byte, GlossaryArchiveReference, GlossaryArchiveReference, error) {
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	path, err := repositoryRelativePath(root, selectedInvocationReceiptPath(dir, r, attempt))
	if err != nil {
		return nil, GlossaryArchiveReference{}, GlossaryArchiveReference{}, err
	}
	var invocation *selectedImportedInvocation
	if len(shared) > 0 {
		invocation = shared[0][path]
	}
	if invocation == nil {
		invocation, err = readSelectedImportedInvocation(root, m.Locale, path)
		if err != nil {
			return nil, GlossaryArchiveReference{}, GlossaryArchiveReference{}, err
		}
		if len(shared) > 0 && shared[0] != nil {
			shared[0][path] = invocation
		}
	}
	receipt, gm, files := invocation.receipt, invocation.manifest, invocation.files
	manifest, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil || !bytes.Equal(manifest, files["formal/manifest.json"]) || sum(files["formal/inputs/"+filepath.Base(r.InputPath)]) != r.InputSHA256 || gm.Locale != m.Locale || gm.BatchID != m.BatchID || gm.Attempt != attempt || gm.UnitKind != r.UnitKind || (attempt > 1 && (gm.TaskKind != "translation-unit-retry" || len(gm.ExpectedOutputs) != 1)) {
		return nil, GlossaryArchiveReference{}, GlossaryArchiveReference{}, fmt.Errorf("whitespace attempt import/batch identity mismatch")
	}
	matched := 0
	for _, out := range gm.ExpectedOutputs {
		if out.UnitID == r.UnitID && out.InstallPath == rawPath {
			for _, f := range receipt.Outputs {
				if f == NewTransportBundleFile(out.BundlePath, "", raw) {
					matched++
				}
			}
		}
	}
	disk, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rawPath)))
	if err != nil || !bytes.Equal(disk, raw) || matched != 1 {
		return nil, GlossaryArchiveReference{}, GlossaryArchiveReference{}, fmt.Errorf("whitespace attempt original raw/provenance mismatch")
	}
	if m.ProtectionMode == currentRevisionProtection && attempt > 1 && files[attemptWhitespaceMember] == nil {
		if _, _, err := currentRevisionRetryOrigin(root, m, r, files, shared...); err != nil {
			return nil, GlossaryArchiveReference{}, GlossaryArchiveReference{}, err
		}
	}
	return files, invocation.receiptRef, invocation.archiveRef, nil
}

// Ordinary retries retain the initial editor and its original reviewed input.
// The separate previous-attempt response is the editable retry baseline. An
// internally rehashed retry archive cannot substitute a different source map.
func currentRevisionRetryOrigin(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, files map[string][]byte, shared ...map[string]*selectedImportedInvocation) (GlossaryArchiveReference, GlossaryArchiveReference, error) {
	name := filepath.Base(r.InputPath)
	rawPath := "raw-responses/" + name
	raw, err := readSnapshotReferencedFile(root, "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/"+rawPath)
	if err != nil {
		return GlossaryArchiveReference{}, GlossaryArchiveReference{}, err
	}
	initial, receipt, archive, err := whitespaceInvocation(root, m, r, 1, rawPath, raw, shared...)
	if err != nil {
		return receipt, archive, err
	}
	for _, path := range []string{currentRevisionMember(r.UnitID), currentRevisionReferences,
		"formal/protected-candidates/" + name, "formal/candidates/" + name,
		"formal/predecessors/" + r.PreviousSnapshotID + "/manifest.json",
		"formal/predecessors/" + r.PreviousSnapshotID + "/validation/" + name + ".json"} {
		if len(initial[path]) == 0 || !bytes.Equal(initial[path], files[path]) {
			return receipt, archive, fmt.Errorf("revision predecessor/finding input changed: %s", path)
		}
	}
	return receipt, archive, nil
}

func whitespaceValidation(root string, unit *TranslationUnit, m *RetranslationBatchManifest, r RetranslationBatchUnit, data []byte) (*RetranslationValidation, error) {
	v, err := decodeRetranslationValidation(data, unit)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(r.InputPath)
	flat, ext := strings.TrimSuffix(name, filepath.Ext(name)), filepath.Ext(name)
	attempt, err := retryValidationAttemptForExtension(v.RawResponsePath, flat, ext)
	if err != nil || attempt != v.Attempt || v.SchemaVersion != retranslationProcessSchemaVersion || v.Locale != m.Locale || v.BatchID != m.BatchID || v.UnitID != r.UnitID || v.UnitKind != r.UnitKind || v.SourceSHA256 != r.SourceSHA256 || v.InputPath != r.InputPath || (v.Status != "validation_failed" && v.Status != "restore_failed") {
		return nil, fmt.Errorf("whitespace attempt validation binding mismatch")
	}
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	for _, path := range []string{filepath.Join(dir, "validation", flat+".json"), filepath.Join(dir, "retries", flat, fmt.Sprintf("attempt-%03d-validation.json", attempt))} {
		b, err := os.ReadFile(path)
		if err == nil && bytes.Equal(b, data) {
			return v, nil
		}
	}
	return nil, fmt.Errorf("whitespace attempt validation is not exact current/immutable history evidence")
}

// Rebuild solely from exact frozen origin + source-owned coordinates. No
// historical candidate/PASS is selected through a mutable current pointer.
func buildWhitespaceAttempt(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, files map[string][]byte) (*attemptWhitespaceResponse, error) {
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, err
	}
	if attempt < 2 || m.TransportRecovery != nil || u.Kind != UnitKindPage || u.SourcePath != r.SourcePath || u.SourceSHA256 != r.SourceSHA256 || sum(u.Source) != r.SourceSHA256 {
		return nil, fmt.Errorf("whitespace attempt Unit/source mismatch")
	}
	source, err := readCompatibilityFile(root, u.SourcePath)
	if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil || m.ArtifactEOF != retranslationArtifactEOFSingleLF {
		return nil, fmt.Errorf("whitespace attempt fresh source/EOF identity mismatch")
	}
	g, err := LoadGlossary(root, m.Locale)
	if err != nil {
		return nil, err
	}
	base, err := prepareTranslationUnitInput(u, g)
	if err != nil {
		return nil, err
	}
	input, err := readCompatibilityFile(root, filepath.ToSlash(filepath.Join("data/retranslation-runs", m.Locale, m.BatchID, r.InputPath)))
	if err != nil || sum(input) != r.InputSHA256 || !bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(base.Text))) || len(base.Tokens) != r.ProtectedTokenCount {
		return nil, fmt.Errorf("whitespace attempt formal input/decoder mismatch")
	}
	if r.GenerationOrigin != nil || r.RevisionFeedbackSource == CurrentValidationRevisionFeedback {
		return nil, fmt.Errorf("protected-response representation cannot express this validation repair: unsupported original decoder")
	}
	for _, name := range whitespaceFrozenMembers {
		if _, ok := files[attemptWhitespacePrefix+name]; !ok {
			return nil, fmt.Errorf("whitespace attempt missing %s", name)
		}
	}
	originRaw, originCandidate := files[attemptWhitespacePrefix+whitespaceFrozenMembers[0]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[1]]
	originData, previousRaw, previousData := files[attemptWhitespacePrefix+whitespaceFrozenMembers[2]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[3]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[4]]
	origin, err := whitespaceValidation(root, u, m, r, originData)
	if err != nil {
		return nil, err
	}
	previous, err := whitespaceValidation(root, u, m, r, previousData)
	if err != nil {
		return nil, err
	}
	if previous.Attempt+1 != attempt || origin.Attempt > previous.Attempt || origin.Status != "validation_failed" || origin.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return nil, fmt.Errorf("whitespace codec wrong attempt/origin")
	}
	originFiles, oi, oa, err := whitespaceInvocation(root, m, r, origin.Attempt, origin.RawResponsePath, originRaw)
	if err != nil {
		return nil, err
	}
	previousFiles, pi, pa, err := whitespaceInvocation(root, m, r, previous.Attempt, previous.RawResponsePath, previousRaw)
	if err != nil {
		return nil, err
	}
	if origin.Attempt != previous.Attempt {
		var parent attemptWhitespaceCodec
		if err := decodeStrictBundleJSON(previousFiles[attemptWhitespaceMember], &parent); err != nil || parent.Schema != attemptWhitespaceSchema || parent.Identity != parent.identity() || parent.Locale != m.Locale || parent.BatchID != m.BatchID || parent.Attempt != previous.Attempt || parent.OriginalRawSHA256 != sum(originRaw) || parent.OriginalCandidateSHA256 != sum(originCandidate) || parent.OriginalValidationSHA256 != sum(originData) || !reflect.DeepEqual(parent.Record, r) {
			return nil, fmt.Errorf("whitespace attempt cannot change its immutable origin")
		}
		if previous.Status == "validation_failed" && !strings.HasPrefix(previous.Error, "candidate has trailing whitespace at line ") {
			return nil, fmt.Errorf("whitespace-only codec cannot repair a non-whitespace validation failure")
		}
	}
	decoder := base
	sealedDecoder := false
	// Bind the response decoder to the origin invocation rather than the
	// previous retry or the current batch's protected source input.
	archivedLineage, archived := originFiles["formal/representation-lineage/"+r.UnitID+".json"]
	if m.ProtectionMode == currentRevisionProtection {
		decoder, err = readCurrentRevisionDecoder(c, g, r, originFiles)
		if err != nil {
			return nil, err
		}
		sealedDecoder = true
	} else if r.RepresentationBridge != nil {
		if r.RevisionFeedbackSource != "quality_check" || archived {
			return nil, fmt.Errorf("whitespace repair requires the exact imported ordinary bridge")
		}
		inputs, err := snapshotPassedBridgeInputs(root, c, m, *r.RepresentationBridge)
		if err != nil {
			return nil, err
		}
		for _, input := range inputs {
			if !bytes.Equal(originFiles[input.path], input.data) {
				return nil, fmt.Errorf("whitespace repair initial bridge input changed: %s", input.path)
			}
		}
		decoder, err = frozenBridgeOutput(root, c, g, m.Locale, r)
		if err != nil {
			return nil, err
		}
		sealedDecoder = true
	} else if r.RevisionFeedbackSource == "surface_review" {
		// The imported Surface projection, not its predecessor's raw,
		// owns the actual failed response.
		if origin.Attempt != 1 || originFiles[surfaceBridgeMember(r.UnitID)] == nil {
			return nil, fmt.Errorf("whitespace repair requires the exact imported Surface origin")
		}
		surface, lineage, err := surfaceTransportOutput(root, c, m.Locale, r)
		if err != nil || lineage == nil {
			return nil, fmt.Errorf("whitespace repair sealed Surface decoder unavailable: %v", err)
		}
		decoder = surface
	} else if archived || hasInheritedBridgePredecessor(r) {
		inherited, lineage, err := inheritedBridgeOutput(root, c, g, m.Locale, r, m.BatchID)
		if err != nil {
			return nil, err
		}
		if archived != (lineage != nil) || (archived && !bytes.Equal(archivedLineage, mustJSON(lineage))) {
			return nil, fmt.Errorf("whitespace codec original representation lineage mismatch: %s", r.UnitID)
		}
		if lineage != nil {
			decoder = inherited
			sealedDecoder = true
		}
	}
	restored, failures := decoder.restore(string(originRaw))
	if len(failures) != 0 || !bytes.Equal(canonicalizeRetranslationArtifactEOF([]byte(restored)), originCandidate) {
		return nil, fmt.Errorf("whitespace codec original decoder/candidate mismatch")
	}
	if err := validateRetranslationCandidateArtifact(originCandidate); err == nil || err.Error() != origin.Error {
		return nil, fmt.Errorf("whitespace codec original failure mismatch")
	}
	inspectionAdapter, inspectionRaw := decoder.Adapter, originRaw
	if r.RevisionFeedbackSource == "surface_review" {
		// Reuse the source-owned inverse and verify its exact restoration.
		// No new Surface edit permission is granted by the WS1 codec.
		inspectionAdapter, inspectionRaw, _, err = surfaceSameUnitBridgeOutput(root, c, m.Locale, r, originRaw, originCandidate, originFiles, func(path string) ([]byte, error) {
			return readSnapshotReferencedFile(root, path)
		})
		if err != nil {
			return nil, err
		}
	}
	inspector, ok := inspectionAdapter.(StructuralWhitespaceInspector)
	if !ok || originFiles[attemptWhitespaceMember] != nil {
		return nil, fmt.Errorf("protected-response representation cannot express this validation repair: unsupported original decoder")
	}
	repairs, representation, err := inspector.InspectStructuralWhitespace(inspectionRaw)
	if err != nil && sealedDecoder {
		// A source-owned ordinary bridge may retain an exact private scaffold
		// with changed opaque atom values. Its parser trace must still prove
		// the same physical coordinates and protected token metadata.
		if sealed, ok := inspectionAdapter.(interface {
			InspectSealedStructuralWhitespace([]byte) ([]StructuralWhitespaceRepair, string, error)
		}); ok {
			repairs, representation, err = sealed.InspectSealedStructuralWhitespace(inspectionRaw)
		}
	}
	if err != nil {
		return nil, err
	}
	manifestData, err := os.ReadFile(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID, "manifest.json"))
	if err != nil {
		return nil, err
	}
	glossary, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(m.Locale))
	if err != nil {
		return nil, err
	}
	// Imported historical readers use the frozen invocation glossary; current
	// exporter/import/process eligibility separately checks today's glossary.
	if frozen, ok := files["formal/glossary.yaml"]; ok {
		glossary = frozen
	}
	codec := attemptWhitespaceCodec{Schema: attemptWhitespaceSchema, Locale: m.Locale, BatchID: m.BatchID, Attempt: attempt, Record: r, ManifestSHA256: sum(manifestData), GlossarySHA256: sum(glossary), OriginalRepresentation: representation, OriginImport: oi, OriginArchive: oa, PreviousImport: pi, PreviousArchive: pa, OriginalRawSHA256: sum(originRaw), OriginalCandidateSHA256: sum(originCandidate), OriginalValidationSHA256: sum(originData), PreviousRawSHA256: sum(previousRaw), PreviousValidationSHA256: sum(previousData), Repairs: repairs}
	var expected bytes.Buffer
	pos := 0
	for _, repair := range repairs {
		expected.Write(originCandidate[pos:repair.Start])
		pos = repair.End
	}
	expected.Write(originCandidate[pos:])
	codec.RepairedCandidateSHA256 = sum(expected.Bytes())
	codec.Identity = codec.identity()
	return whitespaceResponse(codec, originCandidate, base.Adapter)
}

func whitespaceAttemptFromFiles(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, files map[string][]byte) (*attemptWhitespaceResponse, error) {
	b, present := files[attemptWhitespaceMember]
	if !present {
		return nil, nil
	}
	var frozen attemptWhitespaceCodec
	if err := decodeStrictBundleJSON(b, &frozen); err != nil {
		return nil, err
	}
	if frozen.Schema != attemptWhitespaceSchema || frozen.Locale != m.Locale || frozen.BatchID != m.BatchID || frozen.Attempt != attempt || !reflect.DeepEqual(frozen.Record, r) || frozen.Identity != frozen.identity() {
		return nil, fmt.Errorf("whitespace attempt codec identity/scope mismatch")
	}
	if !bytes.Equal(b, mustJSON(frozen)) {
		return nil, fmt.Errorf("non-canonical whitespace attempt codec")
	}
	p, err := buildWhitespaceAttempt(root, c, m, r, attempt, files)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(p.codec), mustJSON(frozen)) {
		return nil, fmt.Errorf("whitespace attempt codec source/coordinate/evidence drift")
	}
	text, _, _ := p.ProtectedInput(nil)
	if !bytes.Equal(files[attemptWhitespacePrefix+"response.article"], canonicalizeRetranslationArtifactEOF([]byte(text))) {
		return nil, fmt.Errorf("whitespace attempt supplied response mismatch")
	}
	allowed := map[string]bool{attemptWhitespaceMember: true, attemptWhitespacePrefix + "response.article": true}
	for _, name := range whitespaceFrozenMembers {
		allowed[attemptWhitespacePrefix+name] = true
	}
	for path := range files {
		if strings.HasPrefix(path, attemptWhitespacePrefix) && !allowed[path] {
			return nil, fmt.Errorf("unexpected whitespace attempt member")
		}
	}
	return p, nil
}

func importedWhitespaceAttempt(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, attempt int, rawPath string, raw []byte) (*attemptWhitespaceResponse, string, error) {
	if attempt <= 1 {
		return nil, "", nil
	}
	files, receipt, archive, err := whitespaceInvocation(root, m, r, attempt, rawPath, raw)
	if os.IsNotExist(err) && !bytes.Contains(raw, []byte("⟪GTI18N_WS1_")) {
		probe := GenerationBundleManifest{TaskKind: "translation-unit-retry", Attempt: attempt, ExpectedOutputs: []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + filepath.Base(r.InputPath)}}}
		_, missing := os.Lstat(generationImportReceiptPath(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID), probe))
		if os.IsNotExist(missing) {
			return nil, "", nil
		} // Only genuinely manual/legacy retries.
	}
	if err != nil {
		return nil, "", err
	}
	p, err := whitespaceAttemptFromFiles(root, c, m, r, attempt, files)
	if err != nil {
		return nil, "", err
	}
	if p == nil {
		if bytes.Contains(raw, []byte("⟪GTI18N_WS1_")) {
			return nil, "", fmt.Errorf("whitespace codec requires exact imported attempt")
		}
		return nil, "", nil
	}
	return p, receipt.SHA256 + "/" + archive.SHA256, nil
}

func prepareWhitespaceRetry(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, validation []byte, enabled bool) ([]generationBundleInput, error) {
	u, err := c.Unit(r.UnitID)
	if err != nil {
		return nil, err
	}
	if _, err := whitespaceValidation(root, u, m, r, validation); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(v.RawResponsePath)))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	var prior map[string][]byte
	trailing := v.Status == "validation_failed" && strings.HasPrefix(v.Error, "candidate has trailing whitespace at line ")
	if v.Attempt > 1 || (!enabled && trailing && (m.ProtectionMode == currentRevisionProtection || hasInheritedBridgePredecessor(r))) {
		prior, _, _, err = whitespaceInvocation(root, m, r, v.Attempt, v.RawResponsePath, raw)
		if err != nil {
			_, missing := os.Lstat(pageBoundaryImportReceiptPath(dir, r, v.Attempt))
			if !os.IsNotExist(err) || !os.IsNotExist(missing) {
				return nil, err
			}
		}
		if _, present := prior[attemptWhitespaceMember]; present {
			if !enabled {
				return nil, fmt.Errorf("protected-response representation cannot express this validation repair; exact attempt codec requires --protected-whitespace-repair")
			}
			if v.Status == "validation_failed" && !trailing {
				return nil, fmt.Errorf("whitespace-only codec cannot repair a non-whitespace validation failure")
			}
			if _, err := whitespaceAttemptFromFiles(root, c, m, r, v.Attempt, prior); err != nil {
				return nil, err
			}
			for _, name := range whitespaceFrozenMembers[:3] {
				files[attemptWhitespacePrefix+name] = prior[attemptWhitespacePrefix+name]
			}
		}
	}
	if len(files) == 0 {
		if !trailing {
			if enabled {
				return nil, fmt.Errorf("whitespace repair requires exact protected structural-whitespace failure")
			}
			return nil, nil
		}
		if !enabled {
			if m.ProtectionMode == currentRevisionProtection {
				g, err := LoadGlossary(root, m.Locale)
				if err != nil {
					return nil, err
				}
				p, err := readCurrentRevisionDecoder(c, g, r, prior)
				if err != nil {
					return nil, err
				}
				return nil, proveEditableWhitespaceResponse(root, m, r, v, raw, p)
			}
			if lineage, ok := prior["formal/representation-lineage/"+r.UnitID+".json"]; ok {
				return nil, proveImportedEditableWhitespace(root, c, m, r, v, raw, lineage)
			}
			inspector, ok := u.Adapter.(StructuralWhitespaceInspector)
			if !ok {
				if u.Kind == UnitKindPage && u.Adapter != nil {
					return nil, fmt.Errorf("source-owned structural whitespace proof unavailable")
				}
				return nil, nil
			}
			repairs, _, err := inspector.InspectStructuralWhitespace(raw)
			if err != nil {
				return nil, fmt.Errorf("protected-response representation cannot express this validation repair: %w", err)
			}
			for _, repair := range repairs {
				if repair.OpaqueLine {
					return nil, fmt.Errorf("protected-response representation cannot express this validation repair; use explicit --protected-whitespace-repair after contract gate")
				}
			}
			return nil, nil
		}
		if v.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
			return nil, fmt.Errorf("whitespace repair candidate path mismatch")
		}
		candidate, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(v.CandidatePath)))
		if err != nil {
			return nil, err
		}
		files[attemptWhitespacePrefix+whitespaceFrozenMembers[0]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[1]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[2]] = raw, candidate, validation
	}
	files[attemptWhitespacePrefix+whitespaceFrozenMembers[3]], files[attemptWhitespacePrefix+whitespaceFrozenMembers[4]] = raw, validation
	p, err := buildWhitespaceAttempt(root, c, m, r, v.Attempt+1, files)
	if err != nil {
		return nil, err
	}
	text, _, _ := p.ProtectedInput(nil)
	inputs := []generationBundleInput{{attemptWhitespaceMember, "", mustJSON(p.codec)}, {attemptWhitespacePrefix + "response.article", "", canonicalizeRetranslationArtifactEOF([]byte(text))}}
	for _, name := range whitespaceFrozenMembers {
		inputs = append(inputs, generationBundleInput{attemptWhitespacePrefix + name, "", files[attemptWhitespacePrefix+name]})
	}
	if r.RevisionFeedbackSource == "quality_check" {
		// Keep the selected inherited response lineage in the retry archive.
		// It is historical provenance, not the original whole-batch editor.
		archive, err := readCompatibilityReference(root, p.codec.OriginArchive)
		if err != nil {
			return nil, err
		}
		_, origin, err := readGenerationBundle(archive)
		if err != nil {
			return nil, err
		}
		member := "formal/representation-lineage/" + r.UnitID + ".json"
		if b, ok := origin[member]; ok {
			inputs = append(inputs, generationBundleInput{member, "", b})
		}
	}
	return inputs, nil
}

func proveImportedEditableWhitespace(root string, c *Catalog, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, raw, archivedLineage []byte) error {
	g, err := LoadGlossary(root, m.Locale)
	if err != nil {
		return err
	}
	p, lineage, err := inheritedBridgeOutput(root, c, g, m.Locale, r, m.BatchID)
	if err != nil {
		return err
	}
	if lineage == nil || !bytes.Equal(archivedLineage, mustJSON(lineage)) {
		return fmt.Errorf("ordinary retry imported representation lineage mismatch: %s", r.UnitID)
	}
	return proveEditableWhitespaceResponse(root, m, r, v, raw, p)
}

func proveEditableWhitespaceResponse(root string, m *RetranslationBatchManifest, r RetranslationBatchUnit, v *RetranslationValidation, raw []byte, p protectedTranslation) error {
	prover, ok := p.Adapter.(interface {
		ProveEditableStructuralWhitespace(raw, restored []byte) error
	})
	if !ok {
		return fmt.Errorf("ordinary retry decoder cannot prove editable whitespace: %s", r.UnitID)
	}
	restored, failures := p.restore(string(raw))
	candidate := []byte(restored)
	if m.ArtifactEOF == retranslationArtifactEOFSingleLF {
		candidate = canonicalizeRetranslationArtifactEOF(candidate)
	}
	if v.CandidatePath != "candidates/"+filepath.Base(r.InputPath) {
		return fmt.Errorf("ordinary retry whitespace candidate path mismatch: %s", r.UnitID)
	}
	saved, err := readCompatibilityFile(root, "data/retranslation-runs/"+m.Locale+"/"+m.BatchID+"/"+v.CandidatePath)
	if err != nil || len(failures) != 0 || !bytes.Equal(candidate, saved) || (v.CandidateSHA256 != "" && v.CandidateSHA256 != sum(saved)) {
		return fmt.Errorf("ordinary retry decoder does not restore the failed candidate: %s", r.UnitID)
	}
	if defect := validateRetranslationCandidateArtifact(saved); defect == nil || defect.Error() != v.Error {
		return fmt.Errorf("ordinary retry whitespace failed validation changed: %s", r.UnitID)
	}
	if err := prover.ProveEditableStructuralWhitespace(raw, []byte(restored)); err != nil {
		return fmt.Errorf("protected-response representation cannot express this validation repair: %w", err)
	}
	return nil
}
