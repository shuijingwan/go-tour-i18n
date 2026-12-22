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

const qc033FixtureUnit = "5b475205acbf5bd75bf05d04a110ff6d39bbc4e6b377943170aa2151ce86bed8"

func TestQC033InlineWhitespaceProjection(t *testing.T) {
	root := repositoryRoot(t)
	read := func(path string) []byte { return mustReadFixture(t, root, path) }
	sealed := func(ref i18n.GlossaryArchiveReference) []byte {
		t.Helper()
		b := read(ref.Path)
		if digest(b) != ref.SHA256 {
			t.Fatal("immutable reference drift", ref.Path)
		}
		return b
	}
	decode := func(b []byte, value any) {
		t.Helper()
		if err := json.Unmarshal(b, value); err != nil {
			t.Fatal(err)
		}
	}
	var receipt i18n.QualityCheckSurfaceReopen
	decode(sealed(i18n.GlossaryArchiveReference{
		Path: "data/quality-check-reopens/zh-CN/learn-docs-qc032-ws1-bridge-001.json", SHA256: "b015268966939a76fc29196759d3041959972282795cfce2179feed610f9c22f",
	}), &receipt)
	var snapshot i18n.QualityCheckSnapshotManifest
	decode(read("data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-033/manifest.json"), &snapshot)
	unit := snapshot.Units[8]
	if unit.UnitID != qc033FixtureUnit {
		t.Fatal("wrong QC033 index 9")
	}
	candidate := sealed(i18n.GlossaryArchiveReference{Path: unit.CandidatePath, SHA256: unit.CandidateSHA256})
	source := sealed(i18n.GlossaryArchiveReference{Path: unit.SourcePath, SHA256: unit.SourceSHA256})
	d, err := ParseWorkflowDocument(Source{Path: unit.SourcePath, Kind: "page", Route: "/doc/tutorial/getting-started", SHA256: unit.SourceSHA256}, source, unit.Index)
	if err != nil || d.Units[0].ID != unit.UnitID {
		t.Fatal("exact Page fixture", err)
	}
	var origin i18n.SameUnitBridgeBinding
	var prior i18n.QualityCheckSnapshotUnit
	for _, b := range receipt.SameUnitBridge.Bindings {
		if b.UnitID == unit.UnitID {
			origin = b
		}
	}
	for _, u := range receipt.Units {
		if u.UnitID == unit.UnitID {
			prior = u.Snapshot
		}
	}
	members, err := i18n.ReadTransportBundle(sealed(origin.Archive), i18n.TranslationUnitGenerationBundleMaxFiles, i18n.TranslationUnitGenerationBundleMaxBytes)
	if err != nil || digest(members[origin.TransportMember]) != origin.TransportSHA256 {
		t.Fatal("exact WS1 archive", err)
	}
	var codec struct {
		Repairs []i18n.StructuralWhitespaceRepair `json:"repairs"`
	}
	decode(members[origin.TransportMember], &codec)
	a := PageAdapter{*d, source}
	old, baseline, err := a.BridgeWhitespaceRevision(members["formal/whitespace-attempt/origin-raw.article"], sealed(i18n.GlossaryArchiveReference{Path: prior.CandidatePath, SHA256: prior.CandidateSHA256}), codec.Repairs)
	if err != nil || !bytes.Equal(baseline, []byte(origin.Template)) {
		t.Fatal("exact WS1 bridge reproduction", err)
	}
	raw := read("data/retranslation-runs/zh-CN/" + unit.SelectedBatchID + "/raw-responses/" + unit.UnitID + ".article")
	p := old.(*whitespaceOrdinaryBridge)
	adapter, projected, err := p.ProjectQC033InlineWhitespace(raw, candidate)
	if err != nil {
		t.Fatal(err)
	}
	got, err := adapter.Restore(string(projected))
	if err != nil || !bytes.Equal(got, candidate) {
		t.Fatal("projected baseline changed the reviewed candidate", err)
	}
	_, oldTokens, _ := p.ProtectedInput(nil)
	_, tokens, _ := adapter.ProtectedInput(nil)
	if !reflect.DeepEqual(oldTokens, tokens) {
		t.Fatal("protected token inventory changed")
	}
	for _, token := range tokens {
		if bytes.Count(projected, []byte(token)) != 1 {
			t.Fatal("token is not unique", token)
		}
	}

	exact := map[string]bool{"⟦P13⟧": true, "⟦P67⟧": true, "⟦P89⟧": true, "⟦P92⟧": true, "⟦P116⟧": true, "⟦P153⟧": true, "⟦P170⟧": true}
	_, expansions, err := expandPageBoundaryTokens(p.page.Document.Units[0], raw)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	removed := bytes.Clone(projected)
	var wantAll bytes.Buffer
	cursor := 0
	for _, e := range expansions {
		token := e.piece.token
		if exact[token.Token] || token.Token == "⟦P69⟧" {
			wantAll.Write(candidate[cursor:e.restoredAt])
			cursor = e.restoredAt + len(token.Raw)
		}
		if !exact[token.Token] {
			continue
		}
		seen++
		control := []byte(token.Token + token.Raw)
		if bytes.Count(projected, control) != 1 {
			t.Fatal("finding interval not exposed exactly once", token.Token)
		}
		removed = bytes.Replace(removed, control, []byte(token.Token), 1)
		edited := bytes.Replace(projected, control, []byte(token.Token), 1)
		got, err := adapter.Restore(string(edited))
		before := e.restoredAt
		want := append(bytes.Clone(candidate[:before]), candidate[before+len(token.Raw):]...)
		if token.Token == "⟦P67⟧" {
			const gap = "<a href=\"/doc/modules/managing-dependencies#naming_module\">\n            "
			want = bytes.Replace(want, []byte(gap), []byte(strings.TrimRight(gap, "\n ")), 1)
		}
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("deletion changed bytes outside finding interval", token.Token, err)
		}
	}
	if seen != 7 || !bytes.Equal(removed, raw) {
		t.Fatal("projection changed protected token order or unrelated bytes")
	}
	wantAll.Write(candidate[cursor:])
	got, err = adapter.Restore(string(removed))
	if err != nil || !bytes.Equal(got, wantAll.Bytes()) || !bytes.Contains(got, []byte("Go\n      模块参考")) {
		t.Fatal("selected 088 decoder changed bytes outside the seven gaps", err)
	}
	legacy, err := p.Restore(string(removed))
	if err != nil || !bytes.Equal(legacy, candidate) || bytes.Equal(legacy, got) {
		t.Fatal("fixture must distinguish the original WS1 decoder from the selected 088 decoder", err)
	}
	t.Run("accepted ordinary continuation", func(t *testing.T) {
		reviewed := read("data/retranslation-runs/zh-CN/chatgpt-zh-CN-088/candidates/" + unit.UnitID + ".article")
		if !bytes.Equal(bridgeEOF(got), reviewed) {
			t.Fatal("accepted historical candidate differs from the proved formatting response")
		}
		projection, _, err := a.CurrentRevisionProjection(adapter, removed, reviewed)
		if err != nil {
			t.Fatal(err)
		}
		decoder, err := a.ReadSurfaceTransportProjection(projection.Codec)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := decoder.Restore(projection.Template)
		if err != nil || !bytes.Equal(bridgeEOF(actual), reviewed) {
			t.Fatal("ordinary current codec changed accepted formatting", err)
		}
		_, currentTokens, err := decoder.ProtectedInput(nil)
		if err != nil || len(currentTokens) < len(oldTokens) || !reflect.DeepEqual(currentTokens[:len(oldTokens)], oldTokens) {
			t.Fatal("ordinary editor changed the protected source token inventory", err)
		}
		edited := strings.Replace(projection.Template, "其他教程", "其他资料", 1)
		actual, err = decoder.Restore(edited)
		if edited == projection.Template || err != nil || !bytes.Equal(bridgeEOF(actual), bytes.Replace(reviewed, []byte("其他教程"), []byte("其他资料"), 1)) {
			t.Fatal("ordinary language edit did not preserve the accepted formatting", err)
		}
		if _, _, err := a.CurrentRevisionProjection(adapter, removed, candidate); err == nil {
			t.Fatal("accepted historical decoder allowed the wrong predecessor baseline")
		}
		if _, err := decoder.Restore(strings.Replace(projection.Template, "⟦P13⟧", "", 1)); err == nil {
			t.Fatal("ordinary editor allowed deletion of a retained formatting token")
		}
	})
	for name, bad := range map[string]string{
		"remove token":         strings.Replace(string(projected), "⟦P14⟧", "", 1),
		"duplicate token":      strings.Replace(string(projected), "⟦P14⟧", "⟦P14⟧⟦P14⟧", 1),
		"reorder tokens":       strings.NewReplacer("⟦P14⟧", "⟦P15⟧", "⟦P15⟧", "⟦P14⟧").Replace(string(projected)),
		"Han–Latin whitespace": strings.Replace(string(projected), "⟦P156⟧", "", 1),
		"attribute and URL":    strings.Replace(string(projected), "⟦P14⟧", "<a href=\"https://example.test\">", 1),
		"code":                 strings.Replace(string(projected), "⟦P159⟧", "<code>changed</code>", 1),
		"block boundary":       strings.Replace(string(projected), "⟦P16⟧", "", 1),
		"partial whitespace":   strings.Replace(string(projected), "⟦P13⟧\n  ", "⟦P13⟧\n ", 1),
		"unrelated prose":      strings.Replace(string(projected), "其他教程", "教程", 1),
	} {
		if _, err := adapter.Restore(bad); bad == string(projected) || err == nil {
			t.Fatal("scope or token violation accepted", name)
		}
	}
}

func TestQC033InlineWhitespaceBundleReadonly(t *testing.T) {
	if os.Getenv("GO_TOUR_QC033_INLINE_READONLY") != "1" {
		t.Skip("explicit readonly check against the local unconsumed 088 manifest")
	}
	root := repositoryRoot(t)
	catalog := func() *i18n.Catalog {
		t.Helper()
		c, err := i18n.BuildSourceCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
			t.Fatal(err)
		}
		AttachIntegratedSurfaceAuthority(c)
		if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
			t.Fatal(err)
		}
		return c
	}
	// The Go constructor returns bytes in memory. No CLI or publisher runs.
	zip, m, err := i18n.ExportTranslationUnitGenerationBundle(root, catalog(), i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: "chatgpt-zh-CN-088"})
	if err != nil {
		t.Fatal(err)
	}
	checked, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, catalog(), zip)
	if err != nil || !reflect.DeepEqual(checked, m) || len(m.ExpectedOutputs) != 1 || m.ExpectedOutputs[0].UnitID != qc033FixtureUnit {
		t.Fatal("independent current-check did not reproduce the exact single-output Bundle", err)
	}
}
