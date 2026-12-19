package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// This is invocation-local Snapshot evidence, not a receipt, recovery action,
// or exemption for process/retry/revalidate. The archive remains immutable.
type snapshotApprovedPass struct {
	inputs             []generationBundleInput
	outputs            map[string]protectedTranslation
	observed           map[string]string
	predecessorMembers map[string]snapshotPredecessorMember
}

// Only Snapshot historical-PASS reconstruction separates resolver-only reads
// from the dependencies and members of the authenticated original invocation.
type snapshotApprovedDependencies struct {
	archive             map[string][]byte
	representationPaths map[string]bool
	current             map[string]string
}

func newSnapshotApprovedDependencies(archive map[string][]byte, files []TransportBundleFile) *snapshotApprovedDependencies {
	s := &snapshotApprovedDependencies{archive: archive, representationPaths: map[string]bool{}, current: map[string]string{}}
	for _, file := range files {
		if strings.HasPrefix(file.BundlePath, representationAuthorityMemberPrefix) {
			s.representationPaths[file.RepositoryPath] = true
		}
	}
	return s
}

func (s *snapshotApprovedDependencies) representationReferences(root string, machine *machineSelection) ([]GlossaryArchiveReference, error) {
	if s == nil {
		return machineAuthorityReferences(machine), nil
	}
	return s.machineReferences(root, machine, s.representationPaths)
}

func (s *snapshotApprovedDependencies) machineReferences(root string, machine *machineSelection, recorded map[string]bool) ([]GlossaryArchiveReference, error) {
	if machine.ctx.resolution == nil || machine.ctx.resolution.EventCatalog == nil {
		return machineAuthorityReferences(machine), nil
	}
	refs := machineRecordedAuthorityReferences(machine)
	for _, ref := range machine.ctx.resolution.SuccessorReferences {
		if recorded[ref.Path] {
			refs = append(refs, ref)
			continue
		}
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return nil, err
		}
		if prior, ok := s.current[ref.Path]; ok && prior != ref.SHA256 {
			return nil, fmt.Errorf("Snapshot event dependency changed during reconstruction: %s", ref.Path)
		}
		s.current[ref.Path] = ref.SHA256
	}
	return refs, nil
}

func (s *snapshotApprovedDependencies) approvedReferences(root, id string, machine *machineSelection) ([]GlossaryArchiveReference, error) {
	old, err := recoveryProofFromFiles(s.archive, id)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, fmt.Errorf("Snapshot historical approved proof missing: %s", id)
	}
	recorded := map[string]bool{}
	for _, ref := range old.Dependencies {
		recorded[ref.Path] = true
	}
	return s.machineReferences(root, machine, recorded)
}

func (s *snapshotApprovedDependencies) recheck(root string, observed map[string]string) error {
	for path, sha := range s.current {
		if _, err := readCompatibilityReference(root, GlossaryArchiveReference{Path: path, SHA256: sha}); err != nil {
			return err
		}
		if prior, ok := observed[path]; ok && prior != sha {
			return fmt.Errorf("Snapshot event dependency conflicts with observed evidence: %s", path)
		}
		observed[path] = sha
	}
	return nil
}

// The producer and adapter authorities may evolve; every semantic/evidence
// field is explicitly retained. Private runtime decoders are freshly built by
// revisionGenerationInputsAtPredecessor, never decoded from historical JSON.
type snapshotPredecessorSemanticBody struct {
	Schema                         string
	Locale                         string
	ContentPackage                 string
	PackageIdentity                string
	OrderedScope                   []string
	SnapshotManifest               GlossaryArchiveReference
	OldRepresentationIdentity      string
	ResponseRepresentationIdentity string
	CurrentRepresentationIdentity  string
	UnitID                         string
	CurrentSource                  GlossaryArchiveReference
	SourcePath                     string
	Snapshot                       QualityCheckSnapshotUnit
	Raw                            GlossaryArchiveReference
	OrdinaryRestore                bool
	RecoveryClass                  string
	Blocker                        string
	Reopen                         GlossaryArchiveReference
	ReopenIdentity                 string
	Selected                       []RetranslationBatchUnit
	OldRecord                      RetranslationBatchUnit
	CurrentInputSHA256             string
	Template                       string
	TemplateSHA256                 string
	Dependencies                   []GlossaryArchiveReference
}

func snapshotPredecessorSemantic(p *CurrentValidationPredecessor) snapshotPredecessorSemanticBody {
	return snapshotPredecessorSemanticBody{
		Schema:                         p.Schema,
		Locale:                         p.Locale,
		ContentPackage:                 p.ContentPackage,
		PackageIdentity:                p.PackageIdentity,
		OrderedScope:                   p.OrderedScope,
		SnapshotManifest:               p.SnapshotManifest,
		OldRepresentationIdentity:      p.OldRepresentationIdentity,
		ResponseRepresentationIdentity: p.ResponseRepresentationIdentity,
		CurrentRepresentationIdentity:  p.CurrentRepresentationIdentity,
		UnitID:                         p.UnitID,
		CurrentSource:                  p.CurrentSource,
		SourcePath:                     p.SourcePath,
		Snapshot:                       p.Snapshot,
		Raw:                            p.Raw,
		OrdinaryRestore:                p.OrdinaryRestore,
		RecoveryClass:                  p.RecoveryClass,
		Blocker:                        p.Blocker,
		Reopen:                         p.Reopen,
		ReopenIdentity:                 p.ReopenIdentity,
		Selected:                       p.Selected,
		OldRecord:                      p.OldRecord,
		CurrentInputSHA256:             p.CurrentInputSHA256,
		Template:                       p.Template,
		TemplateSHA256:                 p.TemplateSHA256,
		Dependencies:                   p.Dependencies,
	}
}

