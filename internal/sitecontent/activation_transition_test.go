package sitecontent

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestReviewedSurfaceDiscoveryObservation(t *testing.T) {
	const zh = "data/locale-language/zh-CN/surface"
	const fr = "data/locale-language/fr-FR/surface"
	first := Reference{"first.json", digest([]byte("first"))}
	second := Reference{"second.json", digest([]byte("second"))}
	body := func(locale string, closure Reference) []byte {
		b, err := Encode(IntegratedSurfaceReceipt{Decision: "passed", Scope: IntegratedSurfaceScope{Locale: locale, Closures: []Reference{closure}}})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	root := t.TempDir()
	writeFixture(t, root, zh+"/review.json", body("zh-CN", first))
	writeFixture(t, root, fr+"/review.json", body("fr-FR", second))
	if err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		for _, tc := range []struct {
			dir  string
			want Reference
		}{{zh, first}, {fr, second}, {zh, first}} {
			if _, err := reviewedSurfaceNames(root, tc.dir, owner); err != nil {
				return err
			}
			ref, got, err := reviewedSurfaceCandidates(root, tc.dir+"/review.json", owner)
			if err != nil || !slices.Equal(got, []Reference{tc.want}) || ref.SHA256 != owner.guard.deps[ref.Path] {
				t.Fatal("wrong discovery projection", got, err)
			}
		}
		if len(owner.reviewedSurfaceClosures) != 2 {
			t.Fatal("receipt observations were not exact-reference scoped")
		}
		ref, _, err := reviewedSurfaceCandidates(root, zh+"/review.json", owner)
		if err != nil {
			return err
		}
		if err := validateHistoricalIntegratedSurface(root, "zh-CN", ref, first); err == nil || !strings.Contains(err.Error(), "invalid historical integrated Surface PASS") {
			t.Fatal("unexpected validation result for wrong receipt identity", err)
		}
		ref.SHA256 = second.SHA256
		if err := validateHistoricalIntegratedSurface(root, "zh-CN", ref, first); err == nil || !strings.Contains(err.Error(), "evidence hash mismatch") {
			t.Fatal("unexpected validation result for wrong receipt SHA", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	bad := zh + "/invalid.json"
	writeFixture(t, root, bad, []byte(`{"decision":"passed","decision":"failed"}`))
	if err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		if _, _, err := reviewedSurfaceCandidates(root, bad, owner); err == nil || len(owner.reviewedSurfaceClosures) != 0 {
			t.Fatal("malformed receipt entered discovery reuse")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	for _, mutation := range []string{"bytes", "mode", "symlink", "inventory"} {
		t.Run(mutation, func(t *testing.T) {
			root := t.TempDir()
			name := zh + "/review.json"
			writeFixture(t, root, name, body("zh-CN", first))
			mutated := false
			err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
				if _, err := reviewedSurfaceNames(root, zh, owner); err != nil {
					return err
				}
				if _, _, err := reviewedSurfaceCandidates(root, name, owner); err != nil {
					return err
				}
				mutated = true
				switch mutation {
				case "bytes":
					writeFixture(t, root, name, body("zh-CN", second))
				case "mode":
					if err := os.Chmod(pathJoin(root, name), 0600); err != nil {
						t.Fatal(err)
					}
				case "symlink":
					if err := os.Remove(pathJoin(root, name)); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink("replacement.json", pathJoin(root, name)); err != nil {
						t.Fatal(err)
					}
				case "inventory":
					writeFixture(t, root, zh+"/extra.json", body("zh-CN", second))
				}
				return nil
			})
			if err == nil || !mutated {
				t.Fatal("final observation did not reject mutation", err)
			}
		})
	}
}

func TestReviewedActivationReceiptReuse(t *testing.T) {
	root, gate, receipt, state := reviewedActivationFixture(t)
	globalBytes, err := readRegular(root, GlobalPath)
	if err != nil {
		t.Fatal(err)
	}
	var global Global
	if err := StrictJSON(globalBytes, &global); err != nil {
		t.Fatal(err)
	}
	actual, _ := Encode(state)
	want, _ := Encode(receipt.Scope.ExistingCoverage)
	err = withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		owner.historicalMetrics = map[string]int{}
		for range 2 {
			baseline, err := reviewedActivationStateBaseline(root, gate, receipt, &global, state, actual, true, owner)
			if err != nil || !bytes.Equal(baseline, want) {
				t.Fatalf("activation replay changed its historical baseline: %v", err)
			}
		}
		if owner.historicalMetrics["reviewed-activation-receipt-decode"] != 1 ||
			owner.historicalMetrics["reviewed-activation-receipt-reuse"] != 1 {
			t.Fatalf("expected one exact receipt decode and one checked reuse: %v", owner.historicalMetrics)
		}
		closure := receipt.Scope.Closures[0]
		if err := validateReviewedActivationSurface(root, "fr-FR", gate, closure, owner); err == nil {
			t.Fatal("decoded receipt authorized another locale")
		}
		wrongSHA := Reference{gate.Path, digest([]byte("wrong epoch"))}
		if _, err := readReviewedActivationReceipt(root, wrongSHA, owner); err == nil {
			t.Fatal("decoded receipt accepted an incorrect SHA")
		}
		if err := os.Chmod(pathJoin(root, gate.Path), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readReviewedActivationReceipt(root, gate, owner); err == nil || !strings.Contains(err.Error(), "mode changed") {
			t.Fatalf("cached receipt hid a mode change: %v", err)
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "validation dependency changed") {
		t.Fatalf("final observation did not reject the changed receipt: %v", err)
	}
}

func TestReviewedActivationReceiptRechecksHistoricalEvidence(t *testing.T) {
	root, gate, receipt, _ := reviewedActivationFixture(t)
	err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		closure := receipt.Scope.Closures[0]
		if err := validateReviewedActivationSurface(root, receipt.Scope.Locale, gate, closure, owner); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, receipt.Evidence.Path, []byte("tampered Reviewer evidence"))
		if err := validateReviewedActivationSurface(root, receipt.Scope.Locale, gate, closure, owner); err == nil ||
			!strings.Contains(err.Error(), "Surface Markdown changed") {
			t.Fatalf("decoded receipt hid changed Reviewer evidence: %v", err)
		}
		writeFixture(t, root, gate.Path, []byte(`{"decision":"passed"}`))
		if _, err := readReviewedActivationReceipt(root, gate, owner); err == nil {
			t.Fatal("decoded receipt hid changed receipt bytes")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "validation dependency changed") {
		t.Fatalf("final observation did not reject the changed receipt: %v", err)
	}
}

// Copy only the references needed by the non-recursive transition proof.
// Full package/QC verification belongs to the sequential activation regression.
func reviewedActivationFixture(t *testing.T) (string, Reference, IntegratedSurfaceReceipt, Locale) {
	t.Helper()
	repository, root := repositoryRoot(t), t.TempDir()
	gate, err := ReferenceFile(repository, "data/locale-language/zh-CN/surface/20261011-zh-CN-integrated-surface-002.json")
	if err != nil {
		t.Fatal(err)
	}
	var r IntegratedSurfaceReceipt
	if err := readReference(repository, gate, &r); err != nil {
		t.Fatal(err)
	}
	refs := append(surfaceContextReferences(r.Scope), i18n.GlossaryArchiveReference{Path: gate.Path, SHA256: gate.SHA256}, i18n.GlossaryArchiveReference{Path: r.Evidence.Path, SHA256: r.Evidence.SHA256})
	for _, ref := range refs {
		b, err := readRegular(repository, ref.Path)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, ref.Path, b)
	}
	// Tests of the current transition need a receipt for the fixture's runtime.
	// Keep the repository receipt untouched and bind the copied project source.
	for i, ref := range r.Scope.Runtime {
		if ref.Path == "internal/tour/project.go" {
			r.Scope.Runtime[i], err = ReferenceFile(root, ref.Path)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	gate = sealActivationFixtureReceipt(t, root, &r)
	// The repository may have advanced to another reviewed source epoch.
	// This fixture belongs to this receipt, not the final mutable locale file.
	var global Global
	b, err := readRegular(root, GlobalPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(b, &global); err != nil {
		t.Fatal(err)
	}
	state := r.Scope.ExistingCoverage
	state.Packages = append([]Completion{}, state.Packages...)
	for _, ref := range r.Scope.Closures {
		var closure PackageClosure
		if err := readReference(root, ref, &closure); err != nil {
			t.Fatal(err)
		}
		p, err := packageByID(&global, closure.Package)
		if err != nil || p.Identity != closure.PackageSHA {
			t.Fatal("fixture closure/source epoch mismatch", err)
		}
		refs := []Reference{ref, gate}
		state.Packages = append(state.Packages, Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: routeFamilies(p.ID), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: closure.Identity})
	}
	b, err = Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, LocalePath(r.Scope.Locale), b)
	return root, gate, r, state
}

func reviewedActivationBaseline(root string, g *Global, r IntegratedSurfaceReceipt, state Locale) ([]byte, error) {
	closures, err := readReviewedActivationClosures(root, r.Scope)
	if err != nil {
		return nil, err
	}
	return reconstructReviewedActivationBaseline(root, g, r.Scope, state, closures, nil)
}

func sealActivationFixtureReceipt(t *testing.T, root string, r *IntegratedSurfaceReceipt) Reference {
	t.Helper()
	r.Scope.Identity = ""
	r.Scope.Identity = identity(r.Scope)
	r.Identity = ""
	r.Identity = identity(*r)
	b, err := Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	ref := Reference{"data/locale-language/" + r.Scope.Locale + "/surface/" + r.ReviewID + ".json", digest(b)}
	writeFixture(t, root, ref.Path, b)
	return ref
}

func TestReviewedActivationExactReplacementSlots(t *testing.T) {
	for _, position := range []string{"first", "middle", "last"} {
		t.Run(position, func(t *testing.T) {
			root, originalGate, original, state := reviewedActivationFixture(t)
			localePath := LocalePath(state.Locale)
			g, err := reviewedActivationGlobal(root)
			if err != nil {
				t.Fatal(err)
			}
			slot := 1
			if position == "first" {
				// Both atomic packages were first activated into empty coverage.
				initial := original
				initial.ReviewID = "fixture-initial-no-tour"
				initial.Scope.ExistingCoverage.Packages = []Completion{}
				initial.Scope.Carried, initial.Scope.Reviewed = nil, nil
				gate := sealActivationFixtureReceipt(t, root, &initial)
				if err := os.Remove(pathJoin(root, originalGate.Path)); err != nil {
					t.Fatal(err)
				}
				state.Packages = state.Packages[1:]
				for i := range state.Packages {
					c := &state.Packages[i]
					c.Evidence = []Reference{c.Evidence[0], gate}
					c.EvidenceIdentity = identity(c.Evidence)
				}
				if err := os.Remove(pathJoin(root, localePath)); err != nil {
					t.Fatal(err)
				}
				initialState := initial.Scope.ExistingCoverage
				var priorBytes []byte
				for _, completion := range state.Packages {
					var closure PackageClosure
					if err := readReference(root, completion.Evidence[0], &closure); err != nil {
						t.Fatal(err)
					}
					plan, err := planActivation(root, g, closure, completion, initialState, priorBytes)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := applyActivationPlan(root, plan, plan.PriorSHA); err != nil {
						t.Fatal("initial append failed", err)
					}
					if err := proveReviewedActivationTransition(root, gate, initial); err != nil {
						t.Fatal("first-slot fixture has no valid initial activation", err)
					}
					initialState.Packages = append(initialState.Packages, completion)
					priorBytes = plan.result
				}
				slot = 0
			} else if position == "last" {
				slot = len(state.Packages) - 1
			}
			before, _ := Encode(state)
			prior := state.Packages[slot]
			var successor PackageClosure
			if err := readReference(root, prior.Evidence[0], &successor); err != nil {
				t.Fatal(err)
			}
			successor.StructuredBaseline = &prior.Evidence[0]
			successor.Structured = nil
			successor.Identity = ""
			successor.Identity = identity(successor)
			closureBytes, _ := Encode(successor)
			closure := Reference{workflowPath(state.Locale, prior.Package, "closure", successor.Identity), digest(closureBytes)}
			writeFixture(t, root, closure.Path, closureBytes)
			r := original
			r.ReviewID = "fixture-single-successor"
			r.Scope.Closures = []Reference{closure}
			r.Scope.ExistingCoverage.Packages = slices.Delete(slices.Clone(state.Packages), slot, slot+1)
			r.Scope.Carried = []SurfaceAsset{{Evidence: []Reference{{localePath, digest(before)}}}}
			r.Scope.Reviewed = nil
			gate := sealActivationFixtureReceipt(t, root, &r)
			baseline, _, err := readReviewedActivationTransition(root, gate, r)
			if err != nil || !bytes.Equal(baseline, before) {
				t.Fatal("preflight did not prove exact prior bytes", err)
			}
			if position == "middle" {
				wrong := state
				wrong.Packages = slices.Clone(state.Packages)
				wrong.Packages[slot].ContextIdentity = digest([]byte("different predecessor context"))
				b, _ := Encode(wrong)
				writeFixture(t, root, localePath, b)
				if err := proveReviewedActivationTransition(root, gate, r); err == nil || !strings.Contains(err.Error(), "predecessor completion/closure identity mismatch") {
					t.Fatal("incorrect predecessor accepted", err)
				}
				writeFixture(t, root, localePath, before)
			}
			completion := prior
			completion.Evidence = []Reference{closure, gate}
			completion.EvidenceIdentity = identity(completion.Evidence)
			completion.ContextIdentity = successor.Identity
			plan, err := planActivation(root, g, successor, completion, state, before)
			if err != nil || plan.AlreadyActive || plan.PriorSHA != digest(before) {
				t.Fatal("replacement plan", err)
			}
			if _, err := applyActivationPlan(root, plan, digest(nil)); err == nil || err.Error() != "activation prior state changed" {
				t.Fatal("incorrect caller CAS accepted", err)
			}
			writeFixture(t, root, localePath, append(bytes.Clone(before), '\n'))
			if _, err := applyActivationPlan(root, plan, plan.PriorSHA); err == nil || err.Error() != "activation concurrent mutation" {
				t.Fatal("concurrent byte drift accepted", err)
			}
			writeFixture(t, root, localePath, before)
			if _, err := applyActivationPlan(root, plan, plan.PriorSHA); err != nil {
				t.Fatal(err)
			}
			want := state
			want.Packages = slices.Clone(state.Packages)
			want.Packages[slot] = completion
			wantBytes, _ := Encode(want)
			actual, _ := readRegular(root, localePath)
			if !bytes.Equal(wantBytes, actual) || plan.ResultSHA != digest(actual) {
				t.Fatal("replacement changed another slot or its bytes")
			}
			build := func(string, string, []Reference) (*IntegratedSurfaceScope, error) {
				s := r.Scope
				s.Carried = []SurfaceAsset{{Evidence: []Reference{{localePath, digest(actual)}}}}
				return &s, nil
			}
			if got, err := requireIntegratedSurface(root, state.Locale, closure, build); err != nil || got != gate {
				t.Fatal("already-active closure lost the current PASS", err)
			}
			if err := validateIntegratedSurfaceAuthority(root, nil, r, build, true); err != nil {
				t.Fatal("current Surface authority rejected the exact replacement", err)
			}
			already, err := planActivation(root, g, successor, completion, want, actual)
			if err != nil || !already.AlreadyActive || already.PriorSHA != already.ResultSHA {
				t.Fatal("already-active plan", err)
			}
			if _, err := applyActivationPlan(root, already, already.PriorSHA); err != nil {
				t.Fatal("already-active apply", err)
			}
			old := i18n.GlossaryArchiveReference{Path: localePath, SHA256: digest(before)}
			if b, err := readHistoricalActivationContext(root, state.Locale, old); err != nil || !bytes.Equal(b, before) {
				t.Fatal("historical reader lost the original bytes", err)
			}
			concurrentBuild := func(root, locale string, refs []Reference) (*IntegratedSurfaceScope, error) {
				s, err := build(root, locale, refs)
				writeFixture(t, root, localePath, before)
				return s, err
			}
			if _, err := currentReviewedScope(root, r, gate, concurrentBuild); err == nil {
				t.Fatal("scope rebuilt against a concurrently changed snapshot")
			}
			// Keep the retained subsequence intact while moving the replaced slot.
			moved := slices.Delete(slices.Clone(want.Packages), slot, slot+1)
			if slot == 0 {
				moved = append(moved, completion)
			} else {
				moved = slices.Insert(moved, 0, completion)
			}
			want.Packages = moved
			movedBytes, _ := Encode(want)
			writeFixture(t, root, localePath, movedBytes)
			if err := proveReviewedActivationTransition(root, gate, r); err == nil || !strings.Contains(err.Error(), "baseline bytes") {
				t.Fatal("reordered slot accepted", err)
			}
			writeFixture(t, root, localePath, before)
			r.Scope.Carried = nil
			unbound := sealActivationFixtureReceipt(t, root, &r)
			if err := proveReviewedActivationTransition(root, unbound, r); err == nil || !strings.Contains(err.Error(), "prior coverage SHA") {
				t.Fatal("replacement without an exact prior coverage binding accepted", err)
			}
		})
	}
}

func TestIntegratedSurfaceActivationTransition(t *testing.T) {
	root, gate, r, state := reviewedActivationFixture(t)
	before, _ := readRegular(root, gate.Path)
	baseline, _ := Encode(r.Scope.ExistingCoverage)
	old := i18n.GlossaryArchiveReference{Path: LocalePath(r.Scope.Locale), SHA256: digest(baseline)}
	if err := proveReviewedActivationTransition(root, gate, r); err != nil {
		t.Fatal("first package completion from the same reviewed scope", err)
	}
	if err := verifyHistoricalActivationContext(root, r.Scope.Locale, old); err != nil {
		t.Fatal("frozen historical replacement context", err)
	}
	// Both activation orders and the fully completed reviewed transaction have
	// the same exact closure/receipt requirements, without another judgment.
	var global Global
	globalBytes, _ := readRegular(root, GlobalPath)
	if err := StrictJSON(globalBytes, &global); err != nil {
		t.Fatal(err)
	}
	completions := map[string]Completion{}
	for _, ref := range r.Scope.Closures {
		var closure PackageClosure
		if err := readReference(root, ref, &closure); err != nil {
			t.Fatal(err)
		}
		p, err := packageByID(&global, closure.Package)
		if err != nil {
			t.Fatal(err)
		}
		refs := []Reference{ref, gate}
		completions[p.ID] = Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: routeFamilies(p.ID), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: closure.Identity}
	}
	for _, order := range [][]string{{"learn-docs-v1", "site-v2-shell"}, {"site-v2-shell", "learn-docs-v1"}} {
		expected := r.Scope.ExistingCoverage
		expected.Packages = append([]Completion{}, expected.Packages...)
		for _, pkg := range order {
			expected.Packages = append(expected.Packages, completions[pkg])
			b, _ := Encode(expected)
			writeFixture(t, root, old.Path, b)
			if err := proveReviewedActivationTransition(root, gate, r); err != nil {
				t.Fatal("reviewed completion order", order, pkg, err)
			}
		}
	}
	accepted, _ := Encode(state)
	writeFixture(t, root, old.Path, accepted)
	build := func(string, string, []Reference) (*IntegratedSurfaceScope, error) {
		b, _ := Encode(r.Scope)
		var s IntegratedSurfaceScope
		if err := StrictJSON(b, &s); err != nil {
			return nil, err
		}
		current, _ := readRegular(root, old.Path)
		for i := range s.Carried {
			for j := range s.Carried[i].Evidence {
				if s.Carried[i].Evidence[j].Path == old.Path {
					s.Carried[i].Evidence[j].SHA256 = digest(current)
				}
			}
		}
		s.Identity = ""
		s.Identity = identity(s)
		return &s, nil
	}
	if ref, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], build); err != nil || ref != gate {
		t.Fatal("remaining prospective closure lost the exact PASS", err)
	}
	frozenCheckpoint := func(string, string, []Reference) (*IntegratedSurfaceScope, error) {
		b, _ := Encode(r.Scope)
		var s IntegratedSurfaceScope
		if err := StrictJSON(b, &s); err != nil {
			return nil, err
		}
		return &s, nil // Tour checkpoint retains its SHA-exact baseline ref.
	}
	if ref, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], frozenCheckpoint); err != nil || ref != gate {
		t.Fatal("frozen current checkpoint lost the exact PASS", err)
	}
	// Historical failed scope shares the shell closure but binds qc-009. Its
	// immutable identity is checked; it must never enter current PASS rebuild.
	failedPath := "data/locale-language/zh-CN/surface/20261011-zh-CN-integrated-surface-001.json"
	failedBytes, err := readRegular(repositoryRoot(t), failedPath)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, failedPath, failedBytes)
	calls := 0
	currentOnly := func(root, locale string, refs []Reference) (*IntegratedSurfaceScope, error) {
		calls++
		if len(refs) != len(r.Scope.Closures) || refs[0] != r.Scope.Closures[0] {
			t.Fatal("failed historical scope entered current PASS selection")
		}
		return build(root, locale, refs)
	}
	if ref, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], currentOnly); err != nil || ref != gate || calls != 1 {
		t.Fatal("historical failed scope blocked current PASS", err)
	}
	// Baseline bytes remain admissible before any activation.
	writeFixture(t, root, old.Path, baseline)
	if err := proveReviewedActivationTransition(root, gate, r); err != nil {
		t.Fatal("reviewed baseline", err)
	}
	if err := verifyHistoricalActivationContext(root, r.Scope.Locale, old); err == nil {
		t.Fatal("a baseline without activated completion claimed a successor transition")
	}
	b, _ := Encode(state)
	writeFixture(t, root, old.Path, b)
	after, _ := readRegular(root, gate.Path)
	if !bytes.Equal(before, after) {
		t.Fatal("transition proof rewrote immutable receipt")
	}
	// Only coverage evidence may normalize; language/public fields remain exact.
	bad := func(root, locale string, refs []Reference) (*IntegratedSurfaceScope, error) {
		s, err := build(root, locale, refs)
		if err == nil {
			s.Reviewed[0].TargetSHA = digest([]byte("changed language candidate"))
		}
		return s, err
	}
	if _, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], bad); err == nil {
		t.Fatal("changed reviewed language carried")
	}
	badReference := func(root, locale string, refs []Reference) (*IntegratedSurfaceScope, error) {
		s, err := build(root, locale, refs)
		if err == nil {
			for i := range s.Carried {
				for j := range s.Carried[i].Evidence {
					if s.Carried[i].Evidence[j].Path == old.Path {
						s.Carried[i].Evidence[j].SHA256 = digest([]byte("unrelated reference"))
					}
				}
			}
		}
		return s, err
	}
	if _, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], badReference); err == nil {
		t.Fatal("path whitelist accepted an unproven coverage reference")
	}
	if _, err := requireIntegratedSurface(root, r.Scope.Locale, Reference{Path: "data/unrelated-closure.json", SHA256: old.SHA256}, build); err == nil {
		t.Fatal("out-of-scope package received activation authority")
	}
	const project = "internal/tour/project.go"
	code, err := readRegular(root, project)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, project, append(code, []byte("\n// New runtime build.\n")...))
	if restored, err := readHistoricalActivationContext(root, r.Scope.Locale, old); err != nil || !bytes.Equal(restored, baseline) {
		t.Fatal("runtime change prevented exact historical coverage proof", err)
	}
	if err := proveReviewedActivationTransition(root, gate, r); err == nil || !strings.Contains(err.Error(), project) {
		t.Fatal("historical runtime hash allowed a current activation", err)
	}
	if _, err := requireIntegratedSurface(root, r.Scope.Locale, r.Scope.Closures[1], frozenCheckpoint); err == nil {
		t.Fatal("historical receipt became current Surface authority after runtime change")
	}
	if err := os.Remove(pathJoin(root, r.Evidence.Path)); err != nil {
		t.Fatal(err)
	}
	if _, err := readHistoricalActivationContext(root, r.Scope.Locale, old); err == nil {
		t.Fatal("historical proof accepted missing reviewer evidence after runtime change")
	}
}

