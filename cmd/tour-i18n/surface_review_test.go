package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFullLocalePreviewRequiresCurrentSurfaceReviewAGate(t *testing.T) {
	_, catalog := publishTestCatalog(t)
	root := t.TempDir()
	if err := requireFullLocalePreviewGate(root, catalog, "es-ES"); err == nil || (!strings.Contains(err.Error(), "gate missing") && !strings.Contains(err.Error(), "stale")) {
		t.Fatalf("full preview gate error=%v", err)
	}
}

func TestCandidatePreviewIsNotSubjectToFullLocaleGate(t *testing.T) {
	options := previewOptions{Locale: "es-ES", ID: "welcome/1"}
	if previewRequiresLocaleSurfaceReviewAGate(options) {
		t.Fatal("candidate preview would be incorrectly gated")
	}
}

func TestSurfaceReviewRecordARequiresCompletedEvidence(t *testing.T) {
	root, c, _, _, _ := finalizeFixture(t)
	identity := courseContextRead(t, root, "production/identity.json")
	live, err := replaceTargetState(identity, "zz-ZZ")
	if err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, "production/identity.json", live)
	const name = "data/locale-surface-reviews/zz-ZZ/live"
	args := []string{"--locale", "zz-ZZ", "--review-id", "live", "--reviewer", "another-reviewer"}
	checkBlocked := func() {
		t.Helper()
		if err := recordLocaleSurfaceReviewACommand(root, c, args); err == nil {
			t.Fatal("recorded incomplete evidence")
		}
		if _, err := os.Lstat(filepath.Join(root, name+".a-gate.json")); !os.IsNotExist(err) {
			t.Fatal("partial receipt", err)
		}
	}
	checkBlocked()
	for _, body := range []string{" \n", "- findings: `REVIEWER_TO_COMPLETE`\n"} {
		courseContextWrite(t, root, name+".md", []byte(body))
		checkBlocked()
	}
	path := filepath.Join(root, name+".md")
	if err := os.Rename(path, path+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "data/locale-surface-reviews/zz-ZZ/review-1.md"), path); err != nil {
		t.Fatal(err)
	}
	checkBlocked()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, name+".md", []byte("Synthetic independent test only.\n- preview acceptance result: `OPERATOR_TO_COMPLETE`\n"))
	if err := recordLocaleSurfaceReviewACommand(root, c, args); err != nil {
		t.Fatal(err)
	}
}

func TestSurfaceReviewExportRequiresNewRegularDestination(t *testing.T) {
	root, c := publishTestCatalog(t)
	dir := t.TempDir()
	alias := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, alias); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		export func(string) error
	}{
		{"review.json", func(name string) error {
			return exportLocaleSurfaceReviewCommand(root, c, []string{"--locale", "zh-CN", "--output", name})
		}},
		{"review.zip", func(name string) error {
			return exportLocaleSurfaceReviewReviewerBundleCommand(root, c, []string{"--locale", "zh-CN", "--output", name})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := filepath.Join(dir, tc.name)
			if err := tc.export(name); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, []byte("previous"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := tc.export(name); err == nil {
				t.Error("replaced existing evidence")
			}
			if b, err := os.ReadFile(name); err != nil || string(b) != "previous" {
				t.Error("previous evidence lost", err)
			}
			if err := tc.export(filepath.Join(alias, "other-"+tc.name)); err == nil {
				t.Error("exported through symlink")
			}
		})
	}
}

func TestStageTourEvidenceRejectsIncompleteDraft(t *testing.T) {
	root, _, _, _, _ := finalizeFixture(t)
	const relative = "data/locale-surface-reviews/zz-ZZ/other.md"
	draft := filepath.Join(t.TempDir(), "draft.md")
	target := filepath.Join(root, relative)
	fresh := func() *lifecycleStageResult {
		return &lifecycleStageResult{Stage: "tour-surface-record-a", Locale: "zz-ZZ", Mutation: "none"}
	}
	for _, body := range []string{"\n", "No required first-production block.\n", "`REVIEWER_TO_COMPLETE`\n" + finalizationPlaceholder + "\n"} {
		r := fresh()
		raw := []byte(body)
		if err := os.WriteFile(draft, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := stageReviewerEvidence(root, r, relative, draft, hashCommandBytes(raw)); err == nil || r.Mutation != "none" {
			t.Fatal("unfinished evidence", err, r)
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatal("partial evidence", err)
		}
	}
	raw := []byte("# Synthetic fixture only\n`OPERATOR_TO_COMPLETE`\n" + finalizationPlaceholder + "\n")
	if err := os.WriteFile(draft, raw, 0600); err != nil {
		t.Fatal(err)
	}
	current := fresh()
	if err := stageReviewerEvidence(root, current, relative, draft, hashCommandBytes(raw)); err != nil || current.Mutation != "known" || len(current.Artifacts) != 1 {
		t.Fatal("new draft", err, current)
	}
	resume := fresh()
	if err := stageReviewerEvidence(root, resume, relative, "", hashCommandBytes(raw)); err != nil || resume.Mutation != "none" || len(resume.Artifacts) != 1 || resume.Artifacts[0] != current.Artifacts[0] {
		t.Fatal("existing evidence", err, resume)
	}
}
