package sitecontent

import (
	"bytes"
	"strings"
	"testing"
)

func TestCurrentRevisionSourceRoleAndContinuousEdit(t *testing.T) {
	source := []byte("# Example\n\n" +
		"```go\npackage p\nfunc check() int {\n name := 1\n // Check the result with a name, then return.\n // Return the variable name.\n return name\n}\n```\n")
	a, raw, _ := surfaceLexicalFixture(t, "_content/doc/current-role.md", source)
	projection, _, err := a.CurrentRevisionProjection(a, []byte(raw), source)
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := a.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	codec := decoder.(*surfacePageTransport)
	var occurrence surfaceTransportPart
	for _, p := range codec.Parts {
		if p.Comment > 0 && p.Value == "name" && p.End != "" {
			if occurrence.Token != "" {
				t.Fatal("actual variable reference was released")
			}
			occurrence = p
		}
	}
	if occurrence.Token == "" {
		t.Fatal("source-selected nominal occurrence missing")
	}
	edit := func(raw, old, new string) string {
		return strings.Replace(raw, occurrence.Token+old+occurrence.End, occurrence.Token+new+occurrence.End, 1)
	}
	first := edit(projection.Template, "name", "試験")
	got, err := decoder.Restore(first)
	want := bytes.Replace(source, []byte("with a name,"), []byte("with a 試験,"), 1)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("first exact edit: %v", err)
	}
	next, _, err := a.CurrentRevisionProjection(decoder, []byte(first), want)
	if err != nil {
		t.Fatal(err)
	}
	nextDecoder, err := a.ReadSurfaceTransportProjection(next.Codec)
	if err != nil {
		t.Fatal(err)
	}
	second := edit(next.Template, "試験", "exemple")
	got, err = nextDecoder.Restore(second)
	want = bytes.Replace(want, []byte("試験"), []byte("exemple"), 1)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("second exact edit: %v", err)
	}
	// A later independent Surface reopen uses the same source-owned mapping;
	// it may edit its exact newly authorized prose while preserving the QC
	// comment and all code identities.
	inventory, _, err := a.SurfaceTransportProjection(nextDecoder, []byte(second), nil)
	if err != nil {
		t.Fatal(err)
	}
	region := ""
	for _, r := range inventory.Available {
		if r.Kind == "ordinary-prose" && strings.Contains(r.Preview, "Example") {
			region = r.ID
			break
		}
	}
	if region == "" {
		t.Fatal("missing ordinary Surface source region")
	}
	surface, _, err := a.SurfaceTransportProjection(nextDecoder, []byte(second), []string{region})
	if err != nil {
		t.Fatal(err)
	}
	surfaceDecoder, err := a.ReadSurfaceTransportProjection(surface.Codec)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := surfaceDecoder.Restore(strings.Replace(surface.Template, "Example", "Fixture", 1))
	if err != nil || !bytes.Equal(restored, bytes.Replace(want, []byte("# Example"), []byte("# Fixture"), 1)) {
		t.Fatalf("current revision to exact Surface edit: %v", err)
	}
	for _, bad := range []string{
		strings.Replace(second, occurrence.Token, "", 1),
		edit(second, "exemple", "name()"),
		strings.Replace(second, "⟦P0⟧", "", 1),
	} {
		if _, err := nextDecoder.Restore(bad); err == nil {
			t.Fatal("illegal current editor output accepted")
		}
	}
}

func TestCurrentTeachingNominalRoleSourceGrammar(t *testing.T) {
	for _, tc := range []struct {
		body, word string
		want       bool
	}{
		{"Check with a label, then return.", "label", true},
		{"The parser takes region tags as input.", "region", true},
		{"A map to associate keys with values.", "keys", true},
		{"A map to associate keys with values.", "values", true},
		{"Get a record for each key.", "key", true},
		{"A slice of message variants.", "variants", true},
		{"the audit entry prefix and a flag", "audit", true},
		{"Request greeting records for the people.", "records", true},
		{"Preserve data from returned results.", "results", true},
		{"Return the variable name.", "name", false},
		{"Call name().", "name", false},
		{"For the value of name, call name().", "name", false},
		{"Return rows, using Scan.", "rows", false},
		{"Use name as the output variable.", "name", false},
		{"Check with a string, then return.", "string", false},
	} {
		at := strings.Index(tc.body, tc.word)
		if got := currentTeachingNominalRole(tc.body, at, at+len(tc.word)); got != tc.want {
			t.Errorf("%q/%s: role=%t want=%t", tc.body, tc.word, got, tc.want)
		}
	}
}

func TestCurrentRevisionOpaqueParentSurfaceContinuation(t *testing.T) {
	source := []byte("# Example\n\nFirst paragraph.\n\nSecond paragraph.\n")
	a, raw, _ := surfaceLexicalFixture(t, "_content/doc/current-opaque-parent.md", source)
	pieces, err := protectionPieces(a.Document.Units[0])
	if err != nil {
		t.Fatal(err)
	}
	var left, right string
	for i, piece := range pieces {
		if piece.token == nil && piece.text == "First paragraph." && i > 0 && i+1 < len(pieces) {
			left, right = pieces[i-1].text, pieces[i+1].text
		}
	}
	if left == "" || right == "" {
		t.Fatal("missing source-owned parent boundaries")
	}
	const parent = "⟦GTI18N_BRIDGE_fixture⟧"
	text := strings.Replace(raw, left+"First paragraph."+right, left+parent+right, 1)
	if text == raw {
		t.Fatal("fixture did not seal parent")
	}
	_, tokens, err := a.ProtectedInput(nil)
	if err != nil {
		t.Fatal(err)
	}
	old := &approvedOrdinaryBridge{old: a, text: text, tokens: append(tokens, parent), parentToken: parent, parent: "First paragraph.", left: left, right: right}
	current, _, err := a.CurrentRevisionProjection(old, []byte(text), source)
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := a.ReadSurfaceTransportProjection(current.Codec)
	if err != nil {
		t.Fatal(err)
	}
	inventory, _, err := a.SurfaceTransportProjection(decoder, []byte(current.Template), nil)
	if err != nil {
		t.Fatal(err)
	}
	var region string
	for _, r := range inventory.Available {
		if strings.Contains(r.Preview, "First paragraph.") {
			t.Fatal("opaque parent acquired unproved child edit scope")
		}
		if r.Kind == "ordinary-prose" && strings.Contains(r.Preview, "Second paragraph.") {
			region = r.ID
		}
	}
	if region == "" {
		t.Fatal("unrelated current source prose missing")
	}
	projection, _, err := a.SurfaceTransportProjection(decoder, []byte(current.Template), []string{region})
	if err != nil {
		t.Fatal(err)
	}
	bounded, err := a.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(projection.Template, "Second paragraph.", "Fixture paragraph.", 1)
	want := bytes.Replace(source, []byte("Second paragraph."), []byte("Fixture paragraph."), 1)
	got, err := bounded.Restore(edited)
	if err != nil || !bytes.Equal(bridgeEOF(got), want) {
		t.Fatal("exact Surface successor with opaque parent", err)
	}
	following, _, err := a.CurrentRevisionProjection(bounded, []byte(edited), want)
	if err != nil {
		t.Fatal(err)
	}
	followingDecoder, err := a.ReadSurfaceTransportProjection(following.Codec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := followingDecoder.Restore(strings.Replace(following.Template, parent, "unsafe", 1)); err == nil {
		t.Fatal("future ordinary edit opened opaque parent")
	}
}
