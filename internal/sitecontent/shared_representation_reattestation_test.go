package sitecontent

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func landSharedReattestationFixture(t *testing.T, root, path string, value any) Reference {
	t.Helper()
	b, err := Encode(value)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, path, b)
	ref, err := ReferenceFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

func TestSharedRepresentationReattestationLifecycle(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, _, generation, _ := sharedRepresentationFixtureWithHomepage(t, true)
	raw, err := readRegular(root, "_content/site.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	old, err := ExtractShellLanguageSource("_content/site.tmpl", raw)
	if err != nil {
		t.Fatal(err)
	}
	const slot = "0719e14f5f889a9c0dccb5eb291c9fe1de9604b6f5423b3c1497204c4276a85d"
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell", AssetID: "source:_content/site.tmpl", Path: "_content/site.tmpl", SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedRepresentationRule, Slots: []string{slot}}
	request := landSharedReattestationFixture(t, root, "data/shared-request.json", q)
	p, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	input := landSharedReattestationFixture(t, root, "data/shared-plan.json", p)
	t.Run("prospective-parser-epoch", func(t *testing.T) {
		path := sharedRepresentationParserPaths[0]
		b := mustSharedFixtureBytes(t, root, path)
		defer writeFixture(t, root, path, b)
		writeFixture(t, root, path, append(bytes.Clone(b), '\n'))
		if _, err := InspectSharedStructuredRepresentation(root, input); err == nil {
			t.Fatal("unpublished plan accepted changed parser")
		}
		next, err := PlanSharedStructuredRepresentation(root, request)
		if err != nil || next.Identity == p.Identity || next.Request != request {
			t.Fatal("prospective plan did not bind the new epoch", err)
		}
		if _, _, _, err := sharedRepresentationConsumedGeneration(root, generation, newClosureValidation(root)); err != nil {
			t.Fatal("consumed Generation required today's parser bytes", err)
		}
		for _, path := range []string{next.CurrentPath, p.Receipt.Path, next.Receipt.Path} {
			if _, err := os.Stat(pathJoin(root, path)); !os.IsNotExist(err) {
				t.Fatal("readonly planning published authority", path, err)
			}
		}
	})
	if _, err := InspectSharedStructuredRepresentation(root, input); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplySharedStructuredRepresentation(root, input, p.PriorIdentity, p.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	baseBytes, _ := readRegular(root, p.Receipt.Path)
	baseHead, _ := readRegular(root, p.CurrentPath)
	historyBytes, _ := readRegular(root, generation.Path)
	_, historical, _, err := historicalStructuredGeneration(root, generation)
	if err != nil {
		t.Fatal(err)
	}
	before, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal("post-apply source-only package comparison", err)
	}
	noop, err := PlanSharedRepresentationReattestation(root, p.Receipt)
	if err != nil || noop.Eligible || !noop.BaseCurrent {
		t.Fatal("unchanged dependencies unexpectedly eligible", err)
	}
	if _, err := ApplySharedRepresentationReattestation(root, landSharedReattestationFixture(t, root, "data/noop.json", noop), noop.PriorPointerSHA); err == nil {
		t.Fatal("no-op authority published")
	}
	t.Run("fresh-base-go-checker-provenance", func(t *testing.T) {
		path := sharedReattestationValidationPaths[0]
		b := mustSharedFixtureBytes(t, root, path)
		defer writeFixture(t, root, path, b)
		writeFixture(t, root, path, append(bytes.Clone(b), []byte("\n// later additive checker epoch\n")...))
		got, err := PlanStructuredAssets(root, sharedFixtureLocale)
		if err != nil || !reflect.DeepEqual(got, before) {
			t.Fatal("Go checker drift changed current language work", err)
		}
		proposed, err := PlanSharedRepresentationReattestation(root, p.Receipt)
		if err != nil || proposed.Eligible || !proposed.BaseCurrent || len(proposed.Authority.Changes) != 1 {
			t.Fatal("Go checker drift unexpectedly requires publication", err)
		}
	})
	t.Run("fresh-base-go-parser-provenance", func(t *testing.T) {
		path := sharedRepresentationParserPaths[0]
		b := mustSharedFixtureBytes(t, root, path)
		defer writeFixture(t, root, path, b)
		writeFixture(t, root, path, append(bytes.Clone(b), []byte("\n// later parser epoch\n")...))
		got, err := PlanStructuredAssets(root, sharedFixtureLocale)
		if err != nil || !reflect.DeepEqual(got, before) {
			t.Fatal("Go parser drift changed current language work", err)
		}
		proposed, err := PlanSharedRepresentationReattestation(root, p.Receipt)
		if err != nil || proposed.Eligible || !proposed.BaseCurrent || len(proposed.Authority.Changes) != 1 {
			t.Fatal("Go parser drift unexpectedly requires publication", err)
		}
	})
	parser := "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
	code, _ := readRegular(root, parser)
	writeFixture(t, root, parser, append(bytes.Clone(code), []byte("\n<!-- synthetic contract epoch -->\n")...))
	if _, err := PlanStructuredAssets(root, sharedFixtureLocale); err == nil {
		t.Fatal("drift silently accepted without authority")
	}
	rea, err := PlanSharedRepresentationReattestation(root, p.Receipt)
	if err != nil {
		t.Fatal("bootstrap required stale current checker", err)
	}
	if !rea.Eligible || rea.BaseCurrent || !reflect.DeepEqual(rea.Authority.Base, p.Authority) || rea.Authority.RepresentationIdentity != p.Authority.NewIdentity || len(rea.Authority.Changes) != 1 || len(rea.Authority.Added) != 0 || len(rea.Authority.Removed) != 0 {
		t.Fatal("dependency-only invariant lost")
	}
	reviewed := landSharedReattestationFixture(t, root, "data/shared-dependency-plan.json", rea)
	if _, err := InspectSharedRepresentationReattestation(root, reviewed); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"base", "representation-identity", "topology", "released", "dependency-addition", "mode", "old-input", "source-package", "registry", "source-ref"} {
		t.Run("plan-"+name, func(t *testing.T) {
			b, _ := Encode(rea)
			var bad SharedRepresentationReattestationPlan
			_ = StrictJSON(b, &bad)
			switch name {
			case "base":
				bad.Authority.BaseReceipt.SHA256 = strings.Repeat("a", 64)
			case "representation-identity":
				bad.Authority.RepresentationIdentity = strings.Repeat("a", 64)
			case "topology":
				bad.Authority.Base.New.Slots[0].Unit.Source += "changed"
			case "released":
				bad.Authority.Base.Released[0].Token.Raw = "other"
			case "dependency-addition":
				bad.Authority.CurrentInputs = append(bad.Authority.CurrentInputs, ShellRepresentationInput{Reference: Reference{"internal/unknown.go", strings.Repeat("a", 64)}, Mode: 0644})
			case "mode":
				bad.Authority.CurrentInputs[0].Mode ^= 0111
			case "old-input":
				bad.Authority.OldInputs[0].Reference.SHA256 = strings.Repeat("a", 64)
			case "source-package":
				bad.Authority.Base.SourcePackage.SourceIdentity = strings.Repeat("a", 64)
			case "registry":
				bad.Authority.Base.RegistrySHA = strings.Repeat("a", 64)
			case "source-ref":
				bad.Authority.Base.SourceAuthority[0].SHA256 = strings.Repeat("a", 64)
			}
			bad.Authority.Identity = ""
			bad.Authority.Identity = identity(bad.Authority)
			bad.Receipt = sharedReattestationReceipt(&bad.Authority)
			bad.Identity = ""
			bad.Identity = identity(bad)
			if _, err := InspectSharedRepresentationReattestation(root, landSharedReattestationFixture(t, root, "data/bad-"+name+".json", bad)); err == nil {
				t.Fatal("mutated invariant accepted")
			}
		})
	}
	for name, path := range map[string]string{"raw-source": q.Path, "source-authority": p.Authority.SourceAuthority[0].Path, "base-head": p.CurrentPath, "base-receipt": p.Receipt.Path} {
		t.Run(name, func(t *testing.T) {
			b, err := readRegular(root, path)
			if err != nil {
				t.Fatal(err)
			}
			defer writeFixture(t, root, path, b)
			writeFixture(t, root, path, append(bytes.Clone(b), ' '))
			// Whitespace remains valid JSON but changes the exact hash/head.
			if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
				t.Fatal("source/base bytes drift accepted")
			}
		})
	}
	t.Run("registry-drift", func(t *testing.T) {
		b, _ := readRegular(root, i18n.GlossaryCorpusPath)
		defer writeFixture(t, root, i18n.GlossaryCorpusPath, b)
		var corpus i18n.GlossarySourceCorpus
		_ = StrictJSON(b, &corpus)
		for i := range corpus.Contributors {
			c := &corpus.Contributors[i]
			if c.ID == q.AssetID {
				c.Contexts[0].Text += " synthetic drift"
				c.SourceSHA = i18n.ContributorIdentity(*c)
			}
		}
		corpus.Identity = i18n.CorpusIdentity(corpus)
		if err := i18n.ValidateGlossaryCorpus(&corpus); err != nil {
			t.Fatal(err)
		}
		b, _ = Encode(corpus)
		writeFixture(t, root, i18n.GlossaryCorpusPath, b)
		if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
			t.Fatal("registry drift accepted")
		}
	})
	t.Run("mode-drift", func(t *testing.T) {
		st, _ := os.Stat(pathJoin(root, parser))
		defer os.Chmod(pathJoin(root, parser), st.Mode())
		_ = os.Chmod(pathJoin(root, parser), st.Mode()^0100)
		if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
			t.Fatal("mode drift accepted")
		}
	})
	t.Run("stale-reviewed-plan", func(t *testing.T) {
		b, _ := readRegular(root, parser)
		defer writeFixture(t, root, parser, b)
		writeFixture(t, root, parser, append(bytes.Clone(b), []byte("\n// later epoch\n")...))
		if _, err := InspectSharedRepresentationReattestation(root, reviewed); err == nil {
			t.Fatal("stale reviewed plan accepted")
		}
	})
	t.Run("ambiguous-head", func(t *testing.T) {
		writeFixture(t, root, rea.CurrentPath, []byte(`[{"path":"one"},{"path":"two"}]`))
		defer os.Remove(pathJoin(root, rea.CurrentPath))
		if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
			t.Fatal("ambiguous head accepted")
		}
	})
	if _, err := InspectShellRepresentationReattestation(root, reviewed); err == nil {
		t.Fatal("Homepage accepted shared re-attestation")
	}
	homeOnly := landSharedReattestationFixture(t, root, "data/homepage-dependency-kind.json", ShellRepresentationReattestationPlan{Schema: ShellRepresentationReattestationSchema + "/plan"})
	if _, err := InspectSharedRepresentationReattestation(root, homeOnly); err == nil {
		t.Fatal("shared asset accepted Homepage re-attestation")
	}
	if _, err := InspectSharedStructuredRepresentation(root, reviewed); err == nil {
		t.Fatal("dependency plan accepted as topology successor")
	}
	if _, err := ApplySharedRepresentationReattestation(root, reviewed, strings.Repeat("0", 64)); err == nil {
		t.Fatal("wrong prior accepted")
	}
	if _, err := applySharedReattestation(root, reviewed, rea.PriorPointerSHA, func() { writeFixture(t, root, rea.CurrentPath, []byte("concurrent")) }); err == nil {
		t.Fatal("concurrent pointer mutation accepted")
	}
	if err := os.Remove(pathJoin(root, rea.CurrentPath)); err != nil {
		t.Fatal(err)
	}
	result, err := ApplySharedRepresentationReattestation(root, reviewed, rea.PriorPointerSHA)
	if err != nil || !result.Applied || result.Mutation != "known" {
		t.Fatal("isolated apply", result, err)
	}
	replay, err := ApplySharedRepresentationReattestation(root, reviewed, rea.PriorPointerSHA)
	if err != nil || replay.Applied || !replay.AlreadyCurrent || replay.Mutation != "none" {
		t.Fatal("exact no-op", err)
	}
	if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
		t.Fatal("already current preflight generated second authority")
	}
	after, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal("isolated current structured plan", err)
	}
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(after.Expected, []string{"locales/" + sharedFixtureLocale + "/structured/" + q.Path}) {
		t.Fatal("re-attestation changed language work scope")
	}
	t.Run("historical-write-observation-clean-checkout", func(t *testing.T) {
		legacy := rea.Authority
		legacy.CurrentInputs = legacyWriteObservations(legacy.CurrentInputs)
		legacy.ValidationInputs = legacyWriteObservations(legacy.ValidationInputs)
		legacy.Changes, err = sharedDependencyChanges(legacy.OldInputs, legacy.CurrentInputs)
		if err != nil {
			t.Fatal(err)
		}
		legacy.Identity = ""
		legacy.Identity = identity(legacy)
		ref := sharedReattestationReceipt(&legacy)
		if err := saveImmutable(root, ref.Path, legacy); err != nil {
			t.Fatal(err)
		}
		frozen, _ := readRegular(root, ref.Path)
		pointer, _ := readRegular(root, rea.CurrentPath)
		defer writeFixture(t, root, rea.CurrentPath, pointer)
		b, _ := Encode(ref)
		writeFixture(t, root, rea.CurrentPath, b)
		st, err := os.Stat(pathJoin(root, parser))
		if err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(pathJoin(root, parser), st.Mode().Perm())
		for _, mode := range []os.FileMode{0644, 0664} {
			if err := os.Chmod(pathJoin(root, parser), mode); err != nil {
				t.Fatal(err)
			}
			got, err := PlanStructuredAssets(root, sharedFixtureLocale)
			if err != nil || !reflect.DeepEqual(got.Expected, after.Expected) {
				t.Fatal("shared raw write observation invalidated unchanged source", err)
			}
		}
		if err := os.Chmod(pathJoin(root, parser), 0755); err != nil {
			t.Fatal(err)
		}
		if _, err := PlanStructuredAssets(root, sharedFixtureLocale); err == nil {
			t.Fatal("shared executable-class drift accepted")
		}
		got, _ := readRegular(root, ref.Path)
		if !bytes.Equal(frozen, got) {
			t.Fatal("historical shared receipt rewritten")
		}
	})
	for _, a := range after.Assets {
		if a.ID == q.AssetID {
			if a.State != "generation-required" {
				t.Fatal(a.State)
			}
			for _, u := range a.Document.Units {
				for _, p := range u.Protected {
					if p.Raw == "activate/deactivate" {
						t.Fatal("released prose refrozen")
					}
				}
			}
		}
	}
	bundle, _, err := ExportStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal("frozen additive context transport", err)
	}
	_, archived, err := readStructuredBundle(bundle)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range []Reference{rea.Receipt, {Path: rea.CurrentPath, SHA256: digest(mustSharedFixtureBytes(t, root, rea.CurrentPath))}} {
		if digest(archived["inputs/"+ref.Path]) != ref.SHA256 {
			t.Fatal("actual additive context missing from Bundle", ref.Path)
		}
	}
	_, files, _, err := historicalStructuredGeneration(root, generation)
	if err != nil || !reflect.DeepEqual(files, historical) {
		t.Fatal("frozen predecessor history changed", err)
	}
	for path, b := range map[string][]byte{p.Receipt.Path: baseBytes, p.CurrentPath: baseHead, generation.Path: historyBytes, q.Path: raw} {
		if got, _ := readRegular(root, path); !bytes.Equal(got, b) {
			t.Fatal("immutable bytes changed", path)
		}
	}
	for _, path := range []string{parser, sharedReattestationValidationPaths[0], sharedRepresentationParserPaths[0], "docs/SHARED_STRUCTURED_REPRESENTATION_REATTESTATION.md"} {
		t.Run("installed-current-input-drift-"+filepath.Base(path), func(t *testing.T) {
			b := mustSharedFixtureBytes(t, root, path)
			defer writeFixture(t, root, path, b)
			writeFixture(t, root, path, append(bytes.Clone(b), []byte("\n// later epoch\n")...))
			got, err := PlanStructuredAssets(root, sharedFixtureLocale)
			if sharedReattestationProvenance(path) {
				if err != nil || !reflect.DeepEqual(got, after) {
					t.Fatal("installed provenance blocked current eligibility", err)
				}
				replay, err := InspectSharedRepresentationReattestation(root, reviewed)
				if err != nil || !replay.AlreadyCurrent || replay.Mutation != "none" {
					t.Fatal("installed exact plan replay rejected provenance drift", replay, err)
				}
			} else if err == nil {
				t.Fatal("unadopted contract drift silently accepted")
			}
		})
	}
	t.Log("ISOLATED_REATTESTATION_LIFECYCLE=PASS CURRENT_STRUCTURED_PLAN=PASS EXPECTED_COUNT=1; all other structured assets unchanged; native Homepage authority preserved")
}

