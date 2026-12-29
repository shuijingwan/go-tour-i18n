package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func integratedReviewerFixture(t *testing.T) (string, IntegratedSurfaceReviewerOptions) {
	t.Helper()
	// The performance fixture is shell-only. This Bundle test needs a real
	// current A-only Page checkpoint plus a structured baseline/delta. English
	// source-identical comments use their legitimate English locale authority.
	const locale = "en-GB"
	root, _, initial, page := structuredLifecycleFixture(t, "learn-docs-v1", locale)
	// Match the Learn structured baseline/delta world that this Bundle test
	// exercises; the shell-only performance fixture has a different delta.
	const term = "The Go Programming Language"
	structuredGlossarySuccessorWithLabel(t, root, term, "Synthetic replacement label", "structured-current-review", locale)
	bundle, manifest, err := ExportStructuredAssets(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	var old StructuredGeneration
	if err := readReference(root, initial, &old); err != nil {
		t.Fatal(err)
	}
	output := StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: []StructuredTarget{}}
	for _, wanted := range manifest.Plan.Expected {
		for _, target := range old.Output.Outputs {
			if target.Path == wanted {
				target.Slots = append([]Target(nil), target.Slots...)
				for i := range target.Slots {
					target.Slots[i].Text = strings.ReplaceAll(target.Slots[i].Text, term, "Synthetic replacement label")
				}
				output.Outputs = append(output.Outputs, target)
			}
		}
	}
	raw, _ := Encode(output)
	_, deltaPath, err := ImportStructuredAssets(root, bundle, raw, old.Provenance)
	if err != nil {
		t.Fatal(err)
	}
	delta, err := ReferenceFile(root, deltaPath)
	if err != nil {
		t.Fatal(err)
	}
	generations := []Reference{initial, delta}
	for _, name := range append(append([]string{}, integratedSurfaceComposition...), integratedSurfaceReviewerAuthorities...) {
		b, err := readRegular(repositoryRoot(t), name)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, b)
	}
	// Only Learn/Docs consumes this delta. The shell uses its complete original
	// Generation, independently current under the unchanged shell glossary.
	_, name, err := FinalizePackageClosure(root, locale, "learn-docs-v1", page, generations)
	if err != nil {
		t.Fatal(err)
	}
	learn, err := ReferenceFile(root, name)
	if err != nil {
		t.Fatal(err)
	}
	_, shellPath, err := FinalizePackageClosure(root, locale, "site-v2-shell", nil, []Reference{initial})
	if err != nil {
		t.Fatal(err)
	}
	shell, err := ReferenceFile(root, shellPath)
	if err != nil {
		t.Fatal(err)
	}
	return root, IntegratedSurfaceReviewerOptions{Locale: locale, Closures: []Reference{learn, shell}}
}

