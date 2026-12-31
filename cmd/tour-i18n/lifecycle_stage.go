package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

// Stage results are invocation output, never a persisted lifecycle receipt.
// Only the existing domain writers establish durable evidence.
type lifecycleStageResult struct {
	explicitPackage string
	workingSet      []string        // Handoff only. Keep the full machine result unchanged.
	Stage           string          `json:"stage"`
	Locale          string          `json:"locale"`
	Package         string          `json:"content_package"`
	Result          string          `json:"result"`
	Stop            string          `json:"stop"`
	Mutation        string          `json:"mutation"`
	Completed       []string        `json:"completed"`
	FailedStep      string          `json:"failed_step,omitempty"`
	Error           string          `json:"error,omitempty"`
	Artifacts       []stageArtifact `json:"artifacts"`
	Facts           map[string]any  `json:"facts"`
}

type stageArtifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

func (r *lifecycleStageResult) begin(step string, mutation bool) {
	r.FailedStep = step
	if mutation {
		r.Mutation = "unknown"
	}
}

func (r *lifecycleStageResult) done(step string, mutation bool) {
	r.Completed = append(r.Completed, step)
	r.FailedStep = ""
	if mutation {
		r.Mutation = "known"
	}
}

func (r *lifecycleStageResult) artifact(root, path string) error {
	r.FailedStep = "observe_artifact"
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(root, filepath.FromSlash(path))
	}
	b, err := readRegularBundleFile(full)
	if err != nil {
		return err
	}
	r.Artifacts = append(r.Artifacts, stageArtifact{path, hashCommandBytes(b), len(b)})
	r.FailedStep = ""
	return nil
}

func (r *lifecycleStageResult) publish(step, output string, b []byte) error {
	// The existing no-replace writer has no formal writes before its final link.
	r.begin(step, false)
	path, err := writeNewTransportOutput(output, b)
	if err != nil {
		return err
	}
	r.done(step, false)
	r.Artifacts = append(r.Artifacts, stageArtifact{path, hashCommandBytes(b), len(b)})
	return nil
}

func stageNewOutput(path string) error {
	if path == "" {
		return fmt.Errorf("new output path required")
	}
	path, err := i18n.LocalTransportPath(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return fmt.Errorf("output must be absent: %s", path)
	}
	if st, err := os.Stat(filepath.Dir(path)); err != nil || !st.IsDir() {
		return fmt.Errorf("output parent must exist: %s", path)
	}
	return nil
}

func stageInput(path, sha string) ([]byte, error) {
	b, err := readRegularBundleFile(path)
	if err != nil {
		return nil, err
	}
	if sha == "" || hashCommandBytes(b) != sha {
		return nil, fmt.Errorf("input SHA256 mismatch: %s", path)
	}
	return b, nil
}

func stageSnapshotPath(locale, snapshot, file string) (string, error) {
	if err := i18n.ValidateLocaleName(locale); err != nil {
		return "", err
	}
	if snapshot == "" || !filepath.IsLocal(snapshot) || filepath.Base(snapshot) != snapshot || strings.HasPrefix(snapshot, ".") || strings.ContainsAny(snapshot, "/\\") {
		return "", fmt.Errorf("invalid Snapshot ID")
	}
	return filepath.ToSlash(filepath.Join("data/quality-check-snapshots", locale, snapshot, file)), nil
}

// Keep flag's parsing rules (including --name=value and bare booleans).
// Only the built-in scalar flags silently use the last value. The list
// flags and the explicitly validated Func flags have their own contracts.
type singleScalarFlag struct {
	flag.Getter
	name string
	set  bool
}

func (s *singleScalarFlag) Set(value string) error {
	if s.set {
		return fmt.Errorf("duplicate --%s", s.name)
	}
	s.set = true
	return s.Getter.Set(value)
}

func (s *singleScalarFlag) IsBoolFlag() bool {
	b, ok := s.Getter.(interface{ IsBoolFlag() bool })
	return ok && b.IsBoolFlag()
}

func (s *singleScalarFlag) String() string {
	if s.Getter == nil { // PrintDefaults evaluates a zero value.
		return ""
	}
	return s.Getter.String()
}

func parseStageOrRecordFlags(fs *flag.FlagSet, args []string) error {
	fs.VisitAll(func(f *flag.Flag) {
		if v, ok := f.Value.(flag.Getter); ok {
			f.Value = &singleScalarFlag{Getter: v, name: f.Name}
		}
	})
	return fs.Parse(args)
}