type snapshotPredecessorMember struct {
	path, historicalSHA, currentSHA string
}

func snapshotCurrentValidationPredecessorEquivalent(root string, old, current *CurrentValidationPredecessor, historical, fresh map[string][]byte) (map[string]snapshotPredecessorMember, error) {
	if !bytes.Equal(mustJSON(snapshotPredecessorSemantic(old)), mustJSON(snapshotPredecessorSemantic(current))) {
		return nil, fmt.Errorf("Snapshot historical predecessor semantic evidence changed")
	}
	for _, sha := range []string{old.ImplementationIdentity, current.ImplementationIdentity, old.CurrentAuthority, current.CurrentAuthority} {
		if !validSHA256(sha) {
			return nil, fmt.Errorf("Snapshot predecessor invalid producer/adapter identity")
		}
	}
	if len(old.ImplementationInputs) != len(currentValidationPredecessorImplementationPaths) || len(current.ImplementationInputs) != len(currentValidationPredecessorImplementationPaths) {
		return nil, fmt.Errorf("Snapshot predecessor implementation inventory changed")
	}
	members := map[string]snapshotPredecessorMember{}
	for i, path := range currentValidationPredecessorImplementationPaths {
		a, b := old.ImplementationInputs[i], current.ImplementationInputs[i]
		key := "formal/current-validation-predecessor-implementation/" + path
		if a.Path != path || b.Path != path || !validSHA256(a.SHA256) || !validSHA256(b.SHA256) {
			return nil, fmt.Errorf("Snapshot predecessor implementation path/hash invalid: %s", path)
		}
		ab, aok := historical[key]
		bb, bok := fresh[key]
		if !aok || !bok || sum(ab) != a.SHA256 || sum(bb) != b.SHA256 {
			return nil, fmt.Errorf("Snapshot predecessor implementation member binding changed: %s", path)
		}
		disk, err := readSnapshotReferencedFile(root, path)
		if err != nil || sum(disk) != b.SHA256 {
			return nil, fmt.Errorf("Snapshot predecessor current implementation changed: %s", path)
		}
		members[key] = snapshotPredecessorMember{path, a.SHA256, b.SHA256}
	}
	for _, ref := range current.Dependencies {
		if validateGenerationInstallPath(ref.Path) != nil || !validSHA256(ref.SHA256) {
			return nil, fmt.Errorf("Snapshot predecessor invalid dependency: %s", ref.Path)
		}
		if _, _, err := readHistoricalBridgeReference(root, current.Locale, ref); err != nil {
			return nil, err
		}
	}
	return members, nil
}

// Exact-current means both derived transports are exact, not just the
// approved proof. Producer-only predecessor drift must reach the full
// historical-PASS admission instead of falling back to an ordinary reader.
func snapshotPredecessorInputsExact(inputs []generationBundleInput, historical map[string][]byte) bool {
	relevant := func(path string) bool {
		return strings.HasPrefix(path, "formal/current-validation-predecessor-transport/") || strings.HasPrefix(path, "formal/current-validation-predecessor-implementation/")
	}
	current := map[string][]byte{}
	for _, in := range inputs {
		if relevant(in.path) {
			if _, duplicate := current[in.path]; duplicate {
				return false
			}
			current[in.path] = in.data
		}
	}
	for path, data := range historical {
		if !relevant(path) {
			continue
		}
		got, ok := current[path]
		if !ok || !bytes.Equal(got, data) {
			return false
		}
		delete(current, path)
	}
	return len(current) == 0
}

// Reconcile only complete typed-equivalent transports. Nothing is substituted
// until all transports and both member inventories have been checked.
func (s *snapshotApprovedPass) reconcilePredecessors(root string, historical map[string][]byte) error {
	const transport = "formal/current-validation-predecessor-transport/"
	const implementation = "formal/current-validation-predecessor-implementation/"
	fresh := map[string][]byte{}
	for _, in := range s.inputs {
		if _, exists := fresh[in.path]; exists {
			return fmt.Errorf("Snapshot duplicate formal input: %s", in.path)
		}
		fresh[in.path] = in.data
	}
	verified := map[string]bool{}
	members := map[string]snapshotPredecessorMember{}
	for path, data := range fresh {
		if !strings.HasPrefix(path, transport) {
			continue
		}
		oldData, ok := historical[path]
		if !ok || filepath.Ext(path) != ".json" || filepath.ToSlash(filepath.Dir(path))+"/" != transport {
			return fmt.Errorf("Snapshot predecessor transport inventory changed: %s", path)
		}
		var a, b CurrentValidationPredecessor
		if err := contentidentity.StrictJSON(oldData, &a); err != nil {
			return err
		}
		if err := contentidentity.StrictJSON(data, &b); err != nil {
			return err
		}
		refs, err := snapshotCurrentValidationPredecessorEquivalent(root, &a, &b, historical, fresh)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for key, ref := range refs {
			if prior, ok := members[key]; ok && prior != ref {
				return fmt.Errorf("Snapshot conflicting predecessor implementation binding: %s", key)
			}
			members[key] = ref
		}
		verified[path] = true
	}
	for _, inventory := range []map[string][]byte{historical, fresh} {
		for path := range inventory {
			if strings.HasPrefix(path, transport) && !verified[path] {
				return fmt.Errorf("Snapshot extra predecessor transport: %s", path)
			}
			if strings.HasPrefix(path, implementation) {
				if _, ok := members[path]; !ok {
					return fmt.Errorf("Snapshot orphan predecessor implementation: %s", path)
				}
			}
		}
	}
	for i, in := range s.inputs {
		_, covered := members[in.path]
		if verified[in.path] || covered {
			// The current transport/decoder was independently reconstructed and proved
			// equivalent above. Original bytes here serve historical invocation identity
			// only: neither the old transport nor its implementation becomes CURRENT.
			s.inputs[i].data = historical[in.path]
		}
	}
	s.predecessorMembers = members
	return nil
}