func mustSharedFixtureBytes(t *testing.T, root, path string) []byte {
	t.Helper()
	b, err := readRegular(root, path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSharedReattestationPendingStops(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, SharedReattestationPending, []byte("synthetic unknown publication"))
	for _, run := range []func() error{
		func() error { _, e := PlanSharedRepresentationReattestation(root, Reference{}); return e },
		func() error { _, e := InspectSharedRepresentationReattestation(root, Reference{}); return e },
		func() error { _, e := ApplySharedRepresentationReattestation(root, Reference{}, "prior"); return e },
		func() error { _, e := PlanShellRepresentationSuccessor(root, ShellTeachingRepresentation); return e },
		func() error { _, e := PlanSharedStructuredRepresentation(root, Reference{}); return e },
	} {
		if err := run(); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
			t.Fatal("pending recovery bypassed", err)
		}
	}
	if _, err := os.Stat(pathJoin(root, SharedReattestationPending)); err != nil {
		t.Fatal("pending erased", err)
	}
}

// Exercise the current selection contract in the same disposable repository
// as the timestamp consumer, including an independent pending source asset.
func TestSharedReattestationIndependentSourceRevision(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root, finding, plan, _ := sharedRevisionFixture(t, true)
	global, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"locales/" + sharedFixtureLocale + "/structured/_content/site.tmpl", "locales/" + sharedFixtureLocale + "/structured/" + sharedTranslationPath}
	if !reflect.DeepEqual(global.Expected, want) {
		t.Fatal("global pending set", global.Expected)
	}
	var source *StructuredAsset
	for i := range global.Assets {
		a := &global.Assets[i]
		switch a.TargetPath {
		case want[0]:
			if a.State != "generation-required" || a.Assessment == nil || a.Assessment.RepresentationSuccessor == nil || *a.Assessment.RepresentationSuccessor != plan.Receipt {
				t.Fatal("incorrect representation obligation")
			}
		case want[1]:
			source = a
			if a.State != "generation-required" || a.Assessment == nil || a.Assessment.SourceSuccessor == nil || a.Assessment.RepresentationSuccessor != nil {
				t.Fatal("incorrect source obligation")
			}
		default:
			if a.State != "carry" && a.State != "context-only" {
				t.Fatal("unrelated asset reopened", a.ID)
			}
		}
	}
	// The new source postdates the sealed finding. The full exporter must
	// reject this drift even though selection itself can narrow the scope.
	if _, _, err := ExportStructuredAssetsRevision(root, sharedFixtureLocale, finding); err == nil || !strings.Contains(err.Error(), "unrelated structured scope drift: "+sharedTranslationPath) {
		t.Fatal("unexpected currentness decision", err)
	}
	var receipt IntegratedSurfaceReceipt
	if err := readReference(root, finding, &receipt); err != nil {
		t.Fatal(err)
	}
	revision := *global
	revision.Assets = append([]StructuredAsset(nil), global.Assets...)
	if err := selectStructuredSurfaceRevision(root, &revision, &receipt); err != nil || !reflect.DeepEqual(revision.Expected, want[:1]) {
		t.Fatal("revision selection", err)
	}
	for _, a := range revision.Assets {
		if source != nil && a.ID == source.ID {
			if a.State != "context-only" || !reflect.DeepEqual(a.Assessment, source.Assessment) || !reflect.DeepEqual(a.Document, source.Document) || a.TargetPath != source.TargetPath {
				t.Fatal("independent source obligation changed")
			}
			after, err := PlanStructuredAssets(root, sharedFixtureLocale)
			if err != nil || !reflect.DeepEqual(global, after) {
				t.Fatal("revision mutated global work", err)
			}
			return
		}
	}
	t.Fatal("missing source context")
}

