package sitecontent

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const wsBridgeSource = "# Fixture\n\nThis prose wraps\n    before `API` and [link](https://example.test).\n\nAnother sentence.\n\n```go\n//go:generate echo keep\nconst value = \"opaque\"\n```\n"

const wsBridgeTeaching = "\n```go\nfunc reply() int {\n a := 1\n // Send the record as a response using reply.\n return a\n}\n```\n"

const wsBridgeLaterParagraph = "\nThis second paragraph wraps\n        before <em>kept</em> markup.\n"

func whitespaceTeachingFixture(t *testing.T) (PageAdapter, []byte) {
	t.Helper()
	a, raw := whitespacePageFixture(t, wsBridgeSource+wsBridgeLaterParagraph+wsBridgeTeaching, "_content/doc/whitespace.md")
	raw = bytes.Replace(raw, []byte("Send the record as "), []byte("将记录作为 "), 1)
	raw = bytes.Replace(raw, []byte(" response using "), []byte(" 响应返回，并调用 "), 1)
	return a, raw
}

func TestWhitespaceBridgeTrappedTeachingAtom(t *testing.T) {
	a, raw := whitespaceTeachingFixture(t)
	original, err := a.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	repairs, _, err := a.InspectStructuralWhitespace(raw)
	if err != nil {
		t.Fatal(err)
	}
	var reviewed bytes.Buffer
	pos := 0
	for _, r := range repairs {
		reviewed.Write(original[pos:r.Start])
		pos = r.End
	}
	reviewed.Write(original[pos:])
	trapped := ""
	pieces, err := protectionPieces(a.Document.Units[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pieces {
		if p.token != nil && p.token.Raw == "a" {
			owner, unique := bridgeFormattingOwner(a.Document, p)
			if unique && strings.Contains(owner.Locator, "#teaching-comment:") {
				trapped = p.token.Token
			}
		}
	}
	if trapped == "" || !bytes.Contains(raw, []byte(trapped)) {
		t.Fatal("fixture article is not a protected source atom")
	}
	decoder, template, err := a.BridgeWhitespaceRevision(raw, reviewed.Bytes(), repairs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(template, []byte("作为 a 响应")) {
		t.Fatal("trapped grammatical source atom stayed opaque")
	}
	if bytes.Contains(template, []byte("reply")) {
		t.Fatal("technical comment identity became editable")
	}
	if _, err := a.Restore(string(template)); err == nil {
		t.Fatal("canonical Page decoder acquired private bridge representation")
	}
	private := decoder.(*whitespaceOrdinaryBridge)
	technical := 0
	for _, p := range private.page.Document.Units[0].Protected {
		if p.Raw == "reply" {
			technical++
			if _, err := decoder.Restore(strings.Replace(string(template), p.Token, "replacement", 1)); err == nil {
				t.Fatal("technical comment token removal accepted")
			}
			if _, err := decoder.Restore(string(template) + p.Token); err == nil {
				t.Fatal("technical comment token duplication accepted")
			}
		}
	}
	if technical == 0 {
		t.Fatal("fixture lacks a protected technical identity in the same comment")
	}
	got, err := decoder.Restore(string(template))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed.Bytes()) {
		t.Fatal("pre-edit inverse", err)
	}
	edited := bytes.Replace(template, []byte("作为 a 响应"), []byte("作为响应"), 1)
	got, err = decoder.Restore(string(edited))
	if err != nil || !bytes.Contains(got, []byte("作为响应")) || !bytes.Contains(got, []byte("return a")) || !bytes.Contains(got, []byte("reply")) {
		t.Fatal("trapped prose revision", err)
	}
	t.Run("editable-trailing-space", func(t *testing.T) {
		raw := bytes.Replace(edited, []byte("Another sentence."), []byte("Another sentence. "), 1)
		restored, err := private.Restore(string(raw))
		if err != nil || !bytes.Contains(restored, []byte("Another sentence. \n")) {
			t.Fatal("fixture must restore with editable trailing whitespace", err)
		}
		if err := private.ProveEditableStructuralWhitespace(raw, restored); err != nil {
			t.Fatal("bridge could not prove editable trailing whitespace", err)
		}
	})
	t.Run("teaching-comment-syntax", func(t *testing.T) {
		invalid := bytes.Replace(template, []byte("作为 a 响应"), []byte("作为 a 响应 & 返回"), 1)
		raw := bytes.Replace(invalid, []byte("Another sentence."), []byte("Another sentence. "), 1)
		// Token expansion can reproduce these bytes, but cannot enforce the
		// bridge's teaching-comment checks on the scratch response.
		restored, err := private.page.Restore(string(raw))
		if err != nil {
			t.Fatal("fixture must pass the unwrapped Page restore", err)
		}
		if err := private.ProveEditableStructuralWhitespace(raw, restored); err == nil || !strings.Contains(err.Error(), "comment payload syntax/layout changed") {
			t.Fatal("whitespace proof bypassed bridge teaching-comment validation", err)
		}
	})
	t.Run("Surface-successor", func(t *testing.T) {
		discovery, _, err := a.SurfaceTransportProjection(decoder, template, nil)
		if err != nil {
			t.Fatal(err)
		}
		var region string
		for _, r := range discovery.Available {
			if r.Kind == "teaching-comment" && strings.HasPrefix(r.Preview, "Send the record") {
				region = r.ID
				break
			}
		}
		p, _, err := a.SurfaceTransportProjection(decoder, template, []string{region})
		if err != nil {
			t.Fatal(err)
		}
		sealed, err := a.ReadSurfaceTransportProjection(p.Codec)
		if err != nil {
			t.Fatal(err)
		}
		revised := strings.Replace(p.Template, "作为 a 响应", "作为响应", 1)
		candidate, err := sealed.Restore(revised)
		want := bytes.Replace(reviewed.Bytes(), []byte("作为 a 响应"), []byte("作为响应"), 1)
		if err != nil || !bytes.Equal(candidate, want) {
			t.Fatal("WS1 Surface revision changed protected bytes", err)
		}
		next, raw, _, err := a.BridgeSurfaceRevision(sealed, []byte(revised), candidate)
		if err != nil {
			t.Fatal("WS1 Surface successor", err)
		}
		if got, err := next.Restore(string(raw)); err != nil || !bytes.Equal(got, want) {
			t.Fatal("WS1 Surface successor exact restore", err)
		}
		if _, err := next.Restore(strings.Replace(string(raw), "作为响应", "作为响应 & 返回", 1)); err == nil {
			t.Fatal("ordinary successor dropped WS1 teaching syntax checks")
		}
		if _, _, err := a.SurfaceTransportProjection(sealed, []byte(revised), nil); err != nil {
			t.Fatal("WS1 Surface successor discovery", err)
		}
	})
}

func TestWhitespaceBridgeEditableWhitespaceRejectsProtectedSuffix(t *testing.T) {
	src := []byte("# Fixture\n\n```text\nprotected literal \n```\n")
	d, err := ParseWorkflowDocument(Source{Path: "_content/doc/whitespace.md", Kind: "page", SHA256: digest(src)}, src, 1)
	if err != nil {
		t.Fatal(err)
	}
	bridge := &whitespaceOrdinaryBridge{page: PageAdapter{*d, src}}
	raw := []byte(d.Units[0].Source + "\n")
	restored, err := bridge.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := bridge.ProveEditableStructuralWhitespace(raw, restored); err == nil || !strings.Contains(err.Error(), "protected trailing whitespace") {
		t.Fatal("whitespace proof admitted a protected suffix", err)
	}
}

func TestWhitespaceBridgeKeepsAmbiguousTeachingAtoms(t *testing.T) {
	for _, comment := range []string{"Return a.", "Treat a as a response.", "Refer to variable a.", "Use reply as a or another value.", "Send the record as a reply."} {
		t.Run(comment, func(t *testing.T) {
			source := strings.Replace(wsBridgeSource+wsBridgeTeaching, "Send the record as a response using reply.", comment, 1)
			a, raw := whitespacePageFixture(t, source, "_content/doc/whitespace.md")
			repairs, _, err := a.InspectStructuralWhitespace(raw)
			if err != nil {
				t.Fatal(err)
			}
			original, err := a.Restore(string(raw))
			if err != nil {
				t.Fatal(err)
			}
			var reviewed bytes.Buffer
			pos := 0
			for _, r := range repairs {
				reviewed.Write(original[pos:r.Start])
				pos = r.End
			}
			reviewed.Write(original[pos:])
			decoder, template, err := a.BridgeWhitespaceRevision(raw, reviewed.Bytes(), repairs)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(template), " a ") || strings.Contains(string(template), "a.") {
				t.Fatal("ambiguous/code article spelling released")
			}
			got, err := decoder.Restore(string(template))
			if err != nil || !bytes.Equal(bridgeEOF(got), reviewed.Bytes()) {
				t.Fatal("protected inverse", err)
			}
		})
	}
}

// Optional local historical fixture: read only. This exercises source-owned
// composition directly, never formal bridge record/export or target generation.
func TestWhitespaceBridgeRealTrappedTeachingAtoms(t *testing.T) {
	root := repositoryRoot(t)
	path := "data/quality-check-reopens/zh-CN/learn-docs-qc026-ws1-ordinary-qc-bridge-001.json"
	b, err := os.ReadFile(filepath.Join(root, path))
	if os.IsNotExist(err) {
		t.Skip("local historical bridge unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	var receipt i18n.QualityCheckSurfaceReopen
	if err := json.Unmarshal(b, &receipt); err != nil {
		t.Fatal(err)
	}
	id := "c3dfdb3d129df54ca09e79e21054c0afa5d3ec1bbd4e6cbeb227476bd8dcb0c3"
	var binding i18n.SameUnitBridgeBinding
	for _, q := range receipt.SameUnitBridge.Bindings {
		if q.UnitID == id {
			binding = q
		}
	}
	archive := mustReadFixture(t, root, binding.Archive.Path)
	if digest(archive) != binding.Archive.SHA256 {
		t.Fatal("historical archive drift")
	}
	files, err := i18n.ReadTransportBundle(archive, 8192, 128<<20)
	if err != nil {
		t.Fatal(err)
	}
	var codec struct {
		Record  i18n.RetranslationBatchUnit       `json:"record"`
		Repairs []i18n.StructuralWhitespaceRepair `json:"repairs"`
	}
	if err := json.Unmarshal(files["formal/whitespace-attempt/codec.json"], &codec); err != nil {
		t.Fatal(err)
	}
	source := mustReadFixture(t, root, codec.Record.SourcePath)
	doc, err := ParseWorkflowDocument(Source{Path: codec.Record.SourcePath, Kind: "page", Route: "/doc/tutorial/web-service-gin", SHA256: digest(source)}, source, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := PageAdapter{*doc, source}
	released, _, err := a.whitespaceBridgeTeachingArticles()
	if err != nil {
		t.Fatal(err)
	}
	pieces, err := protectionPieces(doc.Units[0])
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, p := range pieces {
		if p.token != nil && (p.token.Token == "⟦P369⟧" || p.token.Token == "⟦P455⟧" || p.token.Token == "⟦P480⟧") {
			if p.token.Raw != "a" || !released[[2]int{p.start, p.end}] {
				t.Fatal("real source article not proved", p.token.Token)
			}
			seen++
		}
	}
	if seen != 3 {
		t.Fatal("real fixture token identity changed")
	}
	var reviewed []byte
	for _, q := range receipt.Units {
		if q.UnitID == id {
			reviewed = mustReadFixture(t, root, q.Snapshot.CandidatePath)
			if digest(reviewed) != q.Snapshot.CandidateSHA256 {
				t.Fatal("reviewed candidate drift")
			}
		}
	}
	decoder, template, err := a.BridgeWhitespaceRevision(files["formal/whitespace-attempt/origin-raw.article"], reviewed, codec.Repairs)
	if err != nil {
		t.Fatal("real source composition", err)
	}
	got, err := decoder.Restore(string(template))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		t.Fatal("real pre-edit exact inverse", err)
	}
	discovery, _, err := a.SurfaceTransportProjection(decoder, template, nil)
	if err != nil {
		t.Fatal("WS1 Surface discovery", err)
	}
	var region string
	for _, r := range discovery.Available {
		if r.Kind == "teaching-comment" {
			region = r.ID
			break
		}
	}
	if region == "" {
		t.Fatal("no teaching region")
	}
	p, _, err := a.SurfaceTransportProjection(decoder, template, []string{region})
	if err != nil {
		t.Fatal("WS1 Surface projection", err)
	}
	loaded, err := a.ReadSurfaceTransportProjection(p.Codec)
	if err != nil {
		t.Fatal(err)
	}
	got, err = loaded.Restore(p.Template)
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		t.Fatal("WS1 Surface exact inverse", err)
	}
	var codec2 surfacePageTransport
	if err := json.Unmarshal(p.Codec, &codec2); err != nil || len(codec2.WhitespaceTeaching) == 0 {
		t.Fatal("missing proven WS1 teaching mapping", err)
	}
	codec2.WhitespaceTeaching[-1] = true
	bad, err := json.Marshal(codec2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ReadSurfaceTransportProjection(bad); err == nil {
		t.Fatal("unproved WS1 slot accepted")
	}
}

func TestWhitespaceBridgeSourceComposition(t *testing.T) {
	a, raw := whitespacePageFixture(t, wsBridgeSource, "_content/doc/whitespace.md")
	before, _ := json.Marshal(a)
	original, err := a.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	repairs, _, err := a.InspectStructuralWhitespace(raw)
	if err != nil {
		t.Fatal(err)
	}
	var reviewed bytes.Buffer
	pos := 0
	for _, r := range repairs {
		reviewed.Write(original[pos:r.Start])
		pos = r.End
	}
	reviewed.Write(original[pos:])
	decoder, template, err := a.BridgeWhitespaceRevision(raw, reviewed.Bytes(), repairs)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decoder.Restore(string(template))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed.Bytes()) {
		t.Fatal("exact private inverse", err)
	}
	if !bytes.Contains(template, []byte("Another sentence.")) || bytes.Contains(template, []byte("API")) || bytes.Contains(template, []byte("https://")) || bytes.Contains(template, []byte("//go:generate")) || bytes.Contains(template, []byte("opaque")) {
		t.Fatal("ordinary/technical scope changed")
	}
	edited := bytes.Replace(template, []byte("Another sentence."), []byte("Another revised sentence."), 1)
	got, err = decoder.Restore(string(edited))
	if err != nil || !bytes.Contains(got, []byte("Another revised sentence.")) || !bytes.Contains(got, []byte("`API`")) || !bytes.Contains(got, []byte("//go:generate echo keep")) {
		t.Fatal("ordinary revision capability", err)
	}
	if _, err := decoder.Restore(strings.Replace(string(template), "⟦P", "⟦wrong", 1)); err == nil {
		t.Fatal("protected identity changed")
	}
	for _, p := range a.Document.Units[0].Protected {
		if strings.Contains(p.Raw, "API") || strings.Contains(p.Raw, "https://") || strings.Contains(p.Raw, "//go:generate") || strings.Contains(p.Raw, "opaque") {
			if _, err := decoder.Restore(strings.Replace(string(template), p.Token, "replacement", 1)); err == nil {
				t.Fatal("technical payload opened", p.Token)
			}
		}
	}
	bad := append([]i18n.StructuralWhitespaceRepair(nil), repairs...)
	bad[0].Start--
	if _, _, err := a.BridgeWhitespaceRevision(raw, reviewed.Bytes(), bad); err == nil {
		t.Fatal("unproved coordinate accepted")
	}
	if _, _, err := a.BridgeWhitespaceRevision(raw, append(reviewed.Bytes(), 'x'), repairs); err == nil {
		t.Fatal("candidate delta accepted")
	}
	after, _ := json.Marshal(a)
	if !bytes.Equal(before, after) {
		t.Fatal("canonical mapping mutated")
	}
}

func TestPassedWhitespaceRetryOrdinaryQCBridge(t *testing.T) {
	testPassedWhitespaceRetryOrdinaryQCBridge(t, false, false, false)
}

func TestPassedWhitespaceRetryOrdinaryQCTrappedAtom(t *testing.T) {
	testPassedWhitespaceRetryOrdinaryQCBridge(t, true, false, false)
}

func TestPassedWhitespaceBridgeSupersededExport(t *testing.T) {
	testPassedWhitespaceRetryOrdinaryQCBridge(t, false, true, false)
}

func TestPassedWhitespaceBridgeExactHistoryScope(t *testing.T) {
	testPassedWhitespaceRetryOrdinaryQCBridge(t, false, true, true)
}

// These tests use a synthetic one-Page descriptor. Give it its own Review
// corpus instead of depending on the repository's pre-adoption Site inventory.
func whitespaceBridgeFixtureRoot(t *testing.T) string {
	t.Helper()
	root, src := t.TempDir(), repositoryRoot(t)
	copyFile := func(p string) { writeFixture(t, root, p, mustReadFixture(t, src, p)) }
	for _, dir := range []string{"internal/i18n", "internal/sitecontent", "internal/languageaudit", "internal/languageview"} {
		if err := filepath.WalkDir(filepath.Join(src, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasSuffix(p, "_test.go") {
				return err
			}
			rel, err := filepath.Rel(src, p)
			if err == nil {
				copyFile(filepath.ToSlash(rel))
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range append(append([]string{}, PackageAuthorities...), "go.mod", "go.sum", "locales/zh-CN/locale.json", "docs/SHARED_TRANSLATION_UNIT_LIFECYCLE.md", "docs/RETRANSLATION_RUNBOOK.md", "docs/TRANSLATION_QUALITY_REVIEW.md", "docs/TRANSLATION_UNIT_REPLACEMENT.md", "docs/LANGUAGE_DEFECT_EXHAUSTION.md", "docs/SURFACE_REVISION_TRANSPORT.md", "docs/NEW_LOCALE_RUNBOOK.md", "docs/TERMINOLOGY_GUIDE.md", "docs/TRANSLATION_TERMINOLOGY.md") {
		copyFile(p)
	}
	corpus := i18n.GlossarySourceCorpus{Schema: i18n.GlossaryCorpusSchema, Sources: []i18n.GlossaryArchiveReference{}, Contributors: []i18n.LanguageContributor{{ID: "tour:page:fixture/1", Parser: "present-visible/v1", Package: "tour-v1", Path: "_content/tour/fixture.article", Contexts: []i18n.LanguageContext{{ID: "fixture", Text: "Go programming language teaching fixture", Protected: []string{}}}}}}
	corpus.Contributors[0].SourceSHA = i18n.ContributorIdentity(corpus.Contributors[0])
	corpus.Identity = i18n.CorpusIdentity(corpus)
	writeFixture(t, root, i18n.GlossaryCorpusPath, mustEncodeFixture(t, corpus))
	writeFixture(t, root, "locales/zh-CN/glossary.yaml", []byte("locale: zh-CN\nmandatory:\n  synthetic-test-term: 测试术语\n"))
	if _, _, err := i18n.RecordGlossaryReview(root, "zh-CN", "fixture-glossary-1", "independent-fixture-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, bundle, "synthetic-unified-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	return root
}

func testPassedWhitespaceRetryOrdinaryQCBridge(t *testing.T, trapped, superseded, exactHistory bool) {
	root := whitespaceBridgeFixtureRoot(t)
	a, raw := whitespacePageFixture(t, wsBridgeSource, "_content/doc/whitespace.md")
	if trapped {
		a, raw = whitespaceTeachingFixture(t)
	}
	writeFixture(t, root, a.Document.Path, a.Source)
	id := a.Document.Units[0].ID
	c := &i18n.Catalog{}
	desc := i18n.TranslationPackageDescriptor{ID: "synthetic-whitespace", AuthoritySHA256: digest([]byte("synthetic-whitespace")), Units: []i18n.AdaptedTranslationUnit{{Unit: i18n.TranslationUnit{ID: id, Kind: i18n.UnitKindPage, SourcePath: a.Document.Path, Source: a.Source, SourceSHA256: digest(a.Source)}, Adapter: a, StableIndex: 1, Route: a.Document.Route, WorkingSet: "batch-1", WorkingSetLimit: 30}}}
	if err := c.RegisterTranslationPackage(desc); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationUnitScope([]string{id}); err != nil {
		t.Fatal(err)
	}
	cvpredBridgeFixtureContext(t, root, c)
	e, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}})
	if err != nil {
		t.Fatal(err)
	}
	bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID})
	if err != nil {
		t.Fatal(err)
	}
	surfaceImport(t, root, c, bundle, map[string][]byte{id: raw})
	if r, _ := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: e.BatchID}); r == nil || r.ValidationFailed != 1 {
		t.Fatal("fixture must fail whitespace")
	}
	retry, gm, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id, ProtectedWhitespaceRepair: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	fixed := bytes.ReplaceAll(files["formal/whitespace-attempt/response.article"], []byte(" "), nil)
	surfaceImport(t, root, c, retry, map[string][]byte{id: fixed})
	if r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: "zh-CN", BatchID: e.BatchID, UnitID: id}); err != nil || r.ValidationPassed != 1 {
		t.Fatal(r, err)
	}
	const snapshot = "ws1-independent-qc"
	s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot})
	if err != nil {
		t.Fatal(err)
	}
	finding := "Revise the ordinary prose referent; preserve technical identities."
	if trapped {
		finding = "Remove the leaked grammatical source article from the Go teaching comment; preserve code identities."
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, ReviewerSession: "independent-later-reviewer", UnitIDs: []string{id}, Rating: "C", Finding: finding}); err != nil {
		t.Fatal(err)
	}
	review := []byte("Independent QC C: " + id + "\n" + finding + "\n")
	writeFixture(t, root, "engineering/ws1-review.md", review)
	snapshotPath := "data/quality-check-snapshots/zh-CN/" + snapshot + "/manifest.json"
	o := i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: desc.ID, BridgeID: "ws1-ordinary-qc", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(mustReadFixture(t, root, snapshotPath)), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/ws1-review.md", SHA256: digest(review)}, UnitIDs: []string{id}}
	plan, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil {
		t.Fatal("WS1 readonly bridge", err)
	}
	if plan.Recorded || plan.Mutation != "none" {
		t.Fatal("readonly mutation")
	}
	if plan.Receipt.Units[0].PreviousRating != "C" || plan.Receipt.Units[0].Finding != finding || plan.Receipt.SameUnitBridge.Options.ReviewerEvidence != o.ReviewerEvidence {
		t.Fatal("independent QC/evidence authority changed")
	}
	if _, err := os.Stat(filepath.Join(root, plan.ReceiptPath)); !os.IsNotExist(err) {
		t.Fatal("preflight wrote receipt")
	}
	binding := plan.Receipt.SameUnitBridge.Bindings[0]
	if binding.TransportMember != "formal/whitespace-attempt/codec.json" || binding.Archive.SHA256 != digest(retry) || binding.Raw.SHA256 != digest(fixed) || binding.TemplateSHA256 != digest([]byte(binding.Template)) || !bytes.Contains([]byte(binding.Template), []byte("Another sentence.")) {
		t.Fatal("binding/template mismatch")
	}
	if trapped && !strings.Contains(binding.Template, "作为 a 响应") {
		t.Fatal("passed WS1 -> independent QC left trapped atom opaque")
	}
	// All mutations are isolated synthetic repository bytes and restored after
	// each test. None may fall back to the ordinary current decoder.
	importPath := binding.Import.Path
	for _, mode := range []string{"missing-import", "attempt", "output", "archive", "input-identity", "codec-missing", "response-missing", "candidate", "source", "input", "reviewer", "rating", "finding", "unit"} {
		t.Run(mode, func(t *testing.T) {
			r := cloneBridgeSuccessorFixture(t, root)
			switch mode {
			case "missing-import":
				if err := os.Remove(filepath.Join(r, importPath)); err != nil {
					t.Fatal(err)
				}
			case "attempt", "output", "input-identity":
				var receipt i18n.GenerationResultBundleManifest
				if err := json.Unmarshal(mustReadFixture(t, r, importPath), &receipt); err != nil {
					t.Fatal(err)
				}
				if mode == "attempt" {
					receipt.Attempt++
				} else if mode == "output" {
					receipt.Outputs[0].SHA256 = digest([]byte("wrong"))
				} else {
					receipt.InputIdentitySHA256 = digest([]byte("wrong"))
				}
				writeFixture(t, r, importPath, mustEncodeFixture(t, receipt))
			case "codec-missing", "response-missing":
				// A readable replacement archive with a different member inventory
				// cannot substitute for the actual imported invocation.
				b := bytes.Clone(retry)
				name := "formal/whitespace-attempt/codec.json"
				if mode == "response-missing" {
					name = "formal/whitespace-attempt/response.article"
				}
				b = bytes.ReplaceAll(b, []byte(name), []byte(strings.Replace(name, "formal/", "absent/", 1)))
				writeFixture(t, r, binding.Archive.Path, b)
			case "archive":
				writeFixture(t, r, binding.Archive.Path, append(bytes.Clone(retry), 'x'))
			case "candidate":
				writeFixture(t, r, s.Units[0].CandidatePath, []byte("wrong\n"))
			case "source":
				writeFixture(t, r, a.Document.Path, append(bytes.Clone(a.Source), 'x'))
			case "input":
				writeFixture(t, r, binding.ProtectedInput.Path, []byte("wrong\n"))
			case "reviewer":
				writeFixture(t, r, o.ReviewerEvidence.Path, []byte("wrong\n"))
			case "rating", "finding":
				path := "data/quality-check-snapshots/zh-CN/" + snapshot + "/quality-check-results.json"
				b := mustReadFixture(t, r, path)
				if mode == "rating" {
					b = bytes.Replace(b, []byte(`"rating": "C"`), []byte(`"rating": "A"`), 1)
				} else {
					b = bytes.Replace(b, []byte(finding), nil, 1)
				}
				writeFixture(t, r, path, b)
			case "unit":
				o.UnitIDs = []string{strings.Repeat("0", 64)}
				defer func() { o.UnitIDs = []string{id} }()
			}
			if _, err := i18n.PrepareSameUnitRepresentationBridge(r, c, o); err == nil {
				t.Fatal("tampered predecessor accepted", mode)
			}
		})
	}
	o.Record = true
	sealed, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o)
	if err != nil {
		t.Fatal("synthetic record", err)
	}
	var priorPaths []string
	var priorBytes [][]byte
	if exactHistory {
		// The shared namespace contains an unrelated historical identity absent
		// from the current Catalog. Bridge and ordinary exact QC export must
		// still reserve its number and validate its manifest.
		var retired i18n.RetranslationBatchManifest
		if err := json.Unmarshal(mustReadFixture(t, root, e.BatchPath+"/manifest.json"), &retired); err != nil {
			t.Fatal(err)
		}
		retired.BatchID = "chatgpt-zh-CN-898"
		retired.Units[0].UnitID = "retired-page"
		retired.Units[0].SourcePath = "_content/doc/retired.md"
		retired.Units[0].InputPath = "inputs/retired.article"
		retiredPath := "data/retranslation-runs/zh-CN/" + retired.BatchID + "/manifest.json"
		writeFixture(t, root, retiredPath, mustEncodeFixture(t, retired))
		writeFixture(t, root, "data/retranslation-runs/zh-CN/"+retired.BatchID+"/inputs/retired.article", mustReadFixture(t, root, e.BatchPath+"/inputs/"+filepath.Base(gm.ExpectedOutputs[0].BundlePath)))
		ordinary := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, BatchID: "chatgpt-zh-CN-899", UnitIDs: []string{id}, PreviousSnapshotID: snapshot, AllowReexport: true}
		oldOrdinary, err := i18n.ExportRetranslationBatch(root, c, ordinary)
		if err != nil {
			t.Fatal("old export without ordinary capability", err)
		}
		ordinary.BatchID = ""
		if _, err := i18n.ExportRetranslationBatch(root, c, ordinary); err == nil || !strings.Contains(err.Error(), "already exported") {
			t.Fatalf("ordinary current duplicate: %v", err)
		}
		// Continue the original explicit bridge test using the historical
		// export-only mode that existed before the current editor.
		seedLegacyOrdinaryExportOnlyManifest(t, root, oldOrdinary.BatchPath)
		for _, p := range []string{oldOrdinary.BatchPath + "/manifest.json", oldOrdinary.BatchPath + "/inputs/" + filepath.Base(gm.ExpectedOutputs[0].BundlePath)} {
			priorPaths = append(priorPaths, p)
			priorBytes = append(priorBytes, mustReadFixture(t, root, p))
		}
	}
	if superseded {
		if _, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, BatchID: "chatgpt-zh-CN-900", UnitIDs: []string{id}, PreviousSnapshotID: snapshot, AllowReexport: true, RepresentationBridgeID: o.BridgeID}); err != nil {
			t.Fatal("old export-only bridge branch", err)
		}
		if _, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, PreviousSnapshotID: snapshot, AllowReexport: true, RepresentationBridgeID: o.BridgeID}); err == nil || !strings.Contains(err.Error(), "already consumed predecessor") {
			t.Fatalf("same bridge duplicate: %v", err)
		}
		for _, p := range []string{"data/retranslation-runs/zh-CN/chatgpt-zh-CN-900/manifest.json", "data/retranslation-runs/zh-CN/chatgpt-zh-CN-900/inputs/" + filepath.Base(gm.ExpectedOutputs[0].BundlePath)} {
			priorPaths = append(priorPaths, p)
			priorBytes = append(priorBytes, mustReadFixture(t, root, p))
		}
		o.BridgeID += "-successor"
		sealed, err = i18n.PrepareSameUnitRepresentationBridge(root, c, o)
		if err != nil {
			t.Fatal("later recorded bridge", err)
		}
	}
	nextOptions := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, PreviousSnapshotID: snapshot, AllowReexport: true, RepresentationBridgeID: o.BridgeID}
	if superseded {
		nextOptions.BatchID = "chatgpt-zh-CN-004"
	}
	if exactHistory {
		for _, mode := range []string{"wrong-bridge", "wrong-predecessor", "wrong-scope", "number", "malformed-history", "invalid-provenance", "prior-finding", "prior-input", "prior-output"} {
			t.Run(mode, func(t *testing.T) {
				clone := cloneBridgeSuccessorFixture(t, root)
				options := nextOptions
				switch mode {
				case "wrong-bridge":
					options.RepresentationBridgeID = "unknown-bridge"
				case "wrong-predecessor":
					options.PreviousSnapshotID = "wrong-review"
				case "wrong-scope":
					options.UnitIDs = []string{id, "retired-page"}
				case "number":
					options.BatchID = "codex-zh-CN-898"
					options.Generator = i18n.RetranslationGeneratorCodex
				case "malformed-history", "invalid-provenance", "prior-finding":
					path := "data/retranslation-runs/zh-CN/chatgpt-zh-CN-898/manifest.json"
					if mode == "prior-finding" {
						path = priorPaths[0]
					}
					var m i18n.RetranslationBatchManifest
					if err := json.Unmarshal(mustReadFixture(t, clone, path), &m); err != nil {
						t.Fatal(err)
					}
					if mode == "malformed-history" {
						m.UnitCount++
					} else if mode == "invalid-provenance" {
						m.Units[0].RepresentationBridge = &i18n.GlossaryArchiveReference{Path: "invalid", SHA256: "invalid"}
					} else {
						m.Units[0].PreviousFinding = "different finding"
					}
					writeFixture(t, clone, path, mustEncodeFixture(t, m))
				case "prior-input":
					writeFixture(t, clone, priorPaths[1], []byte("changed input\n"))
				case "prior-output":
					writeFixture(t, clone, "data/retranslation-runs/zh-CN/chatgpt-zh-CN-899/raw-responses/partial.article", []byte("partial\n"))
				}
				if _, err := i18n.ExportRetranslationBatch(clone, c, options); err == nil {
					t.Fatal("invalid bridge revision accepted", mode)
				}
				if _, err := os.Stat(filepath.Join(clone, "data/retranslation-runs/zh-CN", options.BatchID)); !os.IsNotExist(err) {
					t.Fatal("failed export published a batch", err)
				}
			})
		}
	}
	next, err := i18n.ExportRetranslationBatch(root, c, nextOptions)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range priorPaths {
		if !bytes.Equal(mustReadFixture(t, root, p), priorBytes[i]) {
			t.Fatal("prior export changed", p)
		}
	}
	successor, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: "zh-CN", BatchID: next.BatchID})
	if err != nil {
		t.Fatal("bridge successor export", err)
	}
	if _, err := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, successor); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{o.ReviewerEvidence.Path, "data/quality-check-snapshots/zh-CN/" + snapshot + "/quality-check-results.json"} {
		before := mustReadFixture(t, root, path)
		writeFixture(t, root, path, append(bytes.Clone(before), ' '))
		_, currentErr := i18n.VerifyCurrentTranslationUnitGenerationBundle(root, c, successor)
		writeFixture(t, root, path, before)
		if currentErr == nil {
			t.Fatal("QC/evidence drift left bridge Bundle current", path)
		}
	}
	frozen, err := i18n.ReadTransportBundle(successor, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(gm.ExpectedOutputs[0].BundlePath)
	if !bytes.Equal(frozen["formal/candidates/"+name], mustReadFixture(t, root, s.Units[0].CandidatePath)) || !bytes.Equal(frozen["formal/protected-candidates/"+name], []byte(sealed.Receipt.SameUnitBridge.Bindings[0].Template)) || !bytes.Equal(frozen["formal/historical-protected-candidates/"+name], fixed) || !reflect.DeepEqual(frozen["formal/representation-bridge/transport/"+id+".json"], files["formal/whitespace-attempt/codec.json"]) {
		t.Fatal("frozen predecessor/template/history drift")
	}
	edited := bytes.Replace([]byte(binding.Template), []byte("Another sentence."), []byte("Another revised sentence."), 1)
	if trapped {
		edited = bytes.Replace([]byte(binding.Template), []byte("作为 a 响应"), []byte("作为响应"), 1)
	}
	surfaceImport(t, root, c, successor, map[string][]byte{id: edited})
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: "zh-CN", BatchID: next.BatchID}); err != nil || r.ValidationPassed != 1 {
		t.Fatal("ordinary prose successor", r, err)
	}
	if superseded {
		nextOptions.BatchID = ""
		if _, err := i18n.ExportRetranslationBatch(root, c, nextOptions); err == nil {
			t.Fatal("already processed successor accepted")
		}
	}
	if trapped {
		candidate := mustReadFixture(t, root, next.BatchPath+"/candidates/"+id+".article")
		if !bytes.Contains(candidate, []byte("作为响应")) || !bytes.Contains(candidate, []byte("return a")) || !bytes.Contains(candidate, []byte("reply")) {
			t.Fatal("trapped article not revised or code identity changed")
		}
		t.Run("inherited-protected-whitespace-retry", func(t *testing.T) {
			testInheritedWhitespaceBridgeRetry(t, cloneBridgeSuccessorFixture(t, root), c, id, snapshot, next.BatchID, true)
		})
		t.Run("inherited-ordinary-retry", func(t *testing.T) {
			testInheritedWhitespaceBridgeRetry(t, root, c, id, snapshot, next.BatchID, false)
		})
	}
	o.Record = false
	if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o); err == nil || !strings.Contains(err.Error(), "successor result") {
		t.Fatal("existing successor result accepted", err)
	}
	if exactHistory {
		return // The added unrelated history exercises only exact QC export.
	}
	if superseded {
		// A real WS1 bridge successor is imported, processed and independently A;
		// its distinct old bridge export remains completely unconsumed.
		const accepted = "ws1-accepted-successor"
		current, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: accepted})
		if err != nil {
			t.Fatal(err)
		}
		if current.Units[0].SelectedBatchID != next.BatchID {
			t.Fatal("wrong selected bridge branch")
		}
		if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: accepted, PreviousSnapshotID: snapshot, UnitIDs: []string{id}, Rating: "A", ReviewerSession: "independent-later-reviewer"}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := i18n.FinalizeQualityCheck(root, c, i18n.QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: accepted, PreviousSnapshotID: snapshot}); err != nil {
			t.Fatal(err)
		}
		const reviewID = "later-independent-surface"
		const freshFinding = "Correct this new independent Surface defect."
		path := "data/locale-language/zh-CN/surface/" + reviewID + ".json"
		data := []byte("synthetic immutable independently FAILED Surface evidence\n")
		writeFixture(t, root, path, data)
		ref := i18n.GlossaryArchiveReference{Path: path, SHA256: digest(data)}
		authority := &i18n.SurfaceReviewAuthority{Locale: "zh-CN", ReviewID: reviewID, Stage: "failed", ReceiptIdentity: "synthetic-failed-receipt", ScopeIdentity: "synthetic-current-scope", Receipt: ref, Evidence: ref,
			Findings: []i18n.SurfaceLanguageFinding{{ID: a.Document.Path, Finding: freshFinding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: accepted, Unit: current.Units[0]}}}}}
		c.SurfaceAuthorityReader = func(string, string, string, bool, *i18n.Catalog) (*i18n.SurfaceReviewAuthority, error) {
			return authority, nil
		}
		reopen, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, i18n.QualityCheckSurfaceReopenOptions{Locale: "zh-CN", ReopenID: "later-surface-reopen", PreviousSnapshotID: accepted, SurfaceReviewID: reviewID, Finding: freshFinding, UnitIDs: []string{id}, IntegratedSurface: true})
		if err != nil {
			t.Fatal("current independent Surface reopen", err)
		}
		options := i18n.RetranslationExportOptions{Locale: "zh-CN", Generator: i18n.RetranslationGeneratorChatGPT, BatchID: "chatgpt-zh-CN-901", UnitIDs: []string{id}, AllowReexport: true, PreviousSnapshotID: accepted, SurfaceReopenID: reopen.ReopenID}
		// An unselected export-only branch is still active until explicitly
		// terminated under the shared branch lifecycle contract.
		const obsolete = "chatgpt-zh-CN-900"
		if _, err := i18n.ExportRetranslationBatch(root, c, options); err == nil || !strings.Contains(err.Error(), "already has a successor export in "+obsolete) {
			t.Fatal("unterminated overlapping branch was not rejected", err)
		}
		oldPath := "data/retranslation-runs/zh-CN/" + obsolete + "/manifest.json"
		oldManifest := mustReadFixture(t, root, oldPath)
		if _, recorded, err := i18n.TerminateRetranslationBranch(root, c, "zh-CN", obsolete, accepted, false); err != nil || recorded {
			t.Fatal("termination preflight", recorded, err)
		}
		if _, recorded, err := i18n.TerminateRetranslationBranch(root, c, "zh-CN", obsolete, accepted, true); err != nil || !recorded {
			t.Fatal("explicit branch termination", recorded, err)
		}
		if !bytes.Equal(oldManifest, mustReadFixture(t, root, oldPath)) {
			t.Fatal("termination rewrote old manifest")
		}
		exported, err := i18n.ExportRetranslationBatch(root, c, options)
		if err != nil || exported.UnitCount != 1 {
			t.Fatal("terminated WS1 bridge branch blocked new Surface revision", exported, err)
		}
		var manifest i18n.RetranslationBatchManifest
		if err := json.Unmarshal(mustReadFixture(t, root, exported.BatchPath+"/manifest.json"), &manifest); err != nil {
			t.Fatal(err)
		}
		u := manifest.Units[0]
		if u.RepresentationBridge != nil || u.PreviousFinding != freshFinding || u.RevisionFeedbackSource != "surface_review" || u.RevisionAuthorizationID != reopen.ReopenID {
			t.Fatal("old bridge granted new Surface authority", u)
		}
	}
}