func lifecycleStageCommand(root string, c *i18n.Catalog, stage, pkg string, args []string, out io.Writer) (retErr error) {
	var report string
	explicitPackage := pkg
	if pkg == "" {
		pkg = "tour-v1"
	}
	r := &lifecycleStageResult{explicitPackage: explicitPackage, Stage: stage, Package: pkg, Result: "FAILED", Stop: "input_or_gate_failure", Mutation: "none", Completed: []string{}, Artifacts: []stageArtifact{}, Facts: map[string]any{}}
	defer func() {
		if retErr == nil && report != "" {
			summary, err := publishStageReport(report, r)
			if err == nil {
				_, retErr = out.Write(summary)
				return
			}
			r.FailedStep = "report"
			retErr = err
		}
		if retErr != nil {
			r.Error = retErr.Error()
			if r.Result == "PASS" || r.Result == "NO_WORK" {
				r.Result = "PARTIAL"
			}
			if r.Mutation == "unknown" {
				r.Stop = "preserve_and_diagnose_mutation"
			} else if len(r.Completed) > 0 && r.Result != "PARTIAL" {
				r.Result = "PARTIAL"
			}
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		retErr = errors.Join(retErr, enc.Encode(r))
	}()
	fs := flag.NewFlagSet("stage "+stage, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Func("report", "save full success JSON outside the repository and print the handoff", func(value string) error {
		if report != "" || value == "" {
			return fmt.Errorf("expected a single report path")
		}
		report = value
		return nil
	})
	locale := fs.String("locale", "", "target locale")
	apply := fs.Bool("apply", false, "authorize the explicit formal mutation")
	switch stage {
	case "glossary-land", "native-prepare", "native-land", "glossary-record", "structured-land", "integrated-surface-record":
		if explicitPackage != "" {
			return fmt.Errorf("locale-wide stage forbids a content package selector")
		}
	case "bundle-prepare":
		// The parsed task chooses its authority inside stageBundlePrepare.
	case "seo-land":
		// Registered SEO uses its exact accepted body closure. A native task
		// has no dependency on the unrelated registered package inventory.
		if pkg != "tour-v1" && pkg != sitecontent.LearnDocsPageSEOPackage {
			return fmt.Errorf("unsupported SEO package %s", pkg)
		}
		if c != nil && len(c.TranslationScope) > 0 {
			if explicitPackage == "" {
				return fmt.Errorf("registered SEO requires explicit package")
			}
			if _, err := i18n.SelectCurrentValidationReopenPackage(c, explicitPackage); err != nil {
				return err
			}
		}
	default:
		if c == nil {
			return fmt.Errorf("stage catalog required")
		} else if explicitPackage != "" {
			selected, err := i18n.SelectCurrentValidationReopenPackage(c, explicitPackage)
			if err != nil {
				return err
			}
			c = selected
		} else if len(c.TranslationScope) != 0 {
			return fmt.Errorf("registered stage requires explicit package")
		}
	}
	var execute func() error
	switch stage {
	case "generation-prepare":
		execute = stageGenerationPrepare(root, c, r, fs, apply)
	case "generation-land":
		execute = stageGenerationLand(root, c, r, fs, apply)
	case "review-prepare":
		execute = stageReviewPrepare(root, c, r, fs, apply)
	case "review-record":
		execute = stageReviewRecord(root, c, r, fs, apply)
	case "finalize":
		execute = stageFinalize(root, c, r, fs, apply)
	case "canonical-prepare":
		execute = stageCanonicalPrepare(root, c, r, fs, apply)
	case "bundle-prepare":
		execute = stageBundlePrepare(root, c, r, fs, apply)
	case "seo-land":
		execute = stageSEOLand(root, c, r, fs, apply)
	case "structured-land":
		execute = stageStructuredLand(root, r, fs, apply)
	case "tour-surface-record-a":
		execute = stageTourSurfaceRecord(root, c, r, fs, apply)
	case "glossary-land", "native-prepare", "native-land":
		execute = stageLocaleReplacement(root, r, fs, apply)
	case "glossary-record":
		execute = stageGlossaryRecord(root, r, fs, apply)
	case "integrated-surface-record":
		execute = stageIntegratedSurfaceRecord(root, r, fs, apply)
	default:
		return fmt.Errorf("unknown stage %q", stage)
	}
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional stage arguments")
	}
	if err := i18n.ValidateLocaleName(*locale); err != nil {
		return err
	}
	r.Locale = *locale
	if report != "" {
		if err := checkStageReport(root, report, fs); err != nil {
			return err
		}
	}
	if stage != "bundle-prepare" && stage != "seo-land" && pkg != "tour-v1" && (c == nil || len(c.TranslationScope) == 0) {
		return fmt.Errorf("explicit package scope required")
	}
	return execute()
}

func requireStageApply(apply bool) error {
	if !apply {
		return fmt.Errorf("--apply required for the selected formal writes")
	}
	return nil
}

func stageGenerationPrepare(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	mode := fs.String("mode", "", "export, existing, or retry")
	batch := fs.String("batch-id", "", "explicit new or existing batch")
	generator := fs.String("generator", "codex", "generation provider for new batch")
	kind := fs.String("unit-kind", "", "page or example")
	previous := fs.String("previous-snapshot-id", "", "exact QC predecessor")
	bridge := fs.String("representation-bridge-id", "", "existing exact bridge")
	reopen := fs.String("surface-reopen-id", "", "existing exact reopen")
	glossary := fs.Bool("glossary-stale", false, "exact glossary-stale reexport")
	var ids repeatedStrings
	fs.Var(&ids, "id", "exact Unit ID (repeatable)")
	limit := fs.Int("limit", 0, "bounded legacy working set")
	retry := fs.String("retry-unit", "", "one exact failed Unit")
	var retryTargets repeatedStrings
	fs.Var(&retryTargets, "target", "grouped retry mode:unit-id (repeatable)")
	retryAttempt := fs.Int("attempt", 0, "exact next common grouped retry attempt")
	whitespace := fs.Bool("protected-whitespace-repair", false, "restricted retry")
	fresh := fs.Bool("fresh-surface-generation", false, "existing fresh Surface generation")
	freshRetry := fs.Bool("fresh-surface-retry", false, "existing fresh Surface retry")
	output := fs.String("output", "", "new Generation ZIP")
	return func() error {
		if err := stageNewOutput(*output); err != nil {
			return err
		}
		if *kind != "page" && *kind != "example" {
			return fmt.Errorf("--unit-kind page or example required")
		}
		if *mode == "export" {
			if err := requireStageApply(*apply); err != nil {
				return err
			}
			if *retry != "" || len(retryTargets) != 0 || *retryAttempt != 0 || *whitespace || *freshRetry {
				return fmt.Errorf("retry requires existing batch")
			}
			// Ordinary QC uses a current same-package predecessor. Surface
			// reopen admission already verifies its historical predecessor in
			// the authorized representation and membership context.
			if *previous != "" && *reopen == "" {
				if err := i18n.RequireQualityCheckSnapshotScope(root, c, r.Locale, *previous, r.Package); err != nil {
					return err
				}
			}
			if (*previous != "" || *glossary || *reopen != "" || *bridge != "") && len(ids) == 0 {
				return fmt.Errorf("revision requires explicit IDs")
			}
			for _, id := range ids {
				if err := stageUnit(c, r.Package, id, i18n.UnitKind(*kind)); err != nil {
					return err
				}
			}
			if *reopen != "" && r.explicitPackage == "" {
				receipt, err := i18n.CheckQualityCheckSurfaceReopen(root, c, r.Locale, *reopen)
				if err != nil {
					return err
				}
				if receipt.AuthoritySource == i18n.CurrentValidationAuthority {
					return fmt.Errorf("current-validation export requires explicit --content-package")
				}
			}
			x, err := stageExportBatch(root, c, r, i18n.RetranslationExportOptions{
				Locale: r.Locale, BatchID: *batch, Generator: i18n.RetranslationGenerator(*generator), UnitIDs: ids, UnitKind: i18n.UnitKind(*kind), Limit: *limit, CompleteInitial: *limit == 0,
				AllowReexport: *previous != "" || *glossary, PreviousSnapshotID: *previous, RepresentationBridgeID: *bridge, SurfaceReopenID: *reopen, GlossaryStale: *glossary})
			if err != nil {
				return err
			}
			if r.Result == "NO_WORK" {
				return nil
			}
			*batch = x.BatchID
		} else if *mode == "existing" || *mode == "retry" {
			if *apply || *batch == "" || len(ids) != 0 || *previous != "" || *bridge != "" || *reopen != "" || *glossary || *limit != 0 || (*mode == "retry") != (*retry != "" || len(retryTargets) != 0) {
				return fmt.Errorf("existing/retry mode requires exact batch and no export authority; retry requires --retry-unit")
			}
		} else {
			return fmt.Errorf("--mode export, existing or retry required")
		}
		if len(retryTargets) != 0 {
			if *mode != "retry" || *retry != "" || *whitespace || *fresh || *freshRetry || r.explicitPackage == "" || *retryAttempt < 2 || *retryAttempt > 999 {
				return fmt.Errorf("grouped retry requires explicit package, --target and --attempt in 2..999; excludes single retry and fresh flags")
			}
			request, err := parseRetryHandoffTargets(retryTargets)
			if err != nil {
				return err
			}
			for _, t := range request {
				if err := stageUnit(c, r.Package, t.UnitID, i18n.UnitKind(*kind)); err != nil {
					return err
				}
			}
			r.begin("retry_handoff_current", false)
			b, h, err := i18n.ExportRetryHandoffForUnits(root, c, r.Locale, *batch, *retryAttempt, request)
			if err != nil {
				return err
			}
			r.done("retry_handoff_current", false)
			r.Facts["batch_id"], r.Facts["attempt"], r.Facts["unit_kind"], r.Facts["task_kind"], r.Facts["members"] = *batch, *retryAttempt, *kind, "translation-unit-retry", h.Members
			r.Facts["unit_count"] = len(h.Members)
			if err := r.publish("retry_handoff", *output, b); err != nil {
				return err
			}
			r.Result = "PASS"
			r.Stop = "language_generation"
			return nil
		}
		if *retryAttempt != 0 {
			return fmt.Errorf("--attempt is for grouped retry with --target")
		}
		if *retry != "" {
			if err := stageUnit(c, r.Package, *retry, i18n.UnitKind(*kind)); err != nil {
				return err
			}
		}
		return stageGenerationBundle(root, c, r, i18n.GenerationBundleOptions{Locale: r.Locale, BatchID: *batch, UnitID: *retry, ProtectedWhitespaceRepair: *whitespace, FreshSurfaceGeneration: *fresh, FreshSurfaceRetry: *freshRetry}, i18n.UnitKind(*kind), *output)
	}
}

func stageExportBatch(root string, c *i18n.Catalog, r *lifecycleStageResult, o i18n.RetranslationExportOptions) (*i18n.RetranslationExportResult, error) {
	r.begin("export", false)
	x, err := i18n.ExportRetranslationBatch(root, c, o)
	if err != nil {
		return nil, err
	}
	r.Facts["export"] = x
	if x.AllExported || x.UnitCount == 0 {
		r.done("export_selection", false)
		r.Result = "NO_WORK"
		r.Stop = "no_new_batch"
		return x, nil
	}
	r.done("export", true)
	if err := r.artifact(root, filepath.Join(x.BatchPath, "manifest.json")); err != nil {
		return nil, err
	}
	return x, nil
}

func stageGenerationBundle(root string, c *i18n.Catalog, r *lifecycleStageResult, options i18n.GenerationBundleOptions, kind i18n.UnitKind, output string) error {
	r.begin("generation_bundle_current", false)
	b, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	if err != nil {
		return err
	}
	if m.UnitKind != kind || m.Locale != r.Locale || m.BatchID != options.BatchID || len(m.ExpectedOutputs) == 0 {
		return fmt.Errorf("Generation scope mismatch")
	}
	var ids []string
	for _, u := range m.ExpectedOutputs {
		if err := stageUnit(c, r.Package, u.UnitID, m.UnitKind); err != nil {
			return err
		}
		ids = append(ids, u.UnitID)
	}
	if err := requireCurrentValidationBundlePackage(b, r.explicitPackage); err != nil {
		return err
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, b); err != nil {
		return err
	}
	r.Facts["batch_id"] = m.BatchID
	r.Facts["task_kind"] = m.TaskKind
	r.Facts["unit_kind"] = m.UnitKind
	r.Facts["attempt"] = m.Attempt
	r.Facts["unit_count"] = len(m.ExpectedOutputs)
	r.workingSet = ids
	r.Facts["input_identity_sha256"] = m.InputIdentitySHA256
	r.done("generation_bundle_current", false)
	if err := r.publish("generation_bundle", output, b); err != nil {
		return err
	}
	r.Result = "PASS"
	r.Stop = "language_generation"
	return nil
}

func stageUnit(c *i18n.Catalog, pkg, id string, kind i18n.UnitKind) error {
	u, err := c.Unit(id)
	if err != nil || u.Kind != kind || (pkg == "tour-v1" && u.Adapter != nil) {
		return fmt.Errorf("Unit outside selected locale package/kind: %s", id)
	}
	if pkg != "tour-v1" {
		for _, x := range c.TranslationScope {
			if x == id {
				return nil
			}
		}
		return fmt.Errorf("Unit outside selected package: %s", id)
	}
	return nil
}

type stageReviewOptions struct {
	snapshot, previous, source, output string
	assessFrom                         string
	full, existing                     bool
	start, limit                       int
}

func stageReviewFlags(fs *flag.FlagSet) *stageReviewOptions {
	o := &stageReviewOptions{}
	fs.StringVar(&o.snapshot, "snapshot-id", "", "new or explicitly existing Snapshot")
	fs.StringVar(&o.previous, "previous-snapshot-id", "", "machine or language predecessor")
	fs.StringVar(&o.source, "source-predecessor", "", "source predecessor authorization")
	fs.StringVar(&o.output, "reviewer-output", "", "new Reviewer ZIP")
	fs.BoolVar(&o.full, "full-rereview", false, "explicit complete independent rereview")
	fs.BoolVar(&o.existing, "existing-snapshot", false, "consume existing Snapshot without creating it")
	fs.IntVar(&o.start, "start-index", 0, "exact JIT stable index")
	fs.IntVar(&o.limit, "review-limit", 0, "bounded legacy working set")
	return o
}

func (o *stageReviewOptions) check() error {
	if o.snapshot == "" || o.output == "" {
		return fmt.Errorf("--snapshot-id and --reviewer-output required")
	}
	if o.source != "" && (o.previous != "" || o.full || o.existing) || o.full && !o.existing && o.previous == "" || o.existing && o.full && o.previous != "" {
		return fmt.Errorf("invalid source/full/existing Snapshot selection")
	}
	return stageNewOutput(o.output)
}

func stageReviewPrepare(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	o := stageReviewFlags(fs)
	return func() error {
		if err := o.check(); err != nil {
			return err
		}
		if !o.existing {
			if err := requireStageApply(*apply); err != nil {
				return err
			}
		} else if *apply {
			return fmt.Errorf("existing Snapshot preparation does not accept --apply")
		}
		return prepareStageReview(root, c, r, o)
	}
}

func prepareStageReview(root string, c *i18n.Catalog, r *lifecycleStageResult, o *stageReviewOptions) error {
	var machinePrevious string
	if o.previous != "" {
		if o.previous == o.snapshot {
			return fmt.Errorf("previous Snapshot must differ from current Snapshot")
		}
		var err error
		machinePrevious, err = i18n.QualityCheckMachinePredecessor(root, c, r.Locale, o.previous, r.Package, o.full)
		if err != nil {
			return err
		}
	}
	if !o.existing {
		pkg := r.Package
		if pkg == "tour-v1" {
			pkg = ""
		}
		r.begin("snapshot", false)
		m, path, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: r.Locale, ContentPackage: pkg, SnapshotID: o.snapshot, PreviousSnapshotID: machinePrevious, SourcePredecessor: o.source, FullRereview: o.full})
		if err != nil {
			return err
		}
		r.done("snapshot", true)
		r.Facts["snapshot_unit_count"] = m.UnitCount
		if err := r.artifact(root, path); err != nil {
			return err
		}
	} else {
		if err := i18n.RequireQualityCheckSnapshotScope(root, c, r.Locale, o.snapshot, r.Package); err != nil {
			return err
		}
		p, _ := stageSnapshotPath(r.Locale, o.snapshot, "manifest.json")
		if err := r.artifact(root, p); err != nil {
			return err
		}
		r.done("existing_snapshot", false)
	}
	// Machine baseline and language carry predecessor differ for the full rereview root.
	previous := o.previous
	if o.full {
		previous = ""
	}
	return stageReviewerBundle(root, c, r, i18n.QualityCheckReviewerBundleOptions{Locale: r.Locale, SnapshotID: o.snapshot, PreviousSnapshotID: previous, FullRereview: o.full, StartIndex: o.start, Limit: o.limit}, o.output)
}

