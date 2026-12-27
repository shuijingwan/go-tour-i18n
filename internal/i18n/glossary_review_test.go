package i18n

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlossaryReviewRequiredByRetranslationExport(t *testing.T) {
	root := t.TempDir()
	locale := "zh-CN"
	glossaryPath := writeGlossaryReviewTestGlossary(t, root, locale)
	ensureTestCurrentLocaleAuthority(t, root, locale, testLanguageAuditAuthority(locale, "Han", nil))
	options := RetranslationExportOptions{Locale: locale}
	assertBlockedByUnifiedReview := func() {
		t.Helper()
		// Compare the wrapped gate error, rather than a legacy error sentence.
		gateErr := RequireNewLanguageGlossaryReview(root, locale)
		if gateErr == nil {
			t.Fatal("strict Unified Review gate unexpectedly passed")
		}
		_, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), options)
		cause := errors.Unwrap(err)
		if cause == nil || cause.Error() != gateErr.Error() {
			t.Fatalf("export error = %v, want wrapped strict gate error %v", err, gateErr)
		}
	}

	assertBlockedByUnifiedReview()
	if _, _, err := RecordGlossaryReview(root, locale, "review-1", "independent-reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	// Historical Tour coverage does not authorize new language generation.
	if err := RequireCurrentGlossaryReview(root, locale); err != nil {
		t.Fatal(err)
	}
	assertBlockedByUnifiedReview()
	if _, err := os.Stat(filepath.Join(root, "data", "retranslation-runs", locale)); !os.IsNotExist(err) {
		t.Fatalf("blocked export created batch artifacts: %v", err)
	}
	recordSyntheticUnifiedReview(t, root, "export-review", locale)
	if _, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), options); err != nil {
		t.Fatalf("export with current passed Unified Review: %v", err)
	}
	glossary, err := os.ReadFile(glossaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(glossaryPath, append(glossary, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	// An existing export must not bypass a freshly stale Review gate.
	assertBlockedByUnifiedReview()
}

func TestGlossaryReviewBecomesStaleAfterAnyGlossaryByteChange(t *testing.T) {
	root := t.TempDir()
	locale := "zz-ZZ"
	path := writeGlossaryReviewTestGlossary(t, root, locale)
	if _, _, err := RecordGlossaryReview(root, locale, "review-1", "reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	if err := RequireCurrentGlossaryReview(root, locale); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), "missing or stale") {
		t.Fatalf("changed glossary error = %v", err)
	}
}

func TestGlossaryReviewRejectsInvalidReceipts(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*GlossaryReviewReceipt) []byte
		want   string
	}{
		{name: "malformed", mutate: func(*GlossaryReviewReceipt) []byte { return []byte("{") }, want: "malformed"},
		{name: "non-passed", mutate: func(receipt *GlossaryReviewReceipt) []byte {
			receipt.Decision = "failed"
			receipt.Findings = []string{"术语决策不稳定"}
			return marshalGlossaryReviewTestReceipt(t, receipt)
		}, want: "non-passed"},
		{name: "wrong locale", mutate: func(receipt *GlossaryReviewReceipt) []byte {
			receipt.Locale = "other-AA"
			return marshalGlossaryReviewTestReceipt(t, receipt)
		}, want: "wrong locale"},
		{name: "rubric mismatch", mutate: func(receipt *GlossaryReviewReceipt) []byte {
			receipt.Rubric = "glossary-review/v0"
			return marshalGlossaryReviewTestReceipt(t, receipt)
		}, want: "rubric/version mismatch"},
		{name: "schema mismatch", mutate: func(receipt *GlossaryReviewReceipt) []byte {
			receipt.SchemaVersion++
			return marshalGlossaryReviewTestReceipt(t, receipt)
		}, want: "schema/version mismatch"},
		{name: "glossary path mismatch", mutate: func(receipt *GlossaryReviewReceipt) []byte {
			receipt.GlossaryPath = "locales/other-AA/glossary.yaml"
			return marshalGlossaryReviewTestReceipt(t, receipt)
		}, want: "glossary path mismatch"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			locale := "zz-ZZ"
			writeGlossaryReviewTestGlossary(t, root, locale)
			receipt, path, err := RecordGlossaryReview(root, locale, "review-1", "reviewer", "passed", nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, test.mutate(receipt), 0644); err != nil {
				t.Fatal(err)
			}
			if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("invalid receipt error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestGlossaryReviewRejectsAmbiguousCurrentAuthority(t *testing.T) {
	root := t.TempDir()
	locale := "zz-ZZ"
	writeGlossaryReviewTestGlossary(t, root, locale)
	for _, reviewID := range []string{"review-1", "review-2"} {
		if _, _, err := RecordGlossaryReview(root, locale, reviewID, "reviewer", "passed", nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous receipt error = %v", err)
	}
}

func TestGlossaryReviewRejectsFormalAndLegacyAuthorityTogether(t *testing.T) {
	root := t.TempDir()
	locale := "legacy-AA"
	writeGlossaryReviewTestGlossary(t, root, locale)
	writeLegacyGlossaryReviewTestCoverage(t, root, locale)
	if _, _, err := RecordGlossaryReview(root, locale, "formal-review", "reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("formal and legacy authority error = %v", err)
	}
}

func TestLegacyGlossaryReviewCoverageIsFixedAndByteBound(t *testing.T) {
	root := t.TempDir()
	locale := "legacy-AA"
	glossaryPath := writeGlossaryReviewTestGlossary(t, root, locale)
	ensureTestCurrentLocaleAuthority(t, root, locale, testLanguageAuditAuthority(locale, "Latin", nil))
	writeLegacyGlossaryReviewTestCoverage(t, root, locale)
	if err := RequireCurrentGlossaryReview(root, locale); err != nil {
		t.Fatalf("current fixed legacy coverage: %v", err)
	}
	if _, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{Locale: locale}); err == nil || !strings.Contains(err.Error(), "unified Glossary Review") {
		t.Fatalf("new generation accepted Tour-only coverage: %v", err)
	}
	data, err := os.ReadFile(glossaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(glossaryPath, append(data, '#'), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), "missing or stale") {
		t.Fatalf("changed legacy glossary error = %v", err)
	}
}

func TestMatchingSurfaceReviewDoesNotGrantFutureLocaleCoverage(t *testing.T) {
	root := t.TempDir()
	locale := "future-AA"
	writeGlossaryReviewTestGlossary(t, root, locale)
	_, _, _ = writeLegacyGlossaryReviewTestSurfaceGate(t, root, locale)
	if err := RequireCurrentGlossaryReview(root, locale); err == nil || !strings.Contains(err.Error(), "missing or stale") {
		t.Fatalf("future locale with matching Surface Review error = %v", err)
	}
}

func TestRepositoryLegacyGlossaryReviewCoverageIsFrozen(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(legacyGlossaryReviewCoveragePath)))
	if err != nil {
		t.Fatal(err)
	}
	var coverage legacyGlossaryReviewCoverage
	if err := decodeStrictCourseSourceDescriptionReviewJSON(data, &coverage); err != nil {
		t.Fatal(err)
	}
	if len(coverage.Entries) != 18 {
		t.Fatalf("frozen legacy coverage entries = %d, want migration baseline 18", len(coverage.Entries))
	}
	for _, entry := range coverage.Entries {
		glossary, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(entry.GlossaryPath)))
		if err != nil {
			t.Fatalf("read %s glossary: %v", entry.Locale, err)
		}
		if got := hashBytes(glossary); got != entry.GlossarySHA256 {
			if _, err := readArchivedGlossary(root, entry.Locale, entry.GlossarySHA256); err != nil {
				t.Fatalf("%s historical glossary changed: %v", entry.Locale, err)
			}
			if legacy, err := currentLegacyGlossaryReviewCoverage(root, entry.Locale, entry.GlossaryPath, got); err != nil || legacy {
				t.Fatalf("%s historical review authorized a successor glossary: %v", entry.Locale, err)
			}
			if err := RequireCurrentGlossaryReview(root, entry.Locale); err != nil {
				t.Fatalf("%s successor glossary lacks its own review: %v", entry.Locale, err)
			}
		}
		current, err := currentLegacyGlossaryReviewCoverage(root, entry.Locale, entry.GlossaryPath, entry.GlossarySHA256)
		if err != nil {
			t.Fatalf("%s legacy provenance: %v", entry.Locale, err)
		}
		if !current {
			t.Fatalf("%s fixed legacy coverage is not current", entry.Locale)
		}
	}
}

