package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

const (
	consumedFreshLocale      = "zh-CN"
	consumedFreshPackage     = "learn-docs-v1"
	consumedFreshBatch       = "chatgpt-zh-CN-079"
	consumedFreshBundle      = "f62dbf84ed5575465d3de72737fa3f90a0c290c9d090ad202fd0797f17deb34f"
	consumedFreshReopen      = "20261119-zh-CN-integrated-surface-002-tu-reopen-001"
	consumedFreshPredecessor = "learn-docs-v1-qc-028"
	consumedFreshReviewed    = "learn-docs-v1-qc-030"
	consumedFreshSchema      = "go-tour-i18n/consumed-fresh-surface-authority/v1"
	consumedFreshTarget      = "data/consumed-fresh-surface-authorities/" + consumedFreshLocale + "/" + consumedFreshBundle + ".json"
	consumedFreshBatchPath   = "data/retranslation-runs/" + consumedFreshLocale + "/" + consumedFreshBatch + "/"
)

type ConsumedFreshSurfaceAuthorityOptions struct {
	Locale, ContentPackage, BatchID, InitialBundleSHA256 string
	DependencySHA256, PriorSHA256                        string
	Record                                               bool
}

type ConsumedFreshSurfaceAuthorityPlan struct {
	Operation           string                   `json:"operation"`
	Classification      string                   `json:"classification"`
	InitialBundleSHA256 string                   `json:"initial_bundle_sha256"`
	DependencySHA256    string                   `json:"dependency_sha256"`
	PriorSHA256         string                   `json:"prior_sha256"`
	Receipt             GlossaryArchiveReference `json:"receipt"`
	UnitCount           int                      `json:"unit_count"`
	ArchiveCount        int                      `json:"archive_count"`
	ReviewerOriginCount int                      `json:"reviewer_origin_count"`
	Mutation            string                   `json:"mutation"`
	Recorded            bool                     `json:"recorded"`
}

type consumedFreshAuthorityReceipt struct {
	Schema               string                      `json:"schema"`
	Locale               string                      `json:"locale"`
	BatchID              string                      `json:"batch_id"`
	Package              QualityCheckSnapshotPackage `json:"package"`
	InitialBundleSHA256  string                      `json:"initial_bundle_sha256"`
	ArchivedAuthority    string                      `json:"archived_authority"`
	CurrentAuthority     string                      `json:"current_authority"`
	OriginCommit         string                      `json:"origin_commit"`
	OriginBlob           string                      `json:"origin_blob"`
	Reopen               GlossaryArchiveReference    `json:"reopen"`
	Finalization         GlossaryArchiveReference    `json:"finalization"`
	Surface              GlossaryArchiveReference    `json:"surface"`
	ReviewerOrigins      []GlossaryArchiveReference  `json:"reviewer_origins"`
	Units                []consumedFreshUnitProof    `json:"units"`
	Archives             []GlossaryArchiveReference  `json:"archives"`
	References           []GlossaryArchiveReference  `json:"references"`
	HistoricalReferences []GlossaryArchiveReference  `json:"historical_references"`
}

type consumedFreshUnitProof struct {
	Selection              QualityCheckSnapshotUnit `json:"selection"`
	ProtectedInput         GlossaryArchiveReference `json:"protected_input"`
	ReviewerOrigin         GlossaryArchiveReference `json:"reviewer_origin"`
	ReviewerGlossarySHA256 string                   `json:"reviewer_glossary_sha256"`
}

type consumedFreshPrepared struct {
	proof   *consumedFreshAuthorityReceipt
	outputs map[string]protectedTranslation
	check   func() error
	// Only a continuation that read the reviewed Snapshot with the strict
	// reader owns a verified historical reference set.
	verifiedRoot string
	verifiedRef  GlossaryArchiveReference
	// The verified QC reopen supplies the predecessor representation for this
	// Snapshot preparation or read.
	predecessor     *Catalog
	predecessorRefs []GlossaryArchiveReference

	// Private to a historical bridge read. The current owner and the frozen
	// invocation keep their separate package bindings.
	bridgeCurrent  *Catalog
	bridgeSnapshot *QualityCheckSnapshotManifest
}

// Use the receipt returned by a strict initial Snapshot read. The scoped
// catalog shares only its verified references with historical readers.
func scopeConsumedFreshHistory(root string, c *Catalog, s *QualityCheckSnapshotManifest, receipt *consumedFreshAuthorityReceipt) (*Catalog, *consumedFreshPrepared) {
	if receipt == nil {
		return c, nil
	}
	prepared := &consumedFreshPrepared{proof: receipt, verifiedRoot: root, verifiedRef: *s.ConsumedFreshSurfaceAuthority}
	prepared.check = func() error {
		if _, err := checkSnapshotConsumedFreshAuthorityWithContext(root, c, s, false); err != nil {
			return err
		}
		return checkFrozenRepresentationReferences(root, prepared.predecessorRefs)
	}
	scoped := *c
	scoped.CandidateSnapshotConsumedFresh = prepared
	scoped.HistoricalContextReader = func(repo, locale string, ref GlossaryArchiveReference) ([]byte, error) {
		if repo == root && locale == receipt.Locale && slices.Contains(receipt.References, ref) {
			return readConsumedFreshReference(repo, c, receipt, ref)
		}
		if c.HistoricalContextReader != nil {
			return c.HistoricalContextReader(repo, locale, ref)
		}
		return nil, fmt.Errorf("historical context outside consumed Surface evidence: %s", ref.Path)
	}
	return &scoped, prepared
}