func stageReviewerBundle(root string, c *i18n.Catalog, r *lifecycleStageResult, o i18n.QualityCheckReviewerBundleOptions, output string) error {
	r.begin("reviewer_bundle_current", false)
	b, m, err := i18n.ExportQualityCheckReviewerBundle(root, c, o)
	var noWork *i18n.NoReviewableQualityCheckUnitsError
	if errors.As(err, &noWork) {
		scope := noWork.Scope
		r.Facts["scope"] = stageScopeFacts(scope)
		r.done("reviewer_selection", false)
		r.Result = "NO_WORK"
		r.Stop = "revision_required"
		if scope.ReadyForFinalization {
			r.Stop = "ready_for_finalization"
		}
		return nil
	}
	if err != nil {
		return err
	}
	ctx, err := i18n.VerifyCurrentQualityCheckReviewerContext(root, c, b, o.FullRereview)
	if err != nil {
		return err
	}
	var ids []string
	for _, u := range ctx.Units {
		ids = append(ids, u.UnitID)
	}
	r.workingSet = ids
	r.Facts["reviewer_working_set"] = map[string]any{"snapshot_id": m.SnapshotID, "previous_snapshot_id": m.PreviousSnapshotID, "unit_kind": m.WorkingSetKind, "start_index": m.StartIndex, "end_index": m.EndIndex, "unit_count": m.UnitCount, "input_identity_sha256": m.InputIdentitySHA256}
	r.Facts["scope"] = stageScopeFacts(&ctx.Scope)
	r.done("reviewer_bundle_current", false)
	if err := r.publish("reviewer_bundle", output, b); err != nil {
		return err
	}
	r.Result = "PASS"
	r.Stop = "independent_reviewer"
	return nil
}