func TestFormalGlossaryReviewDoesNotDependOnUnrelatedLegacyGate(t *testing.T) {
	root := t.TempDir()
	futureLocale := "future-AA"
	legacyLocale := "legacy-AA"
	writeGlossaryReviewTestGlossary(t, root, futureLocale)
	if _, _, err := RecordGlossaryReview(root, futureLocale, "formal-review", "reviewer", "passed", nil); err != nil {
		t.Fatal(err)
	}
	writeGlossaryReviewTestGlossary(t, root, legacyLocale)
	writeLegacyGlossaryReviewTestCoverage(t, root, legacyLocale)
	legacyGate, err := LocaleSurfaceReviewAGatePath(root, legacyLocale, "historic-review")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(legacyGate); err != nil {
		t.Fatal(err)
	}

	if err := RequireCurrentGlossaryReview(root, futureLocale); err != nil {
		t.Fatalf("formal future locale was coupled to unrelated legacy gate: %v", err)
	}
	if err := RequireCurrentGlossaryReview(root, legacyLocale); err == nil || !strings.Contains(err.Error(), "read legacy coverage Surface Review gate") {
		t.Fatalf("legacy locale with missing bound gate error = %v", err)
	}
}

func TestRepositoryLegacyGlossaryReviewCoverageRequiresUnifiedReviewForExport(t *testing.T) {
	repository := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(repository, filepath.FromSlash(legacyGlossaryReviewCoveragePath)))
	if err != nil {
		t.Fatal(err)
	}
	var coverage legacyGlossaryReviewCoverage
	if err := decodeStrictCourseSourceDescriptionReviewJSON(data, &coverage); err != nil {
		t.Fatal(err)
	}
	var selected legacyGlossaryReviewCoverageEntry
	for _, entry := range coverage.Entries {
		if entry.Locale == "zh-CN" {
			selected = entry
			break
		}
	}
	if selected.Locale == "" {
		t.Fatal("zh-CN is absent from fixed legacy coverage")
	}

	root := t.TempDir()
	frozen, err := readArchivedGlossary(repository, selected.Locale, selected.GlossarySHA256)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, selected.GlossaryPath, frozen)
	copyGlossaryReviewTestFile(t, repository, root, selected.SurfaceReviewGatePath)
	coverage.Entries = []legacyGlossaryReviewCoverageEntry{selected}
	coverageData, err := json.MarshalIndent(coverage, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	coveragePath := filepath.Join(root, filepath.FromSlash(legacyGlossaryReviewCoveragePath))
	if err := os.MkdirAll(filepath.Dir(coveragePath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(coveragePath, append(coverageData, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	ensureTestCurrentLocaleAuthority(t, root, selected.Locale, testLanguageAuditAuthority(selected.Locale, "Han", nil))
	if err := RequireCurrentGlossaryReview(root, selected.Locale); err != nil {
		t.Fatalf("exact legacy review no longer verifies: %v", err)
	}
	catalog := retranslationTestCatalog(1)
	options := RetranslationExportOptions{Locale: selected.Locale}
	if _, err := ExportRetranslationBatch(root, catalog, options); err == nil || !strings.Contains(err.Error(), "requires current Glossary Review coverage") {
		t.Fatalf("legacy review reached new language work without Unified Review: %v", err)
	}
	recordSyntheticUnifiedReview(t, root, "legacy-fixture-current-review")
	if _, err := ExportRetranslationBatch(root, catalog, options); err != nil {
		t.Fatalf("export with current independent Unified Review: %v", err)
	}
}

func writeGlossaryReviewTestGlossary(t *testing.T, root, locale string) string {
	t.Helper()
	path := filepath.Join(root, "locales", locale, "glossary.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("locale: "+locale+"\nmandatory:\n  Go: Go\nkeep:\n  - Go\n"), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func marshalGlossaryReviewTestReceipt(t *testing.T, receipt *GlossaryReviewReceipt) []byte {
	t.Helper()
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

func writeLegacyGlossaryReviewTestCoverage(t *testing.T, root, locale string) {
	t.Helper()
	gatePath, gateData, glossarySHA := writeLegacyGlossaryReviewTestSurfaceGate(t, root, locale)
	coverage := legacyGlossaryReviewCoverage{
		SchemaVersion: legacyGlossaryReviewCoverageSchemaVersion,
		EvidenceType:  legacyGlossaryReviewCoverageEvidenceType,
		Stage:         legacyGlossaryReviewCoverageStage,
		Entries: []legacyGlossaryReviewCoverageEntry{{
			Locale: locale, GlossaryPath: glossaryReviewGlossaryPath(locale), GlossarySHA256: glossarySHA,
			SurfaceReviewID: "historic-review", SurfaceReviewGatePath: gatePath, SurfaceReviewGateSHA256: hashBytes(gateData),
		}},
	}
	data, err := json.MarshalIndent(coverage, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(legacyGlossaryReviewCoveragePath))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}

func writeLegacyGlossaryReviewTestSurfaceGate(t *testing.T, root, locale string) (string, []byte, string) {
	t.Helper()
	glossary, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(glossaryReviewGlossaryPath(locale))))
	if err != nil {
		t.Fatal(err)
	}
	gate := LocaleSurfaceReviewAGate{
		// Fixed legacy coverage models historical evidence, not a new v4 review.
		// Floating to the latest schema would omit its required source identity.
		SchemaVersion: localeSurfaceReviewASchemaVersionV3,
		Locale:        locale,
		ReviewID:      "historic-review",
		Stage:         localeSurfaceReviewAStage,
		Decision:      "passed",
		Reviewer:      "historic-reviewer",
		Inputs:        LocaleSurfaceReviewAInputs{GlossarySHA256: hashBytes(glossary)},
	}
	data, err := json.MarshalIndent(gate, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	relative := filepath.ToSlash(filepath.Join("data", "locale-surface-reviews", locale, "historic-review.a-gate.json"))
	path := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	return relative, data, hashBytes(glossary)
}

func copyGlossaryReviewTestFile(t *testing.T, sourceRoot, destinationRoot, relative string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(sourceRoot, filepath.FromSlash(relative)))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(destinationRoot, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestGlossaryReviewHistoricalEvidencePhysicalIdentity(t *testing.T) {
	const locale = "zz-ZZ"
	for _, mode := range []string{"receipt", "parent", "directory", "case-alias", "legacy-coverage", "legacy-surface", "writer"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeGlossaryReviewTestGlossary(t, root, locale)
			var path string
			if strings.HasPrefix(mode, "legacy-") {
				writeLegacyGlossaryReviewTestCoverage(t, root, locale)
				path = filepath.Join(root, legacyGlossaryReviewCoveragePath)
				if mode == "legacy-surface" {
					names, err := filepath.Glob(filepath.Join(root, "data", "locale-surface-reviews", locale, "*.a-gate.json"))
					if err != nil || len(names) != 1 {
						t.Fatal(names, err)
					}
					path = names[0]
				}
			} else {
				_, p, err := RecordGlossaryReview(root, locale, "test-fixture", "fixture-reviewer", "passed", nil)
				if err != nil {
					t.Fatal(err)
				}
				path = p
			}
			if err := RequireCurrentGlossaryReview(root, locale); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "directory":
				if err := os.Mkdir(filepath.Join(filepath.Dir(path), "other.review.json"), 0755); err != nil {
					t.Fatal(err)
				}
			case "case-alias":
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(strings.Replace(string(b), `"decision":`, `"DECISION":"failed", "decision":`, 1)), 0644); err != nil {
					t.Fatal(err)
				}
			default:
				if mode == "parent" || mode == "writer" {
					path = filepath.Dir(path)
				}
				if err := os.Rename(path, path+".saved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path+".saved", path); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "writer" {
				if _, _, err := RecordGlossaryReview(root, locale, "other", "fixture-reviewer", "failed", []string{"example"}); err == nil {
					t.Fatal("wrote via symlink")
				}
				if _, err := os.Lstat(filepath.Join(path+".saved", "other.review.json")); !os.IsNotExist(err) {
					t.Fatal("aliased write", err)
				}
				return
			}
			if err := RequireCurrentGlossaryReview(root, locale); err == nil {
				t.Fatal("unsafe historical receipt accepted")
			}
		})
	}
}
