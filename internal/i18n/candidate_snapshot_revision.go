package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
)

// The baseline's assessment or finalized A remains sealed. This additive
// projection binds exact authorized machine-valid replacements; fresh language
// work acquires no Reviewer rating here.
type QualityCheckSnapshotRevision struct {
	Baseline        GlossaryArchiveReference   `json:"baseline"`
	Delta           []QualityCheckSnapshotUnit `json:"delta"`
	Evidence        []GlossaryArchiveReference `json:"immutable_evidence"`
	Identity        string                     `json:"identity_sha256"`
	SourceSuccessor *snapshotSourceSuccessor   `json:"source_successor,omitempty"`
}

func snapshotRevisionIdentity(p QualityCheckSnapshotRevision) string {
	p.Identity = ""
	return sum(mustJSON(p))
}

func choiceMatchesSnapshot(locale string, choice selectedRetranslationUnit, old QualityCheckSnapshotUnit) bool {
	if choice.machine != nil {
		return reflect.DeepEqual(choice.machine.snapshot(old.Index), old)
	}
	base := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/"
	return choice.batchID == old.SelectedBatchID && base+choice.result.CandidatePath == old.CandidatePath && base+choice.result.ValidationPath == old.ValidationPath
}

// Explicit successors of a complete machine baseline use the normal exact
// revision projection without searching the directory of historical Snapshots.
func prepareExplicitSnapshotRevision(root string, c *Catalog, options QualityCheckSnapshotOptions, pkg *QualityCheckSnapshotPackage, commitChecks ...*[]func() error) (*QualityCheckSnapshotManifest, error) {
	base, err := readQualityCheckSnapshotForReview(root, options.Locale, options.PreviousSnapshotID, c)
	if err != nil {
		return nil, err
	}
	if base.CurrentReattestation == nil || base.CurrentRevision == nil {
		return nil, fmt.Errorf("explicit revision Snapshot requires an existing current machine baseline")
	}
	latest, err := selectLatestRetranslationUnits(root, c, options.Locale)
	if err != nil {
		return nil, err
	}
	if len(base.Units) != len(latest.ordered) {
		return nil, fmt.Errorf("explicit revision Snapshot requires complete current membership")
	}
	g, err := LoadGlossary(root, options.Locale)
	if err != nil {
		return nil, err
	}
	outputs, outputChecks, err := prepareSnapshotRevisionOutputs(root, c, options.Locale, g, revisionDeltaSelection(options.Locale, base, latest))
	if err != nil {
		return nil, err
	}
	revision, units, err := buildSnapshotRevision(root, c, options.Locale, base, latest, outputs)
	if err != nil {
		return nil, err
	}
	s := &QualityCheckSnapshotManifest{
		SchemaVersion: QualityCheckSnapshotSchemaVersion, SnapshotID: options.SnapshotID, Locale: base.Locale,
		GlossaryPath: base.GlossaryPath, GlossarySHA256: base.GlossarySHA256, ContentPackage: pkg,
		UnitCount: base.UnitCount, PageCount: base.PageCount, ExampleCount: base.ExampleCount, Units: units,
		CurrentReattestation: base.CurrentReattestation, CurrentRevision: revision,
	}
	checks, err := bindSnapshotPackageAndConsumedAuthority(root, c, s, nil, outputChecks)
	if err != nil {
		return nil, err
	}
	selection, err := snapshotSelectionCheck(root, c, options.Locale, latest, s)
	if err != nil {
		return nil, err
	}
	checks = append(checks, selection, func() error { return checkSnapshotReattestation(root, c, s, true) })
	if len(commitChecks) > 0 {
		*commitChecks[0] = append(*commitChecks[0], checks...)
	} else {
		for _, check := range checks {
			if err := check(); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// Only the exact revised candidates need another output reconstruction. The
// unchanged selections have already been validated by the machine baseline.
func revisionDeltaSelection(locale string, base *QualityCheckSnapshotManifest, latest *latestRetranslationUnits) *latestRetranslationUnits {
	delta := *latest
	delta.ordered = nil
	for i, u := range latest.ordered {
		if !choiceMatchesSnapshot(locale, latest.selectedByID[u.ID], base.Units[i]) {
			delta.ordered = append(delta.ordered, u)
		}
	}
	return &delta
}

func selectedMixedSnapshot(root string, c *Catalog, locale string, latest *latestRetranslationUnits, outputs ...map[string]protectedTranslation) (*CurrentTranslationAuthorization, *QualityCheckSnapshotRevision, []QualityCheckSnapshotUnit, error) {
	if len(c.TranslationScope) == 0 {
		return nil, nil, nil, nil
	}
	entries, err := os.ReadDir(filepath.Join(root, "data/quality-check-snapshots", locale))
	if os.IsNotExist(err) {
		return nil, nil, nil, nil
	}
	if err != nil {
		return nil, nil, nil, err
	}
	var baseline *QualityCheckSnapshotManifest
	var rejected bool
	for _, e := range entries {
		if !e.IsDir() || e.Name()[0] == '.' {
			continue
		}
		s, err := readQualityCheckSnapshotSelection(root, locale, e.Name())
		if err != nil {
			return nil, nil, nil, err
		}
		if s.CurrentReattestation == nil || len(s.Units) != len(latest.ordered) {
			continue
		}
		inScope := true
		for i, u := range s.Units {
			if u.UnitID != latest.ordered[i].ID {
				inScope = false
			}
		}
		if !inScope {
			continue
		}
		changed, authorized := 0, true
		for _, u := range s.Units {
			choice, ok := latest.selectedByID[u.UnitID]
			if !ok || !choiceMatchesSnapshot(locale, choice, u) {
				changed++
				if !ok || choice.manifest.PreviousSnapshotID != s.SnapshotID {
					authorized = false
				}
			}
		}
		if changed == 0 {
			continue
		}
		rejected = true
		if !authorized {
			continue
		}
		if baseline != nil {
			return nil, nil, nil, fmt.Errorf("ambiguous current revision baseline")
		}
		baseline = s
	}
	if baseline == nil {
		if rejected {
			return nil, nil, nil, fmt.Errorf("latest candidate replacement lacks exact current baseline revision authorization")
		}
		return nil, nil, nil, nil
	}
	baseline, err = readQualityCheckSnapshotForReview(root, locale, baseline.SnapshotID, c)
	if err != nil {
		return nil, nil, nil, err
	}
	p, units, err := buildSnapshotRevision(root, c, locale, baseline, latest, outputs...)
	return baseline.CurrentReattestation, p, units, err
}

// A finalized historical baseline may still name the old representation. Its
// exact machine successor supplies the frozen world; fresh successors require
// their own replacement reopen. Neither the historical manifest nor its A
// judgments are rewritten. Only fresh language work enters CurrentRevision.
func selectedRepresentationMixedSnapshot(root string, c *Catalog, locale string, latest *latestRetranslationUnits) (*QualityCheckSnapshotRevision, []QualityCheckSnapshotUnit, []func() error, error) {
	hasMachine := false
	var base *QualityCheckSnapshotManifest
	for _, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		if choice.machine != nil {
			hasMachine = true
			continue
		}
		r := choice.manifest
		if r.RevisionFeedbackSource != RepresentationRevisionFeedback || r.PreviousSnapshotID == "" {
			continue
		}
		s, err := readQualityCheckSnapshot(root, locale, r.PreviousSnapshotID, false)
		if err != nil {
			return nil, nil, nil, err
		}
		if s.CurrentReattestation != nil || len(s.Units) != len(latest.ordered) {
			continue
		}
		unchanged := false
		for _, old := range s.Units {
			unchanged = unchanged || old.UnitID == u.ID
		}
		if !unchanged {
			if base != nil && base.SnapshotID != s.SnapshotID {
				return nil, nil, nil, fmt.Errorf("ambiguous representation mixed baseline")
			}
			base = s
		}
	}
	// Later ordinary revisions keep their own baseline contract. Neither a
	// receipt nor the newest directory name selects a replacement baseline.
	if !hasMachine || base == nil || len(c.TranslationScope) == 0 {
		return nil, nil, nil, nil
	}
	return representationMixedSnapshot(root, c, locale, base, latest)
}

func representationMixedSnapshot(root string, c *Catalog, locale string, base *QualityCheckSnapshotManifest, latest *latestRetranslationUnits) (*QualityCheckSnapshotRevision, []QualityCheckSnapshotUnit, []func() error, error) {
	if len(base.Units) != len(latest.ordered) {
		return nil, nil, nil, nil
	}
	fresh := *latest
	fresh.ordered = nil
	var historical *Catalog
	for i, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		if base.Units[i].UnitID == u.ID {
			continue
		}
		if choice.machine == nil {
			fresh.ordered = append(fresh.ordered, u)
		} else {
			_, selected, err := machineSnapshotEvidence(root, c, locale, choice.machine.snapshot(i+1), nil)
			if err != nil {
				return nil, nil, nil, err
			}
			if selected.receipt.Options.PreviousSnapshotID != base.SnapshotID || !reflect.DeepEqual(selected.unit.Predecessor, base.Units[i]) {
				return nil, nil, nil, fmt.Errorf("representation mixed baseline machine predecessor mismatch")
			}
			historical = selected.ctx.resolution.HistoricalCatalog
		}
	}
	if len(fresh.ordered) == 0 || historical == nil {
		return nil, nil, nil, nil
	}
	history, err := ReadHistoricalTranslationIntegrity(root, historical, locale, base.SnapshotID)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(history.Finalization.Units) != len(base.Units) {
		return nil, nil, nil, fmt.Errorf("representation mixed baseline finalization scope mismatch")
	}
	// This is the existing current-eligibility assessment, including frozen
	// invocation provenance. Imported history is read as evidence, never fed
	// through today's inherited editing decoder. Changed IDs remain stale here
	// until each explicit replacement authority below is independently proved.
	assessment, err := prepareCurrentTranslationAssessment(root, c, locale, *history, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, nil, err
	}
	refs := map[string]GlossaryArchiveReference{}
	bind := func(r GlossaryArchiveReference) error {
		b, err := readCompatibilityFile(root, r.Path)
		if err != nil || sum(b) != r.SHA256 || (refs[r.Path].SHA256 != "" && refs[r.Path] != r) {
			return fmt.Errorf("representation mixed evidence mismatch: %s", r.Path)
		}
		refs[r.Path] = r
		return nil
	}
	for _, ref := range []GlossaryArchiveReference{assessment.authorization.Glossary, assessment.authorization.UnifiedReview} {
		if err := bind(ref); err != nil {
			return nil, nil, nil, err
		}
	}
	finalization, err := successorReference(root, filepath.ToSlash(filepath.Join("data/quality-check-snapshots", locale, base.SnapshotID, "finalization.json")))
	if err != nil {
		return nil, nil, nil, err
	}
	if err := bind(finalization); err != nil {
		return nil, nil, nil, err
	}
	projected := append([]QualityCheckSnapshotUnit(nil), base.Units...)
	verifier := NewRepresentationSuccessorVerifier(root, c, locale)
	for i, old := range base.Units {
		u, choice := latest.ordered[i], latest.selectedByID[latest.ordered[i].ID]
		accepted := history.Finalization.Units[i]
		if accepted.Rating != "A" || !reflect.DeepEqual(accepted.Snapshot, old) || old.Index != i+1 || !selectedRetranslationIdentityMatches(u, choice) || old.SourcePath != u.SourcePath || old.SourceSHA256 != u.SourceSHA256 || old.UnitKind != u.Kind {
			return nil, nil, nil, fmt.Errorf("representation mixed baseline exact membership mismatch")
		}
		if old.UnitID == u.ID {
			x := assessment.authorization.Units[i]
			if !choiceMatchesSnapshot(locale, choice, old) || x.Classification != "compatible" || x.Validation != "passed" {
				return nil, nil, nil, fmt.Errorf("representation mixed unchanged Unit lacks exact current A carry: %s", u.ID)
			}
			if _, err := readSnapshotUnitRepositoryEvidence(root, c, locale, old); err != nil {
				return nil, nil, nil, err
			}
			continue
		}
		if choice.machine != nil {
			p, evidence, err := verifier.Verify(old.UnitID, u.ID)
			if err != nil || p == nil || p.StableIndex != old.Index || choice.machine.receipt.Options.PreviousSnapshotID != base.SnapshotID || !reflect.DeepEqual(choice.machine.unit.Predecessor, old) || *p != choice.machine.unit.Replacement {
				return nil, nil, nil, fmt.Errorf("representation mixed machine replacement mismatch: %v", err)
			}
			for _, ref := range evidence {
				if err := bind(ref); err != nil {
					return nil, nil, nil, err
				}
			}
			projected[i] = choice.machine.snapshot(i + 1)
			continue
		}
		r := choice.manifest
		if r.PreviousSnapshotID != base.SnapshotID || r.RevisionFeedbackSource != RepresentationRevisionFeedback {
			return nil, nil, nil, fmt.Errorf("representation mixed fresh successor lacks exact predecessor authorization")
		}
		reopen, err := readCurrentQualityCheckSurfaceReopen(root, c, locale, r.RevisionAuthorizationID)
		if err != nil {
			return nil, nil, nil, err
		}
		if reopen.PreviousSnapshotID != base.SnapshotID || reopen.AuthoritySource != RepresentationMachineAuthority || reopen.ReplacementContext == nil || len(reopen.Units) != 1 || reopen.Units[0].UnitID != u.ID || !reflect.DeepEqual(reopen.Units[0].Snapshot, old) || reopen.Units[0].Finding != r.PreviousFinding {
			return nil, nil, nil, fmt.Errorf("representation mixed fresh reopen predecessor mismatch")
		}
		resolution, err := replacementResolution(root, c, reopen.ReplacementContext)
		if err != nil {
			return nil, nil, nil, err
		}
		p, ok := resolution.Units[old.UnitID]
		if !ok || p.CurrentUnitID != u.ID || p.StableIndex != old.Index || reopen.Units[0].Replacement == nil || *reopen.Units[0].Replacement != p {
			return nil, nil, nil, fmt.Errorf("representation mixed fresh replacement mapping mismatch")
		}
		ref, err := successorReference(root, filepath.ToSlash(filepath.Join("data/quality-check-reopens", locale, r.RevisionAuthorizationID+".json")))
		if err != nil {
			return nil, nil, nil, err
		}
		if err := bind(ref); err != nil {
			return nil, nil, nil, err
		}
		// This transient row only selects the fully validated fresh candidate
		// below. No projected old candidate or projected A is persisted.
		projected[i].UnitID = u.ID
		projected[i].RepresentationReconciliation = nil
	}
	outputs, checks, err := prepareSnapshotRevisionOutputs(root, c, locale, g, &fresh)
	if err != nil {
		return nil, nil, nil, err
	}
	p, units, err := buildSnapshotRevisionProjection(root, c, locale, base, projected, latest, outputs)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, ref := range p.Evidence {
		if err := bind(ref); err != nil {
			return nil, nil, nil, err
		}
	}
	p.Evidence = nil
	for _, ref := range refs {
		p.Evidence = append(p.Evidence, ref)
	}
	sort.Slice(p.Evidence, func(i, j int) bool { return p.Evidence[i].Path < p.Evidence[j].Path })
	p.Identity = snapshotRevisionIdentity(*p)
	checks = append(checks, func() error { return assessment.verify(root, c) })
	return p, units, checks, nil
}

func buildSnapshotRevision(root string, c *Catalog, locale string, base *QualityCheckSnapshotManifest, latest *latestRetranslationUnits, outputs ...map[string]protectedTranslation) (*QualityCheckSnapshotRevision, []QualityCheckSnapshotUnit, error) {
	return buildSnapshotRevisionProjection(root, c, locale, base, base.Units, latest, outputs...)
}

// projected is invocation-local membership, authenticated before this call.
// Baseline and QC evidence always refer to the immutable historical Snapshot.
func buildSnapshotRevisionProjection(root string, c *Catalog, locale string, base *QualityCheckSnapshotManifest, projected []QualityCheckSnapshotUnit, latest *latestRetranslationUnits, outputs ...map[string]protectedTranslation) (*QualityCheckSnapshotRevision, []QualityCheckSnapshotUnit, error) {
	baselinePath := "data/quality-check-snapshots/" + locale + "/" + base.SnapshotID + "/manifest.json"
	ref, err := successorReference(root, baselinePath)
	if err != nil {
		return nil, nil, err
	}
	p := &QualityCheckSnapshotRevision{Baseline: ref, Delta: []QualityCheckSnapshotUnit{}, Evidence: []GlossaryArchiveReference{}}
	refs := map[string]GlossaryArchiveReference{ref.Path: ref}
	if base.CurrentRevision != nil {
		for _, r := range base.CurrentRevision.Evidence {
			refs[r.Path] = r
		}
	}
	add := func(path string) error {
		r, err := successorReference(root, path)
		if err == nil {
			refs[path] = r
		}
		return err
	}
	g, err := LoadGlossary(root, locale)
	if err != nil {
		return nil, nil, err
	}
	results, err := readQualityCheckResults(root, locale, base)
	if err != nil {
		return nil, nil, err
	}
	units := append([]QualityCheckSnapshotUnit(nil), projected...)
	invocations := map[string][]GlossaryArchiveReference{}
	bridgeInputs := map[string][]generationBundleInput{}
	for i, old := range projected {
		u := latest.ordered[i]
		choice, ok := latest.selectedByID[old.UnitID]
		if !ok || !selectedRetranslationIdentityMatches(u, choice) || old.SourceSHA256 != u.SourceSHA256 || old.SourcePath != u.SourcePath || old.UnitKind != u.Kind {
			return nil, nil, fmt.Errorf("revision baseline source/selection drift: %s", old.UnitID)
		}
		// An invocation-local projected fresh ID is never an unchanged
		// selection, even if a transport happened to reuse its old paths.
		if choiceMatchesSnapshot(locale, choice, old) && (old.UnitID == base.Units[i].UnitID || choice.machine != nil) {
			continue
		}
		r := choice.manifest
		if r.PreviousSnapshotID != base.SnapshotID {
			return nil, nil, fmt.Errorf("revision previous Snapshot mismatch")
		}
		if r.RevisionFeedbackSource == "quality_check" {
			found := false
			if results != nil {
				for _, j := range results.Results {
					if j.UnitID == u.ID && (j.Rating == "B" || j.Rating == "C" || j.Rating == "D") && j.Rating == r.PreviousRating && j.Finding != "" && j.Finding == r.PreviousFinding {
						found = true
					}
				}
			}
			if !found {
				return nil, nil, fmt.Errorf("revision requires exact predecessor B/C/D finding: %s", u.ID)
			}
			if err := add("data/quality-check-snapshots/" + locale + "/" + base.SnapshotID + "/quality-check-results.json"); err != nil {
				return nil, nil, err
			}
		} else if !isReopenFeedback(r.RevisionFeedbackSource) {
			return nil, nil, fmt.Errorf("unauthorized latest replacement: %s", u.ID)
		}
		if authority, err := currentTranslationAuthority(root, u, locale); err != nil || !validSHA256(authority) {
			return nil, nil, fmt.Errorf("unknown revision adapter/parser: %s", u.ID)
		}
		v, boundRefs, err := snapshotBoundCurrentValidationCandidate(root, c, locale, u, choice)
		bound := v != nil
		if err == nil && !bound {
			v, err = validateSelectedRetranslationCandidateWithOutput(root, c, locale, g, u, choice, snapshotPreparedOutput(outputs, u.ID))
		}
		if err != nil {
			return nil, nil, err
		}
		key := choice.batchID
		if v.attempt > 1 {
			key += fmt.Sprintf("/%s/%d", u.ID, v.attempt)
		}
		generationRefs, verified := invocations[key]
		if !verified {
			if bound {
				generationRefs = boundRefs
			} else {
				generationRefs, err = verifySnapshotRevisionInvocation(root, c, locale, choice, v, latest.selectedByID, bridgeInputs)
			}
			if err != nil {
				return nil, nil, err
			}
			invocations[key] = generationRefs
		}
		for _, ref := range generationRefs {
			refs[ref.Path] = ref
		}
		batch := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/"
		for _, path := range []string{batch + "manifest.json", batch + "result.json", batch + r.InputPath, batch + v.candidatePath, batch + v.validationPath} {
			if err := add(path); err != nil {
				return nil, nil, err
			}
		}
		n := old
		n.SelectedBatchID = choice.batchID
		n.CandidatePath = batch + v.candidatePath
		n.CandidateSHA256 = sum(v.candidate)
		n.ValidationPath = batch + v.validationPath
		n.ValidationSHA256 = sum(v.validationData)
		n.Attempt = v.attempt
		n.RepresentationReconciliation = nil
		units[i] = n
		p.Delta = append(p.Delta, n)
	}
	if len(p.Delta) == 0 {
		return nil, nil, fmt.Errorf("mixed Snapshot requires a nonempty authorized delta")
	}
	for _, r := range refs {
		p.Evidence = append(p.Evidence, r)
	}
	sort.Slice(p.Evidence, func(i, j int) bool { return p.Evidence[i].Path < p.Evidence[j].Path })
	p.Identity = snapshotRevisionIdentity(*p)
	return p, units, nil
}

func checkMixedSnapshot(root string, c *Catalog, s *QualityCheckSnapshotManifest, current bool, seen map[string]bool, reviewLineage ...map[string]bool) error {
	p := s.CurrentRevision
	if p.Identity != snapshotRevisionIdentity(*p) || len(p.Delta) == 0 || !validSHA256(p.Baseline.SHA256) || p.Baseline.Path == "data/quality-check-snapshots/"+s.Locale+"/"+s.SnapshotID+"/manifest.json" {
		return fmt.Errorf("mixed Snapshot proof identity mismatch")
	}
	last := 0
	for _, u := range p.Delta {
		if u.Index <= last || u.Index > len(s.Units) || !reflect.DeepEqual(s.Units[u.Index-1], u) {
			return fmt.Errorf("mixed Snapshot delta exact-set mismatch")
		}
		last = u.Index
	}
	if p.SourceSuccessor != nil {
		return checkSourceSuccessorSnapshot(root, c, s, current)
	}
	if !current || c == nil {
		return nil
	}
	if seen[s.SnapshotID] {
		return fmt.Errorf("mixed Snapshot baseline cycle")
	}
	seen[s.SnapshotID] = true
	defer delete(seen, s.SnapshotID)
	for _, r := range p.Evidence {
		b, err := readCompatibilityFile(root, r.Path)
		if err != nil || sum(b) != r.SHA256 {
			return fmt.Errorf("mixed Snapshot evidence changed: %s", r.Path)
		}
	}
	b, err := readCompatibilityFile(root, p.Baseline.Path)
	if err != nil || sum(b) != p.Baseline.SHA256 {
		return fmt.Errorf("mixed Snapshot baseline missing/changed")
	}
	id := filepath.Base(filepath.Dir(p.Baseline.Path))
	if p.Baseline.Path != "data/quality-check-snapshots/"+s.Locale+"/"+id+"/manifest.json" {
		return fmt.Errorf("mixed Snapshot baseline path mismatch")
	}
	base, err := readQualityCheckSnapshot(root, s.Locale, id, false)
	if err != nil {
		return err
	}
	projected := base.CurrentReattestation == nil && s.CurrentReattestation == nil
	sealedBase := false
	var sealedEvidence map[string]string
	if !reflect.DeepEqual(base.CurrentReattestation, s.CurrentReattestation) {
		return fmt.Errorf("mixed Snapshot sealed assessment mismatch")
	}
	if projected {
		// The explicit replacement projection below authenticates the complete
		// historical finalization and current scope; no retroactive assessment.
	} else if base.CurrentRevision != nil && !base.rereviewRoot() {
		// The current mixed Snapshot already binds and checks the flattened
		// evidence of its ancestors. A normalized same-source QC ancestor
		// needs immutable membership/finding integrity, not another execution
		// of its imported representation and operation admission.
		sealedEvidence = map[string]string{}
		for _, ref := range p.Evidence {
			sealedEvidence[ref.Path] = ref.SHA256
		}
		sealed, checkErr := checkSealedCurrentRevisionAncestor(root, c, base, sealedEvidence, seen, reviewLineage...)
		if checkErr != nil {
			return checkErr
		}
		sealedBase = sealed
		if !sealed {
			err = checkMixedSnapshot(root, c, base, true, seen, reviewLineage...)
		}
	} else {
		err = checkSnapshotReattestation(root, c, base, true, reviewLineage...)
	}
	if err != nil {
		return err
	}
	// Reconstruct the exact selected set from this Snapshot, not an arbitrary
	// future latest batch; new latest selection cannot revoke frozen judgment.
	latest := &latestRetranslationUnits{selectedByID: map[string]selectedRetranslationUnit{}}
	ordered, _, _, err := localeWorkflowUnitList(c)
	if err != nil {
		return err
	}
	latest.ordered = ordered
	if len(ordered) != len(s.Units) || len(base.Units) != len(s.Units) {
		return fmt.Errorf("mixed Snapshot scope drift")
	}
	evaluation := newQualityCheckEvaluation(root, s.Locale, c)
	if err := evaluation.bindAcceptedMachineFacts(base); err != nil {
		return err
	}
	for _, u := range s.Units {
		if u.RepresentationReconciliation != nil {
			evidence, err := evaluation.readSnapshotUnitRepositoryEvidence(base.SnapshotID, u)
			if err != nil {
				return err
			}
			latest.selectedByID[u.UnitID] = selectedRetranslationUnit{batchID: u.SelectedBatchID, machine: evidence.machine, result: RetranslationUnitResult{UnitID: u.UnitID, UnitKind: u.UnitKind, Status: "passed", CandidatePath: u.CandidatePath, ValidationPath: u.ValidationPath}}
			continue
		}
		e, err := readSnapshotUnitRepositoryEvidence(root, c, s.Locale, u)
		if err != nil {
			return err
		}
		latest.selectedByID[u.UnitID] = selectedRetranslationUnit{batchID: u.SelectedBatchID, batchDir: e.batchDir, manifest: e.record, result: e.result}
	}
	if projected {
		want, units, checks, err := representationMixedSnapshot(root, c, s.Locale, base, latest)
		if err != nil {
			return err
		}
		for _, check := range checks {
			if err := check(); err != nil {
				return err
			}
		}
		if want == nil || !reflect.DeepEqual(want, p) || !reflect.DeepEqual(units, s.Units) {
			return fmt.Errorf("mixed Snapshot representation projection mismatch")
		}
		return nil
	}
	g, err := LoadGlossary(root, s.Locale)
	if err != nil {
		return err
	}
	if sealedBase {
		if err := checkUnchangedCurrentRevisionCandidates(root, c, s.Locale, g, base, latest, sealedEvidence); err != nil {
			return err
		}
	}
	outputs, checks, err := prepareSnapshotRevisionOutputs(root, c, s.Locale, g, revisionDeltaSelection(s.Locale, base, latest))
	if err != nil {
		return err
	}
	want, units, err := buildSnapshotRevision(root, c, s.Locale, base, latest, outputs)
	if err != nil {
		return err
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	if !reflect.DeepEqual(want, p) || !reflect.DeepEqual(units, s.Units) {
		return fmt.Errorf("mixed Snapshot baseline + delta projection mismatch")
	}
	if len(reviewLineage) > 0 {
		reviewLineage[0][sum(mustJSON(s))] = true
	}
	return nil
}

// A mixed Snapshot already carries the cumulative immutable evidence list.
// Check its ancestor's structural and QC projection against those checked
// hashes. Only a same-source ordinary current editor qualifies. Existing
// representation/source replacement admission retains its own reader.
func checkSealedCurrentRevisionAncestor(root string, c *Catalog, s *QualityCheckSnapshotManifest, evidence map[string]string, seen map[string]bool, reviewLineage ...map[string]bool) (bool, error) {
	p := s.CurrentRevision
	if p == nil || p.SourceSuccessor != nil || s.rereviewRoot() || s.CurrentReattestation == nil {
		return false, nil
	}
	for _, u := range p.Delta {
		m, err := readRetranslationProcessManifest(filepath.Join(root, "data/retranslation-runs", s.Locale, u.SelectedBatchID), s.Locale, u.SelectedBatchID)
		if err != nil {
			return false, err
		}
		if m.ProtectionMode != currentRevisionProtection {
			return false, nil
		}
	}
	if seen[s.SnapshotID] {
		return false, fmt.Errorf("sealed revision baseline cycle")
	}
	seen[s.SnapshotID] = true
	defer delete(seen, s.SnapshotID)
	if err := checkMixedSnapshot(root, nil, s, false, seen); err != nil {
		return false, err
	}
	for _, ref := range p.Evidence {
		if evidence[ref.Path] != ref.SHA256 {
			return false, fmt.Errorf("sealed ancestor evidence differs: %s", ref.Path)
		}
	}
	id := filepath.Base(filepath.Dir(p.Baseline.Path))
	if p.Baseline.Path != "data/quality-check-snapshots/"+s.Locale+"/"+id+"/manifest.json" || evidence[p.Baseline.Path] != p.Baseline.SHA256 {
		return false, fmt.Errorf("sealed ancestor baseline identity mismatch")
	}
	base, err := readQualityCheckSnapshot(root, s.Locale, id, false)
	if err != nil {
		return false, err
	}
	if len(base.Units) != len(s.Units) || !reflect.DeepEqual(base.CurrentReattestation, s.CurrentReattestation) || base.GlossarySHA256 != s.GlossarySHA256 {
		return false, fmt.Errorf("sealed ancestor scope or machine baseline changed")
	}
	results, err := readQualityCheckResults(root, s.Locale, base)
	if err != nil || results == nil {
		return false, fmt.Errorf("sealed ancestor predecessor judgments missing: %v", err)
	}
	delta := map[int]QualityCheckSnapshotUnit{}
	for _, u := range p.Delta {
		delta[u.Index] = u
	}
	for i, u := range s.Units {
		old := base.Units[i]
		if _, changed := delta[i+1]; !changed {
			if !reflect.DeepEqual(old, u) {
				return false, fmt.Errorf("sealed ancestor unchanged membership differs")
			}
			continue
		}
		if old.UnitID != u.UnitID || old.SourcePath != u.SourcePath || old.SourceSHA256 != u.SourceSHA256 || old.UnitKind != u.UnitKind {
			return false, fmt.Errorf("sealed ancestor source/Unit mismatch")
		}
		e, err := readOrdinarySnapshotUnitRepositoryEvidence(root, s.Locale, u)
		if err != nil {
			return false, err
		}
		found := false
		for _, q := range results.Results {
			found = found || (q.Index == u.Index && q.UnitID == u.UnitID && q.Rating != "A" && q.Rating == e.record.PreviousRating && q.Finding != "" && q.Finding == e.record.PreviousFinding)
		}
		if e.record.PreviousSnapshotID != id || e.record.RevisionFeedbackSource != "quality_check" || !found || evidence[u.CandidatePath] != u.CandidateSHA256 || evidence[u.ValidationPath] != u.ValidationSHA256 {
			return false, fmt.Errorf("sealed ancestor finding/candidate identity mismatch")
		}
	}
	// The original machine re-attestation is checked once for this current
	// operation. Intermediate normalized revisions do not replay their raw,
	// Generation Bundle, or historical transport admission.
	if base.CurrentRevision != nil && !base.rereviewRoot() {
		sealed, err := checkSealedCurrentRevisionAncestor(root, c, base, evidence, seen, reviewLineage...)
		if err != nil {
			return false, err
		}
		if !sealed {
			if err := checkMixedSnapshot(root, c, base, true, seen, reviewLineage...); err != nil {
				return false, err
			}
		}
	} else if err := checkSnapshotReattestation(root, c, base, true, reviewLineage...); err != nil {
		return false, err
	}
	if len(reviewLineage) > 0 {
		reviewLineage[0][sum(mustJSON(s))] = true
	}
	return true, nil
}

// With a sealed predecessor, the historical input/response relation is already
// proved by the checked cumulative hashes and exact ancestor QC projection.
// Today's selected unchanged candidate needs today's source/input/validator
// eligibility and exact final-attempt inventory. Re-decoding its accepted raw
// (including WS1) would repeat historical invocation work for each successor.
func checkUnchangedCurrentRevisionCandidates(root string, c *Catalog, locale string, g *Glossary, base *QualityCheckSnapshotManifest, latest *latestRetranslationUnits, evidence map[string]string) error {
	manifests := map[string]*RetranslationBatchManifest{}
	confirmed := map[string]GlossaryArchiveReference{}
	var guards []func() error
	observe := func(ref GlossaryArchiveReference) ([]byte, error) {
		b, err := readCompatibilityReference(root, ref)
		if err == nil {
			confirmed[ref.Path] = ref
		}
		return b, err
	}
	frozen := func(path string) ([]byte, error) {
		sha := evidence[path]
		if !validSHA256(sha) {
			return nil, fmt.Errorf("sealed current editor evidence missing: %s", path)
		}
		return observe(GlossaryArchiveReference{path, sha})
	}
	for i, u := range latest.ordered {
		choice := latest.selectedByID[u.ID]
		row := base.Units[i]
		if choice.machine != nil || !choiceMatchesSnapshot(locale, choice, row) || choice.manifest.RevisionFeedbackSource != "quality_check" {
			continue
		}
		m := manifests[choice.batchID]
		if m == nil {
			var err error
			m, err = readRetranslationProcessManifest(choice.batchDir, locale, choice.batchID)
			if err != nil {
				return err
			}
			manifests[choice.batchID] = m
		}
		if m.ProtectionMode != currentRevisionProtection {
			continue
		}
		source, err := readSnapshotReferencedFile(root, u.SourcePath)
		if err != nil || validateSnapshotSourceIdentity(c, u, source) != nil {
			return fmt.Errorf("sealed current editor source changed: %s", u.ID)
		}
		authority, err := currentTranslationAuthority(root, u, locale)
		if err != nil || !validSHA256(authority) {
			return fmt.Errorf("sealed current editor validator authority unknown: %s", u.ID)
		}
		inputPath := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/" + choice.manifest.InputPath
		input, err := observe(GlossaryArchiveReference{inputPath, choice.manifest.InputSHA256})
		if err != nil {
			return err
		}
		canonical, err := prepareTranslationUnitInput(u, g)
		if err != nil || len(canonical.Tokens) != choice.manifest.ProtectedTokenCount || !bytes.Equal(input, canonicalizeRetranslationArtifactEOF([]byte(canonical.Text))) {
			return fmt.Errorf("sealed current editor protected input changed: %s", u.ID)
		}
		candidate, err := observe(GlossaryArchiveReference{row.CandidatePath, row.CandidateSHA256})
		if err != nil {
			return err
		}
		data, err := observe(GlossaryArchiveReference{row.ValidationPath, row.ValidationSHA256})
		if err != nil {
			return err
		}
		validation, err := decodeRetranslationValidation(data, u)
		if err != nil || validation.Status != "passed" || validation.CandidateSHA256 != row.CandidateSHA256 || validation.Attempt != row.Attempt {
			return fmt.Errorf("sealed current editor validation identity changed: %s", u.ID)
		}
		attempt, err := verifySelectedValidationAttempt(choice.batchDir, u.ID, choice.manifest, validation)
		if err != nil {
			return err
		}
		rawPath := "data/retranslation-runs/" + locale + "/" + choice.batchID + "/" + validation.RawResponsePath
		if _, err := frozen(rawPath); err != nil {
			return err
		}
		receiptPath, err := repositoryRelativePath(root, selectedInvocationReceiptPath(choice.batchDir, choice.manifest, attempt))
		if err != nil {
			return err
		}
		receiptBytes, err := frozen(receiptPath)
		var receipt GenerationResultBundleManifest
		if err != nil || decodeStrictBundleJSON(receiptBytes, &receipt) != nil || !validSHA256(receipt.GenerationBundleSHA256) {
			return fmt.Errorf("sealed current editor import identity changed")
		}
		archivePath := importedGenerationArchive(locale, receipt.GenerationBundleSHA256)
		if _, seen := confirmed[archivePath]; !seen {
			if _, err := frozen(archivePath); err != nil {
				return err
			}
		}
		if err := validateRetranslationCandidateArtifact(candidate); err != nil {
			return err
		}
		if bytes.Contains(candidate, []byte("GTI18N")) || containsProtectedTranslationToken(candidate) {
			return fmt.Errorf("sealed current editor candidate contains protected token: %s", u.ID)
		}
		if err := validateTranslationUnitWithGlossary(root, c, u, locale, candidate, g); err != nil {
			return fmt.Errorf("sealed current editor active validation %s: %w", u.ID, err)
		}
		guards = append(guards, func() error {
			disk, err := readSnapshotReferencedFile(root, u.SourcePath)
			if err != nil || !bytes.Equal(disk, source) {
				return fmt.Errorf("sealed current editor source changed during eligibility")
			}
			got, err := currentTranslationAuthority(root, u, locale)
			if err != nil || got != authority {
				return fmt.Errorf("sealed current editor validator changed during eligibility")
			}
			if _, err := verifySelectedValidationAttempt(choice.batchDir, u.ID, choice.manifest, validation); err != nil {
				return err
			}
			return nil
		})
	}
	for _, ref := range confirmed {
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return err
		}
	}
	for _, guard := range guards {
		if err := guard(); err != nil {
			return err
		}
	}
	return nil
}
