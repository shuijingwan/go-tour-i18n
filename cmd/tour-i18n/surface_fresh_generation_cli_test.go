package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSurfaceFreshGenerationCLIContract(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		pkg   string
	}{
		{[]string{"--fresh-surface-generation"}, ""},
		{[]string{"--fresh-surface-generation=false"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-generation", "--fresh-surface-generation"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-generation", "--unit-id", "unit"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-generation", "--protected-whitespace-repair=false"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-generation", "--approved-interval-selection", "selection.json"}, "learn-docs-v1"},
	} {
		args := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-079", "--output", filepath.Join(t.TempDir(), "bundle.zip")}
		args = append(args, tc.flags...)
		if err := exportGenerationBundleCommand(t.TempDir(), nil, args, tc.pkg); err == nil || !strings.Contains(err.Error(), "fresh-surface-generation") {
			t.Fatal(args, err)
		}
	}
}

func TestSurfaceFreshRetryCLIContract(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		pkg   string
	}{
		{[]string{"--fresh-surface-retry", "--unit-id", "unit"}, ""},
		{[]string{"--fresh-surface-retry"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-retry=false", "--unit-id", "unit"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-retry", "--fresh-surface-retry", "--unit-id", "unit"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-retry", "--unit-id", "unit", "--unit-id", "other"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-retry", "--unit-id", "unit", "--protected-whitespace-repair=false"}, "learn-docs-v1"},
		{[]string{"--fresh-surface-retry", "--unit-id", "unit", "--approved-interval-selection", "selection.json"}, "learn-docs-v1"},
	} {
		args := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-079", "--output", filepath.Join(t.TempDir(), "bundle.zip")}
		args = append(args, tc.flags...)
		if err := exportGenerationBundleCommand(t.TempDir(), nil, args, tc.pkg); err == nil || !strings.Contains(err.Error(), "fresh-surface-retry") {
			t.Fatal(args, err)
		}
	}
}
