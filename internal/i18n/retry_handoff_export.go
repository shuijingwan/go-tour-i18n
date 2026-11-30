package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

// RetryHandoffTarget selects one of the existing exporter modes explicitly.
type RetryHandoffTarget struct {
	UnitID string
	Mode   string
}

type preparedRetryHandoffMember struct {
	manifest GenerationBundleManifest
	inputs   []generationBundleInput
	check    func() error
}

type retryHandoffPreparation struct {
	surfaceInputs []generationBundleInput
	members       []preparedRetryHandoffMember
}

func prepareGenerationBundleSurface(root string, c *Catalog, common *generationBundleCommon) ([]generationBundleInput, error) {
	inputs, err := freshSurfaceGenerationInputs(root, c, common.manifest)
	if err != nil {
		return nil, err
	}
	if common.importedFresh != nil {
		if err := checkImportedFreshSurfaceInputs(root, common.manifest, common.importedFresh, inputs); err != nil {
			return nil, err
		}
	}
	return inputs, nil
}

// ExportRetryHandoffForUnits constructs new canonical members in one readonly
// invocation. Existing ZIPs still use ExportRetryHandoff's independent
// reconstruction, including its authenticated sibling-history rule.
func ExportRetryHandoffForUnits(root string, c *Catalog, locale, batchID string, attempt int, targets []RetryHandoffTarget) ([]byte, RetryHandoff, error) {
	if len(targets) == 0 || len(targets) > MaxRetranslationExportLimit || attempt < 2 || attempt > 999 {
		return nil, RetryHandoff{}, fmt.Errorf("retry handoff requires 1..%d targets and --attempt in 2..999", MaxRetranslationExportLimit)
	}
	seen := make(map[string]bool, len(targets))
	needsPreflight := false
	for _, t := range targets {
		if t.UnitID == "" || seen[t.UnitID] {
			return nil, RetryHandoff{}, fmt.Errorf("empty or duplicate retry handoff Unit %q", t.UnitID)
		}
		seen[t.UnitID] = true
		switch t.Mode {
		case "ordinary", "ws1":
			needsPreflight = true
		case "fresh-surface":
		default:
			return nil, RetryHandoff{}, fmt.Errorf("unknown retry handoff mode %q", t.Mode)
		}
	}
	if c == nil {
		return nil, RetryHandoff{}, fmt.Errorf("generation bundle catalog is required")
	}

	var handoff []byte
	var manifest RetryHandoff
	var checkPublicationInputs func() error
	err := withReadonlyGenerationInputs(root, c, func(scoped *Catalog) error {
		common, err := prepareGenerationBundleCommon(root, scoped, locale, batchID)
		if err != nil {
			return err
		}
		formal := common.manifest
		if err := ensureNoGenerationImportPending(common.batchDir); err != nil {
			return err
		}
		sources := map[string][]byte{}
		for _, record := range formal.Units {
			u, err := scoped.Unit(record.UnitID)
			if err != nil {
				return err
			}
			disk, ok := sources[u.SourcePath]
			if !ok {
				disk, err = readSnapshotReferencedFile(root, u.SourcePath)
				if err != nil {
					return err
				}
				sources[u.SourcePath] = disk
			}
			if err := validateSnapshotSourceIdentity(scoped, u, disk); err != nil {
				return err
			}
		}
		var prepared retryHandoffPreparation
		if common.importedFresh != nil {
			prepared.surfaceInputs, err = prepareGenerationBundleSurface(root, scoped, common)
			if err != nil {
				return err
			}
		}
		var bundles [][]byte
		total := int64(0)
		for _, t := range targets {
			options := GenerationBundleOptions{Locale: locale, BatchID: batchID, UnitID: t.UnitID, ProtectedWhitespaceRepair: t.Mode == "ws1", FreshSurfaceRetry: t.Mode == "fresh-surface"}
			data, member, err := buildTranslationUnitGenerationBundle(root, scoped, options, common, &prepared)
			if err != nil {
				return fmt.Errorf("retry handoff Unit %s: %w", t.UnitID, err)
			}
			if member.Attempt != attempt || retryUnitID(member) != t.UnitID {
				return fmt.Errorf("retry handoff Unit %s next attempt is %d, requested %d", t.UnitID, member.Attempt, attempt)
			}
			manifestBytes, err := json.MarshalIndent(member, "", "  ")
			if err != nil {
				return err
			}
			// The canonical manifest ends with a newline.
			total, err = addRetryHandoffReconstructedInput(total, int64(len(manifestBytes))+1, member.Files)
			if err != nil {
				return err
			}
			bundles = append(bundles, data)
		}
		data, h, err := packRetryHandoff(bundles)
		if err != nil {
			return err
		}
		if _, _, err := ReadRetryHandoff(data); err != nil {
			return err
		}

		// Freshly establish the shared facts after all constituent construction
		// and integrity work. No old complete CURRENT verdict crosses this gate.
		fresh, err := prepareGenerationBundleCommon(root, scoped, locale, batchID)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(common, fresh) {
			return fmt.Errorf("retry handoff shared batch inputs changed")
		}
		if common.importedFresh != nil {
			inputs, err := prepareGenerationBundleSurface(root, scoped, fresh)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(prepared.surfaceInputs, inputs) {
				return fmt.Errorf("retry handoff fresh Surface authority changed")
			}
		}
		if needsPreflight {
			// Same whole-batch raw/protected-input preparation as the ordinary
			// and WS1 CURRENT verifier, shared by all those constituents.
			if _, err := preflightRetranslationProcess(common.batchDir, scoped, fresh.glossary, formal); err != nil {
				return err
			}
		}

		repoInputs := sources
		for _, member := range prepared.members {
			if err := member.check(); err != nil {
				return fmt.Errorf("retry handoff Unit %s: %w", retryUnitID(member.manifest), err)
			}
			for _, input := range member.inputs {
				if input.repositoryPath == "" {
					continue
				}
				if previous, ok := repoInputs[input.repositoryPath]; ok && !bytes.Equal(previous, input.data) {
					return fmt.Errorf("retry handoff repository input changed between members: %s", input.repositoryPath)
				}
				repoInputs[input.repositoryPath] = input.data
			}
		}
		base := filepath.ToSlash(filepath.Dir(common.manifestEntry.repositoryPath))
		result := repoInputs[base+"/result.json"]
		for _, historical := range []bool{true, false} {
			if _, err := verifyRetryBatchResult(common.batchDir, scoped, formal, result, historical); err != nil {
				return err
			}
		}
		// Close byte and attempt-slot observations after the readonly owner's
		// aggregate guard, without carrying its Catalog or a currentness verdict.
		checkPublicationInputs = func() error {
			for path, want := range repoInputs {
				got, err := readSnapshotReferencedFile(root, path)
				if err != nil || !bytes.Equal(got, want) {
					return fmt.Errorf("retry handoff repository input changed: %s: %v", path, err)
				}
			}
			if err := checkFrozenRepresentationReferences(root, common.importRefs); err != nil {
				return err
			}
			for _, member := range prepared.members {
				if err := checkUninstalledRetry(root, member.manifest); err != nil {
					return err
				}
				if err := checkRetryHandoffHistory(common.batchDir, member.manifest); err != nil {
					return err
				}
			}
			return nil
		}
		handoff, manifest = data, h
		return nil
	})
	if err != nil {
		return nil, RetryHandoff{}, err
	}
	if err := checkPublicationInputs(); err != nil {
		return nil, RetryHandoff{}, err
	}
	return handoff, manifest, nil
}

