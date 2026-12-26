package sitecontent

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"

	"github.com/shuijingwan/go-tour-i18n/internal/tour"
)

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}
func repositoryGlobal(t *testing.T) *Global {
	t.Helper()
	t.Cleanup(contentidentity.BeginMemoization())
	g, err := LoadCurrent(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func repositoryFrozenGlobal(t *testing.T) *Global {
	t.Helper()
	g, err := loadHistoricalGlobal(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestStrictJSON(t *testing.T) {
	for _, s := range []string{`{"schema":"x","schema":"y"}`, `{"schema":"x","unknown":1}`, `{"schema":"x"} {}`, `{"packages":[{"state":"x","state":"y"}]}`, `{"schema":`} {
		var l Locale
		if StrictJSON([]byte(s), &l) == nil {
			t.Errorf("accepted %s", s)
		}
	}
	var l Locale
	if err := StrictJSON([]byte(`{"schema":"x","locale":"he","packages":[]}`), &l); err != nil {
		t.Fatal(err)
	}
}

func TestFrozenInventoryCurrent(t *testing.T) {
	g := repositoryFrozenGlobal(t)
	counts := map[string]int{}
	rootCounts := map[string]int{}
	redirects := map[string]bool{}
	for _, s := range g.Sources {
		if s.Package != "learn-docs-v1" {
			continue
		}
		counts[s.Kind]++
		for _, root := range learnRoots {
			if strings.HasPrefix(s.Path, root+"/") {
				rootCounts[root]++
			}
		}
		if s.Kind == "data" && s.Route != "" {
			t.Fatal("data route")
		}
		if s.Kind == "redirect" {
			if s.Route != "" || s.ResolvedRedirect == "" {
				t.Fatal("redirect page")
			}
			redirects[s.Path] = true
		}
		if s.Surface == "security" && s.Kind == "page" && !strings.HasPrefix(s.Route, "/doc/security/") {
			t.Fatal("reverse security canonical")
		}
	}
	if !reflect.DeepEqual(counts, map[string]int{"page": 49, "data": 7, "redirect": 6, "asset": 18}) {
		t.Fatalf("counts %v", counts)
	}
	for i, want := range []int{8, 25, 9, 16, 22} {
		if rootCounts[learnRoots[i]] != want {
			t.Fatalf("root %s count %d", learnRoots[i], rootCounts[learnRoots[i]])
		}
	}
	for _, p := range []string{"vulncheck.md", "vuln/vulncheck.md", "vulndb/index.md", "vulndb/api.md", "vulndb/policy.md"} {
		if !redirects["_content/doc/security/"+p] {
			t.Fatalf("missing redirect %s", p)
		}
	}
	if !redirects["_content/doc/modules/pruning.md"] || len(redirects) != 6 {
		t.Fatal("missing JSON metadata redirect")
	}
	for _, s := range g.Sources {
		if s.Path == "_content/doc/modules/pruning.md" && (s.Kind != "redirect" || s.Alias != "/doc/modules/pruning" || s.Redirect != "/doc/modules/managing-dependencies" || s.ResolvedRedirect != s.Redirect) {
			t.Fatalf("incorrect pruning redirect: %+v", s)
		}
	}
	p, _ := packageByID(g, "learn-docs-v1")
	for _, r := range p.Routes {
		if r == "/doc/modules/pruning" {
			t.Fatal("redirect alias published as page")
		}
	}
	b, err := ReadSourceSnapshot(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	next, err := BuildGlobal(repositoryRoot(t), b)
	if err != nil {
		t.Fatal(err)
	}
	// BuildGlobal also observes live repository runtime assets. Compare the
	// frozen Learn/Docs projection independently and repeat the live build.
	again, err := BuildGlobal(repositoryRoot(t), b)
	if err != nil || !reflect.DeepEqual(next, again) {
		t.Fatal("not deterministic", err)
	}
	learn := func(g *Global) []Source {
		var out []Source
		for _, s := range g.Sources {
			if s.Package == "learn-docs-v1" {
				out = append(out, s)
			}
		}
		return out
	}
	frozenPackage, err := packageByID(g, "learn-docs-v1")
	if err != nil {
		t.Fatal(err)
	}
	currentPackage, err := packageByID(next, "learn-docs-v1")
	if err != nil || !reflect.DeepEqual(frozenPackage, currentPackage) || !reflect.DeepEqual(learn(g), learn(next)) {
		t.Fatal("frozen source inventory changed", err)
	}
}

func TestInventoryDependenciesAndRedirects(t *testing.T) {
	d := dependencyPaths("_content/doc/tutorial/x.md", []byte(`<img src="images/a.png"> https://gstatic.com/a.png <img src="/security/fuzz/example.png"> {{data "a.yaml"}}`))
	want := []Dependency{{Kind: "asset", Path: "_content/doc/security/fuzz/example.png"}, {Kind: "data", Path: "_content/doc/tutorial/a.yaml"}, {Kind: "asset", Path: "_content/doc/tutorial/images/a.png"}}
	if !reflect.DeepEqual(d, want) {
		t.Fatalf("%v", d)
	}
	target, err := redirectMetadata([]byte("---\nredirect: /security/vuln\n---\n"))
	if pageRoute("_content/doc/security/index.md") != "/doc/security/" || err != nil || target != "/security/vuln" {
		t.Fatal("route contract")
	}
	if _, err := redirectsFromSource([]byte(`package redirect; var redirects=map[string]string{"/doc/security/":"/security/"}`)); err == nil {
		t.Fatal("accepted reverse canonical")
	}
}

func TestHTMLCommentJSONRedirectMetadata(t *testing.T) {
	for _, key := range []string{"Redirect", "redirect", "REDIRECT"} {
		target, err := redirectMetadata([]byte(`<!--{"Title":"not a page", "` + key + `":"/doc/modules/managing-dependencies"}-->`))
		if err != nil || target != "/doc/modules/managing-dependencies" {
			t.Fatalf("key %s: target=%q error=%v", key, target, err)
		}
	}
	for _, b := range []string{`<!--{"Redirect":1}-->`, `<!--{"Redirect":"/a","redirect":"/b"}-->`, `<!--{"Redirect":"/a"`, `<!--{invalid}-->`} {
		if _, err := redirectMetadata([]byte(b)); err == nil {
			t.Fatalf("accepted malformed/ambiguous metadata %s", b)
		}
	}
}

func TestTourPublicCanonicalRoutes(t *testing.T) {
	g := repositoryGlobal(t)
	p, _ := packageByID(g, "tour-v1")
	catalog, err := i18n.BuildSourceCatalog(repositoryRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Routes) != len(catalog.Pages)+2 || len(p.Routes) != 105 {
		t.Fatalf("public routes=%d catalog pages=%d", len(p.Routes), len(catalog.Pages))
	}
	routes := map[string]bool{}
	for _, r := range p.Routes {
		if !strings.HasPrefix(r, "/tour/") {
			t.Fatalf("not a public Tour route: %s", r)
		}
		routes[r] = true
	}
	for _, r := range []string{"/tour/", "/tour/list", "/tour/basics/1", "/tour/welcome/1"} {
		if !routes[r] {
			t.Fatalf("missing %s", r)
		}
	}
	if routes["/basics/1"] || routes["/welcome/1"] {
		t.Fatal("internal route exposed as canonical")
	}
	for _, page := range catalog.Pages {
		if strings.HasPrefix(page.Route, "/tour/") || !routes["/tour"+page.Route] {
			t.Fatal("internal catalog identity changed or public projection missing")
		}
	}
}

func TestGlobalScopeRejectsMutations(t *testing.T) {
	original, err := Encode(repositoryGlobal(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []func(*Global){func(g *Global) { g.Schema = "unknown" }, func(g *Global) { g.Packages[1].Routes = append(g.Packages[1].Routes, "/tour/") }, func(g *Global) { g.Sources[0].Package = "unknown" }, func(g *Global) { g.Sources[0].Kind = "unknown" }, func(g *Global) {
		g.Sources[0].Dependencies = append(g.Sources[0].Dependencies, Dependency{Kind: "asset", Path: "../x", SHA256: strings.Repeat("a", 64)})
	}, func(g *Global) {
		for i := range g.Sources {
			if g.Sources[i].Kind == "redirect" {
				g.Sources[i].Route = "/doc/security/fake"
				return
			}
		}
	}} {
		var g Global
		if err := StrictJSON(original, &g); err != nil {
			t.Fatal(err)
		}
		mutation(&g)
		if ValidateGlobal(g) == nil {
			t.Fatal("accepted mutated global")
		}
	}
}

func TestHistoricalGlobalRuntimeScriptDrift(t *testing.T) {
	b, err := readRegular(repositoryRoot(t), GlobalPath)
	if err != nil {
		t.Fatal(err)
	}
	var recorded Global
	if err := StrictJSON(b, &recorded); err != nil {
		t.Fatal(err)
	}
	const script = "_content/tour/static/js/controllers.js"
	for _, test := range []struct {
		name   string
		change func(*Global, *Source)
		match  bool
	}{
		{"runtime bytes", func(_ *Global, s *Source) {}, true},
		{"runtime path", func(_ *Global, s *Source) { s.Path += ".new.js" }, false},
		{"runtime origin", func(_ *Global, s *Source) { s.Origin = "frozen-upstream" }, false},
		{"runtime inventory", func(g *Global, s *Source) { g.Sources = append(g.Sources, *s) }, false},
		{"Tour source bytes", func(g *Global, _ *Source) {
			for i := range g.Sources {
				if s := &g.Sources[i]; s.Package == "tour-v1" && s.Kind == "page" {
					s.SHA256 = digest([]byte("different Tour source"))
					return
				}
			}
			t.Fatal("fixture lacks Tour Page source")
		}, false},
		{"route", func(g *Global, _ *Source) {
			g.Packages[0].Routes = append(g.Packages[0].Routes, "/tour/extra")
		}, false},
		{"dependency", func(_ *Global, s *Source) {
			s.Dependencies = append(s.Dependencies, Dependency{"asset", "css/extra.css", digest([]byte("CSS"))})
		}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var rebuilt Global
			if err := StrictJSON(b, &rebuilt); err != nil {
				t.Fatal(err)
			}
			for i := range rebuilt.Sources {
				s := &rebuilt.Sources[i]
				if s.Path == script {
					s.SHA256 = digest([]byte("current runtime"))
					test.change(&rebuilt, s)
					for j := range rebuilt.Packages {
						bindGlobalPackageSources(&rebuilt.Packages[j], rebuilt.Sources)
					}
					rebuilt.Identity = ""
					rebuilt.Identity = identity(rebuilt)
					if matchesHistoricalGlobal(&recorded, &rebuilt) != test.match {
						t.Fatalf("unexpected historical Global result; want match=%v", test.match)
					}
					return
				}
			}
			t.Fatal("fixture lacks the registered runtime script")
		})
	}
	if err := ValidateGlobal(recorded); err != nil {
		t.Fatal("historical authority was mutated:", err)
	}
}

func TestLegacyCompletionRejectsChangedTourRuntime(t *testing.T) {
	root := t.TempDir()
	const script = "_content/tour/static/js/controllers.js"
	original := []byte("frozen runtime")
	g := &Global{Sources: []Source{{
		Path: script, Kind: "asset", Origin: "repository", Package: "tour-v1", SHA256: digest(original),
	}}}
	writeFixture(t, root, script, original)
	if err := requireFrozenTourRuntime(root, g); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, script, []byte("current runtime"))
	if _, err := legacyLocale(root, g, nil, liveProfile{}); err == nil ||
		!strings.Contains(err.Error(), "exact-current Tour Surface checkpoint required") {
		t.Fatalf("legacy completion did not stop at the frozen runtime gate: %v", err)
	}
}

func incompleteState(g *Global) Locale {
	return Locale{Schema: LocaleSchema, Locale: "he", Packages: []Completion{}}
}

func completedTourState(t *testing.T) Locale {
	t.Helper()
	b, err := readRegular(repositoryRoot(t), LocalePath("he"))
	if err != nil {
		t.Fatal(err)
	}
	var l Locale
	if err := StrictJSON(b, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLocaleScopeFailClosed(t *testing.T) {
	g := repositoryGlobal(t)
	l := incompleteState(g)
	if err := ValidateLocale(g, l); err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []func(*Locale){func(l *Locale) { l.Packages[0].Routes = []string{"/tour/"} }, func(l *Locale) { l.Packages[0].EvidenceKind = "forged" }, func(l *Locale) { l.Packages[0].State = "incomplete" }, func(l *Locale) { l.Packages[0].Package = "unknown" }, func(l *Locale) { l.Packages[0].SourceIdentity = "stale" }, func(l *Locale) { l.Packages = append(l.Packages, l.Packages[0]) }} {
		l := completedTourState(t)
		mutation(&l)
		if ValidateLocale(g, l) == nil {
			t.Fatal("accepted unproven locale")
		}
	}
}

func TestSparseCompletionIndependentGlobalPackages(t *testing.T) {
	baseline := repositoryGlobal(t)
	original, err := Encode(baseline)
	if err != nil {
		t.Fatal(err)
	}
	// Preserve the original delivery verdict across unrelated package
	// changes. A recorded legacy completion may already need a new Surface.
	_, beforeErr := CheckLocale(repositoryRoot(t), baseline, "he")
	for _, id := range []string{"learn-docs-v1", "site-v2-shell", "future-v1", "tour-v1"} {
		t.Run(id, func(t *testing.T) {
			g := &Global{}
			if err := StrictJSON(original, g); err != nil {
				t.Fatal(err)
			}
			l := completedTourState(t)
			before, _ := Encode(l)
			if id == "future-v1" {
				p := Package{ID: id, ParserContract: UnitContract, Activation: "requires-future-gates", Routes: []string{}, Surfaces: []string{}, Dependencies: []Dependency{}, SourceIdentity: strings.Repeat("a", 64)}
				p.Identity = identity(p)
				g.Packages = append(g.Packages, p)
				g.Versions[1].Packages = append(g.Versions[1].Packages, id)
			} else {
				for i := range g.Packages {
					if g.Packages[i].ID == id {
						g.Packages[i].SourceIdentity = strings.Repeat("a", 64)
						g.Packages[i].Identity = ""
						g.Packages[i].Identity = identity(g.Packages[i])
					}
				}
			}
			g.Identity = ""
			g.Identity = identity(g)
			if err := ValidateGlobal(*g); err != nil {
				t.Fatal(err)
			}
			err := ValidateLocale(g, l)
			_, currentErr := CheckLocale(repositoryRoot(t), g, "he")
			if id == "tour-v1" {
				if currentErr == nil || PackageStates(g, &l)[0].State != "incomplete" {
					t.Fatal("changed completed Tour scope retained current eligibility")
				}
				// An enrolled predecessor remains valid historical evidence.
				known := false
				for _, historical := range g.HistoricalPackages {
					if historical.ID == id && historical.Identity == l.Packages[0].PackageIdentity && historical.SourceIdentity == l.Packages[0].SourceIdentity {
						known = true
					}
				}
				if (err == nil) != known {
					t.Fatal("unexpected historical ownership for superseded Tour", err)
				}
				return
			}
			if err != nil || fmt.Sprint(beforeErr) != fmt.Sprint(currentErr) {
				t.Fatalf("unfinished/additive package changed Tour: structural=%v before=%v after=%v", err, beforeErr, currentErr)
			}
			after, _ := Encode(l)
			if !bytes.Equal(before, after) || len(l.Packages) != 1 {
				t.Fatal("locale progress mechanically rewritten")
			}
			states := PackageStates(g, &l)
			if len(states) != len(g.Packages) || states[len(states)-1].State != "incomplete" {
				t.Fatal("missing package not inferred incomplete")
			}
			// A real global future package is still not an authorized completion.
			p, _ := packageByID(g, id)
			l.Packages = append(l.Packages, Completion{Package: id, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, EvidenceKind: "legacy-tour-closure/v1"})
			if ValidateLocale(g, l) == nil {
				t.Fatal("future/non-Tour completion bypassed gate")
			}
		})
	}
}

func TestSnapshotRejectsUnsafeEntries(t *testing.T) {
	for _, names := range [][]string{{"../x"}, {"x", "x"}} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for _, name := range names {
			h := &zip.FileHeader{Name: name}
			h.SetMode(0644)
			w, err := z.CreateHeader(h)
			if err != nil {
				t.Fatal(err)
			}
			w.Write([]byte("x"))
		}
		z.Close()
		if _, err := snapshotFS(b.Bytes()); err == nil {
			t.Fatal("unsafe snapshot accepted")
		}
	}
}

func TestInventoryChangeClassification(t *testing.T) {
	a := Source{Path: "a", Kind: "page", Route: "/a", SHA256: "old", Dependencies: []Dependency{}}
	b := a
	b.Kind = "data"
	b.Route = ""
	b.SHA256 = "new"
	b.Dependencies = []Dependency{{Kind: "data", Path: "b", SHA256: "x"}}
	want := []string{"content_changed", "role_changed", "route_changed", "dependency_changed"}
	changes := CompareInventory([]Source{a}, []Source{b, {Path: "b"}})
	if !reflect.DeepEqual(changes[0].Changes, want) || changes[1].Changes[0] != "added" {
		t.Fatal(changes)
	}
	if CompareInventory([]Source{a}, nil)[0].Changes[0] != "removed" {
		t.Fatal("removed")
	}
}

func TestLegacyBootstrapPreflightAndNoOverwrite(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "production"), 0755)
	profiles := []liveProfile{}
	for _, l := range tour.LanguageRegistry() {
		if !l.Official {
			profiles = append(profiles, liveProfile{Locale: l.Locale, State: "live", Hostname: strings.TrimSuffix(strings.TrimPrefix(l.URL, "https://"), "/"), PublicURL: l.URL})
		}
	}
	write := func() {
		b, _ := json.Marshal(map[string]any{"schema": "go-tour-i18n/production-identity/v1", "locales": profiles})
		if err := os.WriteFile(filepath.Join(root, "production/identity.json"), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if _, err := LiveLocales(root); err != nil {
		t.Fatal(err)
	}
	profiles[0].State = "first-production"
	write()
	if _, err := LiveLocales(root); err == nil {
		t.Fatal("accepted non-live")
	}
	profiles[0].State = "live"
	profiles[1] = profiles[0]
	write()
	if _, err := LiveLocales(root); err == nil {
		t.Fatal("accepted duplicate")
	}
	if _, err := BootstrapTour(root, repositoryGlobal(t)); err == nil {
		t.Fatal("fabricated closure")
	}
	if _, err := os.Stat(filepath.Join(root, "locales")); !os.IsNotExist(err) {
		t.Fatal("partial bootstrap")
	}
	if err := WriteNew(root, "new.json", []byte("old")); err != nil {
		t.Fatal(err)
	}
	if WriteNew(root, "new.json", []byte("new")) == nil {
		t.Fatal("overwrote authority")
	}
	b, _ := os.ReadFile(filepath.Join(root, "new.json"))
	if string(b) != "old" {
		t.Fatal("changed")
	}
}

func TestLegacyTourCompletionAndIndependentFutureState(t *testing.T) {
	g := repositoryGlobal(t)
	root := repositoryRoot(t)
	l, err := readLocaleAuthority(root, g, "he")
	if err != nil || ValidateLocale(g, *l) != nil {
		t.Fatal("historical completion", err)
	}
	if err := requireFrozenTourRuntime(root, g); err != nil {
		if _, err := CheckLocale(root, g, "he"); err == nil || !strings.Contains(err.Error(), "exact-current Tour Surface checkpoint required") {
			t.Fatal("historical completion authorized changed runtime", err)
		}
	}
	states := PackageStates(g, l)
	if len(l.Packages) != 1 || l.Packages[0].State != "complete" || len(l.Packages[0].Evidence) < 122 || states[1].State != "incomplete" || states[2].State != "incomplete" {
		t.Fatalf("unexpected bootstrap")
	}
	b, err := readRegular(root, LocalePath("he"))
	if err != nil {
		t.Fatal(err)
	}
	var mutated Locale
	StrictJSON(b, &mutated)
	mutated.Packages[0].Evidence[0].SHA256 = "forged"
	if ValidateLocale(g, mutated) == nil {
		t.Fatal("forged evidence")
	}
}

func TestHistoricalLanguageEvidenceBoundary(t *testing.T) {
	a := i18n.LocaleSurfaceReviewAInputs{UILocaleSHA256: "ui", GlossarySHA256: "glossary", ArticleMetadataSHA256: "article", CourseMetadataSHA256: "course", CatalogSourceSHA256: "catalog", CourseSourceDescriptionsSHA256: "descriptions", CourseSourceDescriptionReviewSHA256: "source-review", ProjectConfigSHA256: "project", SEOConfigSHA256: "seo", ProductionPublicIdentitySHA256: "target"}
	current := a
	current.UIEnglishSHA256 = "new-shared-English"
	current.LanguagesConfigSHA256 = "appended-registry"
	if !historicalLanguageInputsMatch(a, current, 3) {
		t.Fatal("historical completion incorrectly becomes new review")
	}
	for _, field := range []string{"UILocaleSHA256", "GlossarySHA256", "ArticleMetadataSHA256", "CourseMetadataSHA256", "CatalogSourceSHA256", "CourseSourceDescriptionsSHA256", "CourseSourceDescriptionReviewSHA256", "ProjectConfigSHA256", "SEOConfigSHA256", "ProductionPublicIdentitySHA256"} {
		changed := current
		reflect.ValueOf(&changed).Elem().FieldByName(field).SetString("changed")
		if historicalLanguageInputsMatch(a, changed, 3) {
			t.Fatalf("unverified %s accepted", field)
		}
	}
	g := repositoryGlobal(t)
	root := repositoryRoot(t)
	l, err := readLocaleAuthority(root, g, "ar")
	if err != nil || ValidateLocale(g, *l) != nil {
		t.Fatal("historical language authority", err)
	}
	var gateFound bool
	for _, ref := range l.Packages[0].Evidence {
		if strings.HasSuffix(ref.Path, ".a-gate.json") {
			b, err := readRegularReference(root, ref)
			if err != nil {
				t.Fatal(err)
			}
			id := strings.TrimSuffix(filepath.Base(ref.Path), ".a-gate.json")
			if _, err := i18n.DecodeHistoricalLocaleSurfaceReviewAGate(b, l.Locale, id); err != nil {
				t.Fatal(err)
			}
			gateFound = true
		}
	}
	if !gateFound {
		t.Fatal("missing historical gate")
	}
	if l.Packages[0].LegacySurfaceState != "historical-verified" {
		t.Fatal("historical receipt misrepresented as current gate")
	}
}

func TestGlossaryCompatibilityFormalSchema(t *testing.T) {
	b, err := readRegular(repositoryRoot(t), "data/glossary-compatibility.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]json.RawMessage
	if err := StrictJSON(b, &schema); err != nil {
		t.Fatal(err)
	}
	var defs map[string]json.RawMessage
	json.Unmarshal(schema["$defs"], &defs)
	for _, name := range []string{"reference", "delta", "context", "scope"} {
		if defs[name] == nil {
			t.Fatalf("missing executable evidence definition %s", name)
		}
	}
	var id string
	json.Unmarshal(schema["$id"], &id)
	if id != i18n.GlossaryCompatibilitySchema {
		t.Fatal("compatibility schema/code identity differs")
	}
	if !bytes.Contains(b, []byte(`"mandatory", "preferred", "forbidden", "keep"`)) {
		t.Fatal("missing terminology categories")
	}
}

func TestLegacyCompletionFullQCEvidence(t *testing.T) {
	root := repositoryRoot(t)
	g := repositoryGlobal(t)
	profiles, err := liveProfiles(root)
	if err != nil || len(profiles) != 65 {
		t.Fatal("incomplete cohort", err)
	}
	// Audit each installed completion's own bound Finalization, not a
	// fresh bootstrap under today's source, UI, validator and runtime.
	for _, profile := range profiles {
		l, err := readLocaleAuthority(root, g, profile.Locale)
		if err != nil || ValidateLocale(g, *l) != nil {
			t.Fatal("invalid installed coverage", profile.Locale, err)
		}
		found := false
		for _, pkg := range l.Packages {
			if pkg.Package != "tour-v1" {
				continue
			}
			for _, ref := range pkg.Evidence {
				if !strings.HasSuffix(ref.Path, "/finalization.json") {
					continue
				}
				var f i18n.QualityCheckFinalization
				if err := readReference(root, ref, &f); err != nil {
					t.Fatal(err)
				}
				if found || f.Locale != l.Locale || ref.Path != "data/quality-check-snapshots/"+l.Locale+"/"+f.SnapshotID+"/finalization.json" {
					t.Fatal("ambiguous or foreign QC closure", l.Locale)
				}
				proof, err := i18n.VerifyHistoricalQualityCheckFinalization(root, l.Locale, f.SnapshotID)
				if err != nil || !reflect.DeepEqual(proof.Finalization, f) {
					t.Fatal("historical QC closure", l.Locale, err)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("%s missing QC closure", l.Locale)
		}
	}
	full := i18n.QualityCheckFinalization{SchemaVersion: 1, EvidenceType: i18n.QualityCheckFinalizationEvidenceType, Locale: "he", SnapshotID: "qc", GlossarySHA256: "glossary", Units: []i18n.QualityCheckFinalizationUnit{{UnitID: "unit", Rating: "A", Snapshot: i18n.QualityCheckSnapshotUnit{UnitID: "unit", SourceSHA256: "source", CandidateSHA256: "candidate"}}}}
	current := map[string]canonicalQCIdentity{"unit": {"source", "candidate"}}
	if !finalizationMatchesCanonical(full, "he", "qc", "glossary", current) {
		t.Fatal("valid closure rejected")
	}
	full.Units[0].Rating = "B"
	if finalizationMatchesCanonical(full, "he", "qc", "glossary", current) {
		t.Fatal("non A-only accepted")
	}
	full.Units[0].Rating = "A"
	full.Units[0].Snapshot.CandidateSHA256 = "changed"
	if finalizationMatchesCanonical(full, "he", "qc", "glossary", current) {
		t.Fatal("unreviewed canonical candidate accepted")
	}
}

func TestHistoricalPromotionEOFProjection(t *testing.T) {
	root := t.TempDir()
	b := []byte("reviewed\n\n")
	if err := WriteNew(root, "selected.txt", b); err != nil {
		t.Fatal(err)
	}
	f := i18n.QualityCheckFinalization{Units: []i18n.QualityCheckFinalizationUnit{{Snapshot: i18n.QualityCheckSnapshotUnit{CandidatePath: "selected.txt", CandidateSHA256: digest(b)}}}}
	p, err := finalizationWithPromotionEOF(root, f)
	if err != nil {
		t.Fatal(err)
	}
	if p.Units[0].Snapshot.CandidateSHA256 != digest([]byte("reviewed\n")) || f.Units[0].Snapshot.CandidateSHA256 != digest(b) {
		t.Fatal("normalization changed history")
	}
	f.Units[0].Snapshot.CandidateSHA256 = digest([]byte("other\n"))
	if _, err := finalizationWithPromotionEOF(root, f); err == nil {
		t.Fatal("unreviewed bytes accepted")
	}
}