// A Snapshot can retain machine selections from before its representation
// revision. Resolve that exact predecessor before interpreting those proofs.
// Only a complete owner of this Snapshot can install the continuation; frozen
// readers keep their own Catalog and any already-verified owner they carry.
func prepareConsumedFreshHistory(root string, c *Catalog, s *QualityCheckSnapshotManifest, receipt *consumedFreshAuthorityReceipt, historicalOnly bool) (*Catalog, *consumedFreshPrepared, error) {
	if c == nil || receipt == nil || !slices.Equal(c.TranslationScope, s.ContentPackage.UnitIDs) {
		return c, nil, nil
	}
	index, err := consumedFreshReplacementIndex(s.ContentPackage, receipt)
	if err != nil || index < 0 {
		return c, nil, err
	}
	prepared := c.snapshotConsumedFresh()
	if prepared != nil && prepared.verifiedRoot == root && prepared.verifiedRef == *s.ConsumedFreshSurfaceAuthority && prepared.proof == receipt && prepared.predecessor != nil {
		if historicalOnly {
			// A caller-supplied owner still owes the historical exit checks.
			return c, prepared, nil
		}
		return c, nil, nil
	}
	if err := checkSnapshotPackageBinding(root, c, s, false); err != nil {
		return nil, nil, err
	}
	if prepared == nil || prepared.verifiedRoot != root || prepared.verifiedRef != *s.ConsumedFreshSurfaceAuthority || prepared.proof != receipt || prepared.check == nil {
		c, prepared = scopeConsumedFreshHistory(root, c, s, receipt)
	}
	if historicalOnly {
		// Finalized history needs the representation owner, not a replay of
		// current B/C/D eligibility. The archive pins the original reopen.
		prior, reopen, refs, err := consumedFreshRepresentationSuccessor(root, c, s, receipt, index)
		if err != nil {
			return nil, nil, err
		}
		historical, refs, err := consumedFreshHistoricalPredecessor(root, c, prior, reopen, refs)
		if err != nil {
			return nil, nil, err
		}
		prepared.predecessor, prepared.predecessorRefs = historical, refs
	} else if _, err := verifyConsumedFreshSnapshotSuccessors(root, c, s, receipt); err != nil {
		return nil, nil, err
	}
	return c, prepared, nil
}

