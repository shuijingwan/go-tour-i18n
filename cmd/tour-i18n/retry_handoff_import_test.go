package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetryHandoffImportCLIContract(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "handoff.zip")
	if err := os.WriteFile(path, []byte("test invalid Handoff"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--retry-handoff", path, "--input-dir", dir, "--provider", "chatgpt", "--model", "gpt-5.6-sol-high"}
	for _, test := range []struct {
		name, pkg string
		args      []string
		want      string
	}{
		{"routes to Handoff reader", "learn-docs-v1", args, "open transport bundle"},
		{"no package", "", args, "requires --retry-handoff"},
		{"no model", "learn-docs-v1", args[:6], "requires --retry-handoff"},
		{"no provider", "learn-docs-v1", append(append([]string{}, args[:4]...), args[6:]...), "requires --retry-handoff"},
		{"no staging", "learn-docs-v1", append(append([]string{}, args[:2]...), args[4:]...), "requires --retry-handoff"},
		{"duplicate handoff", "learn-docs-v1", append(args, "--retry-handoff", path), "duplicate --retry-handoff"},
		{"single bundle conflict", "learn-docs-v1", append(args, "--bundle", "single.zip"), "without --bundle"},
		{"result conflict", "learn-docs-v1", append(args, "--result", "result.zip"), "without --bundle"},
		{"recovery conflict", "learn-docs-v1", append(args, "--generation-execution", "e", "--generation-execution-sha256", "sha"), "without --bundle"},
		{"positional argument", "learn-docs-v1", append(args, "unexpected"), "requires --retry-handoff"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := importGenerationResultBundleCommand(dir, nil, test.args, test.pkg)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
			if _, err := os.Lstat(filepath.Join(dir, "data")); !os.IsNotExist(err) {
				t.Fatal("invalid call published outputs", err)
			}
		})
	}
}
