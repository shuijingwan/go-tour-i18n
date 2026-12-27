package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
)

type retryHandoffImportMember struct {
	bundle, manifestBytes, originalResult []byte
	manifest                              GenerationBundleManifest
	outputs                               map[string][]byte
}

// GenerationImportError reports a proved import boundary. Untyped errors
// after entering a publisher must still be treated as unknown.
type GenerationImportError struct {
	Mutation string
	Err      error
}

func (e *GenerationImportError) Error() string { return e.Err.Error() }
func (e *GenerationImportError) Unwrap() error { return e.Err }

// RetryHandoffImportError retains the grouped import API and successful prefix.
type RetryHandoffImportError = GenerationImportError

// ImportRetryHandoffOutputDirectory validates the whole request before writing
// and then uses the normal single-member publisher, in Handoff order. Only
// successful publications are returned. A publisher error may have mutated
// formal state and requires inspection before any further import.
func ImportRetryHandoffOutputDirectory(root string, c *Catalog, data []byte, provider, model, inputDir string) ([]GenerationImportResult, error) {
	h, bundles, err := ReadRetryHandoff(data)
	if err != nil {
		return nil, &RetryHandoffImportError{Mutation: "none", Err: fmt.Errorf("retry handoff preparation mutation=none: %w", err)}
	}
	members, check, err := prepareRetryHandoffImport(root, c, h, bundles, provider, model, inputDir)
	if err != nil {
		return nil, &RetryHandoffImportError{Mutation: "none", Err: fmt.Errorf("retry handoff preparation imported=0 unattempted=%d mutation=none: %w", len(h.Members), err)}
	}
	var imported []GenerationImportResult
	for i, member := range members {
		id := retryUnitID(member.manifest)
		remaining := len(members) - i - 1
		if err := check(member); err != nil {
			mutation := "none"
			if i > 0 {
				mutation = "known"
			}
			return imported, &RetryHandoffImportError{Mutation: mutation, Err: fmt.Errorf("retry handoff stopped before publication: imported=%d failed_unit=%s unattempted=%d mutation=%s: %w", i, id, remaining, mutation, err)}
		}
		result, err := installGenerationOutputs(root, member.manifest, member.bundle, member.manifestBytes, provider, model, member.outputs)
		if err != nil {
			return imported, &RetryHandoffImportError{Mutation: "unknown", Err: fmt.Errorf("retry handoff publication stopped: imported=%d failed_unit=%s unattempted=%d mutation=unknown; preserve and inspect state before retrying: %w", i, id, remaining, err)}
		}
		imported = append(imported, *result)
	}
	return imported, nil
}