func TestIntegratedSurfaceActivationTransitionFailClosed(t *testing.T) {
	root, gate, r, _ := reviewedActivationFixture(t)
	path := LocalePath(r.Scope.Locale)
	original, _ := readRegular(root, path)
	baseline, _ := Encode(r.Scope.ExistingCoverage)
	old := i18n.GlossaryArchiveReference{Path: path, SHA256: digest(baseline)}
	for _, mutation := range []string{"formatting", "baseline", "package-order", "fake-completion", "different-closure", "different-Surface", "unrelated-package", "locale"} {
		t.Run(mutation, func(t *testing.T) {
			var state Locale
			if err := StrictJSON(original, &state); err != nil {
				t.Fatal(err)
			}
			switch mutation {
			case "baseline":
				state.Packages[0].EvidenceIdentity = digest([]byte("rewritten baseline"))
			case "package-order":
				state.Packages[0], state.Packages[1] = state.Packages[1], state.Packages[0]
			case "fake-completion":
				state.Packages[1].ContextIdentity = digest([]byte("fake completion"))
			case "different-closure":
				state.Packages[1].Evidence[0].SHA256 = digest([]byte("unreviewed closure"))
				state.Packages[1].EvidenceIdentity = identity(state.Packages[1].Evidence)
			case "different-Surface":
				state.Packages[1].Evidence[1].Path = "data/locale-language/zh-CN/surface/another-pass.json"
				state.Packages[1].EvidenceIdentity = identity(state.Packages[1].Evidence)
			case "unrelated-package":
				state.Packages[1].Package = "unrelated-package"
			case "locale":
				state.Locale = "fr-FR"
			}
			b, _ := Encode(state)
			if mutation == "formatting" {
				b = append(b, '\n')
			}
			writeFixture(t, root, path, b)
			defer writeFixture(t, root, path, original)
			if err := proveReviewedActivationTransition(root, gate, r); err == nil {
				t.Fatal("unexpected coverage mutation authorized")
			}
			if err := verifyHistoricalActivationContext(root, r.Scope.Locale, old); err == nil {
				t.Fatal("unexpected coverage mutation accepted as historical proof")
			}
		})
	}
	for _, ref := range []Reference{gate, r.Evidence, r.Scope.Closures[0], r.Scope.UnifiedReview, r.Scope.Runtime[0]} {
		t.Run(ref.Path, func(t *testing.T) {
			before, _ := readRegular(root, ref.Path)
			writeFixture(t, root, ref.Path, append(bytes.Clone(before), '\n'))
			defer writeFixture(t, root, ref.Path, before)
			if err := proveReviewedActivationTransition(root, gate, r); err == nil {
				t.Fatal("changed immutable/public context accepted")
			}
			if err := verifyHistoricalActivationContext(root, r.Scope.Locale, old); err == nil {
				t.Fatal("changed immutable/public context accepted by historical proof")
			}
		})
	}
}