// CurrentAuthority is deliberately not part of this historical semantic body:
// every final candidate is independently restored and run through the active
// validator below. All language/representation/provenance fields remain exact.
type snapshotApprovedSemanticBody struct {
	Schema                 string
	Mode                   string
	Selection              string
	Record                 RetranslationBatchUnit
	Reopen                 GlossaryArchiveReference
	Snapshot               QualityCheckSnapshotUnit
	SemanticAuthority      GlossaryArchiveReference
	ProvenanceSource       string
	LegacyReference        *GlossaryArchiveReference
	HistoricalVerification *VerifiedLegacyGenerationProvenance
	RequestedOptions       LegacyGenerationProvenanceOptions
	Projection             *DerivedApprovedConstruction
}

func snapshotApprovedSemantic(c *Catalog, u *TranslationUnit, p *ApprovedIntervalTransport) (snapshotApprovedSemanticBody, error) {
	x, _, err := typedApprovedConstruction(c, u, p)
	if err != nil {
		return snapshotApprovedSemanticBody{}, err
	}
	return snapshotApprovedSemanticBody{p.Schema, p.Mode, p.SelectionSHA256, p.Record, p.Reopen, p.Snapshot, p.SemanticAuthority, p.ProvenanceSource, p.LegacyReference, p.HistoricalVerification, p.RequestedOptions, x}, nil
}

func snapshotApprovedProofEquivalent(c *Catalog, u *TranslationUnit, old, current *ApprovedIntervalTransport) error {
	a, err := snapshotApprovedSemantic(c, u, old)
	if err != nil {
		return err
	}
	b, err := snapshotApprovedSemantic(c, u, current)
	if err != nil {
		return err
	}
	if !bytes.Equal(mustJSON(a), mustJSON(b)) {
		return fmt.Errorf("Snapshot historical approved semantic evidence changed: %s", u.ID)
	}
	if !validSHA256(old.CurrentAuthority) || !validSHA256(current.CurrentAuthority) || len(old.Dependencies) != len(current.Dependencies) {
		return fmt.Errorf("Snapshot historical approved dependency inventory changed")
	}
	implementation := map[string]bool{}
	for _, path := range approvedIntervalImplementationPaths {
		implementation[path] = true
	}
	seen := map[string]string{}
	for i, x := range old.Dependencies {
		y := current.Dependencies[i]
		if x.Path != y.Path || validateGenerationInstallPath(x.Path) != nil || !validSHA256(x.SHA256) || !validSHA256(y.SHA256) {
			return fmt.Errorf("Snapshot historical approved dependency identity mismatch")
		}
		if prior, ok := seen[x.Path]; ok && prior != x.SHA256 {
			return fmt.Errorf("Snapshot historical approved dependency conflict")
		}
		seen[x.Path] = x.SHA256
		if x.SHA256 != y.SHA256 && !implementation[x.Path] {
			return fmt.Errorf("Snapshot historical approved semantic dependency changed: %s", x.Path)
		}
	}
	return nil
}

func snapshotCanonicalHistoricalJSON(value any, data []byte) error {
	expected, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if !bytes.Equal(append(expected, '\n'), data) {
		return fmt.Errorf("Snapshot historical result/validation bytes do not match the canonical passed evidence")
	}
	return nil
}

