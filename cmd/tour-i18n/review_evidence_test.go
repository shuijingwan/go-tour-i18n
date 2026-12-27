package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestReviewEvidenceFormat(t *testing.T) {
	tests := []struct {
		name       string
		data       []byte
		wantLine   string
		wantReason string
	}{
		{name: "empty", data: nil, wantLine: "line 1", wantReason: "file is empty"},
		{name: "Unicode blank", data: []byte("\u3000\n"), wantLine: "line 1", wantReason: "file is empty"},
		{name: "NUL", data: []byte("A\nB\x00\n"), wantLine: "line 2", wantReason: "NUL"},
		{name: "normal multi-paragraph Markdown", data: []byte("# Review\n\nFirst paragraph.\n\n- decision: `A`\n")},
		{name: "two final LFs", data: []byte("# Review\n\n"), wantLine: "line 2", wantReason: "extra blank line"},
		{name: "trailing space", data: []byte("# Review \n"), wantLine: "line 1", wantReason: "trailing space or tab"},
		{name: "trailing tab", data: []byte("# Review\nFinding\t\n"), wantLine: "line 2", wantReason: "trailing space or tab"},
		{name: "missing final LF", data: []byte("# Review"), wantLine: "line 1", wantReason: "exactly one LF"},
		{name: "BOM", data: []byte("\xef\xbb\xbf# Review\n"), wantLine: "line 1", wantReason: "BOM"},
		{name: "invalid UTF-8", data: []byte("# Review\n\xff\n"), wantLine: "line 2", wantReason: "invalid UTF-8"},
		{name: "CRLF", data: []byte("# Review\r\n"), wantLine: "line 1", wantReason: "CRLF"},
		{name: "lone CR", data: []byte("# Review\rtext\n"), wantLine: "line 1", wantReason: "carriage return"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := i18n.ValidateReviewerMarkdown("draft.md", test.data)
			if test.wantReason == "" {
				if err != nil {
					t.Fatalf("valid Markdown rejected: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("invalid Markdown accepted")
			}
			for _, want := range []string{"draft.md", test.wantLine, test.wantReason} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

func TestReviewEvidenceSaveRejectsInvalidInputWithoutOutput(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "draft.md")
	outputDir := filepath.Join(root, "formal")
	if err := os.Mkdir(outputDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("invalid trailing space \n"), 0644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(outputDir, "review.md")
	if _, err := saveReviewEvidence(input, output); err == nil {
		t.Fatal("save accepted invalid input")
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		t.Fatalf("invalid save left output behind: %v", err)
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("invalid save left staging files behind: %v", entries)
	}
}

func TestReviewEvidenceSaveDoesNotOverwriteExistingOutput(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "draft.md")
	output := filepath.Join(root, "formal.md")
	want := []byte("existing receipt-bound evidence\n")
	if err := os.WriteFile(input, []byte("# New review\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, want, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := saveReviewEvidence(input, output); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("save did not reject existing output: %v", err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("existing output changed: got %q want %q", got, want)
	}
}

func TestReviewEvidenceSavePreservesValidatedBytes(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "draft.md")
	output := filepath.Join(root, "formal.md")
	want := []byte("# Review\n\nA paragraph.\n")
	if err := os.WriteFile(input, want, 0600); err != nil {
		t.Fatal(err)
	}
	path, err := saveReviewEvidence(input, output)
	if err != nil {
		t.Fatal(err)
	}
	if path != output {
		t.Fatalf("saved path=%q want %q", path, output)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("saved bytes changed: got %q want %q", got, want)
	}
}

func TestReviewEvidenceCheckDoesNotModifyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "untracked-review.md")
	want := []byte("# Review\n\nNo repository state is required.\n")
	if err := os.WriteFile(path, want, 0644); err != nil {
		t.Fatal(err)
	}
	stamp := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := reviewEvidenceCommand([]string{"check", "--file", path}); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) || !after.ModTime().Equal(before.ModTime()) || after.Mode() != before.Mode() {
		t.Fatalf("check modified file: bytes_equal=%t modtime_before=%s modtime_after=%s mode_before=%s mode_after=%s", bytes.Equal(got, want), before.ModTime(), after.ModTime(), before.Mode(), after.Mode())
	}
}

func TestReviewEvidenceTransportBoundaries(t *testing.T) {
	root := t.TempDir()
	alias := filepath.Join(root, "alias")
	dir := filepath.Join(root, "real")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, alias); err != nil {
		t.Fatal(err)
	}
	draft := filepath.Join(dir, "draft.md")
	if err := os.WriteFile(draft, []byte("# Review\n"), 0600); err != nil {
		t.Fatal(err)
	}
	leaf := filepath.Join(dir, "link.md")
	if err := os.Symlink(draft, leaf); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{leaf, filepath.Join(alias, "draft.md")} {
		if err := reviewEvidenceCommand([]string{"check", "--file", input}); err == nil {
			t.Error("check accepted a link", input)
		}
	}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"leaf", []string{"--input", leaf}},
		{"parent", []string{"--input", filepath.Join(alias, "draft.md")}},
		{"output", []string{"--input", draft}},
		{"repeated-input", []string{"--input", leaf, "--input", draft}},
		{"repeated-output", []string{"--input", draft, "--output", draft}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(dir, tc.name+".md")
			if tc.name == "output" {
				out = filepath.Join(alias, tc.name+".md")
			}
			args := append(append([]string{"save"}, tc.args...), "--output", out)
			if err := reviewEvidenceCommand(args); err == nil {
				t.Error("ambiguous or redirected save accepted")
			}
			if _, err := os.Lstat(filepath.Join(dir, tc.name+".md")); !os.IsNotExist(err) {
				t.Fatal("unexpected saved evidence", err)
			}
		})
	}
	if err := reviewEvidenceCommand([]string{"check", "--file", leaf, "--file", draft}); err == nil {
		t.Error("ambiguous check accepted")
	}
}

