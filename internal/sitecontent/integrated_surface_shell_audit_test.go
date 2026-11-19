package sitecontent

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

// Exercise the exact bridge used by Integrated Surface makePayload. A generic
// Markdown projection rejects this legitimate Shell summary before any audit.
func TestIntegratedSurfaceShellPageLanguageAuditBridge(t *testing.T) {
	root := formalAuditFixture(t)
	a, target := shellLanguageAuditFixture(t)
	current, _, err := selectShellRepresentation(root, a.Raw)
	if err != nil {
		t.Fatal(err)
	}
	doc := *current.Page
	if _, err := scanFormalLanguageDocument(root, "zh-CN", doc, a.Raw, target); err != nil {
		t.Fatal("Integrated Surface Shell Page bridge rejected canonical summary", err)
	}
	adapter, err := shellPageLanguageAuditAdapter(root, doc, a.Raw)
	if err != nil {
		t.Fatal(err)
	}
	source, localized, err := adapter.LanguageAuditDocuments(target)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		d              languageaudit.Document
		title, summary string
	}{
		{source, "The Go Programming Language", "Build services with Go."},
		{localized, "Go 编程语言", "使用 Go 构建服务。"},
	} {
		metadata := map[string]string{}
		for _, b := range tc.d.Blocks {
			if b.Context == "metadata" {
				var text strings.Builder
				for _, p := range b.Pieces {
					text.WriteString(p.Text)
				}
				metadata[b.Locator] = text.String()
			}
		}
		if !reflect.DeepEqual(metadata, map[string]string{"metadata/title": tc.title, "metadata/summary": tc.summary}) {
			t.Fatal("Shell metadata omitted from review", metadata)
		}
	}
	// The summary is really scanned, not merely accepted or omitted.
	bad := bytes.Replace(target, []byte("构建服务。"), []byte("构建服务."), 1)
	audit, err := scanFormalLanguageDocument(root, "zh-CN", doc, a.Raw, bad)
	if err != nil || auditClassCount(audit, "sentence-punctuation", languageaudit.Defect) != 1 {
		t.Fatal("summary escaped deterministic audit", audit, err)
	}
	for _, change := range [][2]string{{"summary:", "unknown:"}, {"summary:", "title:"}, {"template: true", "template: false"}, {"https://go.dev/a.b", "https://evil.example"}} {
		bad := bytes.Replace(target, []byte(change[0]), []byte(change[1]), 1)
		if _, err := scanFormalLanguageDocument(root, "zh-CN", doc, a.Raw, bad); err == nil {
			t.Fatal("invalid Shell metadata/identity accepted", change)
		}
	}
	for _, field := range []string{"source-sha", "structure", "unit", "dependency", "path", "raw"} {
		t.Run(field, func(t *testing.T) {
			b, _ := Encode(doc)
			var changed Document
			if err := StrictJSON(b, &changed); err != nil {
				t.Fatal(err)
			}
			raw := a.Raw
			switch field {
			case "source-sha":
				changed.SourceSHA = strings.Repeat("0", 64)
			case "structure":
				changed.StructureSHA = strings.Repeat("0", 64)
			case "unit":
				changed.Units[0].Source += "unbound"
			case "dependency":
				changed.Dependencies = append(changed.Dependencies, Dependency{Kind: "contract", Path: "foreign.json", SHA256: strings.Repeat("a", 64)})
			case "path":
				changed.Path = "_content/other.md"
			case "raw":
				raw = bytes.Replace(a.Raw, []byte("summary:"), []byte("unknown:"), 1)
			}
			if _, err := scanFormalLanguageDocument(root, "zh-CN", changed, raw, target); err == nil {
				t.Fatal("unbound Document/source accepted")
			}
		})
	}
}

func TestIntegratedSurfaceShellPageCurrentRepresentation(t *testing.T) {
	root, _, _, _ := shellAdoptionFixture(t)
	for _, path := range shellRepresentationParserPaths {
		writeFixture(t, root, path, mustSharedFixtureBytes(t, repositoryRoot(t), path))
	}
	plan, err := PlanShellRepresentationSuccessor(root, ShellTeachingRepresentation)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Encode(plan)
	writeFixture(t, root, "tmp/current-representation-plan.json", b)
	ref, err := ReferenceFile(root, "tmp/current-representation-plan.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyShellRepresentationSuccessor(root, ref, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	docs, raw, err := CurrentPackageDocuments(root, g, "site-v2-shell")
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range docs {
		if doc.Contract != ShellExtractionContract || doc.Kind != "page" {
			continue
		}
		source := raw[doc.Path]
		current, _, err := selectShellRepresentation(root, source)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(current.Page, &doc) {
			t.Fatal("fixture did not bind current formal Document")
		}
		if _, err := scanFormalLanguageDocument(root, "zh-CN", doc, source, source); err != nil {
			t.Fatal("current Shell representation rejected", err)
		}
		legacy, err := ExtractShellLanguageSource(doc.Path, source)
		if err != nil {
			t.Fatal(err)
		}
		if reflect.DeepEqual(legacy.Page, &doc) {
			t.Fatal("fixture needs distinct current and legacy representations")
		}
		if _, err := scanFormalLanguageDocument(root, "zh-CN", *legacy.Page, source, source); err == nil {
			t.Fatal("raw extraction substituted for current representation")
		}
		return
	}
	t.Fatal("current Shell Page missing")
}

// Keep the generic parser's authority separate from Shell's metadata grammar.
var _ i18n.LanguageAuditAdapter = ShellPageAdapter{}