func TestIntegratedSurfaceReviewerResultWireContract(t *testing.T) {
	const authorityPath = "docs/INTEGRATED_SURFACE_REVIEW.md"
	found := false
	for _, path := range integratedSurfaceReviewerAuthorities {
		if path == authorityPath {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Reviewer result authority is absent from the exporter authority list")
	}
	authority := mustSharedFixtureBytes(t, repositoryRoot(t), authorityPath)
	_, section, ok := strings.Cut(string(authority), "## Reviewer result JSON wire contract\n")
	if !ok {
		t.Fatal("Reviewer authority has no non-empty result wire contract")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	if strings.ContainsRune(section, '\uFFFD') {
		t.Fatal("Reviewer result contract contains replacement characters")
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(IntegratedSurfaceReceipt{}), reflect.TypeOf(i18n.SurfaceLanguageFinding{}), reflect.TypeOf(i18n.SurfaceCandidateArtifact{}), reflect.TypeOf(Reference{})} {
		for i := 0; i < typ.NumField(); i++ {
			field, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if field != "" && field != "-" && !strings.Contains(section, "`"+field+"`") {
				t.Fatalf("Reviewer result contract omits %s JSON field %q", typ.Name(), field)
			}
		}
	}
	for _, rule := range []string{
		"`[]string`",
		"`translation-unit-language`", "`structured-surface-language`", "`surface-integration`",
		"`candidate_artifacts`", "原样复制完整 artifact", "不要重建嵌套 `unit`",
		"`identity_sha256` 必须为 `\"\"`",
		"`decision=passed` 要求 `findings=[]` 且 `exact_findings=[]`",
		"`decision=failed` 要求 `findings` 非空",
		"不要求两个数组长度相同", "不要求 `findings[i] == exact_findings[i].finding`",
	} {
		if !strings.Contains(section, rule) {
			t.Fatal("Reviewer result contract omits existing wire semantics", rule)
		}
	}
}

func TestIntegratedSurfaceEvidenceReceiptNamespace(t *testing.T) {
	for _, name := range []string{"data/locale-language/zh-CN/surface-evidence/fixture.md", "fixtures/review.md"} {
		if err := ValidateIntegratedSurfaceEvidencePath(name); err != nil {
			t.Fatal(name, err)
		}
	}
	for _, name := range []string{"data/locale-language/zh-CN/surface/fixture.md", "data/locale-language/en-GB/surface/fixture.md", "../fixture.md"} {
		r := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, ReviewID: "fixture", Reviewer: "independent-fixture", Scope: IntegratedSurfaceScope{Locale: "zh-CN"}, Evidence: Reference{Path: name}}
		b, err := Encode(r)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err = RecordIntegratedSurface(t.TempDir(), b); err == nil || ValidateIntegratedSurfaceEvidencePath(name) == nil || (strings.Contains(name, "/surface/") && !strings.Contains(err.Error(), "outside Surface receipt directories")) {
			t.Fatal("unsafe receipt directory evidence admitted", name, err)
		}
	}
}

func TestIntegratedSurfaceReviewerBundle(t *testing.T) {
	root, o := integratedReviewerFixture(t)
	b, m, err := ExportIntegratedSurfaceReviewerBundle(root, o)
	if err != nil {
		t.Fatal(err)
	}
	parsed, files, err := readIntegratedSurfaceReviewerBundle(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m, parsed) || len(m.Closures) != 2 || m.ReviewRequiredCount != 52 || m.CarriedCount != 6 || len(m.Fresh) != 52 || len(m.Carried) != 6 {
		t.Fatalf("wrong exact fresh/carried scope: fresh=%d carried=%d payloads=%d/%d", m.ReviewRequiredCount, m.CarriedCount, len(m.Fresh), len(m.Carried))
	}
	if _, ok := files[i18n.LanguageAttentionPath]; !ok {
		t.Fatal("Surface Reviewer missing complete language attention")
	}
	// The prospective Page set supplies combination context. Only the
	// unchanged structured owners carry from the installed baseline.
	fresh := map[string]IntegratedSurfaceReviewerPayload{}
	for _, row := range m.Fresh {
		if _, ok := fresh[row.Asset.ID]; ok {
			t.Fatal("duplicate fresh asset", row.Asset.ID)
		}
		fresh[row.Asset.ID] = row
	}
	for _, id := range []string{"_content/learn/books.yaml", "data/site-shell/home.html", "data/site-shell/translation.html"} {
		if len(fresh[id].Generations) == 0 {
			t.Fatal("missing fresh structured owner", id)
		}
	}
	for _, row := range m.Carried {
		if len(row.Asset.CandidateArtifacts) != 0 || len(row.Generations) == 0 || row.Asset.Package != "learn-docs-v1" {
			t.Fatal("unexpected carry", row.Asset.ID)
		}
	}
	other, _, err := ExportIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Scope: files[m.Scope.BundlePath]})
	if err != nil || !bytes.Equal(b, other) {
		t.Fatal("nondeterministic canonical ZIP", err)
	}
	if _, err := CheckIntegratedSurfaceReviewerBundle(root, b); err != nil {
		t.Fatal("current-check", err)
	}
	pagePayloads, structured := 0, 0
	for _, p := range append(append([]IntegratedSurfaceReviewerPayload{}, m.Fresh...), m.Carried...) {
		if len(files[p.Source.BundlePath]) == 0 || digest(files[p.Source.BundlePath]) != p.Source.SHA256 || digest(files[p.Target.BundlePath]) != p.Asset.TargetSHA || p.Representation == nil {
			t.Fatal("missing complete source/target/representation")
		}
		if len(p.Asset.CandidateArtifacts) > 0 {
			pagePayloads++
			if len(p.Provenance) < 3 {
				t.Fatal("missing Page Snapshot/candidate provenance")
			}
		}
		if len(p.Generations) > 0 {
			structured++
		}
		if p.Role == "fresh_review_required" && p.Asset.State == "carry" {
			t.Fatal("carried promoted to fresh")
		}
	}
	if pagePayloads != 49 || structured != 9 {
		t.Fatal("incomplete Page/structured payload", pagePayloads, structured)
	}
	for _, name := range []string{
		"evidence/" + m.Glossary.Path, "evidence/" + m.UnifiedReview.Path,
		"integration/existing-coverage.json", "integration/canonical-routes.json", "evidence/production/identity.json",
		"integration/internal/site/runtime.go", "integration/internal/site/shell_render.go",
		"integration/internal/i18n/projection.go", "evidence/internal/tourpolicy/policy.go", "integration/internal/tour/tour.go",
		"authority/docs/INTEGRATED_SURFACE_REVIEW.md",
	} {
		if len(files[name]) == 0 {
			t.Fatal("missing integration material", name)
		}
	}
	var scope IntegratedSurfaceScope
	if err := StrictJSON(files[m.Scope.BundlePath], &scope); err != nil {
		t.Fatal(err)
	}
	canonical, _ := Encode(scope)
	if digest(canonical) != m.Scope.SHA256 {
		t.Fatal("scope SHA mismatch")
	}
	// Transport corruption fails before any expensive current graph traversal.
	for _, kind := range []string{"missing", "extra", "tampered-payload", "manifest", "scope"} {
		t.Run(kind, func(t *testing.T) {
			entries := []i18n.TransportBundleEntry{}
			manifest := bytes.Clone(files["manifest.json"])
			for name, data := range files {
				if name == "manifest.json" {
					continue
				}
				if kind == "missing" && name == m.Fresh[0].Target.BundlePath {
					continue
				}
				if kind == "tampered-payload" && name == m.Fresh[0].Target.BundlePath {
					data = append(bytes.Clone(data), 'x')
				}
				if kind == "scope" && name == m.Scope.BundlePath {
					data = append(bytes.Clone(data), 'x')
				}
				entries = append(entries, i18n.TransportBundleEntry{Path: name, Data: data})
			}
			if kind == "extra" {
				entries = append(entries, i18n.TransportBundleEntry{Path: "unexpected.txt", Data: []byte("unexpected\n")})
			}
			if kind == "manifest" {
				manifest = bytes.Replace(manifest, []byte(m.Identity), []byte(strings.Repeat("0", 64)), 1)
			}
			bad, err := i18n.WriteDeterministicTransportBundle(manifest, entries)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CheckIntegratedSurfaceReviewerBundle(root, bad); err == nil {
				t.Fatal("corrupt transport accepted")
			}
		})
	}
	// Every row remains bound to current formal repository evidence. This
	// legacy synthetic fixture's source authority is SnapshotPath, not the
	// incidental root copies used by some shared Page adapters.
	var candidate string
	for _, row := range m.Fresh {
		if len(row.Asset.CandidateArtifacts) != 0 {
			candidate = row.Asset.CandidateArtifacts[0].Unit.CandidatePath
			break
		}
	}
	for kind, name := range map[string]string{"closure": m.Closures[0].Path, "glossary": m.Glossary.Path, "review": m.UnifiedReview.Path, "candidate": candidate, "structured-target": fresh["_content/learn/books.yaml"].Generations[0].Path, "runtime": "internal/tour/project.go", "projection": "internal/i18n/projection.go", "public": "production/identity.json", "source": SnapshotPath, "semantic-authority": "docs/INTEGRATED_SURFACE_REVIEW.md"} {
		t.Run(kind+"-drift", func(t *testing.T) {
			before, err := readRegular(root, name)
			if err != nil {
				t.Fatal(err)
			}
			defer writeFixture(t, root, name, before)
			writeFixture(t, root, name, append(bytes.Clone(before), []byte("tamper\n")...))
			if _, err := CheckIntegratedSurfaceReviewerBundle(root, b); err == nil {
				t.Fatal("stale formal input accepted")
			}
		})
	}
	for _, locale := range []string{"fr-FR", "ja-JP"} {
		t.Run(locale+"-scope-input", func(t *testing.T) {
			s := scope
			s.Locale = locale
			s.Identity = ""
			s.Identity = identity(s)
			raw, _ := Encode(s)
			got, _, _, err := integratedSurfaceBundleInputs(IntegratedSurfaceReviewerOptions{Scope: raw})
			if err != nil || got != locale {
				t.Fatal("locale-specific input handling", err)
			}
			if _, _, _, err := integratedSurfaceBundleInputs(IntegratedSurfaceReviewerOptions{Locale: "zh-CN", Scope: raw}); err == nil {
				t.Fatal("mismatched locale accepted")
			}
		})
	}
	bad := scope
	bad.Routes = append(append([]string{}, scope.Routes...), "/forged/")
	bad.Identity = ""
	bad.Identity = identity(bad)
	raw, _ := Encode(bad)
	if _, _, err := ExportIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Scope: raw}); err == nil {
		t.Fatal("self-consistent but stale scope accepted")
	}
	// Execution instructions are not a new semantic dependency for this transport.
	before, _ := readRegular(root, "docs/CHATGPT_LANGUAGE_GENERATION.md")
	writeFixture(t, root, "docs/CHATGPT_LANGUAGE_GENERATION.md", append(bytes.Clone(before), []byte("\nSynthetic execution-only handoff clarification.\n")...))
	if _, err := CheckIntegratedSurfaceReviewerBundle(root, b); err != nil {
		t.Fatal("execution-only docs staled language review transport", err)
	}
}