func consumedFreshRefSet(refs map[string]string) []GlossaryArchiveReference {
	ordered := make([]GlossaryArchiveReference, 0, len(refs))
	for path, sha := range refs {
		ordered = append(ordered, GlossaryArchiveReference{Path: path, SHA256: sha})
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	return ordered
}

// Only this exact consumed invocation can acquire Candidate Snapshot eligibility.
func prepareConsumedFreshAuthority(root string, c *Catalog, m *RetranslationBatchManifest) (*consumedFreshPrepared, error) {
	if m.Locale != consumedFreshLocale || m.BatchID != consumedFreshBatch || m.UnitKind != UnitKindPage || len(m.Units) != 11 {
		return nil, fmt.Errorf("class C: wrong consumed Fresh Surface batch or exact Unit set")
	}
	c, pkg, err := snapshotPackageCatalog(c, consumedFreshPackage)
	if err != nil || len(pkg.UnitIDs) != 51 {
		return nil, fmt.Errorf("class C: complete registered learn-docs-v1 required: %v", err)
	}
	if err := ensureNoGenerationImportPending(filepath.Join(root, consumedFreshBatchPath)); err != nil {
		return nil, err
	}
	archive, importRefs, err := importedFreshSurfaceBundle(root, m)
	if err != nil || sum(archive) != consumedFreshBundle {
		return nil, fmt.Errorf("class C: initial Bundle identity/provenance mismatch: %v", err)
	}
	refs, archives := map[string]string{}, map[string]string{}
	observe := func(path string) ([]byte, error) {
		b, err := readCompatibilityFile(root, path)
		if err != nil {
			return nil, err
		}
		sha := sum(b)
		if old := refs[path]; old != "" && old != sha {
			return nil, fmt.Errorf("consumed Fresh Surface evidence changed: %s", path)
		}
		refs[path] = sha
		return b, nil
	}
	bind := func(ref GlossaryArchiveReference) error {
		b, err := observe(ref.Path)
		if err != nil || sum(b) != ref.SHA256 {
			return fmt.Errorf("consumed Fresh Surface evidence missing or changed: %s", ref.Path)
		}
		return nil
	}
	pkg.AuthorityReferences, err = snapshotPackageReferences(root, m.Locale, c)
	if err != nil {
		return nil, err
	}
	for _, ref := range pkg.AuthorityReferences {
		if err := bind(ref); err != nil {
			return nil, err
		}
	}
	for _, ref := range importRefs {
		if err := bind(ref); err != nil {
			return nil, err
		}
	}
	if _, err := observe("locales/" + m.Locale + "/locale.json"); err != nil {
		return nil, err
	}
	archives[importedGenerationArchive(m.Locale, consumedFreshBundle)] = consumedFreshBundle
	inputs, err := freshSurfaceSemanticInputs(root, c, m)
	if err != nil {
		return nil, err
	}
	for i := range inputs {
		if inputs[i].repositoryPath != "" {
			if err := bind(GlossaryArchiveReference{Path: inputs[i].repositoryPath, SHA256: sum(inputs[i].data)}); err != nil {
				return nil, err
			}
		}
	}
	initialInputs := consumedFreshArchivedInputs(inputs, m)
	if err := checkImportedFreshSurfaceInputs(root, m, archive, initialInputs); err != nil {
		return nil, err
	}

	reopenPath := "data/quality-check-reopens/" + m.Locale + "/" + consumedFreshReopen + ".json"
	reopenBytes, err := observe(reopenPath)
	if err != nil {
		return nil, err
	}
	var reopen QualityCheckSurfaceReopen
	if err := decodeStrictBundleJSON(reopenBytes, &reopen); err != nil || reopen.ReopenID != m.Units[0].RevisionAuthorizationID || reopen.PreviousSnapshotID != consumedFreshPredecessor || reopen.IntegratedAuthority == nil {
		return nil, fmt.Errorf("consumed Fresh Surface historical reopen mismatch: %v", err)
	}
	frozen, err := surfaceReopenPredecessorCatalog(root, c, m.Locale, reopen.PreviousSnapshotID, reopen.IntegratedAuthority)
	if err != nil {
		return nil, err
	}
	history, err := ReadHistoricalTranslationIntegrity(root, frozen, m.Locale, consumedFreshPredecessor)
	if err != nil {
		return nil, err
	}
	if err := checkFlatHistoricalIntegrity(root, frozen, history); err != nil {
		return nil, err
	}
	proof := &consumedFreshAuthorityReceipt{
		Schema: consumedFreshSchema, Locale: m.Locale, BatchID: m.BatchID, Package: *pkg,
		InitialBundleSHA256: consumedFreshBundle, ArchivedAuthority: consumedFreshOldAuthority, CurrentAuthority: consumedFreshNewAuthority,
		OriginCommit: consumedFreshOldCommit, OriginBlob: consumedFreshOldBlob,
		Reopen:               GlossaryArchiveReference{Path: reopenPath, SHA256: sum(reopenBytes)},
		Finalization:         GlossaryArchiveReference{Path: reopen.PreviousFinalizationPath, SHA256: reopen.PreviousFinalizationSHA256},
		Surface:              GlossaryArchiveReference{Path: reopen.SurfaceReviewPath, SHA256: reopen.SurfaceReviewSHA256},
		HistoricalReferences: history.References,
	}
	originByID, err := consumedFreshReviewerOrigins(root, history, &reopen, proof, bind)
	if err != nil {
		return nil, err
	}
	glossaryPath := glossaryReviewGlossaryPath(m.Locale)
	glossaryBytes, err := observe(glossaryPath)
	if err != nil {
		return nil, err
	}
	g, err := LoadGlossary(root, m.Locale)
	if err != nil {
		return nil, err
	}
	batchDir := filepath.Join(root, consumedFreshBatchPath)
	resultBytes, err := observe(consumedFreshBatchPath + "result.json")
	if err != nil {
		return nil, err
	}
	results, err := verifyRetryBatchResult(batchDir, c, m, resultBytes, false)
	if err != nil {
		return nil, err
	}
	manifestBytes, err := observe(consumedFreshBatchPath + "manifest.json")
	if err != nil {
		return nil, err
	}
	var observedManifest RetranslationBatchManifest
	if err := decodeStrictBundleJSON(manifestBytes, &observedManifest); err != nil || !reflect.DeepEqual(m, &observedManifest) {
		return nil, fmt.Errorf("consumed Fresh Surface manifest changed: %v", err)
	}

	outputs := map[string]protectedTranslation{}
	for i, record := range m.Units {
		u, err := c.Unit(record.UnitID)
		if err != nil {
			return nil, err
		}
		if u.Adapter == nil {
			return nil, fmt.Errorf("consumed Fresh Surface current Page adapter unavailable: %s", u.ID)
		}
		source := GlossaryArchiveReference{Path: u.SourcePath, SHA256: u.SourceSHA256}
		protectedInput := GlossaryArchiveReference{Path: consumedFreshBatchPath + record.InputPath, SHA256: record.InputSHA256}
		for _, ref := range []GlossaryArchiveReference{source, protectedInput} {
			if err := bind(ref); err != nil {
				return nil, err
			}
		}
		p, err := prepareTranslationUnitInput(u, g)
		if err != nil {
			return nil, err
		}
		outputs[u.ID] = p
		choice := selectedRetranslationUnit{batchID: m.BatchID, batchDir: batchDir, artifactEOF: m.ArtifactEOF, manifest: record, result: results.Units[i]}
		v, err := validateSelectedRetranslationCandidateWithOutput(root, c, m.Locale, g, u, choice, &p)
		if err != nil {
			return nil, err
		}
		selection := QualityCheckSnapshotUnit{
			UnitID: u.ID, UnitKind: u.Kind, SelectedBatchID: m.BatchID, SourcePath: u.SourcePath, SourceSHA256: u.SourceSHA256,
			CandidatePath: consumedFreshBatchPath + v.candidatePath, CandidateSHA256: sum(v.candidate),
			ValidationPath: consumedFreshBatchPath + v.validationPath, ValidationSHA256: sum(v.validationData), Attempt: v.attempt,
		}
		for _, ref := range []GlossaryArchiveReference{{Path: selection.CandidatePath, SHA256: selection.CandidateSHA256}, {Path: selection.ValidationPath, SHA256: selection.ValidationSHA256}} {
			if err := bind(ref); err != nil {
				return nil, err
			}
		}
		if err := verifyConsumedFreshAttempts(root, c, m, record, u, v, p, glossaryBytes, initialInputs, observe, archives); err != nil {
			return nil, err
		}
		or, ok := originByID[u.ID]
		if !ok {
			return nil, fmt.Errorf("missing consumed Fresh Surface Reviewer origin: %s", u.ID)
		}
		or.Selection, or.ProtectedInput = selection, protectedInput
		proof.Units = append(proof.Units, or)
	}
	if len(archives) != 38 {
		return nil, fmt.Errorf("consumed Fresh Surface archive exact-set mismatch: %d", len(archives))
	}
	proof.Archives, proof.References = consumedFreshRefSet(archives), consumedFreshRefSet(refs)
	prepared := &consumedFreshPrepared{proof: proof, outputs: outputs}
	prepared.check = func() error {
		if err := checkConsumedFreshAttemptInventory(root, proof); err != nil {
			return err
		}
		if err := checkFlatHistoricalIntegrity(root, frozen, history); err != nil {
			return err
		}
		current, err := freshSurfaceSemanticInputs(root, c, m)
		if err != nil || !reflect.DeepEqual(current, inputs) {
			return fmt.Errorf("consumed Fresh Surface currentness changed: %v", err)
		}
		return checkFrozenRepresentationReferences(root, proof.References)
	}
	return prepared, nil
}

func consumedFreshReviewerOrigins(root string, history *HistoricalFinalizationIntegrity, reopen *QualityCheckSurfaceReopen, proof *consumedFreshAuthorityReceipt, bind func(GlossaryArchiveReference) error) (map[string]consumedFreshUnitProof, error) {
	refs := map[string]string{}
	for _, ref := range history.References {
		refs[ref.Path] = ref.SHA256
	}
	origins := map[string]string{}
	results := map[string]consumedFreshUnitProof{}
	for _, old := range reopen.Units {
		if old.Index < 1 || old.Index > len(history.Finalization.Units) {
			return nil, fmt.Errorf("consumed Fresh Surface original index mismatch")
		}
		entry := history.Finalization.Units[old.Index-1]
		if entry.Rating != "A" || entry.UnitID != old.UnitID || !reflect.DeepEqual(entry.Snapshot, old.Snapshot) {
			return nil, fmt.Errorf("consumed Fresh Surface original A identity mismatch: %s", old.UnitID)
		}
		path := filepath.ToSlash(qualityCheckSnapshotManifestPath("", consumedFreshLocale, entry.SourceSnapshotID))
		ref := GlossaryArchiveReference{Path: path, SHA256: refs[path]}
		if !validSHA256(ref.SHA256) {
			return nil, fmt.Errorf("consumed Fresh Surface Reviewer origin manifest has no immutable SHA: %s", path)
		}
		b, err := readCompatibilityReference(root, ref)
		if err != nil {
			return nil, err
		}
		m, _, err := decodeQualityCheckSnapshot(root, consumedFreshLocale, entry.SourceSnapshotID, b, false, nil, nil)
		if err != nil || m.GlossarySHA256 != history.ReviewerGlossaries[old.Index-1] {
			return nil, fmt.Errorf("consumed Fresh Surface Reviewer glossary mismatch: %s", old.UnitID)
		}
		if err := bind(ref); err != nil {
			return nil, err
		}
		origins[path] = ref.SHA256
		results[old.UnitID] = consumedFreshUnitProof{ReviewerOrigin: ref, ReviewerGlossarySHA256: m.GlossarySHA256}
	}
	if len(origins) != 6 || len(results) != 11 {
		return nil, fmt.Errorf("consumed Fresh Surface Reviewer origin or Unit exact-set mismatch")
	}
	proof.ReviewerOrigins = consumedFreshRefSet(origins)
	return results, nil
}

// The pinned initial archive and its retries must carry the original authority
// bytes. The current validator consumes the current Catalog and candidates.
func consumedFreshArchivedInputs(inputs []generationBundleInput, m *RetranslationBatchManifest) []generationBundleInput {
	out := append([]generationBundleInput(nil), inputs...)
	for _, r := range m.Units {
		out = append(out, generationBundleInput{
			path: "formal/current-source-authority/" + r.UnitID + ".txt",
			data: []byte(consumedFreshOldAuthority + "\n"),
		})
	}
	return out
}

func ProcessConsumedFreshSurfaceAuthority(root string, c *Catalog, o ConsumedFreshSurfaceAuthorityOptions) (*ConsumedFreshSurfaceAuthorityPlan, error) {
	if o.Locale != consumedFreshLocale || o.ContentPackage != consumedFreshPackage || o.BatchID != consumedFreshBatch || o.InitialBundleSHA256 != consumedFreshBundle {
		return nil, fmt.Errorf("class C: exact zh-CN / learn-docs-v1 / chatgpt-zh-CN-079 / initial Bundle SHA required")
	}
	if o.Record {
		if o.PriorSHA256 != "absent" || !validSHA256(o.DependencySHA256) {
			return nil, fmt.Errorf("record requires dependency SHA and prior SHA absent")
		}
	} else if o.PriorSHA256 != "" || o.DependencySHA256 != "" {
		return nil, fmt.Errorf("dependency and prior SHA are record-only")
	}
	var report *ConsumedFreshSurfaceAuthorityPlan
	err := withReadonlyGenerationInputs(root, c, func(current *Catalog) error {
		m, err := readRetranslationProcessManifest(filepath.Join(root, consumedFreshBatchPath), o.Locale, o.BatchID)
		if err != nil {
			return err
		}
		p, err := prepareConsumedFreshAuthority(root, current, m)
		if err != nil {
			return err
		}
		if err := p.check(); err != nil {
			return err
		}
		report, err = publishConsumedFreshAuthority(root, p, o)
		return err
	})
	if err != nil && report != nil && report.Recorded {
		return nil, fmt.Errorf("mutation=unknown: receipt published; preserve and inspect %s: %w", consumedFreshTarget, err)
	}
	return report, err
}

func publishConsumedFreshAuthority(root string, p *consumedFreshPrepared, o ConsumedFreshSurfaceAuthorityOptions) (*ConsumedFreshSurfaceAuthorityPlan, error) {
	data := append(mustJSON(p.proof), '\n')
	sha := sum(data)
	report := &ConsumedFreshSurfaceAuthorityPlan{
		Operation: "plan", Classification: "A", InitialBundleSHA256: p.proof.InitialBundleSHA256,
		DependencySHA256: sha, PriorSHA256: "absent",
		Receipt:   GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sha},
		UnitCount: len(p.proof.Units), ArchiveCount: len(p.proof.Archives), ReviewerOriginCount: len(p.proof.ReviewerOrigins), Mutation: "none",
	}
	before, err := readCompatibilityFile(root, consumedFreshTarget)
	switch {
	case err == nil:
		ref := GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum(before)}
		receipt, err := readConsumedFreshAuthority(root, ref)
		if err != nil || !sameConsumedFreshArtifactProof(receipt, p.proof) {
			return nil, fmt.Errorf("consumed Fresh Surface existing receipt differs; preserve and inspect")
		}
		report.DependencySHA256, report.PriorSHA256, report.Receipt = ref.SHA256, ref.SHA256, ref
		if o.Record {
			return nil, fmt.Errorf("consumed Fresh Surface receipt already recorded; mutation=none")
		}
	case !os.IsNotExist(err):
		return nil, err
	}
	if !o.Record {
		return report, nil
	}
	if sha != o.DependencySHA256 {
		return nil, fmt.Errorf("consumed Fresh Surface dependency CAS conflict; mutation=none")
	}
	destination, err := compatibilityPath(root, consumedFreshTarget, true)
	if err != nil {
		return nil, err
	}
	if err := writeNewGenerationFile(destination, data); err != nil {
		return nil, fmt.Errorf("mutation=unknown: inspect %s before retry: %w", consumedFreshTarget, err)
	}
	report.Operation, report.Recorded, report.Mutation, report.PriorSHA256 = "record", true, "known", "absent"
	if _, err := readCompatibilityReference(root, report.Receipt); err != nil {
		return report, err
	}
	if err := p.check(); err != nil {
		return report, err
	}
	return report, nil
}