// Exercise the public dispatcher, including its real source and package
// loading, before the domain writers see a decision or invocation.
func TestDirectDecisionAndInvocationFlags(t *testing.T) {
	root, _ := generationRunSourceFixture(t)
	t.Chdir(root)
	for _, command := range []string{
		"quality-check record-batch --rating B --rating=A",
		"quality-check backfill-finding --finding first --finding=second",
		"retranslation review record --decision rejected --decision=approved",
		"retranslation review record-batch --reviewer one --reviewer=two",
		"retranslation review supersede --rating B --rating=A",
		"course-metadata source review-record --reviewer one --reviewer=two",
		"surface-review evidence-scaffold --reviewer one --reviewer=two",
		"quality-check representation-review-record --evidence one --evidence=two",
		"quality-check representation-review-bundle --review-id first --review-id=second",
		"quality-check representation-review-current-check --bundle first --bundle=second",
		"generation-bundle result-pack --model first --model=second",
		"generation-bundle import --provider chatgpt --provider=codex",
		"course-metadata source assemble --model first --model=second",
		"course-metadata assemble --provider chatgpt --provider=codex",
		"course-metadata refresh --generated-at first --generated-at=second",
		"course-metadata revise --model first --model=second",
		"site-content structured-import --session first --session=second",
		"site-content generation-import --model first --model=second",
		"site-content structured-recover --apply=false --apply",
	} {
		name, _, _ := strings.Cut(command, " --")
		t.Run(name, func(t *testing.T) {
			if err := run(strings.Fields(command)); err == nil || !strings.Contains(err.Error(), "duplicate --") {
				t.Fatal("did not reject ambiguous invocation at flag parsing", err)
			}
		})
	}
}

func TestReviewAndRecoveryRegularInputs(t *testing.T) {
	root := t.TempDir()
	courseContextWrite(t, root, "actual/proof", []byte("{}"))
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(filepath.Join(root, "actual"), alias); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(alias, "proof")
	ordinary := filepath.Join(root, "actual", "proof")
	for name, err := range map[string]error{
		"representation-output": representationReviewCommand(root, nil, "bundle", []string{
			"--locale", "en-GB", "--reconciliation-id", "test", "--previous-snapshot-id", "snapshot", "--previous-snapshot-sha256", strings.Repeat("a", 64),
			"--formal-impact", "impact", "--formal-impact-sha256", strings.Repeat("a", 64), "--historical-documents", "docs", "--historical-documents-sha256", strings.Repeat("b", 64),
			"--id", "unit", "--review-id", "review", "--output", filepath.Join(alias, "new.zip"),
		}),
		"correction":            qualityCheckCorrectCommand(root, nil, []string{"--locale", "en-GB", "--snapshot-id", "sample", "--reviewer-session", "independent", "--correction-file", input, "--correction-sha256", hashCommandBytes([]byte("{}"))}, &bytes.Buffer{}),
		"representation-bundle": representationReviewCommand(root, nil, "current-check", []string{"--bundle", input}),
		"representation-review": representationReviewCommand(root, nil, "record", []string{"--bundle", ordinary, "--evidence", input}),
		"structured":            structuredRecoveryCommand(root, []string{"--bundle", "alias/proof", "--input", ordinary, "--bundle-sha256", strings.Repeat("a", 64), "--output-sha256", strings.Repeat("b", 64), "--provider", "codex", "--model", "test", "--session", "original", "--generated-at", "2026-12-27T01:00:00Z"}),
	} {
		if err == nil || !strings.Contains(err.Error(), "unsafe transport parent") {
			t.Error(name, "followed a redirected file", err)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "actual", "new.zip")); !os.IsNotExist(err) {
		t.Fatal("redirected publication", err)
	}
	if err := representationReviewCommand(root, nil, "current-check", []string{"--bundle", ordinary}); err == nil || !strings.Contains(err.Error(), "open transport bundle") {
		t.Fatal("ordinary input must reach the ZIP validator", err)
	}
}
