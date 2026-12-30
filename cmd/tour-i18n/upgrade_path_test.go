package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

// Replay two registered English epochs in a private repository. No edits
// to accepted evidence, no network and no model calls. All replacement
// descriptions and independent decisions below are synthetic test data.
func upgradeEpoch(t *testing.T, root, revision string, paths ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"archive", revision, "--"}, paths...)...)
	cmd.Dir = "../.."
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(out)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir || h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		if h.Typeflag != tar.TypeReg || !filepath.IsLocal(h.Name) {
			t.Fatal(h.Name)
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		courseContextWrite(t, root, h.Name, b)
		if err := os.Chmod(filepath.Join(root, h.Name), h.FileInfo().Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func upgradeReview(t *testing.T, root, id string) {
	t.Helper()
	z := filepath.Join(t.TempDir(), "independent.zip")
	r := mustStage(t, root, nil, "", "bundle-prepare", "independent_reviewer", "--task", "glossary-review", "--output", z)
	mustStage(t, root, nil, "", "glossary-record", "glossary_ready", "--apply", "--reviewer-bundle", z, "--bundle-sha256", r.Artifacts[0].SHA256, "--review-id", id, "--reviewer", "independent-engineering-fixture", "--generation-session", "synthetic-fixture", "--decision", "passed")
}

// These two integration cases need a full Git history and the SSD test
// workspace. Keep the ordinary focused unit and CLI tests independent.
func installedTourUpgrade(t *testing.T, revision string) (string, *i18n.Catalog) {
	t.Helper()
	if os.Getenv("GO_TOUR_UPGRADE_SCALE") != "1" {
		t.Skip("opt in to the production-scale historical fixture with GO_TOUR_UPGRADE_SCALE=1")
	}
	// Never mix a synthetic campaign with the maintainer's transform store.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Cleanup(contentidentity.BeginMemoization())
	root := t.TempDir()
	paths := strings.Fields(`AGENTS.md _content internal cmd scripts docs content.go go.mod go.sum UPSTREAM_MANIFEST.tsv production/identity.json locales/zh-CN
	data/learn-docs-pages.json data/site-content-scope.json data/site-source-manifest.json data/site-shell data/site-source-contracts data/site-source-history data/source-storage-compatibility data/content-package-adoptions data/content-package-memberships data/structured-source-successors data/tour-pages.tsv data/tour-conditional-pages.tsv data/tour-examples.tsv data/glossary-source-corpus.json data/glossary-corpus-history data/unified-glossary-corpus-successors data/terminology-discovery-sources.json data/terminology-discovery-sources.zip data/glossary-review-legacy-coverage.json data/course-seo data/page-seo data/surface-config-history data/historical-construction-bytes data/unified-glossary-reviews/zh-CN-bundles`)
	for _, dir := range strings.Fields("translation-authorizations generation-archives site-workflow locale-language quality-check-reopens translation-unit-replacements translation-unit-reconciliations representation-reconciliation-reviews quality-check-snapshots retranslation-runs glossary-history glossary-compatibility unified-glossary-reviews locale-surface-reviews promotion-recoveries consumed-fresh-surface-authorities surface-revision-transports generation-provenance-authorities quality-check-review-evidence retranslation-terminations preview-tu-failures translation-runs") {
		paths = append(paths, "data/"+dir+"/zh-CN")
	}
	upgradeEpoch(t, root, revision, paths...)
	c, err := loadNativeCommandCatalog(root)
	if err != nil || len(c.Pages) != 103 {
		t.Fatal("source", err)
	}
	return root, c
}

// Existing v1 consumers can maintain their assets without a migration.
// Exercise the three upgrade commands with a separate, complete legacy base.
func TestUpgradeInstalledTourAssets(t *testing.T) {
	root, c := installedTourUpgrade(t, "01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648")
	upgradeReview(t, root, "engineering-installed")
	exerciseNativeUpgrade(t, root)
	exerciseGlossaryUpgrade(t, root, c)
}

func TestUpgradeCourseProductionScale(t *testing.T) {
	root, c := installedTourUpgrade(t, "a462a837f6efce85aa1751e06a44a4fbcdbd5402")
	const course = "locales/zh-CN/course-metadata.json"
	const glossary = "locales/zh-CN/glossary.yaml"
	const source = "data/course-seo/source-descriptions.json"
	old := courseContextRead(t, root, course)
	g := courseContextRead(t, root, glossary)
	if _, err := i18n.LoadCourseMetadata(root, "zh-CN", c); err != nil {
		t.Fatal("trusted v1", err)
	}
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil {
		upgradeReview(t, root, "engineering-initial")
	}
	t.Log("trusted v1 ready")
	z := filepath.Join(t.TempDir(), "full.zip")
	prep := mustStage(t, root, c, "", "bundle-prepare", "language_generation", "--task", "course-localization", "--output", z)
	if prep.Facts["base_sha256"] != courseContextSHA(old) || prep.Facts["page_count"] != float64(103) {
		t.Fatal(prep)
	}
	var original i18n.CourseSourceDescriptions
	if err := json.Unmarshal(courseContextRead(t, root, source), &original); err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, p := range c.Pages {
		ids = append(ids, p.ID)
	}
	land := func(task, zip string, selected []string, extra ...string) lifecycleStageResult {
		t.Helper()
		pages := []map[string]string{}
		for _, id := range selected {
			pages = append(pages, map[string]string{"page_id": id, "description": fmt.Sprintf("工程隔离测试专用课程描述，验证完整页面身份、增量更新和投影边界。测试编号 %s %s", strings.ReplaceAll(id, "/", "-"), task)})
		}
		in := filepath.Join(t.TempDir(), "fixture.json")
		courseContextWrite(t, filepath.Dir(in), filepath.Base(in), courseContextJSON(t, map[string]any{"pages": pages}))
		b, err := os.ReadFile(zip)
		if err != nil {
			t.Fatal(err)
		}
		args := []string{"--apply", "--task", task, "--bundle", zip, "--bundle-sha256", courseContextSHA(b), "--descriptions", in, "--schema-version", "2", "--provider", "engineering-fixture", "--model", "synthetic-test", "--generated-at", "2026-12-29T10:00:00Z"}
		r := mustStage(t, root, c, "", "seo-land", "seo_ready_for_surface", append(args, extra...)...)
		if r.Mutation != "known" {
			t.Fatal(r)
		}
		t.Logf("%s pages=%d zip=%d bytes", task, len(selected), len(b))
		return r
	}
	land("localization", z, ids, "--base-sha256", courseContextSHA(old))
	check := func() *i18n.CourseMetadata {
		t.Helper()
		m, e := i18n.LoadCourseMetadata(root, "zh-CN", c)
		if e != nil || m.SchemaVersion != 2 || len(m.Pages) != 103 {
			t.Fatal(e)
		}
		assertCourseMetadataOutput(t, filepath.Join(root, "data/course-seo/history/zh-CN", courseContextSHA(old)+".json"), old)
		return m
	}
	full := check()
	if _, err := runStageFixture(t, root, c, "", "bundle-prepare", "--task", "course-localization", "--output", z+"-again"); err == nil {
		t.Fatal("repeated full localization")
	}
	upgradeEpoch(t, root, "01bc6c9b6c7c4ecccc1d6093ad11c1530a5c8648", source, "data/course-seo/source-description-reviews", "data/glossary-source-corpus.json", "data/site-source-history", "data/glossary-corpus-history", "internal/tour/ui/en.json")
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err == nil {
		t.Fatal("changed corpus carried")
	}
	if _, err := i18n.LoadCourseMetadata(root, "zh-CN", c); err == nil {
		t.Fatal("changed canonical carried")
	}
	upgradeReview(t, root, "engineering-successor")
	assertCourseMetadataOutput(t, filepath.Join(root, glossary), g)
	exerciseNativeUpgrade(t, root)
	current, err := i18n.LoadCourseSourceDescriptions(root, c)
	if err != nil {
		t.Fatal(err)
	}
	var changed []string
	for i, p := range current.Pages {
		if p.Description != original.Pages[i].Description {
			changed = append(changed, p.PageID)
		}
	}
	if len(changed) != 5 {
		t.Fatal(changed)
	}
	refresh := z + "-refresh"
	t.Log("source successor ready")
	r := mustStage(t, root, c, "", "canonical-prepare", "language_generation", "--apply", "--snapshot-id", "qc-018", "--finalization-sha256", courseContextSHA(courseContextRead(t, root, "data/quality-check-snapshots/zh-CN/qc-018/finalization.json")), "--course-output", refresh)
	if r.Facts["canonical_target_count"] != float64(122) || !reflect.DeepEqual(r.Facts["selected_page_ids"], []any{changed[0], changed[1], changed[2], changed[3], changed[4]}) {
		t.Fatal(changed, r)
	}
	t.Log("exact refresh", changed)
	land("refresh", refresh, changed)
	updated := check()
	for i, p := range updated.Pages {
		if slices.Contains(changed, p.PageID) == reflect.DeepEqual(p, full.Pages[i]) {
			t.Fatal("wrong refresh membership", p.PageID)
		}
	}
	const finding = "data/locale-surface-reviews/zh-CN/fixture-course.md"
	courseContextWrite(t, root, finding, []byte("Synthetic engineering finding for welcome/1"))
	revise := z + "-revise"
	mustStage(t, root, c, "", "bundle-prepare", "language_generation", "--task", "course-revise", "--page-id", ids[0], "--finding", filepath.Join(root, finding), "--output", revise)
	land("revise", revise, ids[:1])
	last := check()
	if !reflect.DeepEqual(last.Pages[1:], updated.Pages[1:]) || reflect.DeepEqual(last.Pages[0], updated.Pages[0]) {
		t.Fatal("revise scope")
	}
	if r, e := runStageFixture(t, root, c, "", "bundle-prepare", "--task", "course-refresh", "--output", z+"-empty"); e != nil || r.Result != "NO_WORK" || r.Stop != "course_metadata_current" {
		t.Fatal(r, e)
	}
	surface, coverage, err := i18n.ExportLocaleSurfaceReviewPackage(root, "zh-CN", c)
	if err != nil || coverage.Pages != 103 || !bytes.Contains(surface, []byte(last.Pages[0].Description)) {
		t.Fatal("Stage A", coverage, err)
	}
	exerciseNativeFinding(t, root, c)
	projection, err := i18n.BuildLocaleProjection(root, c, "zh-CN", filepath.Join(t.TempDir(), "projection"))
	if err != nil {
		t.Fatal("delivery projection", err)
	}
	payload := courseContextRead(t, projection.ContentDir, "tour/course-seo.json")
	for _, p := range last.Pages {
		if !bytes.Contains(payload, []byte(p.Description)) {
			t.Fatal("delivery", p.PageID)
		}
	}
	t.Log("Stage A", coverage, "projected", len(last.Pages))
	exerciseGlossaryUpgrade(t, root, c)
}

func exerciseNativeUpgrade(t *testing.T, root string) {
	t.Helper()
	z := filepath.Join(t.TempDir(), "native.zip")
	const uiPath = "internal/tour/ui/zh-CN.json"
	base := []string{"--asset", "tour-ui", "--review-id", "20261222-zh-CN-tour-current-surface-015"}
	r := mustStage(t, root, nil, "", "native-prepare", "language_generation", append(base, "--output", z)...)
	old := courseContextRead(t, root, uiPath)
	var dst ui.Catalog
	if err := json.Unmarshal(old, &dst); err != nil {
		t.Fatal(err)
	}
	m := dst.Messages["site.validation_present"]
	m.Text += "（工程隔离测试）"
	dst.Messages["site.validation_present"] = m
	next := courseContextJSON(t, dst)
	input := filepath.Join(root, "native.json")
	args := append(base, "--apply", "--bundle", z, "--bundle-sha256", r.Artifacts[0].SHA256, "--input", input, "--input-sha256", courseContextSHA(next), "--prior-sha256", courseContextSHA(old))
	dst.Messages["tour.title"] = m
	bad := courseContextJSON(t, dst)
	courseContextWrite(t, root, "native.json", bad)
	if r, e := runStageFixture(t, root, nil, "", "native-land", replaceStageFlag(t, args, "--input-sha256", courseContextSHA(bad))...); e == nil || r.Mutation != "none" || !strings.Contains(e.Error(), "outside authorized") {
		t.Fatal(r, e)
	}
	courseContextWrite(t, root, "native.json", next)
	if r := mustStage(t, root, nil, "", "native-land", "native_ready_for_inventory", args...); r.Mutation != "known" {
		t.Fatal(r)
	}
	assertCourseMetadataOutput(t, filepath.Join(root, uiPath), next)
	t.Log("native landing ready")
	if r, e := runStageFixture(t, root, nil, "", "native-land", args...); e == nil || r.Mutation != "none" {
		t.Fatal("stale replay", r, e)
	}
	if r, e := runStageFixture(t, root, nil, "", "native-prepare", "--asset", "article-metadata", "--output", z+"-article"); e != nil || r.Result != "NO_WORK" {
		t.Fatal("unchanged article", r, e)
	}
}

func exerciseNativeFinding(t *testing.T, root string, c *i18n.Catalog) {
	t.Helper()
	const path = "locales/zh-CN/article-metadata.json"
	const finding = "data/locale-surface-reviews/zh-CN/synthetic-header.md"
	reviewed, _, err := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, "zh-CN", c)
	if err != nil {
		t.Fatal(err)
	}
	old := courseContextRead(t, root, path)
	var metadata struct {
		Locale   string                 `json:"locale"`
		Articles []i18n.ArticleMetadata `json:"articles"`
	}
	if err := json.Unmarshal(old, &metadata); err != nil {
		t.Fatal(err)
	}
	for i := range metadata.Articles {
		if metadata.Articles[i].Article == "welcome.article" {
			metadata.Articles[i].Title = "工程测试 " + metadata.Articles[i].Title
		}
	}
	next := courseContextJSON(t, metadata)
	courseContextWrite(t, root, finding, []byte("Synthetic independent finding for welcome.article/title"))
	z := filepath.Join(t.TempDir(), "header.zip")
	flags := []string{"--asset", "article-metadata", "--finding", finding, "--key", "welcome.article/title", "--surface-sha256", courseContextSHA(reviewed)}
	plan := mustStage(t, root, nil, "", "native-prepare", "language_generation", append(flags, "--output", z)...)
	input := filepath.Join(t.TempDir(), "article.json")
	courseContextWrite(t, filepath.Dir(input), filepath.Base(input), next)
	args := append(flags, "--apply", "--bundle", z, "--bundle-sha256", plan.Artifacts[0].SHA256, "--input", input, "--input-sha256", courseContextSHA(next), "--prior-sha256", courseContextSHA(old))
	mustStage(t, root, nil, "", "native-land", "native_ready_for_inventory", args...)
	assertCourseMetadataOutput(t, filepath.Join(root, path), next)
	updated, _, err := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, "zh-CN", c)
	if err != nil || bytes.Equal(reviewed, updated) {
		t.Fatal("new header not observed by Stage A", err)
	}
	t.Log("finding replaced one header and invalidated the reviewed ZIP")
}