func TestFullIntegratedSurfaceRereview(t *testing.T) {
	const locale = "en-GB"
	root, closure, _, _ := structuredLifecycleFixture(t, "site-v2-shell", locale)
	for _, name := range append(append([]string{}, integratedSurfaceComposition...), integratedSurfaceReviewerAuthorities...) {
		b, err := readRegular(repositoryRoot(t), name)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, b)
	}
	var body PackageClosure
	if err := readReference(root, closure, &body); err != nil {
		t.Fatal(err)
	}
	ordinary, err := BuildIntegratedSurfaceScope(root, locale, nil)
	if err != nil || len(ordinary.Reviewed) != 0 || len(ordinary.Carried) != 1 {
		t.Fatal("ordinary retained package scope", err)
	}
	if _, err := BuildFullIntegratedSurfaceScope(root, locale, nil, ""); err == nil {
		t.Fatal("full Surface omitted an active registered package")
	}
	// The ordinary successor closure reuses every current localized byte.
	// Its new identity retains the exact activation predecessor proof.
	newBody, newPath, err := FinalizePackageClosure(root, locale, "site-v2-shell", nil, nil)
	if err != nil || newBody.StructuredBaseline == nil || *newBody.StructuredBaseline != closure || !reflect.DeepEqual(body.Files, newBody.Files) {
		t.Fatal("unchanged machine closure successor", err)
	}
	closure, err = ReferenceFile(root, newPath)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := BuildFullIntegratedSurfaceScope(root, locale, []Reference{closure}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !scope.FullRereview || !reflect.DeepEqual(scope.Closures, []Reference{closure}) || len(scope.Reviewed) != len(body.Files) || len(scope.Carried) != 0 {
		t.Fatalf("full scope fresh=%d carried=%d", len(scope.Reviewed), len(scope.Carried))
	}
	raw, _ := Encode(scope)
	bundle, m, err := ExportIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Scope: raw})
	if err != nil || len(m.Fresh) != len(body.Files) || len(m.Carried) != 0 {
		t.Fatal("full payload", err)
	}
	if _, err := CheckIntegratedSurfaceReviewerBundle(root, bundle); err != nil {
		t.Fatal(err)
	}
	direct, directManifest, err := ExportCurrentIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Locale: locale, Closures: []Reference{closure}, FullRereview: true})
	if err != nil || !bytes.Equal(direct, bundle) || directManifest.ScopeIdentity != m.ScopeIdentity {
		t.Fatal("explicit full selection must produce the exact existing scope transport", err)
	}
	if _, _, err := ExportIntegratedSurfaceReviewerBundle(root, IntegratedSurfaceReviewerOptions{Scope: raw, FullRereview: true}); err == nil {
		t.Fatal("ambiguous full selection accepted")
	}
	// Previously carried structured text obtains the ordinary exact
	// revision authority from this independent failed review.
	var asset SurfaceAsset
	for _, p := range m.Fresh {
		if p.Asset.Package == "site-v2-shell" && p.Asset.ID == "data/site-shell/translation.html" && len(p.Asset.CandidateArtifacts) == 0 {
			asset = p.Asset
			break
		}
	}
	if asset.ID == "" {
		t.Fatal("missing formerly carried structured owner")
	}
	owner, err := compositionStructuredOwner(root, closure, locale, asset, map[Reference]bool{})
	if err != nil || owner.Path == "" {
		t.Fatal("fresh structured review lost its inherited exact Generation owner", owner, err)
	}
	carried := asset
	carried.State = "carry"
	if owner, err := compositionStructuredOwner(root, closure, locale, carried, map[Reference]bool{}); err != nil || owner.Path != "" {
		t.Fatal("ordinary carried context gained unauthorized structured owner", owner, err)
	}
	evidencePath := "engineering-full-surface.md"
	writeFixture(t, root, evidencePath, []byte("Engineering fixture only.\n"))
	evidence, err := ReferenceFile(root, evidencePath)
	if err != nil {
		t.Fatal(err)
	}
	r := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "engineering-full-surface", Reviewer: "engineering-independent-fixture", Decision: "failed", Findings: []string{"Engineering fixture finding"}, ExactFindings: []SurfaceFinding{{ID: asset.ID, Class: "structured-surface-language", Finding: "Engineering fixture finding"}}, Evidence: evidence}
	bad := r
	bad.ExactFindings = []SurfaceFinding{{ID: asset.ID, Class: i18n.SurfaceTranslationUnitLanguage, Finding: "wrong owner"}}
	input, _ := Encode(bad)
	if _, _, err := RecordIntegratedSurface(root, input); err == nil {
		t.Fatal("wrong owner accepted")
	}
	input, _ = Encode(r)
	_, path, err := RecordIntegratedSurface(root, input)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := ReferenceFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	_, revision, err := ExportStructuredAssetsRevision(root, locale, ref)
	if err != nil || len(revision.Plan.Expected) != 1 {
		t.Fatal("exact formerly carried structured revision", err)
	}
	// An independently completed full fixture receipt is consumed through
	// the ordinary integrated Surface gate, with no coverage mutation.
	r.ReviewID = "engineering-full-surface-pass"
	r.Decision = "passed"
	r.Findings, r.ExactFindings = []string{}, []SurfaceFinding{}
	md := []byte("Independent engineering evidence for the completed review.\n")
	r.Evidence = Reference{"data/locale-language/" + locale + "/surface-evidence/" + r.ReviewID + ".md", digest(md)}
	saves := 0
	save := func(ref Reference) error {
		saves++
		if ref != r.Evidence {
			t.Fatal("wrong evidence selected")
		}
		return SaveArtifact(root, ref.Path, md)
	}
	input, _ = Encode(r)
	_, path, err = RecordIntegratedSurfaceWithReviewerBundle(root, input, bundle, save)
	if err != nil {
		t.Fatal(err)
	}
	gate, err := RequireIntegratedSurface(root, locale, closure)
	if err != nil || gate.Path != path || saves != 1 || !bytes.Equal(mustReadFixture(t, root, r.Evidence.Path), md) {
		t.Fatal("full rereview gate not consumed", gate, err)
	}
	// The physical path is unique per review ID. Activation also needs a
	// unique successful receipt per exact closure, including in full mode.
	r.ReviewID = "engineering-duplicate-full-pass"
	input, _ = Encode(r)
	if _, _, err := RecordIntegratedSurfaceWithReviewerBundle(root, input, bundle, save); err == nil || saves != 1 || !strings.Contains(err.Error(), "already has an Integrated Surface PASS") {
		t.Error("second independent PASS would make activation ambiguous", err)
	}
	if _, err := readRegular(root, "data/locale-language/"+locale+"/surface/"+r.ReviewID+".json"); !os.IsNotExist(err) {
		t.Error("duplicate PASS was published", err)
	}
	if got, err := RequireIntegratedSurface(root, locale, closure); err != nil || got != gate {
		t.Error("the accepted closure lost its unique gate", got, err)
	}
}

