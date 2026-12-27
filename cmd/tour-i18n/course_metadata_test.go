package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestStageCourseV1RevisionBundleAndLand(t *testing.T) {
	root, catalog, _, _, _ := courseActivationContextFixture(t)
	courseContextWrite(t, root, "docs/COURSE_SEO_METADATA.md", courseContextRead(t, "../..", "docs/COURSE_SEO_METADATA.md"))
	const basePath = "locales/zh-CN/course-metadata.json"
	base, err := i18n.AssembleCourseMetadata(root, catalog, i18n.CourseMetadataAssemblyOptions{SchemaVersion: 1, Locale: "zh-CN", Provider: "codex", Model: i18n.FormalGenerationModel, GeneratedAt: "2026-12-22T00:00:00Z", Descriptions: []byte(`{"pages":[{"page_id":"lesson/1","description":"A complete synthetic description grounded in the current lesson content."}]}`)})
	if err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, basePath, base)
	finding := filepath.Join(root, "data/locale-surface-reviews/zh-CN/course-v1-fixture.md")
	courseContextWrite(t, root, "data/locale-surface-reviews/zh-CN/course-v1-fixture.md", []byte("# Engineering fixture\n\nClarify lesson/1.\n"))
	zip := filepath.Join(t.TempDir(), "v1-revise.zip")
	mustStage(t, root, catalog, "", "bundle-prepare", "language_generation", "--task", "course-revise", "--page-id", "lesson/1", "--finding", finding, "--output", zip)
	b, err := os.ReadFile(zip)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkCourseMaintenanceGenerationBundleCommand(root, catalog, []string{"--bundle", zip}); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "synthetic.json")
	if err := os.WriteFile(input, []byte(`{"pages":[{"page_id":"lesson/1","description":"A revised synthetic description grounded in the current lesson content."}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--apply", "--task", "revise", "--bundle", zip, "--bundle-sha256", hashCommandBytes(b), "--descriptions", input, "--provider", "codex", "--model", i18n.FormalGenerationModel, "--generated-at", "2026-12-22T01:00:00Z"}
	if r, err := runStageFixture(t, root, catalog, "", "seo-land", append(append([]string{}, args...), "--schema-version", "2")...); err == nil || r.Result != "PARTIAL" || r.Mutation != "none" || r.FailedStep != "seo_validation" || !bytes.Equal(base, courseContextRead(t, root, basePath)) {
		t.Fatal("wrong schema accepted, metadata changed or incorrect validation boundary", err, r)
	}
	mustStage(t, root, catalog, "", "seo-land", "seo_ready_for_surface", append(args, "--schema-version", "1")...)
	var result i18n.CourseMetadata
	if err := json.Unmarshal(courseContextRead(t, root, basePath), &result); err != nil || result.SchemaVersion != 1 || len(result.Pages) != 1 || result.Pages[0].Generation.GeneratedAt != "2026-12-22T01:00:00Z" {
		t.Fatal("v1 result identity", err)
	}
}

func TestWriteCourseMetadataAtomicCreatesOutput(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "course-metadata.json")
	want := []byte("new complete metadata\n")
	if err := writeCourseMetadataAtomic(output, want); err != nil {
		t.Fatal(err)
	}
	assertCourseMetadataOutput(t, output, want)
	assertNoCourseMetadataStaging(t, dir, filepath.Base(output))
}

func TestWriteCourseMetadataAtomicReplacesOutput(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "course-metadata.json")
	if err := os.WriteFile(output, []byte("old metadata\n"), 0644); err != nil {
		t.Fatal(err)
	}
	want := []byte("new complete metadata\n")
	if err := writeCourseMetadataAtomic(output, want); err != nil {
		t.Fatal(err)
	}
	assertCourseMetadataOutput(t, output, want)
	assertNoCourseMetadataStaging(t, dir, filepath.Base(output))
}

func TestWriteCourseMetadataAtomicRejectsInvalidParent(t *testing.T) {
	tests := []struct {
		name   string
		output func(string) string
	}{
		{"missing", func(root string) string { return filepath.Join(root, "missing", "course-metadata.json") }},
		{"not directory", func(root string) string {
			parent := filepath.Join(root, "parent-file")
			if err := os.WriteFile(parent, []byte("not a directory"), 0644); err != nil {
				t.Fatal(err)
			}
			return filepath.Join(parent, "course-metadata.json")
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			output := test.output(root)
			if err := writeCourseMetadataAtomic(output, []byte("metadata\n")); err == nil {
				t.Fatal("write with invalid parent succeeded")
			}
			if _, err := os.Lstat(output); err == nil {
				t.Fatal("target exists after failed write")
			}
			assertNoCourseMetadataStaging(t, root, filepath.Base(output))
		})
	}
}

func TestAssembleCourseMetadataValidationFailurePreservesOutput(t *testing.T) {
	root := t.TempDir()
	descriptions := filepath.Join(root, "descriptions.json")
	if err := os.WriteFile(descriptions, []byte(`{"pages":[],"unknown":true}`), 0644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "course-metadata.json")
	old := []byte("existing complete metadata\n")
	if err := os.WriteFile(output, old, 0644); err != nil {
		t.Fatal(err)
	}
	catalog := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Route: "/lesson/1"}}}
	err := assembleCourseMetadata(root, catalog, []string{
		"--locale", "test-LOCALE",
		"--descriptions", descriptions,
		"--provider", "codex",
		"--model", "fixture-model",
		"--generated-at", "2026-08-26T01:02:03Z",
		"--output", output,
	})
	if err == nil {
		t.Fatal("assemble with incomplete descriptions succeeded")
	}
	assertCourseMetadataOutput(t, output, old)
	assertNoCourseMetadataStaging(t, root, filepath.Base(output))
}

func TestCourseMetadataSourceAssembleValidationFailurePreservesOutput(t *testing.T) {
	root := t.TempDir()
	descriptions := filepath.Join(root, "source-descriptions.json")
	if err := os.WriteFile(descriptions, []byte(`{"pages":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "canonical-source-descriptions.json")
	old := []byte("existing complete source-description asset\n")
	if err := os.WriteFile(output, old, 0644); err != nil {
		t.Fatal(err)
	}
	catalog := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Route: "/lesson/1"}}}
	err := courseMetadataSourceCommand(root, catalog, []string{
		"assemble", "--descriptions", descriptions, "--provider", "codex", "--model", "fixture-model", "--generated-at", "2026-09-15T01:02:03Z", "--output", output,
	})
	if err == nil {
		t.Fatal("source assemble with malformed descriptions succeeded")
	}
	assertCourseMetadataOutput(t, output, old)
	assertNoCourseMetadataStaging(t, root, filepath.Base(output))
}