func prepareSnapshotApprovedPass(root string, current, c *Catalog, g *Glossary, m *RetranslationBatchManifest, selected map[string]selectedRetranslationUnit) (*snapshotApprovedPass, error) {
	if m.TransportRecovery != nil {
		return nil, nil
	} // Existing recovery authority/currentness remains strict.
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	if err := ensureNoGenerationImportPending(filepath.Join(root, base)); err != nil {
		return nil, err
	}
	selection, files, err := importedApprovedIntervalSelection(root, c, m)
	if err != nil || selection == nil {
		return nil, err
	}
	if err := checkImportedSurfaceOutputHashes(root, m); err != nil {
		return nil, err
	}
	if err := checkSurfaceTransportBatch(root, m.Locale, m.BatchID, m.Units, false); err != nil {
		return nil, err
	}
	if err := RequireNewLanguageGlossaryReview(root, m.Locale); err != nil {
		return nil, err
	}
	var initial GenerationBundleManifest
	if err := contentidentity.StrictJSON(files["manifest.json"], &initial); err != nil {
		return nil, err
	}
	dependencies := newSnapshotApprovedDependencies(files, initial.Files)
	// Preserve the complete ordinary fast path, including non-approved sibling
	// decoder variants. Resolver-only reads require historical admission even
	// when the reconstructed historical inputs match the archive.
	outputs := map[string]protectedTranslation{}
	inputs, strictErr := revisionGenerationInputsAtPredecessor(root, nil, c, m.Locale, m.Units, []map[string]protectedTranslation{outputs}, false, prepareProcessOutputContext, dependencies, selection)
	if strictErr == nil {
		inputs, strictErr = applySurfaceTransportInWorld(root, c, m.Locale, m.Units, inputs, true)
		if strictErr == nil && len(dependencies.current) == 0 && compareInstalledApprovedProofs(inputs, files) == nil && snapshotPredecessorInputsExact(inputs, files) {
			return nil, nil
		}
	}
	observed := map[string]string{}
	if strictErr != nil {
		outputs = map[string]protectedTranslation{}
		clear(dependencies.current)
		predecessorOutput := func(dir string, catalog *Catalog, glossary *Glossary, manifest *RetranslationBatchManifest) (map[string]protectedTranslation, func() error, error) {
			return snapshotFrozenPredecessorOutputs(root, dir, current, catalog, glossary, manifest, observed)
		}
		// Keep canonical membership available to nested accepted-response lookup.
		// The separate evidence catalog still owns this frozen invocation's inputs.
		inputs, err = revisionGenerationInputsAtPredecessor(root, current, c, m.Locale, m.Units, []map[string]protectedTranslation{outputs}, false, predecessorOutput, dependencies, selection)
		if err != nil {
			return nil, err
		}
		inputs, err = applySurfaceTransportInWorld(root, c, m.Locale, m.Units, inputs, true)
		if err != nil {
			return nil, err
		}
	}
	state := &snapshotApprovedPass{inputs: append([]generationBundleInput{}, inputs...), outputs: outputs, observed: observed}
	observe := func(path string) ([]byte, error) {
		b, err := readSnapshotReferencedFile(root, path)
		if err == nil {
			state.observed[path] = sum(b)
		}
		return b, err
	}
	review, err := RequireUnifiedGlossaryReview(root, m.Locale)
	if err != nil {
		return nil, err
	}
	paths := append(append([]string{}, translationUnitGenerationAuthorityPaths...), currentValidationReopenDependencies...)
	paths = append(paths, review.Path, GlossaryCorpusPath, glossaryReviewGlossaryPath(m.Locale))
	for _, path := range paths {
		if _, err := observe(path); err != nil {
			return nil, err
		}
	}
	rb, err := observe(base + "result.json")
	if err != nil {
		return nil, err
	}
	result, err := readPromotionResult(filepath.Join(root, base), m.Locale, m.BatchID, len(m.Units))
	if err != nil {
		return nil, err
	}
	n := len(m.Units)
	if n == 0 || n > MaxRetranslationExportLimit || result.NoPendingBatches || result.RestorePassed != n || result.RestoreFailed != 0 || result.ValidationPassed != n || result.ValidationFailed != 0 {
		return nil, fmt.Errorf("Snapshot historical approved batch is not complete full PASS")
	}
	if err := snapshotCanonicalHistoricalJSON(result, rb); err != nil {
		return nil, err
	}
	// Admission verifies the planner's exact choices; it must never select a
	// second candidate set or impose global no-fallback rules on other callers.
	// Historical integrity belongs to the complete batch. Current selection and
	// successor conflicts belong only to Units actually admitted from it. A newer
	// sibling must never be recovered through this batch's decoder/output map.
	admitted := map[string]bool{}
	for _, record := range m.Units {
		if choice, ok := selected[record.UnitID]; ok && choice.batchID == m.BatchID {
			admitted[record.UnitID] = true
		}
	}
	if len(admitted) == 0 {
		return nil, fmt.Errorf("Snapshot historical approved PASS has no selected Units")
	}
	// The normal selector ignores export-only batches. A pending successor on
	// an admitted Unit must still block, even before it has produced a result.
	match := promotionBatchRE(m.Locale).FindStringSubmatch(m.BatchID)
	if match == nil {
		return nil, fmt.Errorf("Snapshot historical batch has no formal ordinal")
	}
	ordinal, _ := strconv.Atoi(match[2])
	batchBase := filepath.Join(root, "data/retranslation-runs", m.Locale)
	entries, err := os.ReadDir(batchBase)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		next := promotionBatchRE(m.Locale).FindStringSubmatch(entry.Name())
		if next == nil {
			continue // Only formal successor invocations can conflict here.
		}
		number, _ := strconv.Atoi(next[2])
		if number <= ordinal {
			continue
		}
		successor, err := readRetranslationProcessManifest(filepath.Join(batchBase, entry.Name()), m.Locale, entry.Name())
		if err != nil {
			return nil, err
		}
		for _, newer := range successor.Units {
			if admitted[newer.UnitID] {
				return nil, fmt.Errorf("Snapshot historical PASS has a conflicting successor: %s", successor.BatchID)
			}
		}
	}
	ib, err := observe(base + "generation-imports/initial-manifest.json")
	if err != nil {
		return nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(ib, &receipt); err != nil {
		return nil, err
	}
	rootRef := recoveryRootDirectory(m.Locale) + "/roots/" + receipt.GenerationBundleSHA256
	for _, suffix := range []string{".json", ".record.pending"} {
		if err := recoveryRequireAbsent(root, rootRef+suffix); err != nil {
			return nil, fmt.Errorf("Snapshot historical PASS conflicts with recovery lineage: %w", err)
		}
	}
	if _, err := observe(importedGenerationArchive(m.Locale, receipt.GenerationBundleSHA256)); err != nil {
		return nil, err
	}
	if initial.TaskKind != "translation-unit-revision" || initial.Attempt != 1 {
		return nil, fmt.Errorf("Snapshot historical approved initial invocation kind/attempt mismatch")
	}
	expected := map[string]bool{}
	for i, record := range m.Units {
		if result.Units[i].UnitID != record.UnitID || result.Units[i].UnitKind != record.UnitKind || result.Units[i].Status != "passed" || result.Units[i].Error != "" {
			return nil, fmt.Errorf("Snapshot historical approved batch is not complete full PASS")
		}
		if choice := selected[record.UnitID]; admitted[record.UnitID] && (filepath.Clean(choice.batchDir) != filepath.Clean(filepath.Join(root, base)) || !reflect.DeepEqual(choice.manifest, record) || !reflect.DeepEqual(result.Units[i], choice.result)) {
			return nil, fmt.Errorf("Snapshot historical approved PASS scope/selection conflicts with latest result")
		}
		// Verify every original final/history without borrowing a successor's
		// result. This local value proves historical integrity; it is never added
		// to the planner's selected map or used to fall back to an old candidate.
		choice := selectedRetranslationUnit{batchID: m.BatchID, batchDir: filepath.Join(root, base), manifest: record, result: result.Units[i]}
		u, err := c.Unit(record.UnitID)
		if err != nil {
			return nil, err
		}
		old, err := recoveryProofFromFiles(files, record.UnitID)
		if err != nil {
			return nil, err
		}
		var adapter TranslationUnitAdapter
		if selection.entry(record.UnitID) != nil {
			if old == nil {
				return nil, fmt.Errorf("Snapshot historical approved proof missing: %s", record.UnitID)
			}
			path := approvedIntervalProofMember(record.UnitID)
			expected[path] = true
			found := false
			for j, input := range inputs {
				if input.path != path {
					continue
				}
				found = true
				current, err := recoveryProofFromFiles(map[string][]byte{path: input.data}, record.UnitID)
				if err != nil {
					return nil, err
				}
				if err := snapshotApprovedProofEquivalent(c, u, old, current); err != nil {
					return nil, err
				}
				for _, ref := range current.Dependencies {
					b, err := observe(ref.Path)
					if err != nil || sum(b) != ref.SHA256 {
						return nil, fmt.Errorf("Snapshot approved current dependency drift: %s", ref.Path)
					}
				}
				// Only the verified archive-comparison input refers to the old
				// proof. The decoder/output remains freshly constructed above.
				state.inputs[j].data = files[path]
			}
			if !found {
				return nil, fmt.Errorf("Snapshot current approved proof missing")
			}
			_, adapter, err = typedApprovedConstruction(c, u, old)
			if err != nil {
				return nil, err
			}
		} else if old != nil {
			return nil, fmt.Errorf("Snapshot extra historical approved proof")
		}
		// Preserve ordinary siblings as well as specialized projections. Later
		// Snapshot candidate checks must consume this invocation's verified decoder,
		// not reconstruct the entire installed batch through the ordinary strict
		// reader. The revision builder above owns receipt-bound old-Unit/batch
		// reconciliation; this decoder belongs to the current successor Unit. It is
		// exposed only if the complete final/history/active-validator checks pass.
		if _, prepared := outputs[record.UnitID]; !prepared {
			ordinary, err := prepareTranslationUnitInput(u, g)
			if err != nil {
				return nil, err
			}
			outputs[record.UnitID] = ordinary
		}
		final, err := recoveryHistoricalFinalUnit(root, c, g, m, choice, initial, files, adapter, outputs[record.UnitID], receipt.Provider, receipt.Model)
		if err != nil {
			return nil, err
		}
		for _, ref := range append(append([]RecoveryDependency{}, final.History...), RecoveryDependency{Ref: final.Raw}, RecoveryDependency{Ref: final.Candidate}, RecoveryDependency{Ref: final.Validation}) {
			b, err := observe(ref.Ref.Path)
			if err != nil || sum(b) != ref.Ref.SHA256 || int64(len(b)) != ref.Ref.Size {
				return nil, fmt.Errorf("Snapshot historical PASS evidence drift")
			}
		}
		vb, err := observe(final.Validation.Path)
		if err != nil {
			return nil, err
		}
		v, err := readPromotionValidation(choice.batchDir, m.BatchID, m.Locale, record, choice.result)
		if err != nil {
			return nil, err
		}
		if v.Error != "" {
			return nil, fmt.Errorf("Snapshot historical passed validation contains an error")
		}
		if err := snapshotCanonicalHistoricalJSON(v, vb); err != nil {
			return nil, err
		}
	}
	for path := range files {
		if strings.HasPrefix(path, "formal/approved-interval-transport/") && !expected[path] {
			return nil, fmt.Errorf("Snapshot extra historical approved proof: %s", path)
		}
	}
	if err := state.reconcilePredecessors(root, files); err != nil {
		return nil, err
	}
	for _, in := range state.inputs {
		if !bytes.Equal(in.data, files[in.path]) {
			return nil, fmt.Errorf("Snapshot historical semantic/finding input changed: %s", in.path)
		}
		if in.repositoryPath != "" {
			if _, err := observe(in.repositoryPath); err != nil {
				return nil, err
			}
		}
	}
	if _, err := observe(base + "manifest.json"); err != nil {
		return nil, err
	}
	for id := range state.outputs {
		if !admitted[id] {
			delete(state.outputs, id)
		}
	}
	if err := dependencies.recheck(root, state.observed); err != nil {
		return nil, err
	}
	return state, nil
}

