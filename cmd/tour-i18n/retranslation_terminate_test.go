package main

import (
	"io"
	"strings"
	"testing"
)

func TestRetranslationTerminateCLIContract(t *testing.T) {
	base := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-012", "--snapshot-id", "qc-002"}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"missing-snapshot", base[:4], "requires --locale, --batch-id and --snapshot-id"},
		{"positionals", append(append([]string{}, base...), "extra"), "no positional arguments"},
		{"duplicate-batch", append(append([]string{}, base...), "--batch-id", "chatgpt-zh-CN-013"), "duplicate --batch-id"},
		{"unknown-mode", append(append([]string{}, base...), "--apply"), "flag provided but not defined"},
		{"absolute-snapshot-path", append(append([]string{}, base[:4]...), "--snapshot-id", "/tmp/qc-002"), "snapshot"},
		{"absolute-batch-path", []string{"--locale", "zh-CN", "--batch-id", "/tmp/batch", "--snapshot-id", "qc-002"}, "batch"},
		{"inspect-dispatch", base, "read retranslation manifest"},
		{"record-dispatch", append(append([]string{}, base...), "--record"), "read retranslation manifest"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := retranslationTerminateCommand(t.TempDir(), nil, tc.args, io.Discard); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	packageID, args, err := parseTranslationContentPackageArgs(append([]string{
		"retranslation", "terminate", "--content-package", "learn-docs-v1",
	}, base...))
	if err != nil || packageID != "learn-docs-v1" || len(args) != len(base)+2 || !readonlyGenerationCatalog(args) {
		t.Fatalf("explicit package selection not preserved: %q %v %v", packageID, args, err)
	}
}