func testInheritedWhitespaceBridgeRetry(t *testing.T, root string, c *i18n.Catalog, id, previousSnapshot, bridgeBatchID string, protected bool) {
	t.Helper()
	const locale = "zh-CN"
	const snapshot = "ws1-bridge-followup-qc"
	s, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: locale, SnapshotID: snapshot})
	if err != nil || s.Units[0].SelectedBatchID != bridgeBatchID {
		t.Fatal("snapshot must select the WS1 bridge successor", s, err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: locale, SnapshotID: snapshot, PreviousSnapshotID: previousSnapshot, ReviewerSession: "independent-followup-reviewer", UnitIDs: []string{id}, Rating: "B", Finding: "Clarify the ordinary prose."}); err != nil {
		t.Fatal(err)
	}
	revision, err := i18n.ExportRetranslationBatch(root, c, i18n.RetranslationExportOptions{Locale: locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: []string{id}, PreviousSnapshotID: snapshot, AllowReexport: true})
	if err != nil {
		t.Fatal(err)
	}
	options := i18n.GenerationBundleOptions{Locale: locale, BatchID: revision.BatchID}
	bundle, generation, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	lineagePath := "formal/representation-lineage/" + id + ".json"
	if len(files[lineagePath]) == 0 {
		t.Fatal("ordinary QC revision did not inherit the WS1 bridge")
	}
	name := filepath.Base(generation.ExpectedOutputs[0].BundlePath)
	if protected {
		assertInheritedWS1ProtectedWhitespaceRetry(t, root, c, id, revision.BatchPath, options, bundle, files)
		return
	}
	corrected := bytes.Replace(files["formal/protected-candidates/"+name], []byte("Another sentence."), []byte("另一句话。"), 1)
	failed := bytes.Replace(corrected, []byte("另一句话。"), []byte("另一句话。 "), 1)
	surfaceImport(t, root, c, bundle, map[string][]byte{id: failed})
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: locale, BatchID: revision.BatchID}); err != nil || r.ValidationFailed != 1 ||
		!strings.Contains(r.Units[0].Error, "candidate has trailing whitespace") {
		t.Fatal("fixture must fail trailing-whitespace validation", r, err)
	}
	options.UnitID = id
	retry, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	if err != nil {
		t.Fatal("inherited WS1 bridge ordinary retry", err)
	}
	retryFiles, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	if m.Attempt != 2 || m.TaskKind != "translation-unit-retry" || !bytes.Equal(retryFiles[lineagePath], files[lineagePath]) ||
		!bytes.Equal(retryFiles["formal/retry/predecessor-response.article"], failed) || retryFiles["formal/whitespace-attempt/codec.json"] != nil {
		t.Fatal("ordinary retry lost its exact predecessor or acquired WS1 codec authority")
	}
	surfaceImport(t, root, c, retry, map[string][]byte{id: corrected})
	if r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: locale, BatchID: revision.BatchID, UnitID: id}); err != nil || r.ValidationPassed != 1 {
		t.Fatal("corrected ordinary retry through inherited WS1 bridge", r, err)
	}
}