func stageScopeFacts(s *i18n.QualityCheckScope) map[string]any {
	return map[string]any{"snapshot_id": s.SnapshotID, "previous_snapshot_id": s.PreviousSnapshotID, "unit_count": s.UnitCount, "carry_forward_count": s.CarryForwardCount, "current_result_count": s.CurrentResultCount, "a_count": s.ACount, "b_count": s.BCount, "c_count": s.CCount, "d_count": s.DCount, "pending_count": s.PendingCount, "pending": s.Pending, "ready_for_finalization": s.ReadyForFinalization}
}

func stageGenerationLand(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	bundle := fs.String("bundle", "", "original Generation ZIP")
	handoff := fs.String("retry-handoff", "", "original grouped retry Handoff ZIP")
	sha := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	batch := fs.String("batch-id", "", "exact selected batch")
	kind := fs.String("unit-kind", "", "page or example")
	attempt := fs.Int("attempt", 0, "exact selected attempt")
	dir := fs.String("input-dir", "", "exact generated outputs directory")
	result := fs.String("result", "", "result ZIP")
	provider := fs.String("provider", "", "actual provider")
	model := fs.String("model", "", "actual model")
	processOnly := fs.Bool("process-only", false, "consume already imported outputs; no import replay")
	o := stageReviewFlags(fs)
	fs.Func("assess-compatibility-from", "authorize Tour compatibility assessment if required for this exact prior SHA", func(value string) error {
		if o.assessFrom != "" || r.Package != "tour-v1" || !releasecontract.ValidSHA(value) {
			return fmt.Errorf("expected Tour and the exact pre-refresh glossary SHA")
		}
		o.assessFrom = value
		return nil
	})
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if *batch == "" || *attempt < 1 || (*kind != "page" && *kind != "example") {
			return fmt.Errorf("exact batch, attempt and unit-kind required")
		}
		if *processOnly {
			if *dir != "" || *result != "" || *provider != "" || *model != "" {
				return fmt.Errorf("process-only consumes the original imported invocation")
			}
		} else if (*dir == "") == (*result == "") || (*dir != "" && (*provider == "" || *model == "")) || (*result != "" && (*provider != "" || *model != "")) {
			return fmt.Errorf("choose input-dir/provider/model or result ZIP")
		}
		if o.snapshot != "" || o.output != "" || o.previous != "" || o.source != "" || o.existing || o.full || o.start != 0 || o.limit != 0 {
			if err := o.check(); err != nil {
				return err
			}
		}
		if *handoff != "" {
			if *bundle != "" || *result != "" || *attempt < 2 || r.explicitPackage == "" {
				return fmt.Errorf("retry-handoff requires explicit package and retry attempt; excludes --bundle and --result")
			}
			b, err := stageInput(*handoff, *sha)
			if err != nil {
				return err
			}
			return stageRetryHandoffLand(root, c, r, b, *batch, i18n.UnitKind(*kind), *attempt, *dir, *provider, *model, *processOnly, o)
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		m, err := i18n.InspectTranslationUnitGenerationBundle(b)
		if err != nil {
			return err
		}
		if m.TaskKind == i18n.TransportRecoveryTaskKind {
			return fmt.Errorf("transport recovery requires its existing explicit execution contract")
		}
		if m.Locale != r.Locale || m.BatchID != *batch || m.UnitKind != i18n.UnitKind(*kind) || m.Attempt != *attempt || len(m.ExpectedOutputs) == 0 {
			return fmt.Errorf("Generation Bundle exact stage scope mismatch")
		}
		for _, u := range m.ExpectedOutputs {
			if err := stageUnit(c, r.Package, u.UnitID, m.UnitKind); err != nil {
				return err
			}
		}
		if err := requireCurrentValidationBundlePackage(b, r.explicitPackage); err != nil {
			return err
		}
		c, err = approvedIntervalImportCatalog(c, b, r.explicitPackage)
		if err != nil {
			return err
		}
		r.Facts["batch_id"] = m.BatchID
		r.Facts["task_kind"] = m.TaskKind
		r.Facts["unit_kind"] = m.UnitKind
		r.Facts["attempt"] = m.Attempt
		var imported *i18n.GenerationImportResult
		if *processOnly {
			r.begin("imported_invocation", false)
			imported, err = i18n.VerifyImportedTranslationUnitGenerationBundle(root, b)
			if err != nil {
				return err
			}
			r.done("imported_invocation", false)
		} else {
			r.begin("generation_import", true)
			if *dir != "" {
				imported, err = i18n.ImportGenerationOutputDirectory(root, c, b, *provider, *model, *dir)
			} else {
				z, e := readRegularBundleFile(*result)
				if e != nil {
					r.Mutation = "none"
					return e
				}
				imported, err = i18n.ImportGenerationResultBundle(root, c, b, z)
			}
			if err != nil {
				var failure *i18n.GenerationImportError
				if errors.As(err, &failure) {
					r.Mutation = failure.Mutation
				}
				return err
			}
			r.done("generation_import", true)
		}
		r.Facts["import"] = imported
		if err := stageGenerationImportArtifacts(root, r, m, imported); err != nil {
			return err
		}
		beforeProcessMutation := r.Mutation
		r.begin("restore_validation", true)
		var p *i18n.RetranslationProcessResult
		switch {
		case m.Attempt == 1:
			p, err = i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: m.Locale, BatchID: m.BatchID})
		case len(m.ExpectedOutputs) == 1:
			p, err = i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: m.Locale, BatchID: m.BatchID, UnitID: m.ExpectedOutputs[0].UnitID})
		default:
			return fmt.Errorf("single retry expected")
		}
		return stageFinishGenerationLand(root, c, r, p, err, m.BatchID, m.Attempt, len(m.ExpectedOutputs), beforeProcessMutation, o)
	}
}

