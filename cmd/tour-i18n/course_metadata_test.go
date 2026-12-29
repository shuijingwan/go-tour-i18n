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

func TestNativeCourseSourceIncrementalCLI(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	const path = "data/course-seo/source-descriptions.json"
	in := filepath.Join(root, "generated.json")
	courseContextWrite(t, root, path, []byte("prior"))
	courseContextWrite(t, root, "generated.json", []byte(`{"pages":[]}`))
	cat := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Route: "/lesson/1", Source: []byte("source"), SourceSHA256: hashCommandBytes([]byte("source"))}}}
	base := []string{"assemble", "--descriptions", in, "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel, "--generated-at", "2026-12-28T00:00:00Z", "--output", path}
	pins := []string{"--prior-sha256", hashCommandBytes([]byte("prior")), "--catalog-source-sha256", strings.Repeat("b", 64)}
	check := func(c *i18n.Catalog, args []string, want string) {
		t.Helper()
		if err := courseMetadataSourceCommand(root, c, args); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%v: %v, expected %q", args, err, want)
		}
		assertCourseMetadataOutput(t, path, []byte("prior"))
		assertNoCourseMetadataStaging(t, root, filepath.Base(path))
	}
	check(cat, []string{"inputs", "--locale", "en-GB"}, "usage")
	check(cat, []string{"inputs"}, "adopted source projection")
	check(cat, append(base, pins...), "adopted source projection")
	for _, flags := range [][]string{pins[:2], pins[2:], {"--prior-sha256=", "--catalog-source-sha256="}} {
		check(cat, append(base, flags...), "both SHA pins")
	}
	for i, value := range map[int]string{2: "generated.json", 10: filepath.Join(root, path), 12: strings.Repeat("0", 64)} {
		args := append(base, pins...)
		args[i] = value
		want := "exact repository-relative"
		if i == 12 {
			want = "predecessor SHA mismatch"
		}
		check(cat, args, want)
	}
	check(cat, append(append(base, pins...), pins[:2]...), "duplicate")
	other, err := i18n.NewPackagePageSEOCatalog("learn-docs-v1", "", "", cat.Pages, nil)
	if err != nil {
		t.Fatal(err)
	}
	check(other, []string{"inputs"}, "usage")
	check(other, append(base, pins...), "exact repository-relative")
}

func TestNativeCourseSourceReviseCLIContract(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	path := i18n.CourseSourceDescriptionsPath(root)
	courseContextWrite(t, root, i18n.PackageSEOSourcePath(nil), []byte("untouched"))
	cat := &i18n.Catalog{Pages: []i18n.Page{{ID: "lesson/1", Route: "/lesson/1", Source: []byte("source"), SourceSHA256: hashCommandBytes([]byte("source"))}}}
	dir := t.TempDir()
	input := filepath.Join(dir, "patch.json")
	if err := os.WriteFile(input, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(input, link); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(dir, "parent")
	if err := os.Symlink(dir, parent); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 64)
	args := []string{"revise", "--descriptions", input, "--registered-sha256", sha, "--prior-sha256", sha,
		"--catalog-source-sha256", sha, "--review-sha256", sha, "--descriptions-sha256", sha,
		"--review-id", "failed-review", "--reviewer", "reviewer", "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel,
		"--generated-at", "2026-10-03T00:00:00Z", "--page-id", "lesson/1", "--page-id", "lesson/2"}
	reject := func(c *i18n.Catalog, a []string, want string) {
		t.Helper()
		if err := courseMetadataSourceCommand(root, c, a); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%v: %v, want %q", a, err, want)
		}
		assertCourseMetadataOutput(t, path, []byte("untouched"))
		assertNoCourseMetadataStaging(t, filepath.Dir(path), filepath.Base(path))
	}
	// Exactly two repeatable --page-id flags reach the repository reader.
	reject(cat, args, "site-source-manifest.json")
	for i := 1; i < len(args)-4; i += 2 {
		short := append(append([]string{}, args[:i]...), args[i+2:]...)
		reject(cat, short, "requires")
		reject(cat, append(args, args[i:i+2]...), "duplicate")
	}
	reject(cat, args[:len(args)-4], "requires")
	for _, extra := range [][]string{{"--output", path}, {"--apply"}, {"--package", "learn-docs-v1"}, {"--locale", "fr-FR"}, {"extra"}} {
		want := "flag provided but not defined"
		if extra[0] == "extra" {
			want = "positional arguments"
		}
		reject(cat, append(args, extra...), want)
	}
	for name, want := range map[string]string{
		"relative.json": "absolute external", path: "absolute external", dir + "/../patch.json": "absolute external",
		dir: "non-symlink", link: "non-symlink", filepath.Join(parent, "patch.json"): "unsafe transport parent",
	} {
		bad := append([]string(nil), args...)
		bad[2] = name
		reject(cat, bad, want)
	}
	other, err := i18n.NewPackagePageSEOCatalog("learn-docs-v1", "", "", cat.Pages, nil)
	if err != nil {
		t.Fatal(err)
	}
	reject(other, args, "native Tour")
}

