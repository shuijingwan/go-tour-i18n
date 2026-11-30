package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetryHandoffTargetCLIContract(t *testing.T) {
	root := t.TempDir()
	output := filepath.Join(root, "handoff.zip")
	base := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-001", "--output", output}
	const pkg = "learn-docs-v1"
	for _, tc := range []struct {
		name, task, pkg string
		flags           []string
		want            string
	}{
		{"one", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "ordinary:example:fixture"}, "catalog is required"},
		{"mixed", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "ordinary:a", "--target", "fresh-surface:b", "--target", "ws1:c"}, "catalog is required"},
		{"missing-package", "retry-handoff", "", []string{"--attempt", "2", "--target", "ordinary:a"}, "--content-package"},
		{"missing-attempt", "retry-handoff", pkg, []string{"--target", "ordinary:a"}, "--attempt"},
		{"bad-attempt", "retry-handoff", pkg, []string{"--attempt", "1", "--target", "ordinary:a"}, "2..999"},
		{"duplicate-attempt", "retry-handoff", pkg, []string{"--attempt", "2", "--attempt", "3", "--target", "ordinary:a"}, "duplicate --attempt"},
		{"duplicate-id", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "ordinary:a", "--target", "ws1:a"}, "duplicate retry handoff Unit"},
		{"bad-mode", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "automatic:a"}, "unknown retry handoff mode"},
		{"bad-target", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "a"}, "mode:unit-id"},
		{"bundle-conflict", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "ordinary:a", "--bundle", "input.zip"}, "without --bundle"},
		{"directory-conflict", "retry-handoff", pkg, []string{"--attempt", "2", "--target", "ordinary:a", "--output-dir", "out"}, "without --bundle"},
		{"wrong-command", "retry-handoff-check", pkg, []string{"--attempt", "2", "--target", "ordinary:a"}, "--target requires retry-handoff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string(nil), base...), tc.flags...)
			err := retryHandoffCommand(root, nil, tc.task, args, tc.pkg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if _, err := os.Lstat(output); !os.IsNotExist(err) {
				t.Fatal("rejected command created output", err)
			}
		})
	}
	if err := os.WriteFile(output, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	args := append(base, "--attempt", "2", "--target", "ordinary:a")
	if err := retryHandoffCommand(root, nil, "retry-handoff", args, pkg); err == nil || !strings.Contains(err.Error(), "output already exists") {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(output); err != nil || string(b) != "preserve" {
		t.Fatal("existing output changed", err)
	}
}