func prepareRetryHandoffImport(root string, c *Catalog, h RetryHandoff, bundles [][]byte, provider, model, inputDir string) ([]retryHandoffImportMember, func(retryHandoffImportMember) error, error) {
	if err := requireFormalGenerationIdentity(provider, model, h.BatchID); err != nil {
		return nil, nil, err
	}
	attempt := h.Members[0].Attempt
	expected := make([]GenerationBundleExpectedOutput, 0, len(h.Members))
	for _, m := range h.Members {
		if attempt < 2 || attempt > 999 || m.Attempt != attempt {
			return nil, nil, fmt.Errorf("retry handoff import requires one common attempt in 2..999")
		}
		expected = append(expected, m.ExpectedOutput)
	}
	outputFiles, err := readExactGenerationOutputDirectory(inputDir, expected)
	if err != nil {
		return nil, nil, err
	}

	var members []retryHandoffImportMember
	var check func(retryHandoffImportMember) error
	err = withReadonlyGenerationInputs(root, c, func(scoped *Catalog) error {
		review, err := RequireUnifiedGlossaryReview(root, h.Locale)
		if err != nil {
			return err
		}
		common, err := prepareGenerationBundleCommon(root, scoped, h.Locale, h.BatchID)
		if err != nil {
			return err
		}
		formal := common.manifest
		if formal.TransportRecovery != nil {
			return fmt.Errorf("retry handoff import does not support recovery invocations")
		}
		if err := ensureNoGenerationImportPending(common.batchDir); err != nil {
			return err
		}
		base := path.Dir(common.manifestEntry.repositoryPath)
		refs, err := observeRetryImportInputs(root, scoped, base, formal, h)
		if err != nil {
			return err
		}
		for _, ref := range common.importRefs {
			if refs[ref.Path] != ref.SHA256 {
				return fmt.Errorf("retry handoff initial import evidence changed: %s", ref.Path)
			}
		}
		var prepared retryHandoffPreparation
		if common.importedFresh != nil {
			prepared.surfaceInputs, err = prepareGenerationBundleSurface(root, scoped, common)
			if err != nil {
				return err
			}
		}
		result, err := readSnapshotReferencedFile(root, base+"/result.json")
		if err != nil {
			return err
		}
		current, err := verifyRetryBatchResult(common.batchDir, scoped, formal, result, false)
		if err != nil {
			return err
		}
		historical := map[string]*RetranslationProcessResult{}
		needsPreflight := false
		for i, bundle := range bundles {
			m, files, err := readGenerationBundle(bundle)
			if err != nil {
				return err
			}
			id := retryUnitID(m)
			var ctx generationContext
			if err := decodeStrictBundleJSON(files["generation-context.json"], &ctx); err != nil {
				return err
			}
			_, whitespace := files[attemptWhitespaceMember]
			if _, approved := files[approvedIntervalSelectionMember]; approved {
				return fmt.Errorf("Unit %s: approved interval requires single Bundle import", id)
			}
			needsPreflight = needsPreflight || !ctx.FreshSurfaceRetry
			commentRetry := surfaceCommentRetryProjectionPresent(files, filepath.Base(m.ExpectedOutputs[0].BundlePath))
			options := GenerationBundleOptions{Locale: h.Locale, BatchID: h.BatchID, UnitID: id, ProtectedWhitespaceRepair: whitespace, FreshSurfaceRetry: ctx.FreshSurfaceRetry, candidateBytePolicy: &ctx.CandidateBytePolicy, frozenCommentRetry: &commentRetry, frozenLanguageFirst: isSurfaceLanguageFirst(ctx)}
			canonical, now, err := buildTranslationUnitGenerationBundle(root, scoped, options, common, &prepared)
			if err != nil {
				return fmt.Errorf("Unit %s: %w", id, err)
			}
			if now.Attempt != attempt || now.ExpectedOutputs[0] != expected[i] {
				return fmt.Errorf("Unit %s: current retry attempt/output does not match Handoff", id)
			}
			original := files["formal/retry/result.json"]
			old := historical[string(original)]
			if old == nil {
				old, err = verifyRetryBatchResult(common.batchDir, scoped, formal, original, true)
				if err != nil {
					return fmt.Errorf("Unit %s original retry result: %w", id, err)
				}
				historical[string(original)] = old
			}
			index := h.Members[i].Index - 1
			if index < 0 || index >= len(formal.Units) || formal.Units[index].UnitID != id || old.Units[index] != current.Units[index] {
				return fmt.Errorf("Unit %s: target retry result or membership changed", id)
			}
			if !bytes.Equal(original, result) {
				_, rebuilt, err := readGenerationBundle(canonical)
				if err != nil {
					return err
				}
				if !bytes.Equal(rebuilt["formal/retry/result.json"], result) {
					return fmt.Errorf("retry handoff result changed during preparation")
				}
				canonical, err = bindCanonicalRetryResult(now, rebuilt, original)
				if err != nil {
					return err
				}
			}
			if !bytes.Equal(canonical, bundle) {
				return fmt.Errorf("Unit %s: generation bundle is stale or non-canonical", id)
			}
			outputs := map[string][]byte{expected[i].BundlePath: outputFiles[filepath.Base(expected[i].BundlePath)]}
			if err := validateGenerationOutputSet(root, scoped, m, outputs, files); err != nil {
				return fmt.Errorf("Unit %s: %w", id, err)
			}
			if err := checkUninstalledRetry(root, m); err != nil {
				return err
			}
			if err := checkRetryHandoffHistory(common.batchDir, m); err != nil {
				return err
			}
			members = append(members, retryHandoffImportMember{bundle, files["manifest.json"], original, m, outputs})
		}
		if needsPreflight {
			if _, err := preflightRetranslationProcess(common.batchDir, scoped, common.glossary, formal); err != nil {
				return err
			}
		}
		if common.importedFresh != nil {
			fresh, err := prepareGenerationBundleSurface(root, scoped, common)
			if err != nil || !reflect.DeepEqual(fresh, prepared.surfaceInputs) {
				return fmt.Errorf("retry handoff import Surface authority changed: %v", err)
			}
		}
		for _, member := range prepared.members {
			if err := member.check(); err != nil {
				return fmt.Errorf("Unit %s: %w", retryUnitID(member.manifest), err)
			}
			for _, input := range member.inputs {
				if input.repositoryPath == "" {
					continue
				}
				hash := sum(input.data)
				if old, ok := refs[input.repositoryPath]; ok && old != hash {
					return fmt.Errorf("retry handoff input changed: %s", input.repositoryPath)
				}
				refs[input.repositoryPath] = hash
			}
		}
		if refs[base+"/result.json"] != sum(result) {
			return fmt.Errorf("retry handoff result changed during preparation")
		}

		// The readonly owner closes before publication. Expected writes touch
		// only new attempt paths and content-addressed archives. Reobserve the
		// bound inputs and independently authenticate each still-pending slot.
		check = func(member retryHandoffImportMember) error {
			for p, hash := range refs {
				if hash == "" {
					if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); !os.IsNotExist(err) {
						return fmt.Errorf("retry handoff input appeared: %s", p)
					}
				} else if _, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: p, SHA256: hash}); err != nil {
					return err
				}
			}
			rawEntries, err := os.ReadDir(filepath.Join(common.batchDir, "raw-responses"))
			if err != nil || len(rawEntries) != formal.UnitCount {
				return fmt.Errorf("retry handoff raw response inventory changed: %v", err)
			}
			now, err := RequireUnifiedGlossaryReview(root, h.Locale)
			if err != nil || now != review {
				return fmt.Errorf("retry handoff Glossary Review changed: %v", err)
			}
			if common.importedFresh != nil {
				id := retryUnitID(member.manifest)
				unit, err := c.Unit(id)
				if err != nil {
					return err
				}
				authority, err := currentTranslationAuthority(root, unit, h.Locale)
				if err != nil {
					return err
				}
				bound := false
				for _, input := range prepared.surfaceInputs {
					if input.path == "formal/current-source-authority/"+id+".txt" {
						bound = string(input.data) == authority+"\n"
						break
					}
				}
				if !bound {
					return fmt.Errorf("retry handoff current source authority changed: %s", id)
				}
			}
			if _, err := verifyRetryBatchResult(common.batchDir, c, formal, member.originalResult, true); err != nil {
				return err
			}
			if _, err := verifyRetryBatchResult(common.batchDir, c, formal, result, false); err != nil {
				return err
			}
			if err := checkUninstalledRetry(root, member.manifest); err != nil {
				return err
			}
			return checkRetryHandoffHistory(common.batchDir, member.manifest)
		}
		return nil
	})
	return members, check, err
}