func readConsumedFreshAuthority(root string, ref GlossaryArchiveReference) (*consumedFreshAuthorityReceipt, error) {
	if ref.Path != consumedFreshTarget || !validSHA256(ref.SHA256) {
		return nil, fmt.Errorf("invalid consumed Fresh Surface Snapshot receipt reference")
	}
	b, err := readCompatibilityReference(root, ref)
	if err != nil {
		return nil, err
	}
	var p consumedFreshAuthorityReceipt
	if err := contentidentity.StrictJSON(b, &p); err != nil || !bytes.Equal(append(mustJSON(p), '\n'), b) || p.Schema != consumedFreshSchema || p.Locale != consumedFreshLocale || p.Package.ID != consumedFreshPackage || p.BatchID != consumedFreshBatch || p.InitialBundleSHA256 != consumedFreshBundle || len(p.Units) != 11 || len(p.Archives) != 38 || len(p.ReviewerOrigins) != 6 {
		return nil, fmt.Errorf("invalid consumed Fresh Surface receipt: %v", err)
	}
	for _, ref := range p.References {
		if !validSHA256(ref.SHA256) || validateTransportBundlePath(ref.Path) != nil {
			return nil, fmt.Errorf("invalid consumed Fresh Surface reference: %s", ref.Path)
		}
	}
	return &p, nil
}