func TestIntegratedSurfaceActivationPreflightCASState(t *testing.T) {
	root, _, r, checked := reviewedActivationFixture(t)
	current, _ := readRegular(root, LocalePath(r.Scope.Locale))
	if err := checkActivationPreflightState(&checked, current, false); err != nil {
		t.Fatal("exact checked state lost its CAS binding", err)
	}
	if err := checkActivationPreflightState(&r.Scope.ExistingCoverage, current, false); err == nil {
		t.Fatal("earlier baseline combined with later prior SHA would drop the first completion")
	}
	if err := checkActivationPreflightState(&checked, nil, true); err == nil {
		t.Fatal("complete coverage survived concurrent deletion")
	}
	empty := Locale{Schema: LocaleSchema, Locale: r.Scope.Locale, Packages: []Completion{}}
	if err := checkActivationPreflightState(&empty, nil, true); err != nil {
		t.Fatal("first sparse creation rejected", err)
	}
}

// The transition reader must consume the same effective package registry as
// the full current reader, including adoption, membership and representation.
func TestReviewedActivationGlobalMatchesCurrentAuthority(t *testing.T) {
	root := repositoryRoot(t)
	got, err := reviewedActivationGlobal(root)
	if err != nil {
		t.Fatal(err)
	}
	want, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("activation registry differs from current effective authority")
	}
}

