package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestSiteContentCLIRejectsUnsafeInputs(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"generation-export", "--plan-batch", "0"},
		{"generation-export", "--unit", "x", "--plan-batch", "1"},
		{"generation-plan", "--plan-batch", "1"},
		{"review-plan", "--unit", "x"},
		{"review-export", "--plan-batch", "-1"},
		{"unknown"},
		{"inventory", "--unknown"},
		{"generation-check", "--bundle", "../outside.zip"},
		{"review-record", "--input", "../outside.json"},
		{"activation-apply", "--input", "../outside.json", "--prior-sha256", ""},
		{"campaign-plan", "--locale", "zh-CN", "--apply"},
		{"campaign-plan", "--locale", "zh-CN", "--package", "learn-docs-v1"},
		{"campaign-plan", "--locale", "../outside"},
		{"surface-scope", "--locale", "zh-CN", "--tour-review-id", "review"},
		{"surface-record", "--full-rereview"},
		{"surface-scope", "--full-rereview", "--locale", "zh-CN", "--generation", "../outside.json"},
		{"surface-scope", "--full-rereview", "--locale", "zh-CN", "--tour-review-id", "one", "--tour-review-id", "two"},
	} {
		if err := siteContentCommand(root, args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if err := siteContentCommand(root, []string{"inventory", "--package", "unknown-package"}); err == nil || !strings.Contains(err.Error(), "unknown package") {
		t.Fatalf("unknown package: %v", err)
	}
}

func TestSiteContentCLICompleteInitialPagePlan(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	b := captureStdout(t, func() error {
		return siteContentCommand(root, []string{"page-plan", "--package", "learn-docs-v1"})
	})
	var p sitecontent.BatchPlan
	if err := sitecontent.StrictJSON(b, &p); err != nil {
		t.Fatal(err)
	}
	global, err := sitecontent.LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	docs, raw, err := sitecontent.WorkflowDocuments(root, global, "learn-docs-v1")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	var contextBytes int
	for _, d := range docs {
		if d.Kind != "page" || d.UnitScope != sitecontent.PageContract || len(d.Units) != 1 {
			t.Fatal("unexpected registered Page membership:", d.Path)
		}
		ids = append(ids, d.Units[0].ID)
		contextBytes += len(raw[d.Path])
	}
	if len(ids) != 51 || len(p.Sets) != 1 || !slices.Equal(p.Sets[0].Selected, ids) || p.Sets[0].ContextBytes != contextBytes || p.Contract != sitecontent.PageContract {
		t.Fatal("CLI did not select the complete current 51-Page plan", p)
	}
}

func TestSiteContentCLIRejectsRetiredPageWorkflow(t *testing.T) {
	for _, name := range []string{"generation-export", "review-plan", "review-scope", "review-export", "review-record", "finalize"} {
		t.Run(name, func(t *testing.T) {
			if err := siteContentCommand(t.TempDir(), []string{name}); err == nil || !strings.Contains(err.Error(), "quality-check --content-package learn-docs-v1") {
				t.Fatal("legacy write path was not rejected at dispatch", err)
			}
		})
	}
}

// No closure is present. Only the explicit first-use empty CAS and a full
// preflight SHA may reach the file read. Never infer first use from omission.
func TestActivationCLIRequiresExplicitPrior(t *testing.T) {
	root := t.TempDir()
	sha := strings.Repeat("a", 64)
	for _, tc := range []struct {
		options []string
		want    string
	}{
		{nil, "--input"},
		{[]string{"--input=", "--prior-sha256="}, "--input"},
		{[]string{"--input=x", "--input=y", "--prior-sha256="}, "--input"},
		{[]string{"--input=x"}, "--prior-sha256"},
		{[]string{"--input=x", "--prior-sha256=" + sha, "--prior-sha256="}, "--prior-sha256"},
		{[]string{"--input=x", "--prior-sha256=123"}, "--prior-sha256"},
		{[]string{"--input=x", "--prior-sha256=" + strings.ToUpper(sha)}, "--prior-sha256"},
		{[]string{"--input=x", "--prior-sha256=" + strings.Repeat("z", 64)}, "--prior-sha256"},
		{[]string{"--input=x", "--prior-sha256=", "--locale=en-GB"}, "--locale"},
		{[]string{"--input=../x", "--prior-sha256="}, "unsafe repository path"},
		{[]string{"--input=" + filepath.Join(root, "x"), "--prior-sha256="}, "unsafe repository path"},
	} {
		if err := siteContentCommand(root, append([]string{"activation-apply"}, tc.options...)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("options %q want %q before file read, got %v", tc.options, tc.want, err)
		}
	}
	if err := siteContentCommand(root, []string{"activation-preflight", "--input=x", "--prior-sha256="}); err == nil || !strings.Contains(err.Error(), "prior-sha256") {
		t.Error("preflight must reject a prior", err)
	}
	for _, args := range [][]string{
		{"activation-preflight", "--input", "missing.json"},
		{"activation-apply", "--input", "missing.json", "--prior-sha256", ""},
		{"activation-apply", "--prior-sha256=" + sha, "--input=missing.json"},
	} {
		if err := siteContentCommand(root, args); !os.IsNotExist(err) {
			t.Errorf("expected missing closure for %q, got %v", args, err)
		}
	}
}

func TestSurfaceRecordSingularInputs(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"surface-record", "--input", "a.json", "--input=b.json"},
		{"surface-record", "--input="},
	} {
		if err := siteContentCommand(root, args); err == nil || !strings.Contains(err.Error(), "one nonempty") {
			t.Errorf("ambiguous input reached reader: %v, %v", args, err)
		}
	}
	for _, name := range []string{"input", "input-sha256", "reviewer-bundle", "bundle-sha256", "evidence-draft"} {
		t.Run(name, func(t *testing.T) {
			r, err := runStageFixture(t, root, nil, "", "integrated-surface-record", "--apply", "--"+name, "first", "--"+name+"=second")
			if err == nil || !strings.Contains(err.Error(), "one nonempty") || r.Mutation != "none" || r.Result != "FAILED" || len(r.Completed) != 0 {
				t.Fatal("ambiguous Reviewer input was not rejected at parsing", r, err)
			}
		})
	}
}