func exerciseGlossaryUpgrade(t *testing.T, root string, c *i18n.Catalog) {
	t.Helper()
	const path = "locales/zh-CN/glossary.yaml"
	for i := 1; i <= 2; i++ {
		z := filepath.Join(t.TempDir(), "glossary.zip")
		r := mustStage(t, root, nil, "", "bundle-prepare", "language_generation", "--task", "glossary-generation", "--output", z)
		old := courseContextRead(t, root, path)
		prior := courseContextSHA(old)
		next := append(bytes.Clone(old), []byte(fmt.Sprintf("\n# engineering fixture %d\n", i))...)
		in := filepath.Join(root, "new.yaml")
		courseContextWrite(t, root, "new.yaml", next)
		args := []string{"--apply", "--prior-sha256", prior, "--bundle", z, "--bundle-sha256", r.Artifacts[0].SHA256, "--input", in, "--input-sha256", courseContextSHA(next)}
		if i == 1 {
			same := replaceStageFlag(t, replaceStageFlag(t, args, "--input", filepath.Join(root, path)), "--input-sha256", prior)
			if r, e := runStageFixture(t, root, nil, "", "glossary-land", same...); e != nil || r.Result != "NO_WORK" || r.Mutation != "none" {
				t.Fatal(r, e)
			}
		}
		if r := mustStage(t, root, nil, "", "glossary-land", "glossary_review_required", args...); r.Mutation != "known" {
			t.Fatal(r)
		}
		if _, e := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); e == nil {
			t.Fatal("inherited review")
		}
		upgradeReview(t, root, fmt.Sprintf("engineering-replacement-%d", i))
		assertCourseMetadataOutput(t, filepath.Join(root, "data/glossary-history/zh-CN", prior+".yaml"), old)
		raw, err := authorizationDiagnosisOutput(t, func() error {
			return glossaryCompatibilityCommand(root, []string{"handoff", "--locale", "zh-CN", "--old-sha256", prior})
		})
		var handoff i18n.GlossaryHandoff
		if err != nil || json.Unmarshal(raw, &handoff) != nil || handoff.Old != prior || handoff.Next != "assess" || handoff.Current != courseContextSHA(next) || handoff.Inventory["tu"] != 122 || handoff.Inventory["seo"] != 103 {
			t.Fatal("handoff", handoff, err)
		}
		edge, name, err := i18n.AssessGlossaryCompatibility(root, "zh-CN", prior, c)
		if err != nil || len(edge.Affected) != 0 {
			t.Fatal("assessment", err)
		}
		if err := i18n.CheckGlossaryCompatibilityEvidence(root, "zh-CN", name, c); err != nil {
			t.Fatal(err)
		}
		if _, err := i18n.LoadCourseMetadata(root, "zh-CN", c); err != nil {
			t.Fatal("dual-scope consumer", err)
		}
		t.Log("successor", i, handoff.Inventory, "affected", len(edge.Affected))
	}
}