// The Handoff has no independent authority. Its exact member Bundles use the
// existing grouped import and grouped retry publisher, then normal review.
func stageRetryHandoffLand(root string, c *i18n.Catalog, r *lifecycleStageResult, b []byte, batch string, kind i18n.UnitKind, attempt int, dir, provider, model string, processOnly bool, o *stageReviewOptions) error {
	h, bundles, err := i18n.ReadRetryHandoff(b)
	if err != nil {
		return err
	}
	if h.Locale != r.Locale || h.BatchID != batch || len(h.Members) == 0 {
		return fmt.Errorf("retry Handoff exact stage scope mismatch")
	}
	manifests := make([]i18n.GenerationBundleManifest, 0, len(bundles))
	ids := make([]string, 0, len(h.Members))
	for i, member := range h.Members {
		m, err := i18n.InspectTranslationUnitGenerationBundle(bundles[i])
		if err != nil {
			return err
		}
		if member.Attempt != attempt || m.UnitKind != kind || m.Attempt != attempt || m.Locale != r.Locale || m.BatchID != batch {
			return fmt.Errorf("retry Handoff exact attempt/kind mismatch")
		}
		if err := stageUnit(c, r.Package, member.UnitID, kind); err != nil {
			return err
		}
		if err := requireCurrentValidationBundlePackage(bundles[i], r.explicitPackage); err != nil {
			return err
		}
		manifests = append(manifests, m)
		ids = append(ids, member.UnitID)
	}
	r.Facts["batch_id"], r.Facts["attempt"], r.Facts["unit_kind"], r.Facts["task_kind"], r.Facts["unit_ids"] = batch, attempt, kind, "translation-unit-retry", ids
	var imported []i18n.GenerationImportResult
	if processOnly {
		r.begin("imported_invocation", false)
		for _, bundle := range bundles {
			result, err := i18n.VerifyImportedTranslationUnitGenerationBundle(root, bundle)
			if err != nil {
				return err
			}
			imported = append(imported, *result)
		}
		r.done("imported_invocation", false)
	} else {
		r.begin("generation_import", true)
		imported, err = i18n.ImportRetryHandoffOutputDirectory(root, c, b, provider, model, dir)
		if err != nil {
			var failure *i18n.RetryHandoffImportError
			if errors.As(err, &failure) {
				r.Mutation = failure.Mutation
			}
			r.Facts["import"] = imported
			if len(imported) > 0 {
				r.Result = "PARTIAL"
				r.Completed = append(r.Completed, "partial_generation_import")
			}
			// Return the actual successful prefix even if the next mutation is unknown.
			for i, result := range imported {
				if observeErr := stageGenerationImportArtifacts(root, r, manifests[i], &result); observeErr != nil {
					return errors.Join(err, observeErr)
				}
			}
			r.FailedStep = "generation_import"
			return err
		}
		r.done("generation_import", true)
	}
	r.Facts["import"] = imported
	for i, result := range imported {
		if err := stageGenerationImportArtifacts(root, r, manifests[i], &result); err != nil {
			return err
		}
	}
	before := r.Mutation
	r.begin("restore_validation", true)
	var p *i18n.RetranslationProcessResult
	if len(ids) == 1 {
		p, err = i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: r.Locale, BatchID: batch, UnitID: ids[0]})
	} else {
		p, err = i18n.ProcessRetranslationRetryBatch(root, c, r.Locale, batch, ids, attempt)
	}
	return stageFinishGenerationLand(root, c, r, p, err, batch, attempt, len(ids), before, o)
}