func prepareSnapshotConsumedFreshAuthority(root string, current *Catalog, locale string, latest *latestRetranslationUnits) (*consumedFreshPrepared, *GlossaryArchiveReference, error) {
	if locale != consumedFreshLocale {
		return nil, nil, nil
	}
	selected := 0
	for _, choice := range latest.selectedByID {
		if choice.machine == nil && choice.batchID == consumedFreshBatch {
			selected++
		}
	}
	if selected == 0 {
		return nil, nil, nil
	}
	b, err := readCompatibilityFile(root, consumedFreshTarget)
	if os.IsNotExist(err) {
		// Preserve the original strict archive validator and its mismatch.
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	ref := GlossaryArchiveReference{Path: consumedFreshTarget, SHA256: sum(b)}
	receipt, err := readConsumedFreshAuthority(root, ref)
	if err != nil {
		return nil, nil, err
	}
	if selected != len(receipt.Units) {
		return prepareConsumedFreshSnapshotContinuation(root, current, locale, latest, receipt, ref)
	}
	// Once Independent QC has bound the original Snapshot, subsequent
	// preparation can use that checkpoint even when every candidate is retained.
	if _, err := os.Lstat(qualityCheckResultsPath(root, locale, consumedFreshReviewed)); err == nil {
		return prepareConsumedFreshSnapshotContinuation(root, current, locale, latest, receipt, ref)
	} else if !os.IsNotExist(err) {
		return nil, nil, err
	}
	m, err := readRetranslationProcessManifest(filepath.Join(root, consumedFreshBatchPath), locale, consumedFreshBatch)
	if err != nil {
		return nil, nil, err
	}
	p, err := prepareConsumedFreshAuthority(root, current, m)
	if err != nil {
		return nil, nil, err
	}
	if !sameConsumedFreshArtifactProof(receipt, p.proof) {
		return nil, nil, fmt.Errorf("consumed Fresh Surface receipt proof changed")
	}
	for _, u := range receipt.Units {
		s := u.Selection
		choice := latest.selectedByID[s.UnitID]
		if choice.machine != nil || choice.batchID != consumedFreshBatch || consumedFreshBatchPath+choice.result.CandidatePath != s.CandidatePath || consumedFreshBatchPath+choice.result.ValidationPath != s.ValidationPath || choice.result.Status != "passed" {
			return nil, nil, fmt.Errorf("Snapshot consumed Fresh Surface latest selection changed: %s", s.UnitID)
		}
	}
	check := p.check
	p.check = func() error {
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return err
		}
		return check()
	}
	return p, &ref, nil
}