// The checked path and receipt are the same pair used by standalone CURRENT.
func checkUninstalledRetry(root string, m GenerationBundleManifest) error {
	if retryUnitID(m) == "" {
		return fmt.Errorf("retry requires exactly one target")
	}
	batchDir := filepath.Join(root, "data", "retranslation-runs", m.Locale, m.BatchID)
	if err := ensureNoGenerationImportPending(batchDir); err != nil {
		return err
	}
	for _, path := range []string{filepath.Join(batchDir, filepath.FromSlash(m.ExpectedOutputs[0].InstallPath)), generationImportReceiptPath(batchDir, m)} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return fmt.Errorf("retry output or provenance already exists: %s", path)
		}
	}
	return nil
}

func checkRetryHandoffHistory(batchDir string, m GenerationBundleManifest) error {
	raw := filepath.FromSlash(m.ExpectedOutputs[0].InstallPath)
	dir := filepath.Join(batchDir, filepath.Dir(raw))
	if m.Attempt == 2 {
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) || (err == nil && len(entries) == 0) {
			return nil
		}
		return fmt.Errorf("unexpected retry history for %s: %v", retryUnitID(m), err)
	}
	return validateRetryAttemptSequenceForExtension(dir, m.Attempt-1, m.Attempt-1, filepath.Ext(raw))
}
