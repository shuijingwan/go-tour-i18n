package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestGlossaryRecordPreflightProtectsCurrentReview(t *testing.T) {
	root, _, _ := authorizationDiagnosisFixture(t, 1)
	prior, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "review.zip")
	b, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, b, 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, reviewer, decision string
		extra                  []string
	}{
		{"conflict", "independent", "passed", nil},
		{"collision", "synthetic-generator ", "failed", []string{"--finding", "issue"}},
		{"blank", "independent", "failed", []string{"--finding", " "}},
	} {
		decision := append([]string{"--review-id", tc.id, "--reviewer", tc.reviewer, "--generation-session", "synthetic-generator", "--decision", tc.decision}, tc.extra...)
		stage := append([]string{"--reviewer-bundle", output, "--bundle-sha256", hashCommandBytes(b), "--apply"}, decision...)
		r, err := runStageFixture(t, root, nil, "", "glossary-record", stage...)
		if err == nil || r.Mutation != "none" || r.Result != "FAILED" {
			t.Error("must reject before writing", tc.id, r.Result, r.Mutation, err)
		}
		if err := recordGlossaryReviewCommand(root, append([]string{"--locale", "zh-CN", "--bundle", output}, decision...)); err == nil {
			t.Error("legacy CLI accepted", tc.id)
		}
		if _, err := os.Lstat(filepath.Join(root, i18n.UnifiedGlossaryReviewPath("zh-CN", tc.id))); !os.IsNotExist(err) {
			t.Error("new review installed", tc.id)
		}
		if now, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil || prior != now {
			t.Error("current authority lost", tc.id, err)
		}
	}
	// A new independent FAILED judgment must still be recordable. This
	// removes eligibility and keeps both judgments for review.
	args := []string{"--reviewer-bundle", output, "--bundle-sha256", hashCommandBytes(b), "--review-id", "real-finding", "--reviewer", "independent", "--generation-session", "synthetic-generator", "--decision", "failed", "--finding", "synthetic blocking issue", "--finding", "another distinct issue", "--apply"}
	r := mustStage(t, root, nil, "", "glossary-record", "glossary_revision_required", args...)
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err == nil || r.Mutation != "known" {
		t.Fatal("failed Review retained current authorization", r, err)
	}
}

func TestTransportRejectsAliasedParents(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	alias := filepath.Join(dir, "tmp")
	if err := os.Symlink(outside, alias); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(outside, "in.zip")
	if err := os.WriteFile(in, []byte("fixture"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readRegularBundleFile(filepath.Join(alias, "in.zip")); err == nil {
		t.Error("read through symlink")
	}
	output := filepath.Join(alias, "out.zip")
	if err := stageNewOutput(output); err == nil {
		t.Error("publication preflight accepted aliased parent")
	}
	if _, err := writeNewTransportOutput(output, []byte("result")); err == nil {
		t.Error("wrote through symlink")
	}
	if _, err := os.Lstat(filepath.Join(outside, "out.zip")); !os.IsNotExist(err) {
		t.Error("side effect")
	}
	if _, err := writeNewTransportOutput(in, []byte("overwritten")); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Error("replaced existing transport", err)
	}
}

// The same independent input must have one interpretation through both
// dispatchers. Do not withdraw an existing judgment on ambiguous flags.
func TestReviewRecordConflictingDecision(t *testing.T) {
	for _, cmd := range []string{"direct", "stage", "stage-apply", "stage-locale", "stage-role"} {
		t.Run(cmd, func(t *testing.T) {
			root, _, _ := authorizationDiagnosisFixture(t, 1)
			prior, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN")
			if err != nil {
				t.Fatal(err)
			}
			b, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
			if err != nil {
				t.Fatal(err)
			}
			input := filepath.Join(t.TempDir(), "real.zip")
			if err := os.WriteFile(input, b, 0600); err != nil {
				t.Fatal(err)
			}
			const id = "ambiguous"
			args := []string{"--review-id", id, "--reviewer", "independent", "--generation-session", "synthetic-generator", "--decision", "failed", "--finding", "first", "--finding", "second"}
			switch cmd {
			case "direct", "stage":
				args = append([]string{"--decision=passed"}, args...)
			case "stage-apply":
				args = append(args, "--apply=false")
			case "stage-locale":
				args = append(args, "-locale=zh-CN")
			case "stage-role":
				args = append([]string{"--reviewer=synthetic-generator"}, args...)
			}
			if cmd == "direct" {
				err = recordGlossaryReviewCommand(root, append([]string{"--locale", "zh-CN", "--bundle", input}, args...))
			} else {
				var r lifecycleStageResult
				args = append(args, "--reviewer-bundle", input, "--bundle-sha256", hashCommandBytes(b), "--apply")
				r, err = runStageFixture(t, root, nil, "", "glossary-record", args...)
				if r.Mutation != "none" || r.Result != "FAILED" || len(r.Completed) > 0 {
					t.Error("unexpected recording", r.Result, r.Mutation, r.Completed)
				}
			}
			if err == nil || !strings.Contains(err.Error(), "duplicate") {
				t.Error("accepted conflicting admission flags", err)
			}
			if _, err := os.Lstat(filepath.Join(root, i18n.UnifiedGlossaryReviewPath("zh-CN", id))); !os.IsNotExist(err) {
				t.Error("ambiguous record published", err)
			}
			if now, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil || prior != now {
				t.Error("lost current authority", err)
			}
		})
	}
}