func checkConsumedFreshSnapshotSelection(root string, historical *Catalog, s *QualityCheckSnapshotManifest, p *consumedFreshAuthorityReceipt) error {
	changed, err := consumedFreshReplacementIndex(s.ContentPackage, p)
	if err != nil {
		return err
	}
	if s.Locale != p.Locale ||
		!reflect.DeepEqual(s.ContentPackage.AuthorityReferences, p.Package.AuthorityReferences) ||
		s.CurrentRevision != nil || s.CurrentReattestation != nil || (changed >= 0 && s.SnapshotID == consumedFreshReviewed) {
		return fmt.Errorf("consumed Fresh Surface receipt requires its complete ordinary Candidate Snapshot scope")
	}
	if len(s.Units) != len(p.Package.UnitIDs) || len(p.Package.UnitIDs) != 51 || len(p.Units) != 11 {
		return fmt.Errorf("consumed Fresh Surface Snapshot exact-set changed")
	}
	original := map[string]QualityCheckSnapshotUnit{}
	for _, u := range p.Units {
		if _, duplicate := original[u.Selection.UnitID]; duplicate || u.Selection.UnitID == "" || u.Selection.SelectedBatchID != p.BatchID {
			return fmt.Errorf("consumed Fresh Surface receipt Unit exact-set changed")
		}
		original[u.Selection.UnitID] = u.Selection
	}
	retained := 0
	seen := map[string]bool{}
	for i, got := range s.Units {
		if got.UnitID != s.ContentPackage.UnitIDs[i] || got.UnitKind != UnitKindPage || seen[got.UnitID] {
			return fmt.Errorf("consumed Fresh Surface Snapshot ordered membership changed")
		}
		seen[got.UnitID] = true
		oldID := p.Package.UnitIDs[i]
		old, found := original[oldID]
		if !found && got.SelectedBatchID != p.BatchID {
			continue
		}
		got.Index = 0
		if !found || got.UnitKind != old.UnitKind || got.SourcePath != old.SourcePath || got.SourceSHA256 != old.SourceSHA256 || got.RepresentationReconciliation != nil {
			return fmt.Errorf("consumed Fresh Surface Snapshot selection changed: %s", got.UnitID)
		}
		if i == changed {
			if _, _, _, err := consumedFreshRepresentationSuccessor(root, historical, s, p, changed); err != nil {
				return err
			}
		} else if got.SelectedBatchID == p.BatchID {
			if !reflect.DeepEqual(got, old) {
				return fmt.Errorf("consumed Fresh Surface Snapshot selection changed: %s", got.UnitID)
			}
			retained++
		} else if s.SnapshotID == consumedFreshReviewed {
			return fmt.Errorf("consumed Fresh Surface reviewed Snapshot must bind the original exact set")
		}
		delete(original, oldID)
	}
	if len(original) != 0 || retained == 0 {
		return fmt.Errorf("consumed Fresh Surface Snapshot exact-set changed")
	}
	return nil
}

// The legacy flat References list included Go implementation provenance.
// Dedicated evidence groups retain their exact bindings.
func consumedFreshArtifactReferences(p *consumedFreshAuthorityReceipt) []GlossaryArchiveReference {
	var refs []GlossaryArchiveReference
	for _, ref := range p.References {
		if ref.Path == "go.mod" || ref.Path == "go.sum" ||
			strings.HasPrefix(ref.Path, "internal/") && strings.HasSuffix(ref.Path, ".go") {
			continue
		}
		refs = append(refs, ref)
	}
	return refs
}

func sameConsumedFreshArtifactProof(stored, current *consumedFreshAuthorityReceipt) bool {
	a, b := *stored, *current
	a.References, b.References = consumedFreshArtifactReferences(stored), consumedFreshArtifactReferences(current)
	return reflect.DeepEqual(a, b)
}