// A historical receipt remains bound to its exact registered package epoch,
// but that epoch must not become eligible for a current activation.
func TestIntegratedSurfaceActivationHistoricalPackageEpoch(t *testing.T) {
	root, gate, r, state := reviewedActivationFixture(t)
	raw, err := readRegular(root, GlobalPath)
	if err != nil {
		t.Fatal(err)
	}
	var g Global
	if err := StrictJSON(raw, &g); err != nil {
		t.Fatal(err)
	}
	for i, p := range g.Packages {
		if p.ID == "learn-docs-v1" {
			g.HistoricalPackages = append(g.HistoricalPackages, p)
			p.SourceIdentity = digest([]byte("synthetic successor source epoch"))
			p.Identity = ""
			p.Identity = identity(p)
			g.Packages[i] = p
		}
	}
	actual, err := Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := proveReviewedActivationState(root, gate, r, &g, state, actual, true); err != nil {
		t.Fatal("exact historical package epoch rejected", err)
	}
	if err := proveReviewedActivationState(root, gate, r, &g, state, actual, false); err == nil {
		t.Fatal("historical package epoch authorized a current activation")
	}
	g.HistoricalPackages = nil
	if err := proveReviewedActivationState(root, gate, r, &g, state, actual, true); err == nil {
		t.Fatal("unregistered historical package epoch accepted")
	}
}

