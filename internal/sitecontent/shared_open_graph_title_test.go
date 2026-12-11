package sitecontent

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func TestSharedOpenGraphTitleSurface004(t *testing.T) {
	root := repositoryRoot(t)
	raw := mustSharedFixtureBytes(t, root, "_content/site.tmpl")
	previous := Reference{SharedRepresentationRoot + "receipts/267dcc42ec34b85435b06fbeae10b3f495a05abf3a1c5b24dec798003bb7dd51.json", "b23f992f3c55b235178d8d8a8112814bc7eb5e510fd9f09d4b5b3d505522506d"}
	var receipt SharedRepresentationSuccessor
	if err := readReference(root, previous, &receipt); err != nil {
		t.Fatal(err)
	}
	old := receipt.New
	consumed := Reference{"data/locale-language/zh-CN/structured-generation/57c34bab32304965ea1c5f06edf76c665beb1a4a4e86087e9eee7742e1a5b205.json", "a09ebf34dab0b022bbe640df46d8a5db10875a72b47b060a07f030e8d797bd20"}
	generation, files, _, err := sharedRepresentationConsumedGeneration(root, consumed, newClosureValidation(root))
	if err != nil {
		t.Fatal("historical consumed Generation", err)
	}
	accepted := false
	for _, asset := range generation.Plan.Assets {
		if asset.ID == "source:_content/site.tmpl" && asset.Document != nil {
			accepted = reflect.DeepEqual(*asset.Document, sharedRepresentationDocument(receipt)) && len(files[asset.TargetPath]) > 0
		}
	}
	if !accepted {
		t.Fatal("expected persisted Generation to bind the existing owner and Document")
	}
	frame, anchor, err := sharedOpenGraphTitleFrame(old, raw)
	if err != nil || frame == nil || len(old.Slots) != 78 || frame.Unit.Source != "The Go Programming Language" || len(frame.Unit.Protected) != 0 {
		t.Fatal("exact previously frozen metadata suffix", frame, err)
	}
	for _, ids := range [][]string{nil, {frame.Unit.ID}, {anchor, anchor}} {
		if _, _, err := sharedRepresentationRuleDelta(old, raw, ids, SharedOpenGraphTitleRule); err == nil {
			t.Fatal("unexpected selector admitted", ids)
		}
	}
	next, releases, err := sharedRepresentationRuleDelta(old, raw, []string{anchor}, SharedOpenGraphTitleRule)
	if err != nil || len(releases) != 0 || len(next.Slots) != 79 {
		t.Fatal("exact additive topology", releases, err)
	}
	preserved := []ShellLanguageSlot{}
	values := map[string]string{}
	for _, slot := range next.Slots {
		values[slot.Unit.ID] = slot.Unit.Source
		if slot.Unit.ID != frame.Unit.ID {
			preserved = append(preserved, slot)
		}
	}
	if !reflect.DeepEqual(preserved, old.Slots) {
		t.Fatal("old slots changed")
	}
	if _, _, err := sharedRepresentationRuleDelta(*next, raw, []string{anchor}, SharedOpenGraphTitleRule); err == nil {
		t.Fatal("already editable suffix admitted")
	}
	successor := SharedRepresentationSuccessor{Request: SharedRepresentationRequest{Rule: SharedOpenGraphTitleRule, Slots: []string{anchor}}, Old: old, New: *next, Released: releases}
	if err := checkSharedSentencePunctuation(successor, raw); err != nil {
		t.Fatal(err)
	}
	successor.Identity = identity(successor)
	doc := sharedRepresentationDocument(successor)
	round, err := reconstructAuthorityStructuredRepresentation(doc, raw, values)
	if err != nil || !bytes.Equal(round, raw) {
		t.Fatal("source round-trip", err)
	}
	const localized = "Go 编程语言"
	values[frame.Unit.ID] = localized
	got, err := reconstructAuthorityStructuredRepresentation(doc, raw, values)
	want := append(bytes.Clone(raw[:frame.Unit.Start]), []byte(localized)...)
	want = append(want, raw[frame.Unit.End:]...)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("only the metadata suffix may change", err)
	}
	for _, bad := range []string{`unsafe" value`, `unsafe {{.URL}}`, "<script>unsafe</script>"} {
		values[frame.Unit.ID] = bad
		if _, err := reconstructAuthorityStructuredRepresentation(doc, raw, values); err == nil {
			t.Fatal("attribute syntax accepted", bad)
		}
	}
	delete(values, frame.Unit.ID)
	legacy, err := reconstructAuthorityStructuredRepresentation(sharedRepresentationDocument(receipt), raw, values)
	if err != nil || !bytes.Equal(legacy, raw) {
		t.Fatal("old frozen representation changed", err)
	}
}

func TestSharedOpenGraphTitleRejectsNonMirror(t *testing.T) {
	for _, tag := range []string{
		`<meta name="og:title" content="{{if .Title}} - Unrelated title{{end}}">`,
		`<meta name="og:description" content="{{if .Title}} - Matching title{{end}}">`,
		`<meta name="og:title" content='{{if .Title}} - Matching title{{end}}'>`,
		`<!-- <meta name="og:title" content="{{if .Title}} - Matching title{{end}}"> -->`,
	} {
		raw := []byte("<head>" + tag + "<title>{{if .Title}} - Matching title{{end}}</title></head>\n")
		old, err := ExtractShellLanguageSource("_content/site.tmpl", raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := sharedRepresentationRuleDelta(*old, raw, []string{old.Slots[0].Unit.ID}, SharedOpenGraphTitleRule); err == nil {
			t.Fatal("non-mirror admitted", tag)
		}
	}
}

func TestSharedOpenGraphTitleLifecycle(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, _, consumed, _ := sharedRepresentationFixture(t)
	const path = "_content/site.tmpl"
	raw := mustSharedFixtureBytes(t, root, path)
	old, err := ExtractShellLanguageSource(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	_, anchor, err := sharedOpenGraphTitleFrame(*old, raw)
	if err != nil || anchor == "" {
		t.Fatal("missing source anchor", err)
	}
	request := landSharedReattestationFixture(t, root, "data/og-title-request.json", SharedRepresentationRequest{
		Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell",
		AssetID: "source:" + path, Path: path, SourceSHA: digest(raw), PreviousIdentity: identity(*old),
		Generation: consumed, Rule: SharedOpenGraphTitleRule, Slots: []string{anchor},
	})
	plan, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	reviewed := landSharedReattestationFixture(t, root, "data/og-title-plan.json", plan)
	if _, err := InspectSharedStructuredRepresentation(root, reviewed); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplySharedStructuredRepresentation(root, reviewed, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	current, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(current.Expected, []string{"locales/" + sharedFixtureLocale + "/structured/" + path}) {
		t.Fatal("unrelated asset entered generation scope", current.Expected)
	}
}
