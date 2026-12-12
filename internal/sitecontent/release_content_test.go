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
	err := v.withCoverageObservation(func() error {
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
	if err := v.withCoverageObservation(func() error {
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
