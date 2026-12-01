package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// The behavioral QC033 projection test shows that the same protected raw
// decodes differently in the original WS1 and selected 088 invocations.
// Keep the predecessor call bound to the selecting Snapshot's batch.
func TestCurrentValidationPredecessorPassesSelectedBatchToInheritedDecoder(t *testing.T) {
	assertInheritedDecoderBatchArgument(t, "current_validation_predecessor.go", "inspectCurrentValidationPredecessor", "s", "SelectedBatchID")
}

func TestSnapshotAndRevisionCapabilityPassBatchToInheritedDecoder(t *testing.T) {
	t.Run("selected-snapshot", func(t *testing.T) {
		assertInheritedDecoderBatchArgument(t, "candidate_snapshot_outputs.go", "prepareSnapshotRevisionOutputsWithAuthority", "choice", "batchID")
	})
	t.Run("revision-capability", func(t *testing.T) {
		assertInheritedDecoderBatchArgument(t, "generation_revision_capability.go", "validateOrdinaryQCRevisionTemplates", "m", "BatchID")
	})
}

func TestQC033InlineWhitespaceSelectsOnlyExactBatch(t *testing.T) {
	for _, tc := range []struct {
		locale, batch string
		projected     bool
	}{
		{"zh-CN", "chatgpt-zh-CN-088", true},
		{"zh-CN", "chatgpt-zh-CN-086", false},
		{"zh-CN", "chatgpt-zh-CN-087", false},
		{"zh-CN", "chatgpt-zh-CN-089", false},
		{"zh-CN", "codex-zh-CN-088", false},
		{"zh-CN", "", false},
		{"fr-FR", "chatgpt-zh-CN-088", false},
	} {
		if qc033InlineWhitespaceBatch(tc.locale, tc.batch) != tc.projected {
			t.Errorf("wrong QC033 projection decision for locale=%q batch=%q", tc.locale, tc.batch)
		}
	}
}

func assertInheritedDecoderBatchArgument(t *testing.T, path, function, receiver, field string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != function {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee, ok := call.Fun.(*ast.Ident)
			if !ok || callee.Name != "inheritedBridgeOutput" {
				return true
			}
			calls++
			if len(call.Args) != 6 {
				t.Fatal("historical decoder lookup must include the selected batch identity")
			}
			batch, ok := call.Args[5].(*ast.SelectorExpr)
			if !ok || batch.Sel.Name != field {
				t.Fatalf("historical decoder lookup did not use %s.%s", receiver, field)
			}
			owner, ok := batch.X.(*ast.Ident)
			if !ok || owner.Name != receiver {
				t.Fatalf("historical decoder lookup did not use %s.%s", receiver, field)
			}
			return false
		})
	}
	if calls != 1 {
		t.Fatalf("expected one inherited decoder lookup in the predecessor reader, got %d", calls)
	}
}

func TestFrozenCurrentValidationInvocationUnchangedScope(t *testing.T) {
	root, registered, _ := futureContentFixture(t)
	for _, current := range []*Catalog{registered, retranslationTestCatalog(2)} {
		ordered, _, _, err := localeWorkflowUnitList(current)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, u := range ordered {
			ids = append(ids, u.ID)
		}
		got, err := frozenCurrentValidationInvocationCatalog(root, current, "zh-CN", RetranslationBatchUnit{}, CurrentValidationPredecessor{OrderedScope: ids})
		if err != nil || got != current {
			t.Fatal("unchanged actual inventory must preserve its existing reader", err)
		}
	}
}

func TestCurrentValidationSameUnitBridgeGuards(t *testing.T) {
	r := RetranslationBatchUnit{UnitID: "page", InputPath: "inputs/page.article", SourcePath: "_content/page.md", InputSHA256: sum([]byte("formal"))}
	old := CurrentValidationPredecessor{Schema: "go-learning/current-validation-predecessor-transport/v1", Locale: "zh-CN", UnitID: r.UnitID, SourcePath: r.SourcePath, CurrentInputSHA256: r.InputSHA256, RecoveryClass: "DETERMINISTIC_REBASE_PASS", Template: "template", TemplateSHA256: sum([]byte("template"))}
	for name, edit := range map[string]func(*CurrentValidationPredecessor){
		"schema":         func(p *CurrentValidationPredecessor) { p.Schema = "unknown" },
		"locale":         func(p *CurrentValidationPredecessor) { p.Locale = "ja-JP" },
		"Unit":           func(p *CurrentValidationPredecessor) { p.UnitID = "different" },
		"source":         func(p *CurrentValidationPredecessor) { p.SourcePath = "other.md" },
		"input":          func(p *CurrentValidationPredecessor) { p.CurrentInputSHA256 = sum([]byte("different")) },
		"recovery-class": func(p *CurrentValidationPredecessor) { p.RecoveryClass = "OTHER_FAIL_CLOSED" },
		"empty-template": func(p *CurrentValidationPredecessor) { p.Template = "" },
		"template-SHA":   func(p *CurrentValidationPredecessor) { p.TemplateSHA256 = sum([]byte("different")) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := old
			edit(&bad)
			_, _, _, err := currentValidationSameUnitBridgeOutput(t.TempDir(), nil, nil, "zh-CN", r, nil, nil, map[string][]byte{currentValidationBridgeMember(r): mustJSON(bad)}, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "identity/template mismatch") {
				t.Fatal("malformed cvpred did not fail before construction", err)
			}
		})
	}
	t.Run("ambiguous-members", func(t *testing.T) {
		for _, other := range []string{surfaceBridgeMember(r.UnitID), approvedIntervalProofMember(r.UnitID), commentTransportPath(r)} {
			err := sameUnitBridgeRepresentationUnambiguous(map[string][]byte{currentValidationBridgeMember(r): mustJSON(old), other: []byte("present")}, r)
			if err == nil || !strings.Contains(err.Error(), "representation is ambiguous") {
				t.Fatal(other, err)
			}
		}
	})
	t.Run("ordinary-capability", func(t *testing.T) {
		normal := cvpredOrdinaryTestDecoder{}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, normal); err != nil {
			t.Fatal(err)
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, cvpredRestrictedDecoder{}); err == nil {
			t.Fatal("restricted decoder accepted")
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, nil); err == nil {
			t.Fatal("missing decoder accepted")
		}
		if err := sameUnitPredecessorOrdinaryDecoder(normal, cvpredUnknownDecoder{}); err == nil {
			t.Fatal("unknown decoder accepted")
		}
	})
}

type cvpredRestrictedDecoder struct{ cvpredOrdinaryTestDecoder }

func (cvpredRestrictedDecoder) UnrestrictedRevisionTransport() bool { return false }

type cvpredUnknownDecoder struct{ cvpredOrdinaryTestDecoder }

type cvpredOrdinaryTestDecoder struct{}

func (cvpredOrdinaryTestDecoder) ProtectedInput(*Glossary) (string, []string, error) {
	return "", nil, nil
}
func (cvpredOrdinaryTestDecoder) Restore(s string) ([]byte, error) { return []byte(s), nil }
func (cvpredOrdinaryTestDecoder) Validate([]byte, *Glossary) error { return nil }
