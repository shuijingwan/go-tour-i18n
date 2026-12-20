package i18n

import (
	"strings"
	"testing"
)

func TestStructuredSessionRejectsPriorQCReviewer(t *testing.T) {
	root := t.TempDir()
	results := QualityCheckResults{SchemaVersion: QualityCheckResultsSchemaVersion, EvidenceType: QualityCheckResultsEvidenceType, Locale: "zh-CN", SnapshotID: "qc-fixture", ReviewerSession: "actual-qc-reviewer"}
	writeSnapshotSource(t, root, "data/quality-check-snapshots/zh-CN/qc-fixture/quality-check-results.json", mustJSON(results))
	if err := CheckUnifiedLanguageRole(root, "zh-CN", results.ReviewerSession, "generation"); err == nil || !strings.Contains(err.Error(), "role/session collision") {
		t.Fatal("prior independent QC reviewer accepted for Generation", err)
	}
	if err := CheckUnifiedLanguageRole(root, "zh-CN", "authorized-successor", "generation"); err != nil {
		t.Fatal("independent successor rejected", err)
	}
	if err := CheckUnifiedLanguageRole(root, "zh-CN", results.ReviewerSession, "reviewer"); err != nil {
		t.Fatal("same-role Reviewer continuation rejected", err)
	}
}
