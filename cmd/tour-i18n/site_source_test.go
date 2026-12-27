package main

import (
	"strings"
	"testing"
)

func TestSourceAuthorityCLIRejectsMutationFlagsOnReadOnlyCommands(t *testing.T) {
	for _, args := range [][]string{
		{"source-check", "--apply=false"},
		{"source-check", "--website-root="},
		{"source-retirement-check", "--apply"},
		{"source-retirement-check", "--website-root=/tmp"},
		{"source-storage-compatibility", "--website-root=/tmp"},
		{"source-storage-compatibility", "--apply", "extra"},
		{"source-migrate", "--apply"},
		{"source-migrate", "--website-root=/tmp", "extra"},
	} {
		if err := siteSourceCommand(t.TempDir(), args); err == nil {
			t.Fatal("unsafe command flags accepted", args)
		}
	}
}

func TestSourceSuccessorCLIRequiresCompletePreflightInputs(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{},
		{"--website-root", root, "--target", "HEAD", "--prior-sha256", "bad", "--path", "_content/tour/welcome.article"},
		{"--website-root", root, "--apply"},
		{"--expect-manifest", "bad"},
		{"--unknown"},
		{"unexpected"},
	} {
		if err := sourceSuccessorCommand(root, args); err == nil {
			t.Fatalf("source successor accepted incomplete arguments: %v", args)
		}
	}
}

func TestProjectSourceSuccessorCLIContract(t *testing.T) {
	root := t.TempDir()
	sha, base, target := strings.Repeat("1", 64), strings.Repeat("2", 40), strings.Repeat("3", 40)
	args := []string{"--project-base", base, "--target", target, "--prior-sha256", sha,
		"--prior-corpus-sha256", sha, "--path", "internal/tour/ui/en.json"}
	for _, tc := range []struct {
		extra []string
		want  string
	}{
		{nil, "project manifest predecessor CAS"},
		{[]string{"--apply", "--expect-manifest", sha, "--expect-corpus", sha}, "project manifest predecessor CAS"},
		{[]string{"--apply", "--expect-manifest", sha}, "requires both expected"},
		{[]string{"--expect-corpus", sha}, "must omit expected"},
		{[]string{"--expect-manifest="}, "must omit expected"},
		{[]string{"--website-root", root}, "no website root"},
		{[]string{"--website-root="}, "no website root"},
		{[]string{"extra"}, "unexpected source-successor arguments"},
	} {
		err := sourceSuccessorCommand(root, append(append([]string{}, args...), tc.extra...))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("project flags %v: %v, want %q", tc.extra, err, tc.want)
		}
	}
	for _, selection := range [][]string{
		{"--path", "data/course-seo/source-descriptions.json"},
		{"--corpus-only", "--path", "data/course-seo/source-descriptions.json"},
		{"--corpus-only", "--path", "internal/tour/ui/en.json", "--apply", "--expect-manifest", sha, "--expect-corpus", sha},
		{"--path", "data/course-seo/source-descriptions.json", "--path", "internal/tour/ui/en.json"},
	} {
		// Both selections must dispatch to the project publisher; the actual
		// file set is compared to committed paths after the predecessor CAS.
		input := append(append([]string{}, args[:len(args)-2]...), selection...)
		if err := sourceSuccessorCommand(root, input); err == nil || !strings.Contains(err.Error(), "project manifest predecessor CAS") {
			t.Fatalf("project source dispatch: %v", err)
		}
	}
	for _, arg := range []string{"--corpus-only", "--corpus-only=false"} {
		if err := sourceSuccessorCommand(root, []string{arg}); err == nil || !strings.Contains(err.Error(), "require --project-base") {
			t.Fatalf("corpus-only option accepted outside project mode: %v", err)
		}
	}
	for _, flag := range []string{"--prior-corpus-sha256", "--expect-corpus"} {
		if err := sourceSuccessorCommand(root, []string{flag, sha}); err == nil || !strings.Contains(err.Error(), "require --project-base") {
			t.Fatalf("project pin accepted in upstream mode: %v", err)
		}
		if err := sourceSuccessorCommand(root, []string{flag + "="}); err == nil || !strings.Contains(err.Error(), "require --project-base") {
			t.Fatalf("empty project pin accepted in upstream mode: %v", err)
		}
	}
	if err := sourceSuccessorCommand(root, []string{"--project-base="}); err == nil || !strings.Contains(err.Error(), "exact --project-base") {
		t.Fatalf("empty project mode accepted: %v", err)
	}
}