func consumedFreshHistoricalReferences(p *consumedFreshAuthorityReceipt) ([]GlossaryArchiveReference, error) {
	refs := make([]GlossaryArchiveReference, 0, len(p.References)+len(p.HistoricalReferences))
	seen := make(map[GlossaryArchiveReference]bool)
	for _, group := range [][]GlossaryArchiveReference{consumedFreshArtifactReferences(p), p.HistoricalReferences, p.Archives, p.ReviewerOrigins} {
		for _, ref := range group {
			if !validSHA256(ref.SHA256) {
				return nil, fmt.Errorf("invalid consumed Fresh Surface evidence SHA: %s", ref.Path)
			}
			if !seen[ref] {
				seen[ref] = true
				refs = append(refs, ref)
			}
		}
	}
	return refs, nil
}

// The consumed import already pins its original Surface context in a
// validated Generation archive. Installed locale projections are mutable;
// their historical bytes do not require a replay of the later publication.
// The language/attempt artifacts remain physical, exact immutable evidence.
func readConsumedFreshReference(root string, _ *Catalog, p *consumedFreshAuthorityReceipt, ref GlossaryArchiveReference) ([]byte, error) {
	data, err := readCompatibilityFile(root, ref.Path)
	if err == nil && sum(data) == ref.SHA256 {
		return data, nil
	}
	if slices.Contains(p.Package.AuthorityReferences, ref) || slices.Contains(p.HistoricalReferences, ref) {
		if frozen, err := sourcestorage.ReadHistoricalSource(root, contentidentity.Reference{Path: ref.Path, SHA256: ref.SHA256}); err == nil {
			return frozen, nil
		}
	}
	if err != nil {
		return nil, err
	}
	// Only the original Surface's installed locale context may be read from
	// the archived invocation. Package/source, Reviewer and machine evidence
	// (including any member also named by Surface) are never substituted.
	if !strings.HasPrefix(ref.Path, "locales/"+p.Locale+"/") || !slices.Contains(p.References, ref) ||
		slices.Contains(p.Package.AuthorityReferences, ref) || slices.Contains(p.HistoricalReferences, ref) ||
		slices.Contains(p.Archives, ref) || slices.Contains(p.ReviewerOrigins, ref) {
		return nil, fmt.Errorf("consumed Fresh Surface immutable reference changed: %s", ref.Path)
	}
	data, err = readConsumedFreshArchivedContext(root, p, ref)
	if err != nil {
		return nil, fmt.Errorf("consumed Fresh Surface historical context %s: %w", ref.Path, err)
	}
	return data, nil
}

func readConsumedFreshArchivedContext(root string, p *consumedFreshAuthorityReceipt, ref GlossaryArchiveReference) ([]byte, error) {
	b, err := readCompatibilityReference(root, p.Reopen)
	if err != nil {
		return nil, err
	}
	var reopen QualityCheckSurfaceReopen
	if err := contentidentity.StrictJSON(b, &reopen); err != nil {
		return nil, err
	}
	a := reopen.IntegratedAuthority
	if reopen.SchemaVersion != qualityCheckSurfaceReopenSchemaVersion || reopen.EvidenceType != qualityCheckSurfaceReopenEvidenceType ||
		reopen.Locale != p.Locale || p.Reopen.Path != "data/quality-check-reopens/"+p.Locale+"/"+reopen.ReopenID+".json" ||
		(GlossaryArchiveReference{Path: reopen.PreviousFinalizationPath, SHA256: reopen.PreviousFinalizationSHA256}) != p.Finalization ||
		(GlossaryArchiveReference{Path: reopen.SurfaceReviewPath, SHA256: reopen.SurfaceReviewSHA256}) != p.Surface ||
		a == nil || a.Locale != p.Locale || a.Stage != "failed" || a.ReviewID != reopen.SurfaceReviewID ||
		a.Receipt != p.Surface || !slices.Contains(a.Context, ref) || a.Receipt == ref || a.Evidence == ref {
		return nil, fmt.Errorf("reference outside exact consumed Surface context: %s", ref.Path)
	}
	// These independently accepted facts must still exist with their original
	// physical hashes; an archived copy cannot conceal their corruption.
	for _, r := range []GlossaryArchiveReference{p.Surface, p.Finalization, a.Evidence} {
		if _, err := readCompatibilityReference(root, r); err != nil {
			return nil, err
		}
	}
	base := "data/retranslation-runs/" + p.Locale + "/" + p.BatchID + "/"
	importPath := base + "generation-imports/initial-manifest.json"
	var importRef GlossaryArchiveReference
	for _, r := range p.References {
		if r.Path == importPath {
			if importRef.Path != "" {
				return nil, fmt.Errorf("duplicate consumed Surface initial import")
			}
			importRef = r
		}
	}
	if importRef.Path == "" || !validSHA256(importRef.SHA256) || !validSHA256(p.InitialBundleSHA256) {
		return nil, fmt.Errorf("consumed Surface initial invocation not bound")
	}
	b, err = readCompatibilityReference(root, importRef)
	if err != nil {
		return nil, err
	}
	var imported GenerationResultBundleManifest
	if err := contentidentity.StrictJSON(b, &imported); err != nil {
		return nil, err
	}
	archiveRef := GlossaryArchiveReference{Path: importedGenerationArchive(p.Locale, p.InitialBundleSHA256), SHA256: p.InitialBundleSHA256}
	if !slices.Contains(p.Archives, archiveRef) {
		return nil, fmt.Errorf("consumed Surface initial archive not bound")
	}
	archive, err := readCompatibilityReference(root, archiveRef)
	if err != nil {
		return nil, err
	}
	gm, files, err := readGenerationBundle(archive)
	if err != nil {
		return nil, err
	}
	if err := checkImportedGenerationIdentity(imported, gm, archive, files); err != nil {
		return nil, err
	}
	if gm.Locale != p.Locale || gm.BatchID != p.BatchID || gm.TaskKind != surfaceFreshGenerationTask || gm.Attempt != 1 {
		return nil, fmt.Errorf("consumed Surface archive invocation mismatch")
	}
	// Require the original receipt, judgment and reopen to be the very ones
	// named by this archive. Select by RepositoryPath AND BundlePath, not SHA
	// alone; the same bytes may occur at unrelated archive members.
	for _, r := range []GlossaryArchiveReference{p.Reopen, p.Surface, p.Finalization, a.Evidence, ref} {
		path := "formal/surface-authority/" + r.Path
		data, ok := files[path]
		matches := 0
		for _, member := range gm.Files {
			if member.BundlePath == path && member.RepositoryPath == r.Path && member.SHA256 == r.SHA256 && member.Size == int64(len(data)) {
				matches++
			}
		}
		if !ok || matches != 1 || sum(data) != r.SHA256 {
			return nil, fmt.Errorf("consumed Surface archived member mismatch: %s", r.Path)
		}
	}
	return files["formal/surface-authority/"+ref.Path], nil
}

