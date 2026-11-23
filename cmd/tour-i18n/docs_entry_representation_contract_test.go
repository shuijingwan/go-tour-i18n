package main

import (
	"strings"
	"testing"
)

func TestDocsEntryRepresentationReconciliationCanonicalCommand(t *testing.T) {
	sha := strings.Repeat("a", 64)
	pkg, args, err := parseTranslationContentPackageArgs([]string{"quality-check", "representation-reconcile", "--content-package", "learn-docs-v1", "--locale", "zh-CN", "--reconciliation-id", "docs-entry-qc028-copypaste-successors", "--previous-snapshot-id", "learn-docs-v1-qc-028", "--previous-snapshot-sha256", sha, "--formal-impact", "docs/protected-representation-evidence/docs-entry-qc028-copypaste-formal-impact.json", "--formal-impact-sha256", sha, "--historical-documents", "docs/protected-representation-evidence/docs-entry-qc028-historical-representations.json", "--historical-documents-sha256", sha})
	if err != nil || pkg != "learn-docs-v1" {
		t.Fatal(pkg, err)
	}
	o, err := parseRepresentationReconciliationOptions(args[2:])
	if err != nil || o.Apply || len(o.LanguageReviewIDs) != 0 || o.PreviousSnapshotID != "learn-docs-v1-qc-028" {
		t.Fatal("readonly composition keeps existing exact command flags", o, err)
	}
	for _, flag := range []string{"--id", "--unit-id", "--record"} {
		if _, err := parseRepresentationReconciliationOptions(append(append([]string{}, args[2:]...), flag, "arbitrary")); err == nil {
			t.Fatal("uncontracted mutation/scope override accepted", flag)
		}
	}
}
