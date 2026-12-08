package sitecontent

import (
	"bytes"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestQCTeachingNounSourceProof(t *testing.T) {
	for _, tc := range []struct {
		body, word string
		want       bool
	}{
		{"Create a packet using a random format.", "packet", true},
		{"the Receive function to get a record for each name.", "record", true},
		{"In the map, associate the retrieved record with", "record", true},
		{"Request a greeting packet.", "packet", true},
		{"If no error was returned, print the returned record", "record", true},
		{"Use the variable packet.", "packet", false},
		{"Create a packet using a packet format.", "packet", false},
		{"Create a string using a random format.", "string", false},
		{"Create a nil using a random format.", "nil", false},
		{"the Receive function to get a record for each name.", "name", false},
		{"Return packet.", "packet", false},
	} {
		t.Run(tc.body+"/"+tc.word, func(t *testing.T) {
			start := strings.Index(tc.body, tc.word)
			if got := qcTeachingNounOccurrence(tc.body, start, start+len(tc.word)); got != tc.want {
				t.Fatalf("proof=%v want=%v", got, tc.want)
			}
		})
	}
}

func TestQCTeachingProjectionOtherScripts(t *testing.T) {
	source := []byte("# Example\n\n" + "```go\npackage p\nfunc reply() int {\n packet := 1\n // Create a packet using a random format.\n // Return the variable packet.\n return packet\n}\n```\n")
	for _, tc := range []struct{ locale, word string }{{"fr-FR", "paquet"}, {"ja-JP", "パケット"}} {
		t.Run(tc.locale, func(t *testing.T) {
			a, raw, legacy := surfaceLexicalFixture(t, "_content/doc/qc-teaching.md", source)
			for _, r := range legacy.Available {
				if r.Kind == "qc-teaching-noun" || r.Kind == "qc-teaching-body" {
					t.Fatal("historical discovery changed")
				}
			}
			disc, _, err := a.surfaceTransportProjectionWithQC(a, []byte(raw), nil, true)
			if err != nil {
				t.Fatal(err)
			}
			var regions []string
			for _, r := range disc.Available {
				if r.Kind == "qc-teaching-body" {
					if r.Preview != "Create a packet using a random format." {
						t.Fatal("unexpected body", r.Preview)
					}
					regions = append(regions, r.ID)
				}
				if r.Kind == "qc-teaching-noun" {
					if r.Preview != "packet" {
						t.Fatal("unexpected atom", r.Preview)
					}
					regions = append(regions, r.ID)
				}
			}
			if len(regions) != 2 {
				t.Fatalf("expected body and atom, got %d", len(regions))
			}
			projection, _, err := a.BridgeQCTeachingProjection(a, []byte(raw), source, regions)
			if err != nil {
				t.Fatal(err)
			}
			dec, err := a.ReadSurfaceTransportProjection(projection.Codec)
			if err != nil {
				t.Fatal(err)
			}
			got, err := dec.Restore(projection.Template)
			if err != nil || !bytes.Equal(got, source) {
				t.Fatal("exact baseline", err)
			}
			edit := projection.Template
			changes := 0
			for _, part := range dec.(*surfacePageTransport).Parts {
				if part.Comment > 0 && part.End != "" && part.Value == "packet" {
					edit = strings.Replace(edit, part.Token+part.Value+part.End, part.Token+tc.word+part.End, 1)
					changes++
				}
			}
			if changes != 1 {
				t.Fatal("exactly one proved atom expected", changes)
			}
			got, err = dec.Restore(edit)
			want := bytes.Replace(source, []byte("Create a packet"), []byte("Create a "+tc.word), 1)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("edit/code identity mismatch", err)
			}
			if err := a.Validate(got, &i18n.Glossary{}); err != nil {
				t.Fatal("validator", err)
			}
			next, nextRaw, _, err := a.BridgeSurfaceRevision(dec, []byte(edit), got)
			if err != nil {
				t.Fatal("SUCCESSOR_COMPOSITION", err)
			}
			inverse, err := next.Restore(string(nextRaw))
			if err != nil || !bytes.Equal(bridgeEOF(inverse), bridgeEOF(got)) {
				t.Fatal("successor inverse", err)
			}
			t.Log("SUCCESSOR_COMPOSITION=PASS")
			later, _, err := a.SurfaceTransportProjection(dec, []byte(edit), nil)
			if err != nil {
				t.Fatal("later discovery", err)
			}
			var region string
			for _, r := range later.Available {
				if strings.HasPrefix(r.Kind, "qc-teaching-") {
					t.Fatal("later Surface inherited old QC grant")
				}
				if r.Kind == "exact-prose" && region == "" {
					region = r.ID
				}
			}
			if region == "" {
				t.Fatal("later independent region missing")
			}
			fresh, _, err := a.SurfaceTransportProjection(dec, []byte(edit), []string{region})
			if err != nil {
				t.Fatal("later Surface projection", err)
			}
			freshDecoder, err := a.ReadSurfaceTransportProjection(fresh.Codec)
			if err != nil {
				t.Fatal(err)
			}
			got2, err := freshDecoder.Restore(fresh.Template)
			if err != nil || !bytes.Equal(bridgeEOF(got2), bridgeEOF(got)) {
				t.Fatal("later Surface inverse", err)
			}
			if len(fresh.Editable) != 1 || fresh.Editable[0] != region || strings.Contains(fresh.Template, tc.word) {
				t.Fatal("old QC scope leaked")
			}
			t.Log("INDEPENDENT_SURFACE_SUCCESSOR=PASS")

			for _, part := range dec.(*surfacePageTransport).Parts {
				if part.End == "" {
					if _, err := dec.Restore(strings.Replace(edit, part.Token, "", 1)); err == nil {
						t.Fatal("opaque boundary removal accepted", part.Token)
					}
				}
			}
		})
	}
}