func observeRetryImportInputs(root string, c *Catalog, base string, m *RetranslationBatchManifest, h RetryHandoff) (map[string]string, error) {
	refs := map[string]string{}
	initial := base + "/generation-imports/initial-manifest.json"
	observeReceipt := func(repoPath string, optional bool) error {
		data, err := readSnapshotReferencedFile(root, repoPath)
		if err != nil {
			if optional && os.IsNotExist(err) {
				refs[repoPath] = ""
				return nil
			}
			return err
		}
		var receipt GenerationResultBundleManifest
		if err := decodeStrictBundleJSON(data, &receipt); err != nil {
			return err
		}
		if !validSHA256(receipt.GenerationBundleSHA256) {
			return fmt.Errorf("invalid retry import predecessor archive SHA")
		}
		refs[repoPath] = sum(data)
		refs[importedGenerationArchive(m.Locale, receipt.GenerationBundleSHA256)] = receipt.GenerationBundleSHA256
		return nil
	}
	if err := observeReceipt(initial, true); err != nil {
		return nil, err
	}
	for _, r := range m.Units {
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, err
		}
		source, err := readSnapshotReferencedFile(root, u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil {
			return nil, fmt.Errorf("retry handoff source changed: %s", u.SourcePath)
		}
		refs[u.SourcePath] = sum(source)
		name := path.Base(r.InputPath)
		raw := base + "/raw-responses/" + name
		b, err := readSnapshotReferencedFile(root, raw)
		if err != nil {
			return nil, err
		}
		refs[raw] = sum(b)
		if r.GenerationOrigin != nil {
			for _, ref := range []GlossaryArchiveReference{r.GenerationOrigin.Bundle, r.GenerationOrigin.Result} {
				refs[ref.Path] = ref.SHA256
			}
		}
	}
	for _, member := range h.Members {
		if member.Attempt == 2 {
			continue
		}
		// Retry paths come from the canonical formal Unit, never the ZIP's
		// proposed install path. The builder then proves the exact attempt.
		if member.Index < 1 || member.Index > len(m.Units) {
			return nil, fmt.Errorf("retry handoff Unit outside batch")
		}
		name := path.Base(m.Units[member.Index-1].InputPath)
		ext := path.Ext(name)
		flat := name[:len(name)-len(ext)]
		predecessor := GenerationBundleManifest{
			TaskKind: "translation-unit-retry", Attempt: member.Attempt - 1,
			ExpectedOutputs: []GenerationBundleExpectedOutput{{BundlePath: "outputs/" + name}},
		}
		receipt := filepath.ToSlash(generationImportReceiptPath(filepath.FromSlash(base), predecessor))
		if err := observeReceipt(receipt, false); err != nil {
			return nil, err
		}
		raw := fmt.Sprintf("%s/retries/%s/attempt-%03d%s", base, flat, member.Attempt-1, ext)
		b, err := readSnapshotReferencedFile(root, raw)
		if err != nil {
			return nil, err
		}
		refs[raw] = sum(b)
	}
	return refs, nil
}