func checkConsumedFreshCurrentCandidates(root string, c *Catalog, s *QualityCheckSnapshotManifest, p *consumedFreshAuthorityReceipt) error {
	affected := make(map[string]bool, len(p.Units))
	for _, unit := range p.Units {
		affected[unit.Selection.UnitID] = true
	}
	for i, selected := range s.Units {
		if !affected[p.Package.UnitIDs[i]] {
			continue
		}
		candidate, err := readCompatibilityReference(root, GlossaryArchiveReference{
			Path: selected.CandidatePath, SHA256: selected.CandidateSHA256,
		})
		if err != nil {
			return err
		}
		if err := ValidateTranslationUnitCandidate(root, c, selected.UnitID, s.Locale, candidate); err != nil {
			return fmt.Errorf("%s: consumed Fresh Surface current validation: %w", selected.UnitID, err)
		}
		if selected.UnitID != p.Package.UnitIDs[i] {
			u, err := c.Unit(selected.UnitID)
			if err != nil {
				return err
			}
			e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, selected)
			if err != nil {
				return err
			}
			g, err := LoadGlossary(root, s.Locale)
			if err != nil {
				return err
			}
			choice := selectedRetranslationUnit{batchID: selected.SelectedBatchID, batchDir: e.batchDir, manifest: e.record, result: e.result}
			v, err := validateSelectedRetranslationCandidate(root, c, s.Locale, g, u, choice)
			if err != nil || v.attempt != selected.Attempt || sum(v.candidate) != selected.CandidateSHA256 || sum(v.validationData) != selected.ValidationSHA256 {
				return fmt.Errorf("%s: consumed Fresh Surface representation current evidence mismatch: %v", selected.UnitID, err)
			}
		}
	}
	return nil
}

func checkSnapshotConsumedFreshAuthority(root string, s *QualityCheckSnapshotManifest, current bool, prepared ...*consumedFreshPrepared) (*consumedFreshAuthorityReceipt, error) {
	return checkSnapshotConsumedFreshAuthorityWithContext(root, nil, s, current, prepared...)
}

func checkSnapshotConsumedFreshAuthorityWithContext(root string, historical *Catalog, s *QualityCheckSnapshotManifest, current bool, prepared ...*consumedFreshPrepared) (*consumedFreshAuthorityReceipt, error) {
	if s.ConsumedFreshSurfaceAuthority == nil {
		if current && s.Locale == consumedFreshLocale && s.ContentPackage != nil && s.ContentPackage.ID == consumedFreshPackage {
			for _, u := range s.Units {
				if u.SelectedBatchID == consumedFreshBatch {
					return nil, fmt.Errorf("current Snapshot requires its consumed Fresh Surface authority receipt")
				}
			}
		}
		return nil, nil
	}
	ref := *s.ConsumedFreshSurfaceAuthority
	var p *consumedFreshAuthorityReceipt
	reuse := !current && len(prepared) > 0 && prepared[0] != nil &&
		prepared[0].proof != nil && prepared[0].verifiedRoot == root && prepared[0].verifiedRef == ref
	if reuse {
		// Every historical Snapshot still binds its own receipt to disk.
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return nil, err
		}
		p = prepared[0].proof
	} else {
		var err error
		p, err = readConsumedFreshAuthority(root, ref)
		if err != nil {
			return nil, err
		}
	}
	if err := checkConsumedFreshSnapshotSelection(root, historical, s, p); err != nil {
		return nil, err
	}
	if err := checkConsumedFreshAttemptInventory(root, p); err != nil {
		return nil, err
	}
	if reuse {
		return p, nil
	}
	refs, err := consumedFreshHistoricalReferences(p)
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		if _, err := readConsumedFreshReference(root, historical, p, ref); err != nil {
			return nil, err
		}
	}
	return p, nil
}