func assertInheritedWS1ProtectedWhitespaceRetry(t *testing.T, root string, c *i18n.Catalog, id, batchPath string, options i18n.GenerationBundleOptions, bundle []byte, originalFiles map[string][]byte) {
	t.Helper()
	u, err := c.Unit(id)
	if err != nil {
		t.Fatal(err)
	}
	const indent = "\n        "
	template := originalFiles["formal/protected-candidates/"+id+".article"]
	sourceStart := bytes.Index(u.Source, []byte(indent))
	var token string
	for _, p := range u.Adapter.(PageAdapter).Document.Units[0].Protected {
		if p.Raw == indent {
			token = p.Token // This atom precedes the released teaching-comment token.
		}
	}
	if sourceStart < 0 || token == "" || bytes.Count(template, []byte(token)) != 1 || !bytes.Contains(template, []byte(" markup.")) {
		t.Fatal("fixture lacks the second source-owned formatting atom")
	}
	raw := bytes.Replace(template, []byte(token), []byte(" "), 1)
	raw = bytes.Replace(raw, []byte(" markup."), []byte(" markup."+token), 1)
	surfaceImport(t, root, c, bundle, map[string][]byte{id: raw})
	receiptPath := batchPath + "/generation-imports/initial-manifest.json"
	receipt := mustReadFixture(t, root, receiptPath)
	if r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: options.Locale, BatchID: options.BatchID}); err != nil || r.ValidationFailed != 1 ||
		!strings.Contains(r.Units[0].Error, "candidate has trailing whitespace") {
		t.Fatal("fixture must fail protected whitespace validation after restore", r, err)
	}
	const prefix = "formal/whitespace-attempt/"
	candidatePath := batchPath + "/candidates/" + id + ".article"
	candidate := mustReadFixture(t, root, candidatePath)
	if bytes.Count(candidate, []byte(indent+"\n")) != 1 || !bytes.Contains(candidate, []byte("作为响应")) {
		t.Fatal("fixture must contain the opaque whitespace line and bridged teaching revision")
	}
	options.UnitID = id
	if _, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options); err == nil || !strings.Contains(err.Error(), "protected trailing whitespace") {
		t.Fatal("ordinary retry admitted protected whitespace", err)
	}
	options.ProtectedWhitespaceRepair = true
	writeFixture(t, root, candidatePath, bytes.Replace(candidate, []byte("作为响应"), []byte("作为答复"), 1))
	_, _, mismatch := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	writeFixture(t, root, candidatePath, candidate)
	if mismatch == nil || !strings.Contains(mismatch.Error(), "original decoder/candidate mismatch") {
		t.Fatal("codec admitted a candidate that the original decoder did not restore", mismatch)
	}
	retry, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, options)
	if err != nil || m.Attempt != 2 {
		t.Fatal("explicit protected retry through inherited WS1 bridge", m, err)
	}
	files, err := i18n.ReadTransportBundle(retry, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	var codec struct {
		Repairs []i18n.StructuralWhitespaceRepair `json:"repairs"`
	}
	if err := json.Unmarshal(files[prefix+"codec.json"], &codec); err != nil || len(codec.Repairs) != 1 || !codec.Repairs[0].OpaqueLine || len(codec.Repairs[0].Origins) != 1 {
		t.Fatal("codec must prove one opaque whitespace interval", codec, err)
	}
	origin := codec.Repairs[0].Origins[0]
	if origin.Token != token || origin.SourceStart != sourceStart || origin.SourceEnd != sourceStart+len(indent) || origin.TokenStart != 1 || origin.TokenEnd != len(indent) {
		t.Fatal("codec lost the physical source coordinate after the earlier WS1 deletion", origin)
	}
	validation := mustReadFixture(t, root, batchPath+"/validation/"+id+".json")
	lineagePath := "formal/representation-lineage/" + id + ".json"
	if !bytes.Equal(files[prefix+"origin-candidate.article"], candidate) || !bytes.Equal(files[prefix+"origin-raw.article"], raw) ||
		!bytes.Equal(files[prefix+"origin-validation.json"], validation) || !bytes.Equal(files[lineagePath], originalFiles[lineagePath]) {
		t.Fatal("codec lost original invocation evidence")
	}
	response := files[prefix+"response.article"]
	fixed := bytes.ReplaceAll(response, []byte(indent[1:]), nil)
	stage := t.TempDir()
	for _, bad := range [][]byte{bytes.Replace(response, []byte(indent[1:]), []byte(" "), 1), append(bytes.Clone(fixed), []byte("prose\n")...)} {
		writeFixture(t, stage, id+".article", bad)
		if _, err := i18n.ImportGenerationOutputDirectory(root, c, retry, "chatgpt", i18n.FormalChatGPTGenerationModel, stage); err == nil {
			t.Fatal("codec admitted a partial deletion or added prose")
		}
	}
	surfaceImport(t, root, c, retry, map[string][]byte{id: fixed})
	if r, err := i18n.ProcessRetranslationRetry(root, c, i18n.RetranslationRetryOptions{Locale: options.Locale, BatchID: options.BatchID, UnitID: id}); err != nil || r.ValidationPassed != 1 {
		t.Fatal("authorized deletion did not pass active validation", r, err)
	}
	want := bytes.Replace(candidate, []byte(indent+"\n"), []byte("\n\n"), 1)
	if got := mustReadFixture(t, root, candidatePath); !bytes.Equal(got, want) {
		t.Fatal("retry changed bytes beyond the exact trailing whitespace")
	}
	if !bytes.Equal(mustReadFixture(t, root, "data/generation-archives/"+options.Locale+"/"+digest(bundle)+".zip"), bundle) ||
		!bytes.Equal(mustReadFixture(t, root, receiptPath), receipt) ||
		!bytes.Equal(mustReadFixture(t, root, batchPath+"/raw-responses/"+id+".article"), raw) ||
		!bytes.Equal(mustReadFixture(t, root, batchPath+"/retries/"+id+"/attempt-001-validation.json"), validation) {
		t.Fatal("retry changed immutable original evidence")
	}
}

func assertOrdinaryRetryNotWhitespaceBridge(t *testing.T, root string, c *i18n.Catalog, id string) {
	t.Helper()
	cvpredBridgeFixtureContext(t, root, c)
	const snapshot = "ordinary-retry-qc"
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: "zh-CN", SnapshotID: snapshot, ReviewerSession: "independent-ordinary-qc", UnitIDs: []string{id}, Rating: "B", Finding: "Revise ordinary prose."}); err != nil {
		t.Fatal(err)
	}
	review := []byte("Independent ordinary QC B: Revise ordinary prose.\n")
	writeFixture(t, root, "engineering/ordinary-qc.md", review)
	o := i18n.SameUnitBridgeOptions{Locale: "zh-CN", ContentPackage: c.TranslationPackages[0].ID, BridgeID: "not-ws1", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(mustReadFixture(t, root, "data/quality-check-snapshots/zh-CN/"+snapshot+"/manifest.json")), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/ordinary-qc.md", SHA256: digest(review)}, UnitIDs: []string{id}}
	if _, err := i18n.PrepareSameUnitRepresentationBridge(root, c, o); err == nil || !strings.Contains(err.Error(), "requires passed restricted") {
		t.Fatal("ordinary retry acquired WS1 authority", err)
	}
}
