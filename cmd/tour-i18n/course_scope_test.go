package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestCourseMetadataOutputScope(t *testing.T) {
	root, c, _, _, old := courseActivationContextFixture(t)
	dir := filepath.Join(root, "locales", "zh-CN")
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(dir, alias); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "locales", "other", "course-metadata.json")
	if err := os.MkdirAll(filepath.Dir(outside), 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(alias, "course-metadata.json"), outside, filepath.Join(root, "data", "new-authority.json"), link} {
		args := []string{"--locale", "zh-CN", "--schema-version", "1", "--provider", "fixture", "--model", "fixture", "--generated-at", "2026-12-22T01:00:00Z", "--descriptions", filepath.Join(root, "replacement.json"), "--output", path}
		if err := refreshCourseMetadata(root, c, args); err == nil {
			t.Error("refresh bypassed canonical transaction or wrote outside its scope", path)
		}
		if err := assembleCourseMetadata(root, c, args); err == nil {
			t.Error("assembly wrote outside its scope", path)
		}
		assertCourseMetadataOutput(t, filepath.Join(dir, "course-metadata.json"), old)
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatal("cross-locale write")
	}
	if _, err := os.Readlink(link); err != nil {
		t.Fatal("link was replaced", err)
	}
}

func TestStageCourseRefreshValidationBoundary(t *testing.T) {
	root, c, _, _, old := courseActivationContextFixture(t)
	courseContextWrite(t, root, "docs/COURSE_SEO_METADATA.md", courseContextRead(t, "../..", "docs/COURSE_SEO_METADATA.md"))
	zip := filepath.Join(t.TempDir(), "refresh.zip")
	mustStage(t, root, c, "", "bundle-prepare", "language_generation", "--task", "course-refresh", "--output", zip)
	b, err := os.ReadFile(zip)
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(root, "replacement.json")
	args := []string{"--apply", "--task", "refresh", "--bundle", zip, "--bundle-sha256", hashCommandBytes(b), "--descriptions", input, "--provider", "codex", "--model", i18n.FormalGenerationModel, "--generated-at", "2026-12-22T01:00:00Z", "--schema-version", "1"}
	valid := courseContextRead(t, root, "replacement.json")
	courseContextWrite(t, root, "replacement.json", []byte(`{"pages":[{"page_id":"lesson/1","description":"short"}]}`))
	r, err := runStageFixture(t, root, c, "", "seo-land", args...)
	if err == nil || r.Mutation != "none" || !strings.Contains(err.Error(), "minimum") {
		t.Fatal("invalid description", r, err)
	}
	assertCourseMetadataOutput(t, filepath.Join(root, "locales/zh-CN/course-metadata.json"), old)
	if _, err := os.Stat(filepath.Join(root, "data/course-seo/history")); !os.IsNotExist(err) {
		t.Fatal("archives written before validation")
	}
	courseContextWrite(t, root, "replacement.json", valid)
	r = mustStage(t, root, c, "", "seo-land", "seo_ready_for_surface", args...)
	if r.Mutation != "known" || r.Facts["transition_identity_sha256"] == nil || len(r.Artifacts) != 4 {
		t.Fatal("missing native transaction", r)
	}
	after := courseContextRead(t, root, "locales/zh-CN/course-metadata.json")
	if bytes.Equal(after, old) {
		t.Fatal("unchanged canonical")
	}
	if _, err := i18n.LoadCourseMetadata(root, "zh-CN", c); err != nil {
		t.Fatal(err)
	}
	if r, err := runStageFixture(t, root, c, "", "seo-land", args...); err == nil || r.Mutation != "none" {
		t.Fatal("reused obsolete bundle", r, err)
	}
	assertCourseMetadataOutput(t, filepath.Join(root, "locales/zh-CN/course-metadata.json"), after)
}