// A nested ancestor supplies a frozen response decoder, not a current candidate
// selection or an admission decision. Its exact imported archive is the sole
// locator. The surrounding revision builder checks raw -> Snapshot candidate;
// the selected batch still reconstructs its own current proof and passes the
// full historical-PASS/equivalence/current-validator checks above. No recursion
// through process or Snapshot selection is used for an approved ancestor.
func snapshotFrozenPredecessorOutputs(root, dir string, current, c *Catalog, g *Glossary, m *RetranslationBatchManifest, observed map[string]string) (map[string]protectedTranslation, func() error, error) {
	if m.TransportRecovery != nil {
		return prepareProcessOutputContext(dir, c, g, m)
	}
	// Candidate evidence may belong to a membership child, but this nested
	// revision's decoder/invocation belongs to its exact frozen Snapshot package.
	for _, record := range m.Units {
		if record.RevisionFeedbackSource != CurrentValidationRevisionFeedback && record.RepresentationBridge == nil {
			continue
		}
		var err error
		c, err = snapshotRevisionEvidenceCatalog(root, current, m.Locale, selectedRetranslationUnit{manifest: record}, c)
		if err != nil {
			return nil, nil, err
		}
		break
	}
	selection, files, err := importedApprovedIntervalSelection(root, c, m)
	if err != nil || selection == nil {
		if err != nil {
			return nil, nil, err
		}
		return prepareProcessOutputContext(dir, c, g, m)
	}
	base, err := repositoryRelativePath(root, dir)
	if err != nil {
		return nil, nil, err
	}
	refs := map[string]string{}
	bind := func(path string) ([]byte, error) {
		b, err := readSnapshotReferencedFile(root, path)
		if err != nil {
			return nil, err
		}
		sha := sum(b)
		if old, ok := observed[path]; ok && old != sha {
			return nil, fmt.Errorf("Snapshot frozen predecessor changed: %s", path)
		}
		observed[path], refs[path] = sha, sha
		return b, nil
	}
	ib, err := bind(base + "/generation-imports/initial-manifest.json")
	if err != nil {
		return nil, nil, err
	}
	var receipt GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(ib, &receipt); err != nil {
		return nil, nil, err
	}
	if _, err := bind(importedGenerationArchive(m.Locale, receipt.GenerationBundleSHA256)); err != nil {
		return nil, nil, err
	}
	if _, err := bind(base + "/manifest.json"); err != nil {
		return nil, nil, err
	}
	implementation := map[string]bool{}
	for _, path := range approvedIntervalImplementationPaths {
		implementation[path] = true
	}
	outputs := map[string]protectedTranslation{}
	frozenInputs := []generationBundleInput{{path: approvedIntervalSelectionMember, data: selection.bytes}, {path: "formal/manifest.json", data: files["formal/manifest.json"]}}
	expectedProofs := map[string]bool{}
	for _, r := range m.Units {
		u, err := c.Unit(r.UnitID)
		if err != nil {
			return nil, nil, err
		}
		p, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, nil, err
		}
		if r.SourcePath != u.SourcePath || r.SourceSHA256 != u.SourceSHA256 || sum(canonicalizeRetranslationArtifactEOF([]byte(p.Text))) != r.InputSHA256 || !bytes.Equal(files["formal/"+r.InputPath], canonicalizeRetranslationArtifactEOF([]byte(p.Text))) {
			return nil, nil, fmt.Errorf("Snapshot frozen predecessor source/input changed: %s", r.UnitID)
		}
		proof, err := recoveryProofFromFiles(files, r.UnitID)
		if err != nil {
			return nil, nil, err
		}
		if selection.entry(r.UnitID) != nil {
			if proof == nil || proof.SelectionSHA256 != sum(selection.bytes) || !reflect.DeepEqual(proof.Record, r) {
				return nil, nil, fmt.Errorf("Snapshot frozen predecessor proof/selection mismatch")
			}
			_, decoder, err := typedApprovedConstruction(c, u, proof)
			if err != nil || decoder == nil {
				return nil, nil, fmt.Errorf("Snapshot frozen predecessor inverse unavailable: %v", err)
			}
			p.Adapter = decoder
			expectedProofs[approvedIntervalProofMember(r.UnitID)] = true
			frozenInputs = append(frozenInputs, generationBundleInput{path: approvedIntervalProofMember(r.UnitID), data: files[approvedIntervalProofMember(r.UnitID)]})
			for _, ref := range proof.Dependencies {
				if implementation[ref.Path] {
					continue
				}
				b, err := bind(ref.Path)
				if err != nil || sum(b) != ref.SHA256 {
					return nil, nil, fmt.Errorf("Snapshot frozen predecessor dependency changed: %s", ref.Path)
				}
			}
		} else if proof != nil || r.RepresentationBridge != nil || len(files[commentTransportPath(r)]) != 0 || len(files["formal/current-validation-predecessor-transport/"+filepath.Base(r.InputPath)+".json"]) != 0 {
			return nil, nil, fmt.Errorf("Snapshot frozen predecessor requires its strict non-approved decoder: %s", r.UnitID)
		}
		outputs[r.UnitID] = p
	}
	for path := range files {
		if strings.HasPrefix(path, "formal/approved-interval-transport/") && !expectedProofs[path] {
			return nil, nil, fmt.Errorf("Snapshot frozen predecessor has an extra approved proof")
		}
	}
	// Bind the exact original import and all final raw provenance, without
	// reconstructing its historical implementation or granting it eligibility.
	result, err := readPromotionResult(dir, m.Locale, m.BatchID, len(m.Units))
	if err != nil {
		return nil, nil, err
	}
	rb, err := bind(base + "/result.json")
	if err != nil {
		return nil, nil, err
	}
	if err := snapshotCanonicalHistoricalJSON(result, rb); err != nil {
		return nil, nil, err
	}
	if result.RestorePassed != len(m.Units) || result.RestoreFailed != 0 || result.ValidationPassed != len(m.Units) || result.ValidationFailed != 0 {
		return nil, nil, fmt.Errorf("Snapshot frozen predecessor is not complete historical PASS")
	}
	for i, r := range m.Units {
		if i >= len(result.Units) || result.Units[i].UnitID != r.UnitID || result.Units[i].Status != "passed" {
			return nil, nil, fmt.Errorf("Snapshot frozen predecessor final result mismatch")
		}
		v, err := readPromotionValidation(dir, m.BatchID, m.Locale, r, result.Units[i])
		if err != nil {
			return nil, nil, err
		}
		choice := selectedRetranslationUnit{batchID: m.BatchID, batchDir: dir, manifest: r, result: result.Units[i]}
		candidate := &validatedRetranslationCandidate{validation: v, attempt: v.Attempt}
		history, err := verifyImportedRevisionInvocationInputs(root, c, m.Locale, choice, candidate, m, frozenInputs)
		if err != nil {
			return nil, nil, err
		}
		for _, ref := range history {
			if b, err := bind(ref.Path); err != nil || sum(b) != ref.SHA256 {
				return nil, nil, fmt.Errorf("Snapshot frozen predecessor import changed")
			}
		}
		for _, path := range []string{result.Units[i].CandidatePath, result.Units[i].ValidationPath, v.RawResponsePath} {
			if _, err := bind(base + "/" + path); err != nil {
				return nil, nil, err
			}
		}
	}
	return outputs, func() error {
		for path, sha := range refs {
			b, err := readSnapshotReferencedFile(root, path)
			if err != nil || sum(b) != sha {
				return fmt.Errorf("Snapshot frozen predecessor changed: %s", path)
			}
		}
		return nil
	}, nil
}

