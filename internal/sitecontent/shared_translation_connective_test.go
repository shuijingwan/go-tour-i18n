package sitecontent

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func translationConnectiveFixture(t *testing.T, raw []byte) *ShellLanguageSource {
	t.Helper()
	d, err := ParseDocument(Source{Path: sharedTranslationPath, Kind: "page", Route: "/translation/", Dependencies: []Dependency{}, SHA256: digest(raw)}, raw)
	if err != nil {
		t.Fatal(err)
	}
	s, err := sharedOwnerSource(*d, raw)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func connectiveIDs(s *ShellLanguageSource) []string {
	ids := []string{}
	for _, slot := range s.Slots {
		for _, p := range slot.Unit.Protected {
			if p.Raw == "&amp;" {
				ids = append(ids, slot.Unit.ID)
			}
		}
	}
	sort.Strings(ids)
	return ids
}

func TestSharedTranslationConnectiveRealSource(t *testing.T) {
	// Exact canonical adopted English body; no localized output is consulted.
	raw := mustSharedFixtureBytes(t, repositoryRoot(t), "data/site-shell/content/translation-about-source-232dc68b9a9115402c089469706ed9650aefc7567411274af844dfd6ee432ab5.html")
	old := translationConnectiveFixture(t, raw)
	ids := connectiveIDs(old)
	if len(ids) != 2 {
		t.Fatal("exact source connective set", ids)
	}
	next, released, err := sharedRepresentationRuleDelta(*old, raw, ids, SharedProseConnectiveRule)
	if err != nil || len(released) != 2 || identity(old) == identity(next) {
		t.Fatal("connective delta", err)
	}
	values := map[string]string{}
	for i, s := range next.Slots {
		values[s.Unit.ID] = s.Unit.Source
		if !slices.Contains(ids, old.Slots[i].Unit.ID) && !reflect.DeepEqual(s, old.Slots[i]) {
			t.Fatal("unselected slot changed")
		}
	}
	ref := Reference{SharedRepresentationRoot + "receipts/" + strings.Repeat("a", 64) + ".json", strings.Repeat("b", 64)}
	doc := sharedRepresentationDocument(SharedRepresentationSuccessor{New: *next, Identity: strings.Repeat("c", 64)})
	doc.Dependencies = []Dependency{{Kind: "contract", Path: ref.Path, SHA256: ref.SHA256}}
	if _, err := frozenSharedStructuredSource(doc, raw); err != nil {
		t.Fatal("frozen owner envelope", err)
	}
	if got, err := reconstructFrozenStructuredRepresentation(doc, raw, values); err != nil || !bytes.Equal(got, raw) {
		t.Fatal("English exact roundtrip", err)
	}
	for i, s := range next.Slots {
		if slices.Contains(ids, old.Slots[i].Unit.ID) {
			values[s.Unit.ID] = strings.Replace(s.Unit.Source, "&amp;", "and", 1)
		}
	}
	got, err := reconstructFrozenStructuredRepresentation(doc, raw, values)
	if err != nil || !bytes.Equal(got, bytes.ReplaceAll(raw, []byte("&amp;"), []byte("and"))) {
		t.Fatal("source-owned connective edit / unrelated bytes", err)
	}
	// One selection cannot silently release the other heading.
	one, releases, err := sharedRepresentationRuleDelta(*old, raw, ids[:1], SharedProseConnectiveRule)
	if err != nil || len(releases) != 1 {
		t.Fatal(err)
	}
	for i, s := range one.Slots {
		if old.Slots[i].Unit.ID != ids[0] && !reflect.DeepEqual(s, old.Slots[i]) {
			t.Fatal("extra delta")
		}
	}
	r := SharedRepresentationSuccessor{Request: SharedRepresentationRequest{Rule: SharedProseConnectiveRule, Slots: ids[:1]}, Old: *old, New: *one, Released: releases}
	if err := checkSharedSentencePunctuation(r, raw); err != nil {
		t.Fatal("frozen topology", err)
	}
	r.New = *next
	if checkSharedSentencePunctuation(r, raw) == nil {
		t.Fatal("extra frozen delta accepted")
	}
}

func TestSharedTranslationConnectiveFailClosed(t *testing.T) {
	raw := []byte(`<main><h1>Go Learning &amp; Documentation Translations</h1><p>Other source prose.</p></main>`)
	old := translationConnectiveFixture(t, raw)
	ids := connectiveIDs(old)
	next, _, err := sharedRepresentationRuleDelta(*old, raw, ids, SharedProseConnectiveRule)
	if err != nil {
		t.Fatal(err)
	}
	for _, badIDs := range [][]string{nil, {ids[0], ids[0]}, {strings.Repeat("a", 64)}, {old.Slots[1].Unit.ID}} {
		if _, _, err := sharedRepresentationRuleDelta(*old, raw, badIDs, SharedProseConnectiveRule); err == nil {
			t.Fatal("invalid slot selection accepted", badIDs)
		}
	}
	if _, _, err := sharedRepresentationRuleDelta(*next, raw, []string{next.Slots[0].Unit.ID}, SharedProseConnectiveRule); err == nil {
		t.Fatal("no-op accepted")
	}
	for _, path := range []string{"_content/index.md", "_content/doc/index.html", "tour/welcome.article", "data/site-shell/home.html"} {
		d := *old.Page
		d.Path = path
		if sharedTranslationOwner("site-v2-shell", d) {
			t.Fatal("foreign owner", path)
		}
		if _, err := sharedTranslationEnvelope(d, raw); err == nil {
			t.Fatal("foreign envelope", path)
		}
	}
	if sharedTranslationOwner("learn-docs-v1", *old.Page) {
		t.Fatal("wrong package admitted")
	}
	// A later release cannot renumber an already accepted, unselected heading.
	repeatedRaw := []byte(`<main><h1>Go Learning &amp; Documentation Translations</h1><h1>Go Learning &amp; Documentation Translations</h1></main>`)
	repeated := translationConnectiveFixture(t, repeatedRaw)
	second, _, err := sharedRepresentationRuleDelta(*repeated, repeatedRaw, []string{repeated.Slots[1].Unit.ID}, SharedProseConnectiveRule)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := sharedRepresentationRuleDelta(*second, repeatedRaw, []string{second.Slots[0].Unit.ID}, SharedProseConnectiveRule); err == nil {
		t.Fatal("unselected slot identity churn accepted")
	}
	for _, change := range []func(*Document){func(d *Document) { d.SourceSHA = strings.Repeat("0", 64) }, func(d *Document) { d.Units = append([]Unit{}, d.Units...); d.Units[0].Start++ }, func(d *Document) { d.UnitScope = PageContract }, func(d *Document) { d.Contract = ShellExtractionContract }} {
		d := *old.Page
		change(&d)
		if _, err := sharedTranslationEnvelope(d, raw); err == nil {
			t.Fatal("wrong source/Document accepted")
		}
	}
	for _, bad := range []string{
		`<h1 title="Go Learning &amp; Documentation Translations">Other prose</h1>`,
		`<h1><a href="/Go-Learning?x=a&amp;y=b">Other prose</a></h1>`,
		`<code><h1>Go Learning &amp; Documentation Translations</h1></code>`,
		`<h1 hidden>Go Learning &amp; Documentation Translations</h1>`,
		`<h1 aria-hidden="true">Go Learning &amp; Documentation Translations</h1>`,
		`<h1 class="material-icons">Go Learning &amp; Documentation Translations</h1>`,
		`<h1 style="display:none">Go Learning &amp; Documentation Translations</h1>`,
		`<svg><h1>Go Learning &amp; Documentation Translations</h1></svg>`,
		`<h1>{{if .Flag}}Go Learning &amp; Documentation Translations{{end}}</h1>`,
		`{{if .Flag}}<h1>Go Learning &amp; Documentation Translations</h1>{{end}}`,
		`<h1>Go Learning &#38; Documentation Translations</h1>`,
		`<h1>Go Learning &quot; Documentation Translations</h1>`,
		`<h1>flags &amp; mask</h1>`,
		`<h1>AT&amp;T</h1>`,
	} {
		b := []byte("<main>" + bad + "<p>Other source prose.</p></main>")
		s := translationConnectiveFixture(t, b)
		for _, slot := range s.Slots {
			if _, _, err := sharedRepresentationRuleDelta(*s, b, []string{slot.Unit.ID}, SharedProseConnectiveRule); err == nil {
				t.Fatal("non-connective authority accepted", bad)
			}
		}
	}
}

func TestSharedTranslationSourceBodyBinding(t *testing.T) {
	// The authority selector itself is exercised by the lifecycle test. Here
	// isolate physical binding after that selector: logical file != adopted body.
	root := t.TempDir()
	raw := []byte(`<main><h1>Go Learning &amp; Documentation Translations</h1></main>`)
	old := translationConnectiveFixture(t, raw)
	writeFixture(t, root, sharedTranslationPath, []byte("retained legacy source"))
	body := Reference{"data/current-translation-body.html", digest(raw)}
	writeFixture(t, root, body.Path, raw)
	source := StructuredSourceSuccessor{Package: "site-v2-shell", Previous: Reference{Path: sharedTranslationPath}, Body: body, Current: *old.Page}
	ref := landSharedReattestationFixture(t, root, "data/source.json", source)
	g := &Global{StructuredSuccessors: []Reference{ref}}
	q := SharedRepresentationRequest{Package: "site-v2-shell", Path: sharedTranslationPath, SourceSHA: digest(raw)}
	if err := bindSharedOwnerSource(root, g, q, *old.Page, successorValidation(root, nil)); err != nil {
		t.Fatal("wrong physical source owner", err)
	}
	for _, name := range []string{"body-tamper", "missing-authority", "ambiguous-authority", "wrong-document", "wrong-package", "wrong-sha"} {
		t.Run(name, func(t *testing.T) {
			gg, qq, doc := *g, q, *old.Page
			switch name {
			case "body-tamper":
				writeFixture(t, root, body.Path, append(bytes.Clone(raw), ' '))
				defer writeFixture(t, root, body.Path, raw)
			case "missing-authority":
				gg.StructuredSuccessors = nil
			case "ambiguous-authority":
				gg.StructuredSuccessors = []Reference{ref, ref}
			case "wrong-document":
				doc.Route = "/foreign/"
			case "wrong-package":
				qq.Package = "learn-docs-v1"
			case "wrong-sha":
				qq.SourceSHA = strings.Repeat("0", 64)
			}
			if err := bindSharedOwnerSource(root, &gg, qq, doc, successorValidation(root, nil)); err == nil {
				t.Fatal("unbound adopted source accepted")
			}
		})
	}
}

func TestSharedTranslationAdoptedBodyReattestationBootstrap(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, _, generation, _ := sharedRepresentationFixtureWithHomepage(t, false, true)
	g := mustGlobal(t, root)
	docs, raws, err := baseCurrentPackageDocuments(root, g, "site-v2-shell")
	if err != nil {
		t.Fatal(err)
	}
	var doc Document
	for _, d := range docs {
		if sharedTranslationOwner("site-v2-shell", d) {
			doc = d
		}
	}
	raw := raws[sharedTranslationPath]
	retained := mustSharedFixtureBytes(t, root, sharedTranslationPath)
	if bytes.Equal(raw, retained) || digest(raw) == digest(retained) {
		t.Fatal("adopted source regression requires distinct bodies")
	}
	old, err := sharedOwnerSource(doc, raw)
	if err != nil {
		t.Fatal(err)
	}
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell", AssetID: "source:" + sharedTranslationPath, Path: sharedTranslationPath, SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedProseConnectiveRule, Slots: connectiveIDs(old)}
	request := landSharedReattestationFixture(t, root, "tmp/bootstrap-request.json", q)
	p, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	input := landSharedReattestationFixture(t, root, "tmp/bootstrap-plan.json", p)
	if _, err := ApplySharedStructuredRepresentation(root, input, p.PriorIdentity, p.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	sealed := map[string][]byte{}
	for _, name := range []string{p.Receipt.Path, p.CurrentPath, input.Path, request.Path, generation.Path} {
		sealed[name] = mustSharedFixtureBytes(t, root, name)
	}
	parser := "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
	code := mustSharedFixtureBytes(t, root, parser)
	changed := append(bytes.Clone(code), []byte("\n// synthetic re-attestable implementation epoch\n")...)
	writeFixture(t, root, parser, changed)
	if _, err := InspectSharedStructuredRepresentation(root, input); err == nil || !installedRepresentationDependencyStaleSignal(err) {
		t.Fatal("ordinary reader must reject dependency stale", err)
	}
	rea, err := PlanSharedRepresentationReattestation(root, p.Receipt)
	if err != nil {
		t.Fatal("source-only bootstrap required dependency currentness", err)
	}
	a := rea.Authority
	if !rea.Eligible || rea.BaseCurrent || !reflect.DeepEqual(a.Added, []ShellRepresentationInput{}) || !reflect.DeepEqual(a.Removed, []ShellRepresentationInput{}) || len(a.Changes) != 1 {
		t.Fatal("not an exact dependency-only projection", rea)
	}
	if a.BaseReceipt != p.Receipt || a.BasePointer != (Reference{p.CurrentPath, digest(sealed[p.CurrentPath])}) || a.BaseIdentity != p.Authority.Identity || a.RepresentationIdentity != p.Authority.NewIdentity || !reflect.DeepEqual(a.Base, p.Authority) || !reflect.DeepEqual(a.OldInputs, p.Authority.Inputs) {
		t.Fatal("sealed owner/topology/request invariant changed")
	}
	change := a.Changes[0]
	if change.Old.Reference != (Reference{parser, digest(code)}) || change.Current.Reference != (Reference{parser, digest(changed)}) || !sameRepresentationMode(change.Old, change.Current) {
		t.Fatal("unexpected dependency change", change)
	}
	// Successful planning must not publish an authority or turn stale into PASS.
	if _, err := InspectSharedStructuredRepresentation(root, input); err == nil || !installedRepresentationDependencyStaleSignal(err) {
		t.Fatal("bootstrap cached/created currentness", err)
	}
	if _, err := os.Stat(pathJoin(root, rea.CurrentPath)); !os.IsNotExist(err) {
		t.Fatal("prospective bootstrap published selector", err)
	}
	if _, err := os.Stat(pathJoin(root, rea.Receipt.Path)); !os.IsNotExist(err) {
		t.Fatal("prospective bootstrap published receipt", err)
	}
	head := structuredSourceCurrent(sharedTranslationPath)
	headBytes := mustSharedFixtureBytes(t, root, head)
	for _, name := range []string{"body-tamper", "body-is-retained", "missing-source-head", "wrong-source-head", "base-head-mismatch"} {
		t.Run(name, func(t *testing.T) {
			switch name {
			case "body-tamper":
				writeFixture(t, root, "data/translation-source-body.html", append(bytes.Clone(raw), ' '))
				defer writeFixture(t, root, "data/translation-source-body.html", raw)
			case "body-is-retained":
				writeFixture(t, root, "data/translation-source-body.html", retained)
				defer writeFixture(t, root, "data/translation-source-body.html", raw)
			case "missing-source-head":
				if err := os.Remove(pathJoin(root, head)); err != nil {
					t.Fatal(err)
				}
				defer writeFixture(t, root, head, headBytes)
			case "wrong-source-head":
				writeFixture(t, root, head, []byte(`{"path":"data/foreign.json","sha256":"`+strings.Repeat("0", 64)+`"}`))
				defer writeFixture(t, root, head, headBytes)
			case "base-head-mismatch":
				writeFixture(t, root, p.CurrentPath, []byte(`{"path":"data/foreign.json","sha256":"`+strings.Repeat("0", 64)+`"}`))
				defer writeFixture(t, root, p.CurrentPath, sealed[p.CurrentPath])
			}
			if _, err := PlanSharedRepresentationReattestation(root, p.Receipt); err == nil {
				t.Fatal("source/base drift accepted by stale-independent bootstrap")
			}
		})
	}
	for _, foreign := range []struct{ pkg, path string }{{"site-v2-shell", "_content/index.md"}, {"learn-docs-v1", "_content/doc/index.html"}, {"tour", "tour/welcome.article"}, {"site-v2-shell", "data/arbitrary.html"}} {
		bad := p.Authority
		bad.Request.Package, bad.Request.Path = foreign.pkg, foreign.path
		bad.Request.AssetID = "source:" + foreign.path
		bad.Identity = ""
		bad.Identity = identity(bad)
		ref := sharedRepresentationReference(bad)
		landSharedReattestationFixture(t, root, ref.Path, bad)
		if _, err := PlanSharedRepresentationReattestation(root, ref); err == nil {
			t.Fatal("foreign Page base accepted", foreign)
		}
	}
	// Restoreability of each negative case and immutability of the installed
	// base are part of bootstrap, not a second apply or language judgment.
	if again, err := PlanSharedRepresentationReattestation(root, p.Receipt); err != nil || !reflect.DeepEqual(rea, again) {
		t.Fatal("bootstrap lost exact invariant after negative probes", err)
	}
	for name, b := range sealed {
		if got := mustSharedFixtureBytes(t, root, name); !bytes.Equal(got, b) {
			t.Fatal("sealed evidence mutated", name)
		}
	}
}

func TestSharedTranslationConnectiveLifecycle(t *testing.T) {
	testSharedTranslationConnectiveLifecycle(t, false)
}

func TestSharedTranslationAdoptedBodyLifecycle(t *testing.T) {
	testSharedTranslationConnectiveLifecycle(t, true)
}

func testSharedTranslationConnectiveLifecycle(t *testing.T, adopted bool) {
	t.Helper()
	done := contentidentity.BeginMemoization()
	defer done()
	root, _, generation, _ := sharedRepresentationFixtureWithHomepage(t, false, adopted)
	before, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	var asset StructuredAsset
	for _, a := range before.Assets {
		if a.Document != nil && a.Document.Path == sharedTranslationPath {
			asset = a
		}
	}
	if asset.Document == nil {
		t.Fatal("translation owner absent")
	}
	g := mustGlobal(t, root)
	_, raws, err := baseCurrentPackageDocuments(root, g, "site-v2-shell")
	if err != nil {
		t.Fatal(err)
	}
	raw := raws[sharedTranslationPath]
	retained := mustSharedFixtureBytes(t, root, sharedTranslationPath)
	if adopted && bytes.Equal(retained, raw) {
		t.Fatal("regression requires different logical/adopted source bytes")
	}
	old, err := sharedOwnerSource(*asset.Document, raw)
	if err != nil {
		t.Fatal(err)
	}
	ids := connectiveIDs(old)
	wantCount := 1
	if adopted {
		wantCount = 2
	}
	if len(ids) != wantCount {
		t.Fatal("fixture source heading", ids)
	}
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell", AssetID: "source:" + sharedTranslationPath, Path: sharedTranslationPath, SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedProseConnectiveRule, Slots: ids}
	request := landSharedReattestationFixture(t, root, "tmp/connective-request.json", q)
	plan, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal("registered consumed translation owner", err)
	}
	if plan.Authority.Request.SourceSHA != digest(raw) || plan.Authority.Old.SourceSHA != digest(raw) {
		t.Fatal("prospective used retained logical bytes")
	}
	input := landSharedReattestationFixture(t, root, "tmp/connective-plan.json", plan)
	if _, err := ApplySharedStructuredRepresentation(root, input, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	installed, err := InspectSharedStructuredRepresentation(root, input)
	if err != nil || !installed.AlreadyCurrent || installed.Applied || installed.Mutation != "none" {
		t.Fatal("same-plan post-apply inspection", installed, err)
	}
	if adopted {
		// The selector requires raw bytes matching the projected Document.
		// The public reader must obtain those bytes from the adopted source.
		docs, _, err := baseCurrentPackageDocuments(root, g, "site-v2-shell")
		if err != nil {
			t.Fatal(err)
		}
		stale := map[string][]byte{}
		for k, v := range raws {
			stale[k] = v
		}
		stale[sharedTranslationPath] = retained
		if _, _, err := selectSharedStructuredDocuments(root, g, "site-v2-shell", docs, stale); err == nil || !strings.Contains(err.Error(), "shared representation identity/scope mismatch") {
			t.Fatal("retained source was accepted as the adopted body", err)
		}
		_, selected, err := CurrentPackageDocuments(root, g, "site-v2-shell")
		if err != nil || !bytes.Equal(selected[sharedTranslationPath], raw) {
			t.Fatal("installed selector retained wrong owner bytes", err)
		}
	}
	after, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range after.Assets {
		if a.ID == q.AssetID {
			if a.State != "generation-required" || a.Assessment == nil || a.Assessment.Classification != "affected" || a.Assessment.RepresentationSuccessor == nil || *a.Assessment.RepresentationSuccessor != plan.Receipt {
				t.Fatal("translation not affected", a)
			}
		} else {
			prior := before.Assets[i]
			// The existing planner marks unaffected work as context-only when
			// an exact delta exists; this is not a reopened language asset.
			if prior.Assessment == nil && prior.State == "generation-required" && a.State == "context-only" {
				a.State = prior.State
			}
			if !reflect.DeepEqual(a, prior) {
				t.Fatal("unrelated asset changed", a.ID)
			}
		}
	}
	if !reflect.DeepEqual(after.Expected, []string{asset.TargetPath}) {
		t.Fatal("nonexact Expected", after.Expected)
	}
	if adopted {
		head := structuredSourceCurrent(sharedTranslationPath)
		headBytes := mustSharedFixtureBytes(t, root, head)
		for _, name := range []string{"body-tamper", "body-is-retained", "missing-source-head", "wrong-source-head"} {
			t.Run(name, func(t *testing.T) {
				switch name {
				case "body-tamper":
					writeFixture(t, root, "data/translation-source-body.html", append(bytes.Clone(raw), ' '))
					defer writeFixture(t, root, "data/translation-source-body.html", raw)
				case "body-is-retained":
					writeFixture(t, root, "data/translation-source-body.html", retained)
					defer writeFixture(t, root, "data/translation-source-body.html", raw)
				case "missing-source-head":
					if err := os.Remove(pathJoin(root, head)); err != nil {
						t.Fatal(err)
					}
					defer writeFixture(t, root, head, headBytes)
				case "wrong-source-head":
					writeFixture(t, root, head, []byte(`{"path":"data/foreign.json","sha256":"`+strings.Repeat("0", 64)+`"}`))
					defer writeFixture(t, root, head, headBytes)
				}
				if _, err := InspectSharedStructuredRepresentation(root, input); err == nil {
					t.Fatal("source authority drift accepted")
				}
				if _, err := PlanStructuredAssets(root, sharedFixtureLocale); err == nil {
					t.Fatal("source authority drift reached structured plan")
				}
			})
		}
	}
	// No FAILED finding, synthetic integration authority or replacement text
	// was supplied. Current source and consumed Generation are independently bound.
	writeFixture(t, root, sharedTranslationPath, append(bytes.Clone(raw), ' '))
	if _, err := PlanStructuredAssets(root, sharedFixtureLocale); err == nil {
		t.Fatal("source drift accepted")
	}
}
