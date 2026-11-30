package sitecontent

import (
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

func TestOrdinaryRetrySpacingRejectsProtectedOrUnsupportedDefect(t *testing.T) {
	src := []byte("<!--{\"Title\":\"Test page\"}-->\n\nPlain prose with `GoSQL` protected.\n")
	doc, err := ParseWorkflowDocument(Source{Path: "_content/doc/test.md", Kind: "page", SHA256: digest(src)}, src, 1)
	if err != nil {
		t.Fatal(err)
	}
	adapter := PageAdapter{*doc, src}
	raw := []byte(doc.Units[0].Source + "\n")
	restored, err := adapter.Restore(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	_, view, err := adapter.LanguageAuditDocuments(restored)
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range view.Blocks {
		var visible strings.Builder
		for _, piece := range block.Pieces {
			visible.WriteString(piece.Text)
		}
		at := strings.Index(visible.String(), "oS")
		if at < 0 {
			continue
		}
		diagnostic := languageaudit.Diagnostic{
			Class: "script-adjacency", Owner: view.Owner, Locator: block.Locator,
			VisibleStart: at, VisibleEnd: at + 2,
		}
		if _, err := adapter.ProveOrdinaryRetrySpacing(raw, restored, restored, []languageaudit.Diagnostic{diagnostic}); err == nil ||
			!strings.Contains(err.Error(), "no proved editable raw spacing") {
			t.Fatal("protected-only diagnostic was not rejected", err)
		}
		diagnostic.Class = "unsupported-fixture-defect"
		if _, err := adapter.ProveOrdinaryRetrySpacing(raw, restored, restored, []languageaudit.Diagnostic{diagnostic}); err == nil ||
			!strings.Contains(err.Error(), "unsupported ordinary retry language defect") {
			t.Fatal("unproved language defect was not rejected", err)
		}
		return
	}
	t.Fatal("fixture lacks the protected diagnostic text")
}