func TestUpgradeCLIFailClosed(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, args := range [][]string{
		{"glossary-land", "--asset", "tour-ui", "--apply"},
		{"glossary-land", "--input", "one", "--input", "two"},
		{"glossary-land", "--bundle", "without-apply"},
		{"native-prepare", "--apply", "--asset", "tour-ui", "--output", "new.zip"},
		{"native-prepare", "--asset", "tour-ui", "--content-package", "tour-v1"},
		{"native-prepare", "--asset", "tour-ui", "--finding", "outside.md", "--output", "new.zip"},
		{"native-prepare", "--asset", "other", "--output", "new.zip"},
		{"native-land", "--asset", "tour-ui", "--asset", "article-metadata", "--apply"},
		{"native-land", "--asset", "tour-ui"},
		{"native-land", "--asset", "tour-ui", "--apply", "--output", "new.zip"},
	} {
		raw, err := authorizationDiagnosisOutput(t, func() error {
			return run(append([]string{"stage", args[0], "--locale", "zh-CN"}, args[1:]...))
		})
		var r lifecycleStageResult
		if err == nil || json.Unmarshal(raw, &r) != nil || r.Stage != args[0] || r.Result != "FAILED" || r.Stop != "input_or_gate_failure" || r.Mutation != "none" || strings.Contains(err.Error(), "no such file") {
			t.Fatal(args, r, err)
		}
	}
	for _, args := range [][]string{{}, {"--old-sha256", "one", "--old-sha256", "two"}, {"--scope", "*"}, {"--apply"}, {"--all"}, {"--evidence", "old.json"}} {
		if err := run(append([]string{"glossary-compatibility", "handoff", "--locale", "zh-CN"}, args...)); err == nil || strings.Contains(err.Error(), "no such file") {
			t.Fatal(args, err)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("preflight wrote files", entries, err)
	}
}
