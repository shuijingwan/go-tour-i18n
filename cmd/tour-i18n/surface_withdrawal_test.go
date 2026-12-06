package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSurfaceWithdrawalCommandContract(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "reviewer.json")
	if err := os.WriteFile(input, []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "alias.json")
	if err := os.Symlink(input, link); err != nil {
		t.Fatal(err)
	}
	flags := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-101", "--successor-batch-id", "chatgpt-zh-CN-102", "--manifest-sha256", strings.Repeat("2", 64), "--evidence-sha256", strings.Repeat("1", 64)}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"missing-evidence", flags, "requires --locale"},
		{"symlink-evidence", append(append([]string{}, flags...), "--evidence", link), "regular non-symlink"},
		{"invalid-evidence", append(append([]string{}, flags...), "--evidence", input), "Reviewer evidence SHA"},
		{"unknown-mode", append(append([]string{}, flags...), "--apply"), "flag provided but not defined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := surfaceWithdrawalCommand(root, nil, tc.args); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	pkg, args, err := parseTranslationContentPackageArgs([]string{"quality-check", "surface-withdrawal", "--content-package", "learn-docs-v1"})
	if err != nil || pkg != "learn-docs-v1" || len(args) != 2 || !readonlyGenerationCatalog(args) {
		t.Fatal("shared content-package and readonly attachment contract", pkg, args, err)
	}
	if _, _, err := parseTranslationContentPackageArgs([]string{"quality-check", "surface-withdrawal"}); err == nil || !strings.Contains(err.Error(), "explicit --content-package") {
		t.Fatal("missing package accepted", err)
	}
}
