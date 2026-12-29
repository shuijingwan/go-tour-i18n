package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

// Start with the actual registered predecessor, including the full source
// manifest, Content Scope and corpus. Git commits and source publications
// below occur exclusively in the isolated test directory.
func projectMaintenanceFixture(t *testing.T) (string, *FrozenSourceManifest, *i18n.GlossarySourceCorpus) {
	t.Helper()
	real, root := repositoryRoot(t), t.TempDir()
	m, err := loadSourceManifest(real)
	if err != nil || m.Adoption == nil {
		t.Fatal("adopted source fixture:", err)
	}
	copyRef := func(ref Reference, blob string, mode os.FileMode) {
		t.Helper()
		if b, err := readRegular(root, ref.Path); err == nil {
			if digest(b) != ref.SHA256 {
				t.Fatalf("fixture source conflict: %s", ref.Path)
			}
			return
		}
		b, err := readRegular(real, ref.Path)
		if err != nil || digest(b) != ref.SHA256 {
			if blob != "" {
				b, err = sourceGit(real, "cat-file", "blob", blob)
			} else {
				b, err = sourceGit(real, "show", "HEAD:"+ref.Path)
				if err != nil || digest(b) != ref.SHA256 {
					b, err = sourceGit(real, "show", "HEAD^:"+ref.Path)
				}
			}
		}
		if err != nil || digest(b) != ref.SHA256 {
			t.Fatalf("exact predecessor fixture source unavailable: %s: %v", ref.Path, err)
		}
		name := filepath.Join(root, ref.Path)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, b, mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(name, mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range m.Files {
		blob := row.ProjectBlob
		if blob == "" {
			blob = row.UpstreamBlob
		}
		copyRef(Reference{row.Path, row.SHA256}, blob, os.FileMode(row.LocalMode))
	}
	for _, ref := range []Reference{m.Adoption.Scope, m.Adoption.PageRegistry} {
		copyRef(ref, "", 0644)
	}
	for _, name := range []string{SourceManifestPath, i18n.GlossaryCorpusPath, "UPSTREAM_MANIFEST.tsv", "data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv"} {
		ref, err := ReferenceFile(real, name)
		if err != nil {
			t.Fatal(err)
		}
		copyRef(ref, "", 0644)
	}
	c, err := readProjectionCorpus(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range c.Sources {
		copyRef(Reference{ref.Path, ref.SHA256}, "", 0644)
	}
	// Registered contributors also bind the repository-owned source bodies,
	// adoption evidence and successor heads outside the upstream manifest.
	copySourceRetirementFiles(t, real, root, "data/site-shell", "data/structured-source-successors",
		"data/content-package-adoptions", "data/content-package-memberships", "data/site-source-contracts",
		"data/site-source-history", "data/source-storage-compatibility", "data/glossary-corpus-history",
		"data/unified-glossary-corpus-successors", "internal/sitecontent", "internal/i18n", "internal/site",
		"internal/tour", "internal/contentidentity", "internal/sourcestorage", "internal/languageaudit",
		"docs", "go.mod", "go.sum")
	for _, name := range []string{
		"locales/zh-CN/glossary.yaml", "locales/zh-CN/locale.json", "AGENTS.md",
		"docs/WORKFLOW_HANDOFF.md", "docs/GLOSSARY_REVIEW.md", "docs/NEW_LOCALE_RUNBOOK.md",
		"docs/TERMINOLOGY_GUIDE.md", "docs/TRANSLATION_TASK_SPEC.md", "docs/TRANSLATION_TERMINOLOGY.md",
		"docs/SITE_V2_WORKFLOW.md", "docs/SITE_V2_ARCHITECTURE.md", "docs/GLOSSARY_COMPATIBILITY.md",
		"docs/TRANSLATION_WORKFLOW.md", "docs/CODEX_TRANSLATION.md", "docs/CHATGPT_LANGUAGE_GENERATION.md",
	} {
		ref, err := ReferenceFile(real, name)
		if err != nil {
			t.Fatal(err)
		}
		copyRef(ref, "", 0644)
	}
	if _, err := CheckFrozenSources(root); err != nil {
		t.Fatal("fixture source check:", err)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal("fixture corpus check:", err)
	}
	if _, err := checkedCatalog(root); err != nil {
		t.Fatal("fixture catalog check:", err)
	}
	return root, m, c
}

func TestProjectSourceSuccessorContinuousMaintenance(t *testing.T) {
	root, original, originalCorpus := projectMaintenanceFixture(t)
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	manifestRaw, _ := readRegular(root, SourceManifestPath)
	corpusRaw, _ := readRegular(root, i18n.GlossaryCorpusPath)
	recordFixtureReview := func(id string) i18n.GlossaryArchiveReference {
		t.Helper()
		bundle, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := i18n.RecordUnifiedGlossaryReview(root, bundle, id, "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
			t.Fatal(err)
		}
		ref, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN")
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}
	oldReview := recordFixtureReview("synthetic-project-source-predecessor")
	paths := []string{
		"_content/js/playground.js", "_content/tour/static/js/controllers.js",
		"_content/tour/static/partials/editor.html", "_content/tour/template/action.tmpl",
		"_content/tour/template/home.tmpl", "_content/tour/template/index.tmpl", i18n.TourUISourcePath,
	}
	gitOutput(t, root, "init", "-q")
	gitOutput(t, root, append([]string{"add", "--"}, paths...)...)
	commit := func(message string) string {
		t.Helper()
		gitOutput(t, root, "-c", "user.name=Engineering Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", message)
		return gitOutput(t, root, "rev-parse", "HEAD")
	}
	base := commit("fixture predecessor")
	originalUI, _ := readRegular(root, i18n.TourUISourcePath)
	oldUI, err := ui.ParseEnglishSource(originalUI)
	if err != nil {
		t.Fatal(err)
	}
	// During an unregistered project edit, exercise its actual English source
	// in the isolated publication. On an already registered checkout use an
	// additional fixture key so this remains a repeatable regression.
	newUIBytes, err := readRegular(repositoryRoot(t), i18n.TourUISourcePath)
	if err != nil {
		t.Fatal(err)
	}
	nextUI, err := ui.ParseEnglishSource(newUIBytes)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(oldUI.Messages, nextUI.Messages) {
		nextUI.Messages["execution.exited"] = ui.Message{Kind: "plain", Text: "Fixture exit."}
		nextUI.Messages["image.maintenance_fixture"] = ui.Message{Kind: "plain", Text: "Fixture source for a new image alternative."}
		newUIBytes, _ = json.Marshal(nextUI)
	}
	writeFixture(t, root, i18n.TourUISourcePath, newUIBytes)
	for _, name := range paths[:len(paths)-1] {
		b, err := readRegular(root, name)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := readRegular(repositoryRoot(t), name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(b, actual) {
			writeFixture(t, root, name, actual)
			continue
		}
		marker := "\n<!-- fixture project presentation revision -->\n"
		if strings.HasSuffix(name, ".js") {
			marker = "\n// fixture project presentation revision\n"
		}
		if strings.HasSuffix(name, ".tmpl") {
			marker = "\n{{/* fixture project presentation revision */}}\n"
		}
		writeFixture(t, root, name, append(b, marker...))
	}
	gitOutput(t, root, append([]string{"add", "--"}, paths...)...)
	target := commit("fixture shared runtime and UI update")
	opts := SourceSuccessorOptions{ProjectBase: base, Target: target, Prior: digest(manifestRaw), PriorCorpus: digest(corpusRaw), Paths: paths}
	if now, err := LoadCurrent(root); err != nil || now.Identity != g.Identity {
		t.Fatal("presentation changes unnecessarily invalidated registered source scope", err)
	}
	if _, err := CheckFrozenSources(root); err == nil {
		t.Fatal("complete enrolled source check accepted changed runtime bytes")
	}
	if _, err := i18n.LoadUnifiedGlossaryCorpus(root); err == nil {
		t.Fatal("unregistered UI source passed current corpus reader")
	}
	plan, err := SourceSuccessor(root, opts)
	if err != nil {
		t.Fatal(err)
	}
	again, err := SourceSuccessor(root, opts)
	if err != nil || !reflect.DeepEqual(plan, again) || plan.Mutation != "none" || len(plan.Units) != 0 || plan.Scope != original.Adoption.Scope {
		t.Fatalf("unstable or widened project source preflight: %+v: %v", plan, err)
	}
	for _, bad := range []SourceSuccessorOptions{
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: opts.PriorCorpus, Paths: paths[1:]},
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: opts.PriorCorpus, Paths: paths[:len(paths)-1]},
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: opts.PriorCorpus, Paths: append(append([]string{}, paths...), paths[0])},
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: opts.PriorCorpus, Paths: []string{"_content/tour/concurrency.article"}},
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: strings.Repeat("1", 64), Paths: paths},
		{ProjectBase: base, Target: target, Prior: opts.Prior, PriorCorpus: opts.PriorCorpus, Paths: paths, Apply: true, Expected: plan.Manifest, ExpectedCorpus: strings.Repeat("1", 64)},
	} {
		if _, err := SourceSuccessor(root, bad); err == nil {
			t.Fatalf("accepted invalid project successor: %+v", bad)
		}
	}
	if b, _ := readRegular(root, SourceManifestPath); !bytes.Equal(b, manifestRaw) {
		t.Fatal("preflight or rejected apply changed manifest")
	}
	if b, _ := readRegular(root, i18n.GlossaryCorpusPath); !bytes.Equal(b, corpusRaw) {
		t.Fatal("preflight or rejected apply changed corpus")
	}
	if _, err := os.Stat(filepath.Join(root, plan.Predecessor.Path)); !os.IsNotExist(err) {
		t.Fatal("preflight or rejected apply published predecessor archive")
	}
	unregistered := "_content/tour/static/js/unregistered-fixture.js"
	writeFixture(t, root, unregistered, []byte("// unregistered fixture input"))
	if _, err := SourceSuccessor(root, opts); err == nil || !strings.Contains(err.Error(), "unregistered Tour source path") {
		t.Fatalf("unregistered presentation input accepted: %v", err)
	}
	if err := os.Remove(filepath.Join(root, unregistered)); err != nil {
		t.Fatal(err)
	}
	opts.Apply, opts.Expected, opts.ExpectedCorpus = true, plan.Manifest, plan.CorpusSHA
	committed, _ := readRegular(root, paths[0])
	writeFixture(t, root, paths[0], append(bytes.Clone(committed), []byte("\n// uncommitted drift\n")...))
	if _, err := SourceSuccessor(root, opts); err == nil || !strings.Contains(err.Error(), "working-tree project source differs") {
		t.Fatalf("post-preflight drift accepted: %v", err)
	}
	writeFixture(t, root, paths[0], committed)
	applied, err := SourceSuccessor(root, opts)
	if err != nil || applied.Mutation != "applied" {
		t.Fatalf("project publication: %+v %v", applied, err)
	}
	current, err := CheckFrozenSources(root)
	if err != nil {
		t.Fatal(err)
	}
	if current.Commit != original.Commit || current.Adoption.Scope != original.Adoption.Scope || !reflect.DeepEqual(current.Adoption.Units, original.Adoption.Units) {
		t.Fatal("project maintenance changed upstream or registered Unit authority")
	}
	for _, row := range current.Files {
		if row.Path == "_content/tour/template/action.tmpl" && (row.Classification != "project-override" || row.ProjectCommit != target) {
			t.Fatal("new template override lost exact project provenance")
		}
	}
	updatedCorpus, err := i18n.LoadUnifiedGlossaryCorpus(root)
	if err != nil {
		t.Fatal(err)
	}
	uiDelta := len(nextUI.Messages) - len(oldUI.Messages)
	if updatedCorpus.Identity == originalCorpus.Identity || len(updatedCorpus.Contributors) != len(originalCorpus.Contributors)+uiDelta {
		t.Fatal("UI corpus additions not projected exactly")
	}
	initial := map[string]i18n.LanguageContributor{}
	for _, contributor := range originalCorpus.Contributors {
		initial[contributor.ID] = contributor
	}
	for _, contributor := range updatedCorpus.Contributors {
		key := strings.TrimPrefix(contributor.ID, "ui:")
		changed := strings.HasPrefix(contributor.ID, "ui:") && oldUI.Messages[key] != nextUI.Messages[key]
		if !changed && !reflect.DeepEqual(initial[contributor.ID], contributor) {
			t.Fatalf("unrelated corpus contributor changed: %s", contributor.ID)
		}
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal(err)
	}
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err == nil || !strings.Contains(err.Error(), "missing/stale") {
		t.Fatalf("old full Glossary Review was not stale after source-language change: %v", err)
	}
	if b, err := readRegular(root, oldReview.Path); err != nil || digest(b) != oldReview.SHA256 {
		t.Fatal("historical full Glossary Review bytes changed", err)
	}
	newReview := recordFixtureReview("synthetic-project-source-successor")
	if now, err := LoadCurrent(root); err != nil || !reflect.DeepEqual(now, g) {
		t.Fatalf("current Content Scope changed: %v", err)
	}
	oldCorpusPath := "data/glossary-corpus-history/" + digest(corpusRaw) + ".json"
	if archived, err := i18n.LoadGlossaryCorpusAt(root, oldCorpusPath); err != nil || !reflect.DeepEqual(archived, originalCorpus) {
		t.Fatalf("historical corpus/UI source no longer readable: %v", err)
	}
	if historical, err := sourcestorage.ReadHistoricalSource(root, Reference{i18n.TourUISourcePath, digest(originalUI)}); err != nil || !bytes.Equal(historical, originalUI) {
		t.Fatal("historical UI bytes lost", err)
	}
	if _, err := SourceSuccessor(root, opts); err == nil {
		t.Fatal("stale predecessor replay accepted")
	}

	// A consecutive project-only template update retains corpus bytes and all
	// package/source identities, while still refreshing exact manifest bytes.
	secondPath := "_content/tour/template/action.tmpl"
	action, _ := readRegular(root, secondPath)
	writeFixture(t, root, secondPath, append(action, []byte("\n{{/* second fixture project revision */}}\n")...))
	gitOutput(t, root, "add", "--", secondPath)
	secondTarget := commit("second fixture project source update")
	newManifest, _ := readRegular(root, SourceManifestPath)
	newCorpus, _ := readRegular(root, i18n.GlossaryCorpusPath)
	second := SourceSuccessorOptions{ProjectBase: target, Target: secondTarget, Prior: digest(newManifest), PriorCorpus: digest(newCorpus), Paths: []string{secondPath}}
	nextPlan, err := SourceSuccessor(root, second)
	if err != nil || nextPlan.CorpusSHA != digest(newCorpus) {
		t.Fatalf("runtime-only successor changed corpus: %+v %v", nextPlan, err)
	}
	second.Apply, second.Expected, second.ExpectedCorpus = true, nextPlan.Manifest, nextPlan.CorpusSHA
	if _, err := SourceSuccessor(root, second); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckFrozenSources(root); err != nil {
		t.Fatal(err)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal(err)
	}
	if ref, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err != nil || ref != newReview {
		t.Fatalf("runtime-only successor unnecessarily invalidated glossary Review: %v", err)
	}
	if now, err := LoadCurrent(root); err != nil || now.Identity != g.Identity {
		t.Fatal("consecutive runtime update changed scope", err)
	}
	// The registered language scope stays valid. The explicit frozen source
	// checker still detects a change from the last enrolled presentation.
	writeFixture(t, root, secondPath, action)
	if now, err := LoadCurrent(root); err != nil || now.Identity != g.Identity {
		t.Fatal("presentation drift invalidated registered source scope", err)
	}
	if _, err := CheckFrozenSources(root); err == nil {
		t.Fatal("complete enrolled source check accepted changed template")
	}
}