func prepareSnapshotOutputContext(batchDir string, current, c *Catalog, g *Glossary, m *RetranslationBatchManifest, selected map[string]selectedRetranslationUnit) (map[string]protectedTranslation, func() error, error) {
	root := filepath.Clean(filepath.Join(batchDir, "../../../.."))
	if m.ProtectionMode == currentRevisionProtection {
		return prepareProcessOutputContext(batchDir, c, g, m)
	}
	if outputs, check, err := prepareFreshSurfaceOutputContext(root, current, g, m, true); err != nil || check != nil {
		return outputs, check, err
	}
	// Resolve invocation scope from the full current inventory, while retaining
	// the member catalog as fallback for ordinary historical candidate evidence.
	resolve := func() (*Catalog, error) {
		if m.TransportRecovery != nil {
			return c, nil
		}
		for _, record := range m.Units {
			if record.RevisionFeedbackSource == CurrentValidationRevisionFeedback || record.RepresentationBridge != nil {
				return snapshotRevisionEvidenceCatalog(root, current, m.Locale, selectedRetranslationUnit{manifest: record}, c)
			}
		}
		return c, nil
	}
	evidence, err := resolve()
	if err != nil {
		return nil, nil, err
	}
	state, err := prepareSnapshotApprovedPass(root, current, evidence, g, m, selected)
	if err != nil {
		return nil, nil, err
	}
	if state == nil {
		return prepareProcessOutputContext(batchDir, evidence, g, m)
	}
	return state.outputs, func() error {
		evidence, err := resolve()
		if err != nil {
			return err
		}
		fresh, err := prepareSnapshotApprovedPass(root, current, evidence, g, m, selected)
		if err != nil || fresh == nil || !reflect.DeepEqual(state.inputs, fresh.inputs) || !reflect.DeepEqual(state.observed, fresh.observed) {
			return fmt.Errorf("Snapshot historical PASS admission changed before commit: %v", err)
		}
		return nil
	}, nil
}