func TestRegisteredCourseQualityCLI(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	path := i18n.CourseSourceDescriptionsPath(root)
	courseContextWrite(t, root, i18n.PackageSEOSourcePath(nil), []byte("untouched"))
	cat := &i18n.Catalog{}
	dir := t.TempDir()
	input := filepath.Join(dir, "revised.json")
	finding := filepath.Join(dir, "quality.md")
	md := []byte("# Isolated finding\n")
	for p, b := range map[string][]byte{input: []byte("{}"), finding: md} {
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(finding, link); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 64)
	args := []string{"revise", "--registered-sha256", sha, "--catalog-source-sha256", sha, "--registered-review-sha256", sha, "--corpus-sha256", sha, "--finding", finding, "--finding-sha256", hashCommandBytes(md), "--descriptions", input, "--descriptions-sha256", hashCommandBytes([]byte("{}")), "--provider", "codex", "--model", i18n.FormalCodexExtraHighModel, "--generated-at", "2027-01-01T00:00:00Z", "--page-id", "lesson/1", "--page-id", "lesson/2"}
	reject := func(a []string, want string) {
		t.Helper()
		if err := courseMetadataSourceCommand(root, cat, a); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%v: %v, want %q", a, err, want)
		}
		assertCourseMetadataOutput(t, path, []byte("untouched"))
		assertNoCourseMetadataStaging(t, filepath.Dir(path), filepath.Base(path))
	}
	reject(args, "site-source-manifest.json")
	reject([]string{"inputs", "--page-id", "lesson/1", "--page-id", "lesson/2"}, "site-source-manifest.json")
	for i := 1; i < len(args)-4; i += 2 {
		reject(append(append([]string{}, args[:i]...), args[i+2:]...), "requires")
		reject(append(args, args[i:i+2]...), "duplicate")
	}
	reject(args[:len(args)-4], "requires")
	for _, flag := range []string{"--review-id", "--reviewer", "--review-sha256", "--prior-sha256"} {
		reject(append(args, flag, ""), "never both")
	}
	for _, flag := range []string{"--output", "--apply", "--package", "--locale"} {
		reject(append(args, flag, "foo"), "flag provided but not defined")
	}
	for _, a := range [][]string{{"inputs", "--locale", "uk-UA"}, {"inputs", "--apply"}, {"inputs", "--registered-sha256", sha}} {
		reject(a, "flag provided but not defined")
	}
	for p, want := range map[string]string{"quality.md": "absolute", link: "non-symlink", input: "finding SHA", dir + "/../quality.md": "absolute"} {
		bad := append([]string{}, args...)
		bad[10] = p
		reject(bad, want)
	}
	alias := append([]string{}, args...)
	alias[10], alias[12] = input, hashCommandBytes([]byte("{}"))
	reject(alias, "must be distinct")
	if err := writeCourseMetadataCAS(path, []byte("illegal"), &sha); err == nil {
		t.Fatal("stale CAS")
	}
	assertCourseMetadataOutput(t, path, []byte("untouched"))
	assertNoCourseMetadataStaging(t, filepath.Dir(path), filepath.Base(path))
}
