package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const surface008FindingPath = "data/locale-language/zh-CN/surface/20261031-zh-CN-integrated-surface-008.json"
const surface008FindingSHA = "b525bc49d7e50625c245c647c39dd666c2ca3cdd64974190047c28b0c700b18f"

type scopeStructuralDifference struct {
	Field   string `json:"field"`
	Old     any    `json:"old"`
	Current any    `json:"current"`
}

// The positive path uses the actual recorded-finding reader and exporter, not
// an injected scope builder or a test-only narrowing of Plan.Expected.
func TestSurfaceRepresentationSuccessorRevisionAuthority(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, closure, generation, _ := sharedRepresentationFixtureWithHomepage(t, true)
	scope, err := BuildIntegratedSurfaceScope(root, sharedFixtureLocale, []Reference{closure})
	if err != nil {
		t.Fatal(err)
	}
	md := []byte("# Independent structured representation finding\nNatural language action is frozen as a machine atom.\n")
	evidence := "data/failed-shared-finding.md"
	writeFixture(t, root, evidence, md)
	r := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "failed-shared-finding", Reviewer: "synthetic-independent-reviewer", Decision: "failed", Findings: []string{"natural language atom"}, ExactFindings: []SurfaceFinding{{ID: "_content/site.tmpl", Class: "structured-surface-language", Finding: "natural language atom"}}, Evidence: Reference{evidence, digest(md)}}
	b, _ := Encode(r)
	sealed, path, err := RecordIntegratedSurface(root, b)
	if err != nil {
		t.Fatal(err)
	}
	finding, _ := ReferenceFile(root, path)
	frozen, _ := readRegular(root, path)
	raw, _ := readRegular(root, "_content/site.tmpl")
	old, err := ExtractShellLanguageSource("_content/site.tmpl", raw)
	if err != nil {
		t.Fatal(err)
	}
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell", AssetID: "source:_content/site.tmpl", Path: "_content/site.tmpl", SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedRepresentationRule, Slots: []string{"0719e14f5f889a9c0dccb5eb291c9fe1de9604b6f5423b3c1497204c4276a85d"}}
	request := landSharedReattestationFixture(t, root, "data/shared-request.json", q)
	p, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	input := landSharedReattestationFixture(t, root, "data/shared-plan.json", p)
	if _, err := ApplySharedStructuredRepresentation(root, input, p.PriorIdentity, p.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	parser := "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
	code := mustSharedFixtureBytes(t, root, parser)
	writeFixture(t, root, parser, append(bytes.Clone(code), []byte("\n// audited currentness dependency epoch\n")...))
	if _, err := validatedSurfaceFinding(root, sharedFixtureLocale, finding); err == nil {
		t.Fatal("stale dependencies accepted")
	}
	rea, err := PlanSharedRepresentationReattestation(root, p.Receipt)
	if err != nil {
		t.Fatal(err)
	}
	reviewed := landSharedReattestationFixture(t, root, "data/shared-dependency-plan.json", rea)
	if _, err := InspectSharedRepresentationReattestation(root, reviewed); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplySharedRepresentationReattestation(root, reviewed, rea.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	if current, err := BuildIntegratedSurfaceScope(root, sharedFixtureLocale, sealed.Scope.Closures); err == nil || reflect.DeepEqual(&sealed.Scope, current) {
		t.Fatal("representation change silently became a current Surface scope")
	}
	if current, err := validatedSurfaceFinding(root, sharedFixtureLocale, finding); err != nil || !reflect.DeepEqual(current, sealed) {
		t.Fatal("full finding validation", err)
	}
	_, bundle, err := ExportStructuredAssetsRevision(root, sharedFixtureLocale, finding)
	if err != nil {
		t.Fatal("full revision exporter", err)
	}
	want := []string{"locales/" + sharedFixtureLocale + "/structured/_content/site.tmpl"}
	if !reflect.DeepEqual(bundle.Plan.Expected, want) {
		t.Fatal("revision expanded", bundle.Plan.Expected)
	}
	for _, a := range bundle.Plan.Assets {
		if a.ID != q.AssetID {
			continue
		}
		if a.State != "generation-required" || a.Document == nil {
			t.Fatal("old language acceptance carried", a.State)
		}
		for _, u := range a.Document.Units {
			for _, token := range u.Protected {
				if token.Raw == "activate/deactivate" {
					t.Fatal("released natural language still frozen")
				}
			}
		}
	}
	if current := mustSharedFixtureBytes(t, root, path); !bytes.Equal(current, frozen) {
		t.Fatal("historical judgment changed")
	}
	if _, _, _, err := historicalStructuredGeneration(root, generation); err != nil {
		t.Fatal("history changed", err)
	}
	t.Log("HISTORICAL_SCOPE_EQUAL_CURRENT=no SUCCESSOR_AUTHORIZATION=PASS FULL_VALIDATED_SURFACE_FINDING=PASS REVISION_EXPECTED_COUNT=1")

	// Forged but internally sealed receipts must still fail at the exact owner,
	// predecessor/scope proof. No mock currentness builder is involved.
	for _, name := range []string{"package", "path", "target", "closure", "glossary", "review", "unrelated", "class", "id", "tu", "tu-artifacts", "duplicate"} {
		t.Run(name, func(t *testing.T) {
			var bad IntegratedSurfaceReceipt
			_ = StrictJSON(frozen, &bad)
			mutate := func(fn func(*SurfaceAsset)) {
				for i := range bad.Scope.Carried {
					if bad.Scope.Carried[i].ID == q.Path {
						fn(&bad.Scope.Carried[i])
					}
				}
				for i := range bad.Scope.Reviewed {
					if bad.Scope.Reviewed[i].ID == q.Path {
						fn(&bad.Scope.Reviewed[i])
					}
				}
			}
			switch name {
			case "package":
				mutate(func(a *SurfaceAsset) { a.Package = "other-package" })
			case "path":
				mutate(func(a *SurfaceAsset) { a.ID = "_content/menus.yaml" })
			case "target":
				mutate(func(a *SurfaceAsset) { a.TargetSHA = strings.Repeat("a", 64) })
			case "closure":
				bad.Scope.Closures[0].SHA256 = strings.Repeat("a", 64)
			case "glossary":
				bad.Scope.GlossarySHA = strings.Repeat("a", 64)
			case "review":
				bad.Scope.UnifiedReview.SHA256 = strings.Repeat("a", 64)
			case "unrelated":
				bad.Scope.Routes = append(bad.Scope.Routes, "/unrelated/")
			case "class":
				bad.ExactFindings[0].Class = "surface-integration"
			case "id":
				bad.ExactFindings[0].ID = "_content/unknown.yaml"
			case "tu":
				mutate(func(a *SurfaceAsset) { a.UnitID = "injected-tu" })
			case "tu-artifacts":
				mutate(func(a *SurfaceAsset) { a.CandidateArtifacts = []i18n.SurfaceCandidateArtifact{{}} })
			case "duplicate":
				bad.Scope.Reviewed = append(bad.Scope.Reviewed, ownersForTest(t, root, sealed)[q.Path])
			}
			bad.Scope.Identity = ""
			bad.Scope.Identity = identity(bad.Scope)
			bad.Identity = ""
			bad.Identity = identity(bad)
			ref := landSharedReattestationFixture(t, root, path, bad)
			defer writeFixture(t, root, path, frozen)
			if _, err := validatedSurfaceFinding(root, sharedFixtureLocale, ref); err == nil {
				t.Fatal("unrelated/forged authority accepted")
			}
		})
	}
	for _, name := range []string{"no-successor", "wrong-successor", "raw", "target-bytes", "missing-reattestation", "stale-reattestation", "released"} {
		t.Run(name, func(t *testing.T) {
			file := p.CurrentPath
			value := []byte("{}\n")
			switch name {
			case "raw":
				file = q.Path
				value = append(bytes.Clone(raw), []byte("changed")...)
			case "target-bytes":
				file = want[0]
				value = []byte("unauthorized target")
			case "missing-reattestation":
				file = rea.CurrentPath
			case "stale-reattestation":
				file = parser
				value = append(mustSharedFixtureBytes(t, root, parser), []byte("\n// drift\n")...)
			case "released":
				file = p.Receipt.Path
				var bad SharedRepresentationSuccessor
				_ = readReference(root, p.Receipt, &bad)
				bad.Released[0].Token.Raw = "forged"
				value, _ = Encode(bad)
			case "wrong-successor":
				value, _ = Encode(Reference{Path: "data/site-shell/representation-successors/current.json", SHA256: strings.Repeat("a", 64)})
			}
			before, readErr := readRegular(root, file)
			if readErr != nil && !os.IsNotExist(readErr) {
				t.Fatal(readErr)
			}
			if os.IsNotExist(readErr) {
				defer os.Remove(pathJoin(root, file))
			} else {
				defer writeFixture(t, root, file, before)
			}
			candidate := finding
			if name == "no-successor" {
				// An unchanged pre-adoption scope is still a valid ordinary
				// finding. It must not rescue a genuinely stale scope without
				// the formal lineage required by this extension.
				bad := *sealed
				bad.Scope.Routes = append(append([]string{}, sealed.Scope.Routes...), "/unrelated/")
				bad.Scope.Identity = ""
				bad.Scope.Identity = identity(bad.Scope)
				bad.Identity = ""
				bad.Identity = identity(bad)
				candidate = landSharedReattestationFixture(t, root, path, bad)
				defer writeFixture(t, root, path, frozen)
			}
			if name == "no-successor" || name == "missing-reattestation" {
				if err := os.Remove(pathJoin(root, file)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFixture(t, root, file, value)
			}
			if _, err := validatedSurfaceFinding(root, sharedFixtureLocale, candidate); err == nil {
				t.Fatal("invalid authority accepted")
			}
		})
	}
}

func ownersForTest(t *testing.T, root string, r *IntegratedSurfaceReceipt) map[string]SurfaceAsset {
	t.Helper()
	a, err := reviewedFindingAssets(root, r)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func exactScopeDifferences(old, current any, path string) []scopeStructuralDifference {
	if reflect.DeepEqual(old, current) {
		return nil
	}
	if a, ok := old.(map[string]any); ok {
		if b, ok := current.(map[string]any); ok {
			keys := map[string]bool{}
			for k := range a {
				keys[k] = true
			}
			for k := range b {
				keys[k] = true
			}
			ordered := []string{}
			for k := range keys {
				ordered = append(ordered, k)
			}
			sort.Strings(ordered)
			out := []scopeStructuralDifference{}
			for _, k := range ordered {
				out = append(out, exactScopeDifferences(a[k], b[k], path+"."+k)...)
			}
			return out
		}
	}
	if a, ok := old.([]any); ok {
		if b, ok := current.([]any); ok && len(a) == len(b) {
			out := []scopeStructuralDifference{}
			for i := range a {
				out = append(out, exactScopeDifferences(a[i], b[i], fmt.Sprintf("%s[%d]", path, i))...)
			}
			return out
		}
	}
	return []scopeStructuralDifference{{path, old, current}}
}

// Surface 008 was consumed. Its sealed owner and accepted target still
// resolve from its own closure, while later work prevents an ordinary replay.
func TestSurface008HistoricalOwner(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	ref := Reference{surface008FindingPath, surface008FindingSHA}
	var receipt IntegratedSurfaceReceipt
	if err := readReference(root, ref, &receipt); err != nil {
		t.Fatal(err)
	}
	if current, err := BuildIntegratedSurfaceScope(root, receipt.Scope.Locale, receipt.Scope.Closures); err == nil && reflect.DeepEqual(current, &receipt.Scope) {
		t.Fatal("historical scope became current")
	}
	if _, err := validatedSurfaceFinding(root, receipt.Scope.Locale, ref); err == nil {
		t.Fatal("consumed finding authorized another revision")
	}
	var representation SharedRepresentationSuccessor
	if err := readReference(root, Reference{installedShared008Receipt, installedShared008ReceiptSHA}, &representation); err != nil {
		t.Fatal(err)
	}
	owner := ownersForTest(t, root, &receipt)[representation.Request.Path]
	for _, closure := range receipt.Scope.Closures {
		var c PackageClosure
		if err := readReference(root, closure, &c); err != nil {
			t.Fatal(err)
		}
		if c.Package != owner.Package {
			continue
		}
		gen, err := compositionStructuredOwner(root, closure, receipt.Scope.Locale, owner, map[Reference]bool{})
		if err != nil || gen != representation.Request.Generation {
			t.Fatal("incorrect historical target owner", err)
		}
		_, files, _, err := historicalStructuredGeneration(root, gen)
		if err != nil || owner.TargetSHA != digest(files["locales/"+receipt.Scope.Locale+"/structured/"+owner.ID]) {
			t.Fatal("incorrect historical target bytes", err)
		}
		return
	}
	t.Fatal("missing historical package")
}

// A published dependency authority is not silently widened by this fix. This
// readonly probe is intentionally separate from all isolated publications.
func TestSurface008RevisionInstalledDependencyGate(t *testing.T) {
	root := repositoryRoot(t)
	ref := Reference{"data/site-shell/shared-representation-reattestations/receipts/4a85573f41957442729cdbc6e645db4c0814690180d6f82e59d0197dd8509b09.json", "ac536845cbfa75ba52718d431e6d832312fe9f862ba2b7cd0d2990524de1d9ed"}
	var sealed SharedRepresentationReattestation
	if err := readReference(root, ref, &sealed); err != nil {
		t.Fatal(err)
	}
	frozen, err := readSharedReattestationLineage(root, ref, &sealed, successorValidation(root, nil), map[Reference]bool{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	current := *frozen
	current.ValidationInputs = append([]ShellRepresentationInput(nil), frozen.ValidationInputs...)
	changed := false
	for i := range current.ValidationInputs {
		input := &current.ValidationInputs[i]
		if input.Reference.Path == "internal/sitecontent/structured.go" {
			input.Reference.SHA256 = digest([]byte("different exporter bytes"))
			changed = true
		}
	}
	if !changed || !sameSharedReattestationEligibility(current, *frozen) || sameSharedReattestationCurrentness(current, *frozen) {
		t.Fatal("sealed exporter provenance and exact plan freshness must be distinct")
	}
}