func verifySnapshotRevisionInvocation(root string, c *Catalog, locale string, choice selectedRetranslationUnit, v *validatedRetranslationCandidate, selected map[string]selectedRetranslationUnit, bridgeInputs map[string][]generationBundleInput) ([]GlossaryArchiveReference, error) {
	m, err := readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
	if err != nil {
		return nil, err
	}
	archive, _, err := importedFreshSurfaceBundle(root, m)
	if err != nil {
		return nil, err
	}
	if archive != nil {
		return verifyImportedFreshSurfaceInvocation(root, c, locale, choice, v, m)
	}
	if inputs, ok := bridgeInputs[m.BatchID]; ok {
		// The same initial invocation supplies every selected retry. Verify
		// each attempt/archive and its repository dependencies independently.
		return verifyImportedRevisionInvocationInputs(root, c, locale, choice, v, m, inputs)
	}
	if m.ProtectionMode == currentRevisionProtection {
		g, err := LoadGlossary(root, locale)
		if err != nil {
			return nil, err
		}
		inputs, err := installedCurrentRevisionInputs(root, c, g, m, nil)
		if err != nil {
			return nil, err
		}
		bridgeInputs[m.BatchID] = inputs
		return verifyImportedRevisionInvocationInputs(root, c, locale, choice, v, m, inputs)
	}
	var ordinary []RetranslationBatchUnit
	bridges := map[GlossaryArchiveReference]bool{}
	var inputs []generationBundleInput
	for _, r := range m.Units {
		if r.RepresentationBridge == nil {
			ordinary = append(ordinary, r)
			continue
		}
		ref := *r.RepresentationBridge
		if bridges[ref] {
			continue
		}
		bound, err := snapshotPassedBridgeInputs(root, c, m, ref)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, bound...)
		bridges[ref] = true
	}
	if len(bridges) != 0 {
		// A mixed export-only replacement is one imported invocation. The
		// ordinary rows still need their normal exact QC inputs, while consumed
		// bridge rows must use the frozen reader (not new-operation admission).
		if len(ordinary) != 0 {
			for _, r := range ordinary {
				if r.RevisionFeedbackSource != "quality_check" || r.PreviousSnapshotID != m.Units[0].PreviousSnapshotID {
					return nil, fmt.Errorf("passed mixed bridge ordinary QC scope mismatch")
				}
			}
			bound, err := revisionGenerationInputsWithBatch(root, nil, c, locale, m.BatchID, ordinary, nil, true, prepareProcessOutputContext, nil, nil)
			if err != nil {
				return nil, err
			}
			inputs = append(inputs, bound...)
		}
		bridgeInputs[m.BatchID] = inputs
		return verifyImportedRevisionInvocationInputs(root, c, locale, choice, v, m, inputs)
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, err
	}
	state, err := prepareSnapshotApprovedPass(root, c, c, g, m, selected)
	if err != nil {
		return nil, err
	}
	if state == nil {
		return verifyImportedRevisionInvocation(root, c, locale, choice, v)
	}
	return verifyImportedRevisionInvocationSnapshotInputs(root, c, locale, choice, v, m, state.inputs, state)
}