func TestReviseCourseMetadataValidationFailurePreservesOutput(t *testing.T) {
	root := t.TempDir()
	descriptions := filepath.Join(root, "revision-descriptions.json")
	if err := os.WriteFile(descriptions, []byte(`{"pages":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "course-metadata.json")
	old := []byte("existing complete metadata\n")
	if err := os.WriteFile(output, old, 0644); err != nil {
		t.Fatal(err)
	}
	catalog := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Route: "/lesson/1"}}}
	err := reviseCourseMetadata(root, catalog, []string{
		"--locale", "test-LOCALE",
		"--descriptions", descriptions,
		"--provider", "chatgpt",
		"--model", "gpt-5.6-sol-high",
		"--generated-at", "2026-09-17T03:04:05Z",
		"--output", output,
	})
	if err == nil || !strings.Contains(err.Error(), "select at least one page") {
		t.Fatalf("revision with empty subset error=%v", err)
	}
	assertCourseMetadataOutput(t, output, old)
	assertNoCourseMetadataStaging(t, root, filepath.Base(output))
}

func assertCourseMetadataOutput(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("output=%q, want exact bytes %q", got, want)
	}
}

func assertNoCourseMetadataStaging(t *testing.T, dir, outputBase string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "."+outputBase+".staging-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("staging files remain: %v", matches)
	}
}