func TestProjectUICorpusRejectsIncompletePredecessor(t *testing.T) {
	source := []byte(`{"locale":"en","html_lang":"en","messages":{"editor.run":{"kind":"plain","text":"Run"}}}`)
	catalog, err := ui.ParseEnglishSource(source)
	if err != nil {
		t.Fatal(err)
	}
	contributors, err := i18n.TourUIContributors(catalog)
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(contributors, func(i, j int) bool { return contributors[i].ID < contributors[j].ID })
	c := &i18n.GlossarySourceCorpus{Schema: i18n.GlossaryCorpusSchema, Sources: []i18n.GlossaryArchiveReference{{Path: i18n.TourUISourcePath, SHA256: digest(source)}}, Contributors: contributors}
	c.Identity = i18n.CorpusIdentity(*c)
	c.Contributors[0].Contexts[0].Text = "Wrong predecessor"
	nextSource := []byte(`{"locale":"en","html_lang":"en","messages":{"editor.run":{"kind":"plain","text":"Run program"}}}`)
	if err := updateProjectUICorpus(c, source, nextSource); err == nil {
		t.Fatal("accepted a mismatched predecessor UI projection")
	}
}

func TestProjectUIQualityRevision(t *testing.T) {
	before := []byte(`{"locale":"en","html_lang":"en","messages":{"lesson.intro":{"kind":"rich","text":"<p>Visit <a href=\"https://go.dev\">Go</a>.</p>"},"lesson.status":{"kind":"plain","text":"Status {status}"}}}`)
	old, err := ui.ParseEnglishSource(before)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := i18n.TourUIContributors(old)
	if err != nil {
		t.Fatal(err)
	}
	corpus := &i18n.GlossarySourceCorpus{Schema: i18n.GlossaryCorpusSchema, Sources: []i18n.GlossaryArchiveReference{{Path: i18n.TourUISourcePath, SHA256: digest(before)}}, Contributors: rows}
	corpus.Identity = i18n.CorpusIdentity(*corpus)
	for _, pair := range [][2]string{
		{"{status}", "{code}"}, {" {status}", ""}, {"plain", "rich"}, {"https://go.dev", "https://invalid.example"},
		{"<p>", "<b>"}, {`<a href=\"https://go.dev\">Go</a>`, "Go"}, {"lesson.status", "lesson.removed"},
	} {
		if err := updateProjectUICorpus(corpus, before, bytes.Replace(before, []byte(pair[0]), []byte(pair[1]), 1)); err == nil {
			t.Fatal("accepted unsafe change", pair)
		}
	}
	after := bytes.Replace(before, []byte("Visit"), []byte("Synthetic fixture"), 1)
	if err := updateProjectUICorpus(corpus, before, after); err != nil {
		t.Fatal(err)
	}
}
