package sitecontent

import (
	"bytes"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestStructuredSourceSuccessorDeltaLifecycle(t *testing.T) {
	root, _, original, _ := structuredLifecycleFixture(t, "site-v2-shell")
	gate := seedNativeStructuredReviewFixture(t, root, original)
	// A working target for an incomplete package is pending independent
	// qualification and must not become either carry or output of this delta.
	pendingPath := "locales/zh-CN/structured/_content/learn/books.yaml"
	writeFixture(t, root, pendingPath, []byte("synthetic pending independent target\n"))
	g := mustGlobal(t, root)
	if err := requireFrozenTourRuntime(root, g); err != nil {
		t.Fatal("initial runtime", err)
	}
	const runtime = "_content/tour/static/js/controllers.js"
	js, err := readRegular(root, runtime)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, runtime, append(js, []byte("\n// synthetic independent runtime successor\n")...))
	if err := requireFrozenTourRuntime(root, g); err == nil {
		t.Fatal("runtime drift accepted for delivery")
	}
	name := "data/site-shell/translation.html"
	old, _ := readRegular(root, name)
	at := bytes.LastIndex(old, []byte("</main>"))
	body := append(bytes.Clone(old[:at]), []byte("<section><h2>Synthetic addition</h2><p>Synthetic new source text.</p></section>\n")...)
	body = append(body, old[at:]...)
	writeFixture(t, root, "data/synthetic-expanded-source.html", body)
	proposal := StructuredSourceProposal{Schema: StructuredSourceSuccessorSchema, Package: "site-v2-shell", Previous: Reference{name, digest(old)}, Body: Reference{"data/synthetic-expanded-source.html", digest(body)}, InsertAt: at}
	b, _ := Encode(proposal)
	writeFixture(t, root, "data/source-expansion.json", b)
	ref, _ := ReferenceFile(root, "data/source-expansion.json")
	a, err := BuildStructuredSourceSuccessor(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptStructuredSourceSuccessor(root, ref, a.BaseIdentity); err != nil {
		t.Fatal(err)
	}
	authority, _ := ReferenceFile(root, StructuredSourceSuccessorPath(a))
	delta, err := PlanStructuredSourceSuccessor(root, "zh-CN", authority)
	if err != nil {
		t.Fatal(err)
	}
	if len(delta.Pending) != 2 || len(delta.Carry) != len(a.Old.Units) {
		t.Fatal("wrong pending/carry set")
	}
	if _, err := PlanStructuredAssets(root, "zh-CN"); err == nil {
		t.Fatal("old corpus authorized added source")
	}
	corpus, _ := readRegular(root, i18n.GlossaryCorpusPath)
	if _, err := AdoptCorpusProjection(root, digest(corpus), true); err != nil {
		t.Fatal(err)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal("current source corpus", err)
	}
	if _, err := PlanStructuredAssets(root, "zh-CN"); err == nil {
		t.Fatal("old full Review authorized expanded corpus")
	}
	review, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, review, "synthetic-expanded-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	zip, m, err := ExportStructuredAssets(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CheckStructuredAssetsBundle(root, zip); err != nil {
		t.Fatal("Bundle currentness", err)
	}
	var asset StructuredAsset
	for _, v := range m.Plan.Assets {
		if v.Document != nil && v.Document.Path == name {
			asset = v
		}
	}
	if asset.State != "generation-required" || !reflect.DeepEqual(asset.CarriedSlots, delta.Carry) {
		t.Fatal("exact carry not frozen")
	}
	if !reflect.DeepEqual(m.Plan.Expected, []string{asset.TargetPath}) {
		t.Fatal("unrelated structured output scope", m.Plan.Expected)
	}
	for _, a := range m.Plan.Assets {
		if a.Package == "tour-v1" && a.State != "carry" {
			t.Fatal("unrelated native language asset reopened by runtime", a.ID, a.State)
		}
		if a.TargetPath == pendingPath && a.State != "context-only" {
			t.Fatal("unrelated pending package became eligible", a.State)
		}
	}
	// A campaign is an aggregate inventory of work, not evidence that the
	// complete Tour or unrelated package may already be delivered.
	campaign, err := PlanLocaleLanguage(root, "zh-CN")
	if err != nil {
		t.Fatal("runtime-stale campaign schedule", err)
	}
	wantStates := map[string]string{
		"tour-ui": "carry", "article-metadata": "carry",
		"tour-surface": "review-required", "course-seo": "generation-required",
		name: "generation-required", "_content/learn/books.yaml": "review-required",
	}
	pendingTU := 0
	for _, work := range campaign.Work {
		if want, ok := wantStates[work.ID]; ok {
			if work.State != want {
				t.Fatalf("campaign %s: got %s want %s", work.ID, work.State, want)
			}
			delete(wantStates, work.ID)
		}
		if strings.HasPrefix(work.ID, "tu:") && work.State == "generation-required" {
			pendingTU++
		}
	}
	if len(wantStates) != 0 || pendingTU == 0 {
		t.Fatal("campaign omitted independent pending work", wantStates, pendingTU)
	}
	// The original bound A evidence cannot be silently treated as stale.
	gateBytes, err := readRegularReference(root, gate)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, gate.Path, append(bytes.Clone(gateBytes), ' '))
	if _, err := PlanStructuredAssets(root, "zh-CN"); err == nil {
		t.Fatal("tampered historical Stage A accepted")
	}
	if _, err := PlanLocaleLanguage(root, "zh-CN"); err == nil {
		t.Fatal("campaign accepted tampered historical Stage A")
	}
	writeFixture(t, root, gate.Path, gateBytes)

	carry := map[string]bool{}
	for _, v := range asset.CarriedSlots {
		carry[v.ID] = true
	}
	target := StructuredTarget{Path: asset.TargetPath, Slots: []Target{}}
	for _, u := range asset.Document.Units {
		if !carry[u.ID] {
			target.Slots = append(target.Slots, Target{ID: u.ID, Text: u.Source})
		}
	}
	out := StructuredOutput{Schema: StructuredSchema, BundleSHA: m.Identity, Outputs: []StructuredTarget{target}}
	b, _ = Encode(out)
	_, generationPath, err := ImportStructuredAssets(root, zip, b, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-10-22T00:00:00Z"})
	if err != nil {
		t.Fatal("shared delta restore/import", err)
	}
	generation, err := ReferenceFile(root, generationPath)
	if err != nil {
		t.Fatal(err)
	}
	// A consumed delta remains eligible when a completely different
	// contributor and the locale-wide Review/corpus advance legally.
	appendFixtureSource(t, root, "data/site-shell/home.html", "Synthetic independent subsequent contributor.")
	publishFixtureCorpus(t, root)
	nextReview, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, nextReview, "synthetic-next-corpus-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	if _, files, err := CheckStructuredGeneration(root, generation); err != nil || len(files) != 1 {
		t.Fatal("unchanged generated output lost current eligibility after independent successor", err)
	}
	bad := target
	bad.Slots = append(append([]Target{}, target.Slots...), asset.CarriedSlots[0])
	if _, err := structuredTargetValues(asset, bad, &i18n.Glossary{Mandatory: map[string]string{}}); err == nil {
		t.Fatal("Generation allowed to rewrite carried slot")
	}
	bad = target
	bad.Slots = append([]Target{}, target.Slots...)
	bad.Slots[0].ID = "unknown"
	if _, err := structuredTargetValues(asset, bad, &i18n.Glossary{Mandatory: map[string]string{}}); err == nil {
		t.Fatal("wrong output slot identity accepted")
	}
	actual, _ := readRegular(root, name)
	if !bytes.Equal(actual, old) {
		t.Fatal("historical source changed")
	}
}

