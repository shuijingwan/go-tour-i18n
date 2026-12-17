package main

import "testing"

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