// Exercise the public dispatch, not just the test path with an injected
// Catalog. Native SEO must reach its own gate with no Site registry.
func TestStageSEOOwnsCatalogScope(t *testing.T) {
	root := t.TempDir()
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(root, "_content/tour"), os.DirFS(filepath.Join(repo, "_content/tour"))); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv"} {
		courseContextWrite(t, root, p, courseContextRead(t, repo, p))
	}
	courseContextWrite(t, root, sitecontent.PackageMembershipPath, []byte("unrelated invalid registry"))
	c, err := loadNativeCommandCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = sitecontent.AttachRegisteredTranslationPackagesReadonly(root, c); err == nil {
		t.Fatal("registry fixture did not fail")
	}
	if err := os.MkdirAll(filepath.Join(root, "locales/en-GB"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	if err := run([]string{"catalog"}); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatal("missing command must return usage", err)
	}
	bundle := filepath.Join(root, "absent.zip")
	for _, args := range [][]string{
		{"bundle-prepare", "--task", "course-refresh", "--output", bundle},
		{"seo-land", "--apply", "--task", "revise", "--bundle", bundle, "--bundle-sha256", "bad", "--schema-version", "2", "--provider", "fixture", "--model", "fixture", "--generated-at", "2026-12-22T01:00:00Z"},
	} {
		var rejected error
		raw := captureStdout(t, func() error {
			rejected = run(append([]string{"stage", args[0], "--locale", "en-GB"}, args[1:]...))
			return nil
		})
		var r lifecycleStageResult
		if err := json.Unmarshal(raw, &r); err != nil || rejected == nil || r.Mutation != "none" || r.Locale != "en-GB" || (!strings.Contains(r.Error, "locales/en-GB") && !strings.Contains(r.Error, "absent.zip")) {
			t.Fatal("wrong gate", err, rejected, r)
		}
	}
	if _, err = os.Lstat(bundle); !os.IsNotExist(err) {
		t.Fatal("published a bundle")
	}
}

func TestCourseCASRejectsChangedBase(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "asset.json")
	absent, err := courseOutputIdentity(path)
	if err != nil || *absent != "" {
		t.Fatal("absent asset", err)
	}
	if err := writeCourseMetadataCAS(path, []byte("one"), absent); err != nil {
		t.Fatal(err)
	}
	if err := writeCourseMetadataCAS(path, []byte("two"), absent); err == nil {
		t.Fatal("overwrote existing asset")
	}
	one, err := courseOutputIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeCourseMetadataCAS(path, []byte("two"), one); err != nil {
		t.Fatal(err)
	}
	if err := writeCourseMetadataCAS(path, []byte("three"), one); err == nil {
		t.Fatal("overwrote changed asset")
	}
	assertCourseMetadataOutput(t, path, []byte("two"))
	assertNoCourseMetadataStaging(t, root, filepath.Base(path))
	if _, _, err := courseOutputScope(root, path, path, "other.json"); err == nil {
		t.Fatal("overwrote input")
	}
}

// Only an explicit full localization can replace a v1 base with v2. A
// version-preserving refresh, a bundle, or an archive grants no Surface A.
func TestCourseV1ToV2FullAssembly(t *testing.T) {
	for _, route := range []string{"direct", "stage"} {
		t.Run(route, func(t *testing.T) { testCourseV1ToV2FullAssembly(t, route) })
	}
}