// Historical active coverage is a valid state after source succession. It is
// still ineligible for retained current coverage and needs an explicit current
// prospective closure. Discovery must not replay its historical content first.
func TestRetainedPackageCompletionRequiresCurrentClosure(t *testing.T) {
	root := t.TempDir()
	old := Package{ID: "learn-docs-v1", Routes: []string{"/learn/"}, Surfaces: []string{"learn"}, SourceIdentity: digest([]byte("historical sources"))}
	old.Identity = identity(old)
	now := old
	now.SourceIdentity = digest([]byte("current sources"))
	now.Identity = ""
	now.Identity = identity(now)
	g := &Global{Packages: []Package{now}, HistoricalPackages: []Package{old}}
	refs := []Reference{{"old-closure.json", digest([]byte("closure"))}, {"old-surface.json", digest([]byte("surface"))}}
	completion := Completion{Package: old.ID, State: "complete", PackageIdentity: old.Identity, SourceIdentity: old.SourceIdentity, Routes: old.Routes, Surfaces: old.Surfaces, RouteFamilies: packageRouteFamilies(old), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: digest([]byte("context"))}
	if err := ValidateLocale(g, Locale{Schema: LocaleSchema, Locale: "zh-CN", Packages: []Completion{completion}}); err != nil {
		t.Fatal("valid historical coverage rejected", err)
	}
	v := newClosureValidation(root)
	if err := v.checkPackageCompletion(root, g, "zh-CN", completion); err == nil || !strings.Contains(err.Error(), "package completion is not current: learn-docs-v1; current prospective closure required") || len(v.deps) != 0 {
		t.Fatal("retained historical coverage replayed or admitted", err)
	}
	completion.PackageIdentity, completion.SourceIdentity = now.Identity, now.SourceIdentity
	if err := v.checkPackageCompletion(root, g, "zh-CN", completion); err == nil || strings.Contains(err.Error(), "current prospective closure required") {
		t.Fatal("current claim failed to require its actual closure evidence", err)
	}
}
