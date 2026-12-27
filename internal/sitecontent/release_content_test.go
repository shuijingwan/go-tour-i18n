package sitecontent

import (
	"bytes"
	"reflect"
	"testing"
)

func TestLocalCoverageObservation(t *testing.T) {
	root, _, _, _ := shellAdoptionFixture(t)
	v := newClosureValidation(root)
	var global *Global
	err := v.withClosureObservation(func() error {
		owner := v.readonlySuccessors
		owner.historicalMetrics = map[string]int{}
		var err error
		global, err = v.loadCurrent(root)
		if err != nil {
			return err
		}
		historical, err := reviewedActivationGlobal(root, owner)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(global, historical) || owner.historicalMetrics["current-source-projection-build"] != 1 ||
			owner.historicalMetrics["current-source-projection-reuse"] == 0 {
			t.Fatal("current and historical consumers did not share the same source projection", owner.historicalMetrics)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-CN", "fr-FR"} {
		b, err := Encode(Locale{Schema: LocaleSchema, Locale: locale, Packages: []Completion{}})
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, LocalePath(locale), b)
		g, l, files, err := LocalCoverageFiles(root, locale)
		if err != nil || !reflect.DeepEqual(g, global) || l.Locale != locale || len(l.Packages) != 0 || len(files) != 0 {
			t.Fatalf("different coverage observed for %s: %v", locale, err)
		}
	}
	french, err := readRegular(root, LocalePath("fr-FR"))
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, LocalePath("zh-CN"), french)
	if _, _, err := LocalCoverage(root, "zh-CN"); err == nil {
		t.Fatal("fresh invocation accepted another locale's coverage")
	}
	p, err := packageByID(global, "site-v2-shell")
	if err != nil {
		t.Fatal(err)
	}
	for _, routes := range [][]string{p.Routes[:1], append(append([]string{}, p.Routes...), "/extra/")} {
		refs := []Reference{{"closure.json", digest([]byte("closure"))}, {"surface.json", digest([]byte("surface"))}}
		c := Completion{Package: p.ID, State: "complete", PackageIdentity: p.Identity, SourceIdentity: p.SourceIdentity, Surfaces: p.Surfaces, Routes: routes, RouteFamilies: packageRouteFamilies(p), EvidenceKind: PackageCompletionKind, Evidence: refs, EvidenceIdentity: identity(refs), ContextIdentity: refs[0].SHA256}
		b, err := Encode(Locale{Schema: LocaleSchema, Locale: "zh-CN", Packages: []Completion{c}})
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, LocalePath("zh-CN"), b)
		if _, _, err := LocalCoverage(root, "zh-CN"); err == nil {
			t.Fatal("accepted non-exact scope", routes)
		}
	}
	v = newClosureValidation(root)
	const source = "_content/article.tmpl"
	if err := v.withClosureObservation(func() error {
		if _, err := v.loadCurrent(root); err != nil {
			return err
		}
		b, err := readRegular(root, source)
		if err != nil {
			return err
		}
		writeFixture(t, root, source, append(bytes.Clone(b), ' '))
		return nil
	}); err == nil {
		t.Fatal("coverage observation escaped after source mutation")
	}
}

func TestCoveredDocumentsBindPhysicalSourceAndSelectedBody(t *testing.T) {
	root := siteFixture(t, "current-authorization-fresh-fixture")
	const name = "data/site-shell/translation.html"
	before, err := readRegular(root, name)
	if err != nil {
		t.Fatal(err)
	}
	ref := appendFixtureSource(t, root, name, "Independent successor.")
	var successor StructuredSourceSuccessor
	if err := readReference(root, ref, &successor); err != nil {
		t.Fatal(err)
	}
	if successor.Body.SHA256 == digest(before) {
		t.Fatal("expected a distinct logical source")
	}
	check := func(change string) error {
		v := newClosureValidation(root)
		return v.withClosureObservation(func() error {
			g, err := v.loadCurrent(root)
			if err != nil {
				return err
			}
			docs, err := v.coveredDocuments(g, successor.Package)
			if err != nil {
				return err
			}
			found := 0
			for _, d := range docs {
				if d.Path == name {
					found++
					if d.RepositorySHA256 != digest(before) || d.Kind != successor.Current.Kind || d.Route != successor.Current.Route {
						t.Fatalf("wrong source projection: %+v", d)
					}
				}
			}
			if found != 1 {
				t.Fatal("missing or duplicate covered source")
			}
			if change != "" {
				writeFixture(t, root, change, []byte("changed after projection"))
			}
			return nil
		})
	}
	if err := check(""); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{name, successor.Body.Path} {
		original, err := readRegular(root, change)
		if err != nil {
			t.Fatal(err)
		}
		if err := check(change); err == nil {
			t.Fatalf("covered source escaped after mutation of %s", change)
		}
		writeFixture(t, root, change, original)
	}
}