// A completed bridge revision consumes the frozen QC invocation, not the
// admission condition that its predecessor has yet to produce a successor.
// Candidate validation has already checked the frozen decoder and the current
// validator. Bind the actual imported template, predecessor and transport here.
func snapshotPassedBridgeInputs(root string, c *Catalog, m *RetranslationBatchManifest, ref GlossaryArchiveReference) ([]generationBundleInput, error) {
	if err := ensureNoGenerationImportPending(filepath.Join(root, "data/retranslation-runs", m.Locale, m.BatchID)); err != nil {
		return nil, err
	}
	r, err := readFrozenSameUnitBridge(root, m.Locale, ref)
	if err != nil {
		return nil, err
	}
	s, err := readQualityCheckSnapshotSelection(root, m.Locale, r.PreviousSnapshotID)
	if err != nil {
		return nil, err
	}
	results, err := readQualityCheckResults(root, m.Locale, s)
	if err != nil || results == nil {
		return nil, fmt.Errorf("passed bridge lacks recorded predecessor QC: %v", err)
	}
	if err := verifyFrozenQCBridgeExport(root, c, m, s, results, ref); err != nil {
		return nil, err
	}
	base := "data/retranslation-runs/" + m.Locale + "/" + m.BatchID + "/"
	predecessor := "formal/predecessors/" + s.SnapshotID + "/"
	var inputs []generationBundleInput
	bind := func(member string, ref GlossaryArchiveReference) error {
		b, err := readSnapshotReferencedFile(root, ref.Path)
		if err != nil || (ref.SHA256 != "" && sum(b) != ref.SHA256) {
			return fmt.Errorf("passed bridge input drift: %s", ref.Path)
		}
		inputs = append(inputs, generationBundleInput{member, ref.Path, b})
		return nil
	}
	if err := bind("formal/manifest.json", GlossaryArchiveReference{Path: base + "manifest.json"}); err != nil {
		return nil, err
	}
	if err := bind(predecessor+"manifest.json", GlossaryArchiveReference{Path: "data/quality-check-snapshots/" + m.Locale + "/" + s.SnapshotID + "/manifest.json", SHA256: r.SameUnitBridge.Options.SnapshotSHA256}); err != nil {
		return nil, err
	}
	for _, record := range m.Units {
		if record.RepresentationBridge == nil || *record.RepresentationBridge != ref {
			continue
		}
		name := filepath.Base(record.InputPath)
		var q QualityCheckSurfaceReopenUnit
		var binding SameUnitBridgeBinding
		for _, unit := range r.Units {
			if unit.UnitID == record.UnitID {
				q = unit
			}
		}
		for _, b := range r.SameUnitBridge.Bindings {
			if b.UnitID == record.UnitID {
				binding = b
			}
		}
		for member, evidence := range map[string]GlossaryArchiveReference{
			"formal/inputs/" + name:                                   {Path: base + record.InputPath, SHA256: record.InputSHA256},
			"formal/candidates/" + name:                               {Path: q.Snapshot.CandidatePath, SHA256: q.Snapshot.CandidateSHA256},
			predecessor + "validation/" + name + ".json":              {Path: q.Snapshot.ValidationPath, SHA256: q.Snapshot.ValidationSHA256},
			"formal/historical-protected-candidates/" + name:          binding.Raw,
			"formal/representation-bridge/" + record.UnitID + ".json": ref,
		} {
			if err := bind(member, evidence); err != nil {
				return nil, err
			}
		}
		archive, err := readSnapshotReferencedFile(root, binding.Archive.Path)
		if err != nil || sum(archive) != binding.Archive.SHA256 {
			return nil, fmt.Errorf("passed bridge transport archive drift")
		}
		_, files, err := readGenerationBundle(archive)
		if err != nil || sum(files[binding.TransportMember]) != binding.TransportSHA256 || sum([]byte(binding.Template)) != binding.TemplateSHA256 {
			return nil, fmt.Errorf("passed bridge transport/template drift")
		}
		inputs = append(inputs,
			generationBundleInput{"formal/protected-candidates/" + name, "", []byte(binding.Template)},
			generationBundleInput{"formal/representation-bridge/transport/" + record.UnitID + ".json", "", files[binding.TransportMember]},
		)
	}
	return inputs, nil
}