func testCourseV1ToV2FullAssembly(t *testing.T, route string) {
	root, c, _, _, old := courseActivationContextFixture(t)
	courseContextWrite(t, root, "docs/COURSE_SEO_METADATA.md", courseContextRead(t, "../..", "docs/COURSE_SEO_METADATA.md"))
	courseContextWrite(t, root, "source.json", []byte(`{"pages":[{"page_id":"lesson/1","description":"This example lesson introduces a short exercise on using Go."}]}`))
	source := i18n.CourseSourceDescriptionsPath(root)
	target := filepath.Join(root, "locales/zh-CN/course-metadata.json")
	input := filepath.Join(root, "replacement.json")
	provenance := []string{"--provider", "fixture", "--model", "synthetic", "--generated-at", "2026-12-22T01:00:00Z"}
	if err := courseMetadataSourceCommand(root, c, append([]string{"assemble", "--descriptions", filepath.Join(root, "source.json"), "--output", source}, provenance...)); err != nil {
		t.Fatal(err)
	}
	z := filepath.Join(t.TempDir(), "localize.zip")
	prepare := []string{"--task", "course-localization", "--output", z}
	if r, err := runStageFixture(t, root, c, "", "bundle-prepare", prepare...); err == nil || r.Mutation != "none" || !strings.Contains(err.Error(), "review gate") {
		t.Fatal("unreviewed English source", r, err)
	}
	sourceData, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	p := c.Pages[0]
	catalog := courseContextJSON(t, []struct {
		ID    string `json:"page_id"`
		Route string `json:"route"`
		SHA   string `json:"source_sha256"`
	}{{p.ID, p.Route, p.SourceSHA256}})
	const review = "synthetic-review"
	evidence, err := i18n.CourseSourceDescriptionReviewEvidencePath("", review)
	if err != nil {
		t.Fatal(err)
	}
	block := courseContextJSON(t, map[string]any{
		"review_id": review, "decision": "passed", "reviewer": "synthetic-independent",
		"artifact_sha256": courseContextSHA(sourceData), "catalog_source_sha256": courseContextSHA(catalog),
		"source_description_schema_version": 1, "generator_contract": i18n.CourseSourceDescriptionsGeneratorContract,
		"prompt_version": i18n.CourseSourceDescriptionsPromptVersion, "page_count": 1,
	})
	courseContextWrite(t, root, evidence, []byte("<!-- course-source-description-review:start -->\n"+string(block)+"\n<!-- course-source-description-review:end -->\n"))
	record := []string{"review-record", "--review-id", review, "--reviewer", "synthetic-independent"}
	if err := courseMetadataSourceCommand(root, c, record); err != nil {
		t.Fatal(err)
	}
	if err := courseMetadataSourceCommand(root, c, record); err == nil {
		t.Fatal("replaced review")
	}
	if route == "stage" {
		// An exact on-disk SHA does not turn a malformed v1 into a valid
		// historical base. Its old source and target may legitimately be
		// stale, so do not require today's content hashes here.
		for _, tc := range []struct {
			name   string
			change func(*i18n.CoursePageMetadata)
		}{
			{"missing model", func(p *i18n.CoursePageMetadata) { p.Generation.Model = "" }},
			{"malformed target", func(p *i18n.CoursePageMetadata) { p.TargetSHA256 = "bad-hash" }},
			{"missing description", func(p *i18n.CoursePageMetadata) { p.Description = "" }},
			{"v2-only binding", func(p *i18n.CoursePageMetadata) { p.SourceDescriptionSHA256 = strings.Repeat("0", 64) }},
		} {
			var v1 i18n.CourseMetadata
			if err := json.Unmarshal(old, &v1); err != nil {
				t.Fatal(err)
			}
			tc.change(&v1.Pages[0])
			bad := courseContextJSON(t, v1)
			courseContextWrite(t, root, "locales/zh-CN/course-metadata.json", bad)
			dst := filepath.Join(t.TempDir(), "invalid-base.zip")
			r, err := runStageFixture(t, root, c, "", "bundle-prepare", "--task", "course-localization", "--output", dst)
			if err == nil || r.Mutation != "none" || r.Facts["base_sha256"] != nil {
				t.Errorf("%s: invalid predecessor offered for migration, stop=%s mutation=%s err=%v", tc.name, r.Stop, r.Mutation, err)
			}
			if _, err := os.Lstat(dst); !os.IsNotExist(err) {
				t.Errorf("%s: published transport for invalid predecessor", tc.name)
			}
			assertCourseMetadataOutput(t, target, bad)
		}
		courseContextWrite(t, root, "locales/zh-CN/course-metadata.json", old)
	}
	prepared := mustStage(t, root, c, "", "bundle-prepare", "language_generation", prepare...)
	check := []string{"--locale", "zh-CN", "--bundle", z}
	if err := checkCourseLocalizationGenerationBundleCommand(root, c, check); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(z)
	if err != nil {
		t.Fatal(err)
	}
	land := append([]string{"--apply", "--task", "localization", "--bundle", z, "--bundle-sha256", courseContextSHA(b), "--descriptions", input, "--schema-version", "2"}, provenance...)
	if r, err := runStageFixture(t, root, c, "", "seo-land", land...); err == nil || r.Mutation != "none" || !strings.Contains(err.Error(), "absent") {
		t.Fatal("initial localization replaced existing v1", r, err)
	}
	args := append([]string{"--locale", "zh-CN", "--schema-version", "2", "--output", target, "--descriptions", input}, provenance...)
	if err := refreshCourseMetadata(root, c, args); err == nil {
		t.Fatal("refresh migrated schema")
	}
	assertCourseMetadataOutput(t, target, old)
	if route == "direct" {
		if err := assembleCourseMetadata(root, c, args); err != nil {
			t.Fatal(err)
		}
	} else {
		if prepared.Facts["base_sha256"] != courseContextSHA(old) {
			t.Fatal("v1 base not identified", prepared)
		}
		pinned := append(append([]string{}, land...), "--base-sha256", courseContextSHA(old))
		for _, bad := range [][]string{
			append(append([]string{}, land...), "--base-sha256", strings.Repeat("0", 64)),
			append(append([]string{}, land...), "--base-sha256", ""),
			append(append([]string{}, pinned...), "--base-sha256", courseContextSHA(old)),
		} {
			if r, err := runStageFixture(t, root, c, "", "seo-land", bad...); err == nil || r.Mutation != "none" {
				t.Fatal("unbound replacement", r, err)
			}
			assertCourseMetadataOutput(t, target, old)
		}
		courseContextWrite(t, root, "locales/zh-CN/course-metadata.json", append(bytes.Clone(old), ' '))
		if r, err := runStageFixture(t, root, c, "", "seo-land", pinned...); err == nil || r.Mutation != "none" {
			t.Fatal("changed predecessor", r, err)
		}
		if _, err := os.Stat(filepath.Join(root, "data/course-seo/history")); !os.IsNotExist(err) {
			t.Fatal("publication before validation", err)
		}
		courseContextWrite(t, root, "locales/zh-CN/course-metadata.json", old)
		r := mustStage(t, root, c, "", "seo-land", "seo_ready_for_surface", pinned...)
		if r.Mutation != "known" || len(r.Artifacts) != 2 || r.Artifacts[0].SHA256 != courseContextSHA(old) || r.Facts["base_sha256"] != courseContextSHA(old) {
			t.Fatal("archive or provenance", r)
		}
		if r, err := runStageFixture(t, root, c, "", "seo-land", pinned...); err == nil || r.Mutation != "none" {
			t.Fatal("replayed replacement", r, err)
		}
	}
	current, err := i18n.LoadCourseMetadata(root, "zh-CN", c)
	if err != nil || current.SchemaVersion != 2 || len(current.Pages) != 1 || current.Pages[0].SourceDescriptionSHA256 == "" || current.Pages[0].Generation.Model != "synthetic" {
		t.Fatal(current, err)
	}
	assertCourseMetadataOutput(t, filepath.Join(root, "data/course-seo/history/zh-CN", courseContextSHA(old)+".json"), old)
	if _, err := os.Stat(filepath.Join(root, "data/course-seo/transitions")); !os.IsNotExist(err) {
		t.Fatal("full assembly published a refresh transition")
	}
	after := courseContextRead(t, root, "locales/zh-CN/course-metadata.json")
	if route == "stage" {
		replaceCurrent := append(append([]string{}, land...), "--base-sha256", courseContextSHA(after))
		if r, err := runStageFixture(t, root, c, "", "seo-land", replaceCurrent...); err == nil || r.Mutation != "none" {
			t.Fatal("v2 replacement through v1 path", r, err)
		}
		assertCourseMetadataOutput(t, target, after)
		const finding = "data/locale-surface-reviews/zh-CN/revision-test.md"
		courseContextWrite(t, root, finding, []byte("Test finding for lesson/1."))
		for _, detail := range []string{"First", "Second"} {
			zip := filepath.Join(t.TempDir(), "revise.zip")
			mustStage(t, root, c, "", "bundle-prepare", "language_generation", "--task", "course-revise", "--page-id", "lesson/1", "--finding", filepath.Join(root, finding), "--output", zip)
			zb, err := os.ReadFile(zip)
			if err != nil {
				t.Fatal(err)
			}
			courseContextWrite(t, root, "replacement.json", []byte(`{"pages":[{"page_id":"lesson/1","description":"`+detail+` synthetic revision for the complete lesson in this fixture."}]}`))
			revise := append([]string{"--apply", "--task", "revise", "--bundle", zip, "--bundle-sha256", courseContextSHA(zb), "--descriptions", input, "--schema-version", "2"}, provenance...)
			if r, err := runStageFixture(t, root, c, "", "seo-land", append(append([]string{}, revise...), "--base-sha256", courseContextSHA(after))...); err == nil || r.Mutation != "none" {
				t.Fatal("mixed base", r, err)
			}
			mustStage(t, root, c, "", "seo-land", "seo_ready_for_surface", revise...)
			updated, err := i18n.LoadCourseMetadata(root, "zh-CN", c)
			if err != nil || !strings.HasPrefix(updated.Pages[0].Description, detail) {
				t.Fatal("v2 consumer", updated, err)
			}
			if r, err := runStageFixture(t, root, c, "", "seo-land", revise...); err == nil || r.Mutation != "none" {
				t.Fatal("stale revise", r, err)
			}
			assertCourseMetadataOutput(t, filepath.Join(root, "data/course-seo/history/zh-CN", courseContextSHA(old)+".json"), old)
		}
		after = courseContextRead(t, root, "locales/zh-CN/course-metadata.json")
	}
	args[3] = "1"
	if err := assembleCourseMetadata(root, c, args); err == nil {
		t.Fatal("silent downgrade")
	}
	assertCourseMetadataOutput(t, target, after)
	courseContextWrite(t, root, evidence, append(block, '\n'))
	if err := checkCourseLocalizationGenerationBundleCommand(root, c, check); err == nil {
		t.Fatal("reused bundle after review changed")
	}
	if _, err := i18n.LoadCourseMetadata(root, "zh-CN", c); err == nil {
		t.Fatal("loaded metadata after review changed")
	}
}

func TestCourseRootStagingMustBeNew(t *testing.T) {
	root, c, _, _, old := courseActivationContextFixture(t)
	run := func(dest string) error {
		return refreshCourseMetadata(root, c, []string{
			"--locale", "zh-CN", "--schema-version", "1",
			"--provider", "fixture", "--model", "fixture", "--generated-at", "2026-10-09T02:29:24Z",
			"--descriptions", filepath.Join(root, "replacement.json"), "--output", dest,
		})
	}
	if err := run(filepath.Join(root, "new.json")); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "existing-plan.json")
	original := []byte("{\"review\":\"existing\"}\n")
	courseContextWrite(t, root, "existing-plan.json", original)
	if err := run(target); err == nil {
		t.Error("overwrote a root-level plan")
	}
	assertCourseMetadataOutput(t, target, original)
	assertCourseMetadataOutput(t, filepath.Join(root, "locales/zh-CN/course-metadata.json"), old)
}
