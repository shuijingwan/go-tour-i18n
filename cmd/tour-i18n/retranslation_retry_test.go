package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRetranslationRetryBatchCLIContract(t *testing.T) {
	base := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-001"}
	for _, tc := range []struct {
		name, pkg string
		args      []string
		want      string
	}{
		{"single", "", []string{"--unit-id", "one"}, "catalog is required"},
		{"exact-batch", "learn-docs-v1", []string{"--attempt", "2", "--unit-id", "one", "--unit-id", "two", "--json"}, "catalog is required"},
		{"missing-package", "", []string{"--attempt", "2", "--unit-id", "one", "--unit-id", "two"}, "explicit --content-package"},
		{"missing-attempt", "learn-docs-v1", []string{"--unit-id", "one", "--unit-id", "two"}, "--attempt in 2–999"},
		{"bad-attempt", "learn-docs-v1", []string{"--attempt", "1", "--unit-id", "one", "--unit-id", "two"}, "--attempt in 2–999"},
		{"duplicate-attempt", "learn-docs-v1", []string{"--attempt", "2", "--attempt", "3", "--unit-id", "one", "--unit-id", "two"}, "duplicate --attempt"},
		{"single-attempt", "learn-docs-v1", []string{"--attempt", "2", "--unit-id", "one"}, "requires multiple"},
		{"duplicate", "learn-docs-v1", []string{"--attempt", "2", "--unit-id", "one", "--unit-id", "one"}, "duplicate --unit-id"},
		{"empty", "learn-docs-v1", []string{"--attempt", "2", "--unit-id", "one", "--unit-id="}, "empty or duplicate"},
		{"positional", "learn-docs-v1", []string{"--attempt", "2", "--unit-id", "one", "--unit-id", "two", "three"}, "不能有位置参数"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string(nil), base...), tc.args...)
			var out bytes.Buffer
			err := retranslationRetryCommand(t.TempDir(), nil, tc.pkg, args, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %v, output %q, want %q", err, out.String(), tc.want)
			}
		})
	}
}