// Audit the actual exported transport without regenerating it or doing another
// expensive current-check; the CLI owns that independent read-only check.
func TestIntegratedSurfaceReviewerRealBundle(t *testing.T) {
	name := os.Getenv("GO_TOUR_INTEGRATED_SURFACE_BUNDLE")
	if name == "" {
		t.Skip("explicit read-only exported Integrated Surface ZIP")
	}
	b, err := readRegular(repositoryRoot(t), name)
	if err != nil {
		t.Fatal(err)
	}
	m, files, err := readIntegratedSurfaceReviewerBundle(b)
	if err != nil {
		t.Fatal(err)
	}
	if m.ScopeIdentity != "faa455c829fd1ae7bb3454bd0df60a65ee099262fc056c779444c5f81028f1b3" || m.Scope.SHA256 != "bd033c9743c0e3193ddc2be7d7874951d1d5c28897c6596abab32fa8d5dea974" || m.ReviewRequiredCount != 14 || m.CarriedCount != 518 {
		t.Fatal("real scope/count/identity drift")
	}
	homepage, structured, page := false, 0, 0
	for _, p := range m.Fresh {
		if p.Asset.ID == "_content/index.md" {
			homepage = p.Asset.State == "context-review-required" && len(p.Asset.CandidateArtifacts) == 1 && bytes.Contains(files[p.Source.BundlePath], []byte("package main")) && bytes.Contains(files[p.Target.BundlePath], []byte("package main"))
		}
		if len(p.Generations) > 0 {
			structured++
		}
		if len(p.Asset.CandidateArtifacts) > 0 {
			page++
		}
	}
	if !homepage || structured != 9 || page != 5 {
		t.Fatal("Homepage/shared structured/Page payload missing", homepage, structured, page)
	}
	if len(files["integration/context-only-tour.json"]) == 0 {
		t.Fatal("missing carried Tour integration context")
	}
	var effective Global
	if err := StrictJSON(files["integration/effective-content-scope.json"], &effective); err != nil {
		t.Fatal(err)
	}
	if effective.ShellAdoption == nil || len(files["integration/"+ShellAdoptionCurrent]) == 0 || len(files["evidence/"+effective.ShellAdoption.Path]) == 0 {
		t.Fatal("missing effective source-adoption composition context")
	}
	t.Logf("fresh=%d carried=%d bytes=%d sha=%s", m.ReviewRequiredCount, m.CarriedCount, len(b), digest(b))
}