// Test-only independent decision for the synthetic initial native outputs.
// No Tour TU, SEO or product acceptance is manufactured by this fixture.
func seedNativeStructuredReviewFixture(t *testing.T, root string, generation Reference) Reference {
	t.Helper()
	r, _, _, err := readStructuredGeneration(root, generation)
	if err != nil {
		t.Fatal(err)
	}
	var uiSHA, articleSHA string
	refs := []Reference{}
	for _, o := range r.Output.Outputs {
		if o.Path == "internal/tour/ui/zh-CN.json" || o.Path == "locales/zh-CN/article-metadata.json" {
			b := []byte(o.Data)
			writeFixture(t, root, o.Path, b)
			refs = append(refs, Reference{o.Path, digest(b)})
			if strings.Contains(o.Path, "/ui/") {
				uiSHA = digest(b)
			} else {
				articleSHA = digest(b)
			}
		}
	}
	c, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	en, err := readRegular(root, i18n.TourUISourcePath)
	if err != nil || uiSHA == "" || articleSHA == "" {
		t.Fatal("fixture native outputs", err)
	}
	gate := i18n.LocaleSurfaceReviewAGate{SchemaVersion: 1, Locale: "zh-CN", ReviewID: "synthetic-native-review", Stage: "locale-level-language-quality-review", Decision: "passed", Reviewer: "synthetic-independent-reviewer", Inputs: i18n.LocaleSurfaceReviewAInputs{UIEnglishSHA256: digest(en), UILocaleSHA256: uiSHA, ArticleMetadataSHA256: articleSHA, CatalogSourceSHA256: identity(c), GlossarySHA256: r.Plan.GlossarySHA}}
	base := "data/locale-surface-reviews/zh-CN/" + gate.ReviewID
	b, _ := Encode(gate)
	md := []byte("# Synthetic native language review evidence\n")
	writeFixture(t, root, base+".a-gate.json", b)
	writeFixture(t, root, base+".md", md)
	gateRef := Reference{base + ".a-gate.json", digest(b)}
	refs = append(refs, gateRef, Reference{base + ".md", digest(md)})
	sort.Slice(refs, func(i, j int) bool { return refs[i].Path < refs[j].Path })
	g := mustGlobal(t, root)
	l, err := readLocaleAuthority(root, g, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	p, err := packageByID(g, "tour-v1")
	if err != nil {
		t.Fatal(err)
	}
	l.Packages = append(l.Packages, Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: p.Routes, RouteFamilies: []string{"/tour/**"}, EvidenceKind: "legacy-tour-closure/v1", Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: digest(md), LegacySurfaceState: "historical-verified"})
	b, _ = Encode(l)
	writeFixture(t, root, LocalePath(l.Locale), b)
	return gateRef
}