func stageGenerationImportArtifacts(root string, r *lifecycleStageResult, m i18n.GenerationBundleManifest, imported *i18n.GenerationImportResult) error {
	receiptPath, err := i18n.GenerationImportReceiptReferencePath(m)
	if err != nil {
		return err
	}
	if err := r.artifact(root, receiptPath); err != nil {
		return err
	}
	if err := r.artifact(root, filepath.Join("data/generation-archives", m.Locale, imported.GenerationBundleSHA256+".zip")); err != nil {
		return err
	}
	for _, path := range imported.InstalledPaths {
		if err := r.artifact(root, path); err != nil {
			return err
		}
	}
	return nil
}

func stageFinishGenerationLand(root string, c *i18n.Catalog, r *lifecycleStageResult, p *i18n.RetranslationProcessResult, err error, batch string, attempt, expected int, beforeProcessMutation string, o *stageReviewOptions) error {
	if err != nil {
		return err
	}
	r.Facts["process"] = p
	if p.NoPendingBatches {
		r.Result = "PARTIAL"
		r.Stop = "no_pending_batch_verify_existing_result"
		r.Mutation = beforeProcessMutation
		return fmt.Errorf("no pending batch is not machine validation PASS")
	}
	r.done("restore_validation", true)
	if err := r.artifact(root, filepath.Join("data/retranslation-runs", r.Locale, batch, "result.json")); err != nil {
		return err
	}
	if p.RestoreFailed != 0 || p.ValidationFailed != 0 || p.ValidationPassed != p.UnitCount || (attempt == 1 && p.UnitCount != expected) || (attempt > 1 && p.RetryAttempt != attempt) {
		r.Result = "PARTIAL"
		r.Stop = "machine_failures"
		return fmt.Errorf("exact machine validation incomplete")
	}
	if o.assessFrom != "" {
		if err := stageCompatibility(root, r, o.assessFrom); err != nil {
			return err
		}
	}
	if o.snapshot != "" {
		return prepareStageReview(root, c, r, o)
	}
	r.Result = "PASS"
	r.Stop = "batch_validated"
	return nil
}