// Hold the reviewed scope constant to isolate the incoming judgment from the
// already tested current-scope rebuild. Never publish a bad result or a draft.
func TestIntegratedSurfaceSubmissionContract(t *testing.T) {
	const locale = "en-GB"
	const owner = "data/site-shell/translation.html"
	scope := IntegratedSurfaceScope{Schema: IntegratedSurfaceSchema, Locale: locale, Reviewed: []SurfaceAsset{{ID: owner, Package: "site-v2-shell"}}}
	scope.Identity = identity(scope)
	build := func(string, string, []Reference) (*IntegratedSurfaceScope, error) { s := scope; return &s, nil }
	for _, name := range []string{"valid-pass", "valid-summary", "valid-finding", "valid-empty-artifacts", "null-artifacts", "unknown-class", "blank-exact", "blank-summary", "missing-identity", "null-findings", "null-exact", "blank-markdown", "invalid-markdown", "blank-id"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			md := []byte("Independent fixture judgment.\n")
			r := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, Scope: scope, ReviewID: "test", Reviewer: "independent", Decision: "passed", Findings: []string{}, ExactFindings: []SurfaceFinding{}}
			switch name {
			case "valid-finding", "valid-empty-artifacts", "null-artifacts", "unknown-class", "blank-exact":
				r.Decision, r.Findings = "failed", []string{"Shared asset"}
				finding := SurfaceFinding{ID: owner, Class: "structured-surface-language", Finding: "One defect"}
				if name == "unknown-class" {
					finding.Class = "typo"
				} else if name == "blank-exact" {
					finding.Finding = "\u3000\t"
				}
				r.ExactFindings = []SurfaceFinding{finding}
			case "valid-summary":
				r.Decision, r.Findings = "failed", []string{"Summary without an exact reopening"}
			case "blank-summary":
				r.Decision, r.Findings = "failed", []string{"   "}
			case "null-findings":
				r.Findings = nil
			case "null-exact":
				r.ExactFindings = nil
			case "blank-markdown":
				md = []byte("\u3000\n")
			case "invalid-markdown":
				md = []byte("Independent fixture judgment. \n")
			case "blank-id":
				r.ReviewID = " "
			}
			r.Evidence = Reference{Path: "fixture.md", SHA256: digest(md)}
			writeFixture(t, root, r.Evidence.Path, md)
			raw, err := Encode(r)
			if err != nil {
				t.Fatal(err)
			}
			if name == "valid-empty-artifacts" || name == "null-artifacts" {
				// Encoder omits empty slices. Exercise explicit wire values too.
				value := []byte(`"artifacts":[],"class":`)
				if name == "null-artifacts" {
					value = []byte(`"artifacts":null,"class":`)
				}
				raw = bytes.Replace(raw, []byte(`"class":`), value, 1)
				if !bytes.Contains(raw, value) {
					t.Fatal("missing class in test wire payload")
				}
			}
			if name == "missing-identity" {
				var obj map[string]json.RawMessage
				if err := json.Unmarshal(raw, &obj); err != nil {
					t.Fatal(err)
				}
				delete(obj, "identity_sha256")
				raw, err = json.Marshal(obj)
				if err != nil {
					t.Fatal(err)
				}
			}
			_, path, err := recordIntegratedSurface(root, raw, nil, build)
			if strings.HasPrefix(name, "valid-") {
				if err != nil || path == "" {
					t.Fatal("valid judgment rejected", err)
				}
				return
			}
			if err == nil || path != "" {
				t.Error("invalid result admitted", path, err)
			}
			if _, err := os.Lstat(pathJoin(root, "data/locale-language/"+locale+"/surface/"+r.ReviewID+".json")); !os.IsNotExist(err) {
				t.Error("invalid judgment left a receipt", err)
			}
			if name == "unknown-class" || name == "blank-exact" {
				if _, err := reviewedFindingAssets(root, &r); err == nil {
					t.Error("invalid finding accepted by owner resolution")
				}
			}
		})
	}
}