// Read the exact historical finding and its own accepted closure. Later
// activations have consumed this source delta; the current completion cannot
// serve as the predecessor for the old obligation.
func TestSharedReattestationExistingSourceDeltaDiagnosis(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	var base SharedRepresentationSuccessor
	if err := readReference(root, Reference{installedShared008Receipt, installedShared008ReceiptSHA}, &base); err != nil {
		t.Fatal(err)
	}
	var finding IntegratedSurfaceReceipt
	ref := Reference{surface008FindingPath, surface008FindingSHA}
	if err := readReference(root, ref, &finding); err != nil {
		t.Fatal(err)
	}
	if len(finding.ExactFindings) != 1 || finding.ExactFindings[0].ID != base.Request.Path || finding.ExactFindings[0].Class != "structured-surface-language" {
		t.Fatal("exact finding semantics changed")
	}
	v := newClosureValidation(root)
	for _, closure := range finding.Scope.Closures {
		var header PackageClosure
		if err := readReference(root, closure, &header); err != nil {
			t.Fatal(err)
		}
		if header.Package != base.Request.Package {
			continue
		}
		// The reviewed closure already contains the generated successor.
		// Its baseline owns the accepted source immediately before that work.
		if header.StructuredBaseline == nil {
			t.Fatal("missing accepted predecessor")
		}
		baseline, err := v.historicalStructuredClosure(root, *header.StructuredBaseline, map[string]bool{}, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, ref := range base.SourceAuthority {
			if !strings.HasPrefix(ref.Path, StructuredSourceSuccessorRoot+"receipts/") {
				continue
			}
			source, err := CheckStructuredSourceSuccessor(root, ref)
			if err != nil {
				t.Fatal(err)
			}
			// A later replacement can have a different live representation
			// head. Use the actual reviewed Generation's verified Document,
			// as the historical structured delta reader does.
			reviewed, err := v.historicalStructuredAsset(root, closure, map[string]bool{}, source.Current.Path)
			if err != nil {
				t.Fatal(err)
			}
			generation := reviewed.Generations[reviewed.Owners[source.Current.Path].Path]
			if generation == nil {
				t.Fatal("missing reviewed source Generation")
			}
			var selected *StructuredAsset
			for i := range generation.Plan.Assets {
				a := &generation.Plan.Assets[i]
				if a.Package == source.Package && a.ID == "source:"+source.Current.Path {
					selected = a
				}
			}
			if selected == nil || selected.Document == nil || selected.Assessment == nil ||
				selected.Assessment.SourceSuccessor == nil || *selected.Assessment.SourceSuccessor != ref ||
				selected.Assessment.Closure != baseline.ClosureRef {
				t.Fatal("missing exact frozen source owner")
			}
			delta, err := sourceDeltaForDocument(root, finding.Scope.Locale, *source, *selected.Document, baseline)
			if err != nil || len(delta.Pending) != 52 || len(delta.Carry) != 6 || source.Current.Path == base.Request.Path ||
				delta.Authority != ref || delta.Generation != selected.Assessment.Generation ||
				delta.AcceptedTargetSHA != selected.Assessment.TargetSHA || !reflect.DeepEqual(delta.Carry, selected.CarriedSlots) {
				t.Fatal("independent historical source delta", delta, err)
			}
			if err := v.verify(); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("missing historical source or closure authority")
}

func TestSharedReattestationGoProvenanceBoundary(t *testing.T) {
	in := func(path, value string) ShellRepresentationInput {
		return ShellRepresentationInput{Reference: Reference{path, digest([]byte(value))}, Mode: 0644}
	}
	parser := sharedRepresentationParserPaths[0]
	contract := "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
	checker := "internal/sitecontent/structured.go"
	checkerContract := "docs/LANGUAGE_DEFECT_EXHAUSTION.md"
	old := []ShellRepresentationInput{in(contract, "old"), in(parser, "old")}
	goOnly := []ShellRepresentationInput{old[0], in(parser, "new")}
	changes, err := sharedDependencyChanges(old, goOnly)
	if err != nil || len(changes) != 1 || sharedReattestationRequired(changes) {
		t.Fatal("declared Go-only drift must be provenance", changes, err)
	}
	mixed := []ShellRepresentationInput{in(contract, "reviewed"), goOnly[1]}
	changes, err = sharedDependencyChanges(old, mixed)
	if err != nil || !sharedReattestationRequired(changes) {
		t.Fatal("contract drift must require re-attestation", changes, err)
	}
	actual := SharedRepresentationReattestation{OldInputs: old, CurrentInputs: mixed, Changes: changes,
		ValidationInputs: []ShellRepresentationInput{in(checkerContract, "reviewed"), in(checker, "reviewed")}}
	want := actual
	want.CurrentInputs = []ShellRepresentationInput{mixed[0], in(parser, "today")}
	want.ValidationInputs = []ShellRepresentationInput{actual.ValidationInputs[0], in(checker, "today")}
	want.Changes, err = sharedDependencyChanges(old, want.CurrentInputs)
	if err != nil || !sameSharedReattestationEligibility(want, actual) || sameSharedReattestationCurrentness(want, actual) {
		t.Fatal("installed eligibility and exact plan comparison not separated", err)
	}
	for _, name := range []string{"contract", "checker-contract", "mode", "path", "inventory", "absence", "source-identity"} {
		t.Run(name, func(t *testing.T) {
			bad := want
			bad.CurrentInputs = append([]ShellRepresentationInput(nil), want.CurrentInputs...)
			bad.ValidationInputs = append([]ShellRepresentationInput(nil), want.ValidationInputs...)
			switch name {
			case "contract":
				bad.CurrentInputs[0] = in(contract, "unreviewed")
			case "checker-contract":
				bad.ValidationInputs[0] = in(checkerContract, "unreviewed")
			case "mode":
				bad.CurrentInputs[1].Mode = 0755
			case "path":
				bad.ValidationInputs[1] = in("internal/foreign.go", "today")
			case "inventory":
				bad.ValidationInputs = bad.ValidationInputs[:1]
			case "absence":
				bad.CurrentInputs[1].Absent = true
			case "source-identity":
				bad.RepresentationIdentity = digest([]byte("different"))
			}
			if sameSharedReattestationEligibility(bad, actual) {
				t.Fatal("non-provenance drift accepted")
			}
		})
	}
	if actual.CurrentInputs[1] != mixed[1] || actual.ValidationInputs[1] != in(checker, "reviewed") {
		t.Fatal("stored evidence mutated")
	}
}
