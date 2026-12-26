package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/assets"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/releasecontract"
	"github.com/shuijingwan/go-tour-i18n/internal/tour"
)

// A real, minimal registry is required by the v3 Surface Review gate.
const firstProductionFixtureLanguages = `package tour

type LanguageLink struct { Locale, EnglishName, Autonym, URL string; Official bool }
type localeProfile struct { TimeLabel string }
var languageRegistry = []LanguageLink{
  {Locale: "en", EnglishName: "English", Autonym: "English", URL: "https://go.dev/tour/", Official: true},
  {Locale: "other-AA", EnglishName: "Other", Autonym: "Other", URL: "https://other.example/"},
  {Locale: "zz-ZZ", EnglishName: "Test", Autonym: "Test", URL: "https://zz.example/"},
}
var localeProfiles = map[string]localeProfile{
  "other-AA": {TimeLabel: "Other"},
  "zz-ZZ": {TimeLabel: "Test"},
}
func languagesFor(locale string) []LanguageLink { return languageRegistry }
`

func finalizeFixture(t *testing.T) (string, *i18n.Catalog, string, string, string) {
	t.Helper()
	root := t.TempDir()
	for path, body := range map[string]string{
		"internal/tour/ui/en.json": "en", "internal/tour/ui/zz-ZZ.json": "target", "locales/zz-ZZ/glossary.yaml": "g", "locales/zz-ZZ/article-metadata.json": "a", "locales/zz-ZZ/course-metadata.json": `{"schema_version":1}`, "internal/tour/languages.go": firstProductionFixtureLanguages, "internal/tour/project.go": "package tour\nconst ProjectName = \"project\"\n", "internal/tour/seo.go": "package tour\nconst TourRoute = \"/tour/\"\n",
		"production/identity.json":       "{\n  \"locales\": [\n    {\"locale\": \"other-AA\", \"production_hostname\": \"other.example\", \"production_public_url\": \"https://other.example/\", \"production_state\": \"first-production\"},\n    {\n      \"locale\": \"zz-ZZ\",\n      \"production_hostname\": \"zz.example\",\n      \"production_public_url\": \"https://zz.example/\",\n      \"production_state\": \"first-production\"\n    }\n  ]\n}\n",
		"scripts/production-identity.py": "#!/usr/bin/env python3\n",
		"README.md":                      "# README\n\n<!-- live-locales:start -->\nold\n<!-- live-locales:end -->\n",
		"README.en.md":                   "# English README\n\n<!-- live-locales:start -->\nold\n<!-- live-locales:end -->\n",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	originalProjector := projectFinalizationREADMEs
	projectFinalizationREADMEs = func(projectRoot string, identity []byte) ([]readmeProjection, error) {
		var projections []readmeProjection
		for _, name := range []string{"README.md", "README.en.md"} {
			path := filepath.Join(projectRoot, name)
			readme, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			projected, err := projectLiveLocales(readme, identity, []tour.LanguageLink{{Locale: "zz-ZZ", EnglishName: "Test", Autonym: "Test language", URL: "https://zz.example/"}})
			if err != nil {
				return nil, err
			}
			projections = append(projections, readmeProjection{Path: path, Old: readme, New: projected})
		}
		return projections, nil
	}
	t.Cleanup(func() { projectFinalizationREADMEs = originalProjector })
	catalog := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Article: "lesson.article", Source: []byte("source"), SourceSHA256: courseContextSHA([]byte("source"))}}}
	evidence := filepath.Join(root, "data", "locale-surface-reviews", "zz-ZZ", "review-1.md")
	if err := os.MkdirAll(filepath.Dir(evidence), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(evidence, []byte("# Evidence\n\n"+finalizationPlaceholder+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordLocaleSurfaceReviewA(root, "zz-ZZ", "review-1", "reviewer", catalog); err != nil {
		t.Fatal(err)
	}
	release := filepath.Join(root, "release-parent", "go-tour-release-20260905-zz-ZZ-a1b2c3d4")
	receipt := sealFirstProductionFinalizeFixture(t, root, release)
	return root, catalog, release, receipt, evidence
}

func sealFirstProductionFinalizeFixture(t *testing.T, root, release string) string {
	t.Helper()
	content := filepath.Join(release, "_content")
	plan := []byte(`{"schema":"go-learning/preview-browser-plan/v1","locale":"zz-ZZ","canonical_routes":["/tour/"],"families":["/tour/**"],"pages":[]}`)
	css := []byte("body { color: black }\n")
	const stylesheet = "css/fixture.css"
	courseContextWrite(t, content, releasecontract.BrowserPlanPath, plan)
	courseContextWrite(t, content, stylesheet, css)
	shared := map[string]string{stylesheet: releasecontract.Digest(css)}
	productionIdentity := courseContextRead(t, root, "production/identity.json")
	artifact := &releasecontract.Artifact{
		Schema: releasecontract.Schema, Locale: "zz-ZZ", Origin: "https://zz.example",
		CoverageIdentity: releasecontract.Digest([]byte("fixture coverage")),
		Routes:           []string{"/tour/"}, Families: []string{"/tour/**"},
		Aliases: map[string]string{}, Pages: map[string]string{},
		Inputs:      map[string]string{"production/identity.json": releasecontract.Digest(productionIdentity)},
		Files:       map[string]string{stylesheet: shared[stylesheet], releasecontract.BrowserPlanPath: releasecontract.Digest(plan)},
		AssetPolicy: releasecontract.AssetPolicy, AssetOrigin: assets.BaseURL,
		SharedAssets: shared, SharedAssetsIdentity: releasecontract.Identity(shared),
	}
	if err := releasecontract.Write(content, artifact); err != nil {
		t.Fatal(err)
	}
	m := releasecontract.Manifest{
		SchemaVersion: releaseManifestSchemaVersion, Locale: artifact.Locale, GOOS: "linux", GOARCH: "amd64",
		ExecutionTransport: "http-playground-proxy", TranslationUnits: 1, Pages: 1, Articles: 1,
		SiteIdentity: artifact.Identity, BuildIdentity: artifact.Identity, InputBuildSHA256: releasecontract.Digest([]byte("fixture build")),
		SharedAssetsIdentity: artifact.SharedAssetsIdentity,
	}
	courseContextWrite(t, release, "release.json", courseContextJSON(t, m))
	courseContextWrite(t, release, "bin/tour", []byte("fixture executable"))
	if err := os.Chmod(filepath.Join(release, "bin", "tour"), 0755); err != nil {
		t.Fatal(err)
	}
	sums, err := releasecontract.Checksums(release)
	if err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, release, "SHA256SUMS", sums)
	input := releasecontract.Digest(sums)
	receiptPath := filepath.Base(release) + ".first-production-result-" + input + ".json"
	r := firstProductionReceipt{
		Schema: firstProductionReceiptSchema, Locale: artifact.Locale, Hostname: "zz.example",
		Release: strings.TrimPrefix(filepath.Base(release), "go-tour-release-"), Result: "passed",
		InputIdentity: input, ContentIdentity: artifact.Identity, SharedAssetsIdentity: artifact.SharedAssetsIdentity,
		MutationStatus: "KNOWN", Stages: map[string]firstProductionStage{},
	}
	for _, stage := range []string{"preflight", "infrastructure", "playground-origin", "deploy", "direct-origin", "cloudflare-dns", "public-machine", "browser"} {
		r.Stages[stage] = firstProductionStage{Result: "PASS", InputIdentity: input}
	}
	courseContextWrite(t, filepath.Dir(release), receiptPath, courseContextJSON(t, r))
	return filepath.Join(filepath.Dir(release), receiptPath)
}

func noIdentityValidation(string, string) error { return nil }

// Finalization tests operate on sealed inputs and test the finalizer's own
// gates and transaction. Release Audit exercises repository currentness.
func fixtureReleaseCurrent(t *testing.T, wantRoot string) func(string, *releasecontract.Artifact) error {
	t.Helper()
	return func(root string, artifact *releasecontract.Artifact) error {
		if root != wantRoot || artifact.Locale != "zz-ZZ" ||
			artifact.CoverageIdentity != releasecontract.Digest([]byte("fixture coverage")) {
			t.Fatal("unexpected release passed to currentness authority")
		}
		return releasecontract.Current(root, artifact)
	}
}

func recordCurrentGate(t *testing.T, root string, catalog *i18n.Catalog, reviewID string) string {
	t.Helper()
	evidence := filepath.Join(root, "data", "locale-surface-reviews", "zz-ZZ", reviewID+".md")
	if err := os.WriteFile(evidence, []byte("# Evidence\n\n"+finalizationPlaceholder+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordLocaleSurfaceReviewA(root, "zz-ZZ", reviewID, "reviewer", catalog); err != nil {
		t.Fatal(err)
	}
	return evidence
}

func TestFinalizationPlaceholderValidationFailsClosed(t *testing.T) {
	for name, evidence := range map[string]string{
		"valid":                 finalizationPlaceholder,
		"missing":               "# Evidence\n",
		"duplicate complete":    finalizationPlaceholder + "\n" + finalizationPlaceholder,
		"duplicate start":       finalizationPlaceholder + "\n<!-- first-production-finalization:start -->",
		"duplicate end":         finalizationPlaceholder + "\n<!-- first-production-finalization:end -->",
		"modified":              strings.Replace(finalizationPlaceholder, "`PENDING`", "`pending`", 1),
		"finalized":             renderFinalization(firstProductionReceipt{Locale: "zz-ZZ", Hostname: "zz.example", Release: "r"}),
		"stale lifecycle prose": "Production machine/browser acceptance remains a later independent gate.\n\n" + finalizationPlaceholder,
	} {
		t.Run(name, func(t *testing.T) {
			err := validateFinalizationPlaceholder([]byte(evidence))
			if name == "valid" && err != nil {
				t.Fatalf("valid placeholder rejected: %v", err)
			}
			if name != "valid" && err == nil {
				t.Fatal("invalid placeholder accepted")
			}
		})
	}
	if err := validateFinalizationPlaceholder([]byte(legacyFinalizationPlaceholder)); err != nil {
		t.Fatalf("legacy untouched placeholder rejected: %v", err)
	}
}

func TestFirstProductionEvidencePreflight(t *testing.T) {
	root, catalog, release, _, evidence := finalizeFixture(t)
	if err := firstProductionEvidencePreflightCommand(root, catalog, []string{"--release-dir", release}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(evidence, []byte("# missing\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := firstProductionEvidencePreflightCommand(root, catalog, []string{"--release-dir", release}); err == nil {
		t.Fatal("invalid evidence preflight accepted")
	}
}

func TestFirstProductionEvidencePreflightRejectsAmbiguousCurrentGates(t *testing.T) {
	root, catalog, release, _, _ := finalizeFixture(t)
	recordCurrentGate(t, root, catalog, "review-2")
	if err := i18n.RequireCurrentLocaleSurfaceReviewA(root, "zz-ZZ", catalog); err != nil {
		t.Fatalf("ordinary current-gate requirement changed: %v", err)
	}
	if err := firstProductionEvidencePreflightCommand(root, catalog, []string{"--release-dir", release}); err == nil {
		t.Fatal("ambiguous current A gates were accepted")
	}
}

func TestFirstProductionEvidencePreflightSelectsOnlyCurrentGate(t *testing.T) {
	root, catalog, release, _, _ := finalizeFixture(t)
	if err := os.WriteFile(filepath.Join(root, "internal", "tour", "seo.go"), []byte("package tour\nconst TourRoute = \"/changed/\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	recordCurrentGate(t, root, catalog, "review-2")
	if err := firstProductionEvidencePreflightCommand(root, catalog, []string{"--release-dir", release}); err != nil {
		t.Fatalf("one current gate after stale historical gate was rejected: %v", err)
	}
}

func TestRecordARequiresPlaceholderOnlyForFirstProduction(t *testing.T) {
	root, catalog, _, _, evidence := finalizeFixture(t)
	if err := os.Remove(filepath.Join(root, "data", "locale-surface-reviews", "zz-ZZ", "review-1.a-gate.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(evidence, []byte("# missing\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := recordLocaleSurfaceReviewACommand(root, catalog, []string{"--locale", "zz-ZZ", "--review-id", "review-1", "--reviewer", "reviewer"}); err == nil {
		t.Fatal("record-a accepted missing first-production placeholder")
	}
	identityPath := filepath.Join(root, "production", "identity.json")
	identity, err := os.ReadFile(identityPath)
	if err != nil {
		t.Fatal(err)
	}
	liveIdentity, err := replaceTargetState(identity, "zz-ZZ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(identityPath, liveIdentity, 0644); err != nil {
		t.Fatal(err)
	}
	if err := recordLocaleSurfaceReviewACommand(root, catalog, []string{"--locale", "zz-ZZ", "--review-id", "review-1", "--reviewer", "reviewer"}); err != nil {
		t.Fatalf("live record-a was incorrectly blocked: %v", err)
	}
}

func TestFirstProductionFinalizeFailsClosedBeforeHumanGate(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
		edit func(*firstProductionReceipt)
	}{
		{name: "missing receipt", want: "read first-production receipt"},
		{name: "malformed receipt", want: "malformed first-production receipt"},
		{name: "receipt mismatch", want: "receipt identity does not match", edit: func(r *firstProductionReceipt) { r.Locale = "other-AA" }},
		{name: "receipt hostname mismatch", want: "receipt identity does not match", edit: func(r *firstProductionReceipt) { r.Hostname = "wrong.example" }},
		{name: "stale input", want: "not bound to current sealed input", edit: func(r *firstProductionReceipt) { r.InputIdentity = "" }},
		{name: "missing public", want: "passed public-machine and browser", edit: func(r *firstProductionReceipt) { delete(r.Stages, "public-machine") }},
		{name: "missing browser", want: "passed public-machine and browser", edit: func(r *firstProductionReceipt) { delete(r.Stages, "browser") }},
		{name: "missing deploy", want: "stage missing exact input: deploy", edit: func(r *firstProductionReceipt) { delete(r.Stages, "deploy") }},
		{name: "sealed byte mutation", want: "artifact checksum exact-set or bytes mismatch"},
		{name: "bad marker", want: "untouched first-production finalization placeholder"},
		{name: "duplicate marker", want: "untouched first-production finalization placeholder"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, catalog, release, receipt, evidence := finalizeFixture(t)
			before, _ := os.ReadFile(filepath.Join(root, "production", "identity.json"))
			switch tc.name {
			case "missing receipt":
				if err := os.Remove(receipt); err != nil {
					t.Fatal(err)
				}
			case "malformed receipt":
				courseContextWrite(t, filepath.Dir(receipt), filepath.Base(receipt), []byte("{"))
			case "sealed byte mutation":
				courseContextWrite(t, release, "_content/css/fixture.css", []byte("tampered"))
			case "bad marker":
				courseContextWrite(t, filepath.Dir(evidence), filepath.Base(evidence), []byte("# Evidence\n"))
			case "duplicate marker":
				courseContextWrite(t, filepath.Dir(evidence), filepath.Base(evidence), []byte(finalizationPlaceholder+"\n"+finalizationPlaceholder))
			default:
				r, err := readFinalReceipt(receipt)
				if err != nil {
					t.Fatal(err)
				}
				tc.edit(&r)
				courseContextWrite(t, filepath.Dir(receipt), filepath.Base(receipt), courseContextJSON(t, r))
			}
			if err := finalizeFirstProduction(root, catalog, release, "review-1", ioDiscard{}, noIdentityValidation, fixtureReleaseCurrent(t, root)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("finalize error=%v, want %q", err, tc.want)
			}
			after, _ := os.ReadFile(filepath.Join(root, "production", "identity.json"))
			if !bytes.Equal(before, after) {
				t.Fatal("identity mutated on failed preflight")
			}
		})
	}
}

func TestFirstProductionFinalizeWithoutHumanGateAndAtomicTransition(t *testing.T) {
	root, catalog, release, _, evidence := finalizeFixture(t)
	var output bytes.Buffer
	if err := finalizeFirstProduction(root, catalog, release, "review-1", &output, noIdentityValidation, fixtureReleaseCurrent(t, root)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "FIRST PRODUCTION FINALIZATION: PASS (locale=zz-ZZ review_id=review-1 production_state=live)") {
		t.Fatal("missing finalization PASS summary")
	}
	identity, _ := os.ReadFile(filepath.Join(root, "production", "identity.json"))
	if !strings.Contains(string(identity), `"locale": "zz-ZZ"`) || !strings.Contains(string(identity), `"production_state": "live"`) || !strings.Contains(string(identity), `"locale": "other-AA", "production_hostname": "other.example", "production_public_url": "https://other.example/", "production_state": "first-production"`) {
		t.Fatal("identity transition was not exact")
	}
	result, _ := os.ReadFile(evidence)
	if strings.Contains(string(result), "visual HUMAN") || strings.Contains(string(result), "`PENDING`") {
		t.Fatal("evidence was not finalized")
	}
	for _, name := range []string{"README.md", "README.en.md"} {
		readme, _ := os.ReadFile(filepath.Join(root, name))
		if !strings.Contains(string(readme), "[Test — Test language](https://zz.example/)") {
			t.Fatalf("%s was not projected from candidate live identity", name)
		}
	}
	if err := i18n.RequireCurrentLocaleSurfaceReviewA(root, "zz-ZZ", catalog); err != nil {
		t.Fatalf("v2 A gate became stale after lifecycle-only finalization: %v", err)
	}
	if err := finalizeFirstProduction(root, catalog, release, "review-1", ioDiscard{}, noIdentityValidation, fixtureReleaseCurrent(t, root)); err == nil {
		t.Fatal("live locale finalized twice")
	}
}

func TestProjectLiveLocales(t *testing.T) {
	const readme = "before\n<!-- live-locales:start -->\nold\n<!-- live-locales:end -->\nafter\n"
	registry := []tour.LanguageLink{
		{Locale: "pt-BR", EnglishName: "Brazilian Portuguese", Autonym: "Português (Brasil)", URL: "https://pt.example/"},
		{Locale: "en", EnglishName: "English", Autonym: "English", URL: "https://go.dev/tour/", Official: true},
		{Locale: "ja-JP", EnglishName: "Japanese", Autonym: "日本語", URL: "https://ja.example/"},
	}
	identity := []byte(`{"locales":[{"locale":"ja-JP","production_state":"live","production_public_url":"https://ja.example/"},{"locale":"pt-BR","production_state":"first-production","production_public_url":"https://pt.example/"}]}`)
	got, err := projectLiveLocales([]byte(readme), identity, registry)
	if err != nil {
		t.Fatal(err)
	}
	want := "before\n<!-- live-locales:start -->\n- [Japanese — 日本語](https://ja.example/)\n<!-- live-locales:end -->\nafter\n"
	if string(got) != want {
		t.Fatalf("projection = %q, want %q", got, want)
	}
	again, err := projectLiveLocales(got, identity, registry)
	if err != nil || !bytes.Equal(got, again) {
		t.Fatalf("projection is not idempotent: %v", err)
	}
}

func TestProjectLiveLocalesFailsClosed(t *testing.T) {
	registry := []tour.LanguageLink{{Locale: "ja-JP", EnglishName: "Japanese", Autonym: "日本語", URL: "https://ja.example/"}}
	identity := []byte(`{"locales":[{"locale":"ja-JP","production_state":"live","production_public_url":"https://wrong.example/"}]}`)
	for name, readme := range map[string]string{
		"missing marker":   "# README\n",
		"duplicate marker": "<!-- live-locales:start --><!-- live-locales:start --><!-- live-locales:end -->",
		"marker order":     "<!-- live-locales:end --><!-- live-locales:start -->",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := projectLiveLocales([]byte(readme), identity, registry); err == nil {
				t.Fatal("malformed README accepted")
			}
		})
	}
	valid := []byte("<!-- live-locales:start -->\n<!-- live-locales:end -->")
	if _, err := projectLiveLocales(valid, identity, registry); err == nil {
		t.Fatal("URL drift accepted")
	}
	missingRegistry := []byte(`{"locales":[{"locale":"ko-KR","production_state":"live","production_public_url":"https://ko.example/"}]}`)
	if _, err := projectLiveLocales(valid, missingRegistry, registry); err == nil {
		t.Fatal("missing registry entry accepted")
	}
	duplicate := []byte(`{"locales":[{"locale":"ja-JP","production_state":"live","production_public_url":"https://ja.example/"},{"locale":"ja-JP","production_state":"live","production_public_url":"https://ja.example/"}]}`)
	if _, err := projectLiveLocales(valid, duplicate, registry); err == nil {
		t.Fatal("duplicate identity accepted")
	}
	if _, err := projectLiveLocales(valid, []byte(`{`), registry); err == nil {
		t.Fatal("malformed identity accepted")
	}
	official := []tour.LanguageLink{{Locale: "ja-JP", EnglishName: "Japanese", Autonym: "日本語", URL: "https://ja.example/", Official: true}}
	if _, err := projectLiveLocales(valid, []byte(`{"locales":[{"locale":"ja-JP","production_state":"live","production_public_url":"https://ja.example/"}]}`), official); err == nil {
		t.Fatal("Official community locale accepted")
	}
}

func TestProjectRootREADMEsMatchCheckedInProjection(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := os.ReadFile(filepath.Join(root, "production", "identity.json"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := projectRootREADMEs(root, identity)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("README projections = %d, want 2", len(got))
	}
	for _, projection := range got {
		if !bytes.Equal(projection.New, projection.Old) {
			t.Fatalf("checked-in %s live locale projection is stale", filepath.Base(projection.Path))
		}
	}
}

func TestFirstProductionFinalizeRejectsStaleGateAndValidationRollback(t *testing.T) {
	root, catalog, release, _, evidence := finalizeFixture(t)
	if err := os.WriteFile(filepath.Join(root, "internal", "tour", "seo.go"), []byte("package tour\nconst TourRoute = \"/changed/\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := finalizeFirstProduction(root, catalog, release, "review-1", ioDiscard{}, noIdentityValidation, fixtureReleaseCurrent(t, root)); err == nil ||
		!strings.Contains(err.Error(), "language review evidence/gate stale") {
		t.Fatal("expected stale A gate", err)
	}
	root, catalog, release, _, evidence = finalizeFixture(t)
	oldEvidence, _ := os.ReadFile(evidence)
	oldIdentity, _ := os.ReadFile(filepath.Join(root, "production", "identity.json"))
	oldREADMEs := map[string][]byte{}
	for _, name := range []string{"README.md", "README.en.md"} {
		oldREADMEs[name], _ = os.ReadFile(filepath.Join(root, name))
	}
	calls := 0
	validator := func(string, string) error {
		calls++
		if calls == 3 {
			return fmt.Errorf("forced validation failure")
		}
		return nil
	}
	if err := finalizeFirstProduction(root, catalog, release, "review-1", ioDiscard{}, validator, fixtureReleaseCurrent(t, root)); err == nil ||
		!strings.Contains(err.Error(), "forced validation failure") || calls != 3 {
		t.Fatal("expected post-write validation to reject finalization", calls, err)
	}
	newEvidence, _ := os.ReadFile(evidence)
	newIdentity, _ := os.ReadFile(filepath.Join(root, "production", "identity.json"))
	if !bytes.Equal(oldEvidence, newEvidence) || !bytes.Equal(oldIdentity, newIdentity) {
		t.Fatal("validation failure left partial finalization")
	}
	for name, oldREADME := range oldREADMEs {
		newREADME, _ := os.ReadFile(filepath.Join(root, name))
		if !bytes.Equal(oldREADME, newREADME) {
			t.Fatalf("validation failure left partial finalization in %s", name)
		}
	}
}

func TestFirstProductionFinalizeRequiresNamedCurrentGateBeforeHumanPrompt(t *testing.T) {
	root, catalog, release, _, _ := finalizeFixture(t)
	if err := os.WriteFile(filepath.Join(root, "internal", "tour", "seo.go"), []byte("package tour\nconst TourRoute = \"/changed/\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	recordCurrentGate(t, root, catalog, "review-2")
	var output bytes.Buffer
	if err := finalizeFirstProduction(root, catalog, release, "review-1", &output, noIdentityValidation, fixtureReleaseCurrent(t, root)); err == nil ||
		!strings.Contains(err.Error(), "language review evidence/gate stale") {
		t.Fatal("expected the named stale gate to be rejected", err)
	}
	if output.Len() != 0 {
		t.Fatal("stale named gate reached the HUMAN prompt")
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