func stageReviewRecord(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	snapshot := fs.String("snapshot-id", "", "exact Snapshot")
	previous := fs.String("previous-snapshot-id", "", "language carry predecessor")
	full := fs.Bool("full-rereview", false, "first complete rereview")
	session := fs.String("reviewer-session", "", "actual independent reviewer session")
	bundle := fs.String("reviewer-bundle", "", "exact Reviewer ZIP")
	sha := fs.String("bundle-sha256", "", "exact original ZIP SHA")
	judgments := fs.String("judgments-file", "", "exact judgments array")
	draft := fs.String("evidence-draft", "", "original Reviewer Markdown")
	evidence := fs.String("evidence", "", "repository-relative evidence destination or existing exact evidence")
	evidenceSHA := fs.String("evidence-sha256", "", "SHA of draft or existing evidence")
	next := fs.String("next-reviewer-output", "", "explicit next JIT group ZIP")
	revisionOutput := fs.String("revision-output", "", "explicit next ordinary exact revision Generation ZIP")
	revisionKind := fs.String("revision-unit-kind", "", "exact revision Page or Example kind")
	revisionGenerator := fs.String("revision-generator", "codex", "actual next Generation provider")
	revisionBatch := fs.String("revision-batch-id", "", "explicit new revision batch")
	var revisionIDs repeatedStrings
	fs.Var(&revisionIDs, "revision-id", "exact authorized non-A Unit ID (repeatable)")
	return func() error {
		if err := requireStageApply(*apply); err != nil {
			return err
		}
		if *session == "" || (*full && *previous != "") || *judgments == "" || *evidence == "" || filepath.Ext(*evidence) != ".md" || !filepath.IsLocal(*evidence) || filepath.ToSlash(filepath.Clean(*evidence)) != *evidence {
			return fmt.Errorf("explicit reviewer, judgments and repository-relative Markdown evidence required")
		}
		if *full {
			p, err := stageSnapshotPath(r.Locale, *snapshot, "quality-check-results.json")
			if err != nil {
				return err
			}
			if _, err := os.Lstat(filepath.Join(root, p)); err == nil {
				return fmt.Errorf("--full-rereview authorizes only the first results write; continue the persisted JIT lineage without this flag")
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		if *revisionOutput != "" {
			if *next != "" || len(revisionIDs) == 0 || (*revisionKind != "page" && *revisionKind != "example") {
				return fmt.Errorf("explicit revision output, exact IDs and kind are required; excludes next Reviewer")
			}
			if err := stageNewOutput(*revisionOutput); err != nil {
				return err
			}
			if err := i18n.ValidateRetranslationGenerator(i18n.RetranslationGenerator(*revisionGenerator)); err != nil {
				return err
			}
			for _, id := range revisionIDs {
				if err := stageUnit(c, r.Package, id, i18n.UnitKind(*revisionKind)); err != nil {
					return err
				}
			}
		} else if len(revisionIDs) > 0 || *revisionKind != "" || *revisionBatch != "" {
			return fmt.Errorf("revision selectors require --revision-output")
		}
		if *next != "" {
			if err := stageNewOutput(*next); err != nil {
				return err
			}
		}
		if err := i18n.RequireQualityCheckSnapshotScope(root, c, r.Locale, *snapshot, r.Package); err != nil {
			return err
		}
		b, err := stageInput(*bundle, *sha)
		if err != nil {
			return err
		}
		if len(b) == 0 {
			return fmt.Errorf("empty Reviewer Bundle")
		}
		j, err := readRegularBundleFile(*judgments)
		if err != nil {
			return err
		}
		var js []i18n.QualityCheckJudgment
		if err := contentidentity.StrictJSON(j, &js); err != nil {
			return err
		}
		// The shared record path authenticates the current ZIP, lineage, role
		// and exact judgments before any Reviewer evidence can be published.
		r.begin("qc_record", false)
		record, err := i18n.RecordQualityCheckJudgments(root, c, i18n.QualityCheckRecordJudgmentsOptions{
			Locale: r.Locale, SnapshotID: *snapshot, PreviousSnapshotID: *previous, FullRereview: *full, ReviewerSession: *session, ReviewerBundle: b, Judgments: js,
			SaveEvidence: func() error {
				if err := stageReviewerEvidence(root, r, *evidence, *draft, *evidenceSHA); err != nil {
					return err
				}
				r.begin("qc_record", false)
				return nil
			},
		})
		if err != nil {
			return err
		}
		r.done("qc_record", true)
		r.Facts["record"] = record
		if err := r.artifact(root, record.Path); err != nil {
			return err
		}
		if *next != "" {
			err := stageReviewerBundle(root, c, r, i18n.QualityCheckReviewerBundleOptions{Locale: r.Locale, SnapshotID: *snapshot, PreviousSnapshotID: record.PreviousSnapshotID}, *next)
			if err == nil && r.Result == "NO_WORK" {
				r.Result = "PASS"
			}
			return err
		}
		r.begin("fresh_scope", false)
		s, err := i18n.BuildQualityCheckScope(root, c, i18n.QualityCheckScopeOptions{Locale: r.Locale, SnapshotID: *snapshot, PreviousSnapshotID: record.PreviousSnapshotID})
		if err != nil {
			return err
		}
		r.done("fresh_scope", false)
		r.Facts["scope"] = stageScopeFacts(s)
		if *revisionOutput != "" {
			pending := map[string]i18n.QualityCheckScopeUnit{}
			for _, u := range s.Pending {
				pending[u.UnitID] = u
			}
			for _, id := range revisionIDs {
				u, ok := pending[id]
				if !ok || u.RequiredAction != i18n.QualityCheckActionRevisionRequired || u.UnitKind != i18n.UnitKind(*revisionKind) {
					return fmt.Errorf("revision selector is not a current exact non-A finding: %s", id)
				}
			}
			x, err := stageExportBatch(root, c, r, i18n.RetranslationExportOptions{Locale: r.Locale, Generator: i18n.RetranslationGenerator(*revisionGenerator), BatchID: *revisionBatch, UnitKind: i18n.UnitKind(*revisionKind), UnitIDs: revisionIDs, AllowReexport: true, PreviousSnapshotID: *snapshot})
			if err != nil {
				return err
			}
			if r.Result == "NO_WORK" {
				return nil
			}
			return stageGenerationBundle(root, c, r, i18n.GenerationBundleOptions{Locale: r.Locale, BatchID: x.BatchID}, i18n.UnitKind(*revisionKind), *revisionOutput)
		}
		r.Result = "PASS"
		if s.ReadyForFinalization {
			r.Stop = "ready_for_finalization"
			return nil
		}
		for _, u := range s.Pending {
			if u.RequiredAction == i18n.QualityCheckActionRequired {
				r.Stop = "review_pending"
				return nil
			}
		}
		r.Stop = "revision_required"
		return nil
	}
}

func stageFinalize(root string, c *i18n.Catalog, r *lifecycleStageResult, fs *flag.FlagSet, apply *bool) func() error {
	snapshot := fs.String("snapshot-id", "", "complete A-only Snapshot")
	previous := fs.String("previous-snapshot-id", "", "language carry predecessor")
	existing := fs.String("existing-finalization-sha256", "", "consume existing Finalization, no repeat")
	promotion := fs.Bool("promotion-preflight", false, "native promotion readonly plan")
	authorization := fs.Bool("current-authorization", false, "explicit current candidate authorization")
	closure := fs.Bool("closure", false, "explicit registered body Closure")
	var generations repeatedStrings
	fs.Var(&generations, "generation", "exact structured generation evidence (repeatable)")
	return func() error {
		if *promotion && r.Package != "tour-v1" || *closure && r.Package == "tour-v1" || len(generations) > 0 && !*closure {
			return fmt.Errorf("promotion and closure require their matching package scope")
		}
		if *existing == "" || *closure || *authorization {
			if err := requireStageApply(*apply); err != nil {
				return err
			}
		} else if *apply {
			return fmt.Errorf("existing finalization with readonly consumer does not accept --apply")
		}
		if err := i18n.RequireQualityCheckSnapshotScope(root, c, r.Locale, *snapshot, r.Package); err != nil {
			return err
		}
		p, err := stageSnapshotPath(r.Locale, *snapshot, "finalization.json")
		if err != nil {
			return err
		}
		var n int
		if *existing != "" {
			raw, err := stageInput(filepath.Join(root, p), *existing)
			if err != nil {
				return err
			}
			var f i18n.QualityCheckFinalization
			if err = contentidentity.StrictJSON(raw, &f); err != nil {
				return err
			}
			if f.PreviousSnapshotID != *previous {
				return fmt.Errorf("existing Finalization predecessor mismatch")
			}
			// Closure/promotion independently validate their complete current
			// input authority. Only a standalone handoff requires this reader.
			if !*closure && !*promotion && !*authorization {
				a, err := i18n.AssessCurrentTranslation(root, c, r.Locale, *snapshot)
				if err != nil {
					return err
				}
				if !a.Ready() {
					return fmt.Errorf("existing finalization is not current eligible")
				}
			}
			n = len(f.Units)
			r.done("existing_finalization", false)
		} else {
			if _, err := os.Lstat(filepath.Join(root, p)); !os.IsNotExist(err) {
				return fmt.Errorf("new Finalization destination must be absent; use existing-finalization-sha256")
			}
			r.begin("finalization", true)
			f, path, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: r.Locale, SnapshotID: *snapshot, PreviousSnapshotID: *previous})
			if err != nil {
				if _, e := os.Lstat(filepath.Join(root, p)); os.IsNotExist(e) {
					r.Mutation = "none"
				}
				return err
			}
			r.done("finalization", true)
			p = path
			n = len(f.Units)
		}
		r.Facts["snapshot_id"] = *snapshot
		r.Facts["a_count"] = n
		if err := r.artifact(root, p); err != nil {
			return err
		}
		if *authorization {
			a, path, err := stageEstablishAuthorization(root, c, r, *snapshot, false, "current_authorization")
			if err != nil {
				return err
			}
			if !a.Ready() || a.Locale != r.Locale || a.Package != r.Package || a.Historical.Finalization.SnapshotID != *snapshot {
				return fmt.Errorf("exact current candidate authorization required")
			}
			r.Facts["authorization_identity_sha256"] = a.Identity
			r.Facts["compatible_count"] = a.Compatible
			if err := r.artifact(root, path); err != nil {
				return err
			}
		}
		if *promotion {
			r.begin("promotion_preflight", false)
			plan, err := i18n.PromoteRetranslation(root, c, i18n.RetranslationPromoteOptions{Locale: r.Locale, SnapshotID: *snapshot})
			if err != nil {
				return err
			}
			changed := []i18n.RetranslationPromotionUnit{}
			for _, u := range plan.Units {
				if u.Changed {
					changed = append(changed, u)
				}
			}
			r.Facts["changed_units"] = changed
			r.Facts["promotion"] = map[string]any{"can_apply": plan.CanApply, "unit_count": plan.UnitCount, "changed_count": plan.ChangedCount, "unchanged_count": plan.UnchangedCount, "missing_evidence": plan.MissingEvidence, "missing_review": plan.MissingReview, "rejected_review": plan.RejectedReview, "invalid_review": plan.InvalidReview}
			if !plan.CanApply {
				return fmt.Errorf("promotion preflight blocked")
			}
			r.done("promotion_preflight", false)
			r.Result = "PASS"
			r.Stop = "promotion_authorization"
			return nil
		}
		if *closure {
			ref, err := sitecontent.ReferenceFile(root, p)
			if err != nil {
				return err
			}
			refs, err := siteContentReferencesInOrder(root, generations)
			if err != nil {
				return err
			}
			// Closure publication is immutable and accepts an exact existing
			// receipt. Observe names only; the domain writer checks the bytes.
			entries, err := os.ReadDir(filepath.Join(root, "data/site-workflow", r.Locale, r.Package, "closure"))
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			beforeClosureMutation := r.Mutation
			r.begin("body_closure", true)
			x, path, err := sitecontent.FinalizePackageClosure(root, r.Locale, r.Package, &ref, refs)
			if err != nil {
				return err
			}
			created := true
			for _, entry := range entries {
				if entry.Name() == filepath.Base(path) {
					created = false
					break
				}
			}
			if !created {
				r.Mutation = beforeClosureMutation
			}
			r.done("body_closure", created)
			r.Facts["closure_identity"] = x.Identity
			r.Facts["localized_file_count"] = len(x.Files)
			if err := r.artifact(root, path); err != nil {
				return err
			}
			r.Result = "PASS"
			r.Stop = "body_closure_ready"
			return nil
		}
		r.Result = "PASS"
		r.Stop = "finalization_ready"
		if *authorization {
			r.Stop = "current_authorization_ready"
		}
		return nil
	}
}
