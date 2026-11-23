package main

import (
	"strings"
	"testing"
)

func TestRepresentationFreshGenerationCanonicalCommand(t *testing.T) {
	sha := strings.Repeat("a", 64)
	args := []string{"--locale", "zh-CN", "--reconciliation-id", "fresh-successors", "--previous-snapshot-id", "learn-docs-v1-qc-028", "--previous-snapshot-sha256", sha, "--formal-impact", "docs/impact.json", "--formal-impact-sha256", sha, "--historical-documents", "docs/frozen.json", "--historical-documents-sha256", sha, "--id", "current-successor", "--reopen-id", "fresh-successor"}
	o, err := parseRepresentationFreshGenerationOptions(args)
	if err != nil || !o.FreshGeneration || o.Record || o.Reconciliation.Apply {
		t.Fatal(o, err)
	}
	old, err := parseRepresentationRevisionOptions(args)
	if err != nil || old.FreshGeneration {
		t.Fatal("old duplicate-prose-literal mode changed", old, err)
	}
	for _, flag := range []string{"--apply", "--rating", "--authority-source", "--language-authority-review-id", "--fresh-generation"} {
		if _, err := parseRepresentationFreshGenerationOptions(append(append([]string{}, args...), flag, "arbitrary")); err == nil {
			t.Fatal("uncontracted flag accepted", flag)
		}
	}
	r, err := parseRepresentationFreshGenerationOptions(append(append([]string{}, args...), "--record"))
	if err != nil || !r.Record || !r.FreshGeneration {
		t.Fatal("explicit record parsing", r, err)
	}
	if _, err := parseRepresentationFreshGenerationOptions(append(append([]string{}, args...), "--id=another")); err == nil {
		t.Fatal("multiple fresh Units accepted")
	}
	pkg, remaining, err := parseTranslationContentPackageArgs(append([]string{"quality-check", "representation-fresh-generation", "--content-package", "learn-docs-v1"}, args...))
	if err != nil || pkg != "learn-docs-v1" {
		t.Fatal("package propagation", pkg, err)
	}
	if selected, err := parseRepresentationFreshGenerationOptions(remaining[2:]); err != nil || !selected.FreshGeneration {
		t.Fatal(selected, err)
	}
}
