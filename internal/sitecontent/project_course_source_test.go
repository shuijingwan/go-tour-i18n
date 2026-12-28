package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Exercise the actual project source publisher with a private fixture Git
// repository, committed input bytes and synthetic, test-only review evidence.
func TestProjectCourseSourceSuccessors(t *testing.T) {
	testProjectCourseSourceSuccessors(t, false)
}

func TestProjectCorpusOnlySuccessors(t *testing.T) {
	testProjectCourseSourceSuccessors(t, true)
}

func testProjectCourseSourceSuccessors(t *testing.T, corpusOnly bool) {
	t.Helper()
	root, original, prior := projectMaintenanceFixture(t)
	cat, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	name := i18n.PackageSEOSourcePath(cat)
	read := func(path string) []byte {
		t.Helper()
		b, err := readRegular(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	copySourceRetirementFiles(t, repositoryRoot(t), root, "data/unified-glossary-reviews/zh-CN", "data/unified-glossary-reviews/zh-CN-bundles")
	review, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	gitOutput(t, root, "init", "-q")
	const asset = "_content/tour/static/js/controllers.js"
	if corpusOnly {
		// This version predates both commits. It has valid Surface scope,
		// but it is not an enrollment of the original frozen presentation.
		writeFixture(t, root, asset, append(read(asset), []byte("\n// independent committed presentation\n")...))
		gitOutput(t, root, "add", "--", "_content/tour", "_content/js/playground.js")
	}
	manifestFile, err := os.Lstat(filepath.Join(root, SourceManifestPath))
	if err != nil {
		t.Fatal(err)
	}
	commit := func(message string) string {
		t.Helper()
		gitOutput(t, root, "add", "--", name)
		gitOutput(t, root, "-c", "user.name=Engineering Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", message)
		return gitOutput(t, root, "rev-parse", "HEAD")
	}
	base := commit("independent fixture basis")
	for n, id := range []string{"synthetic-binding", "synthetic-text"} {
		old := read(name)
		var source i18n.CourseSourceDescriptions
		if err := json.Unmarshal(old, &source); err != nil {
			t.Fatal(err)
		}
		type row struct {
			ID   string `json:"page_id"`
			Text string `json:"description"`
		}
		rows := []row{}
		for _, p := range source.Pages {
			rows = append(rows, row{p.PageID, p.Description})
		}
		if n == 1 {
			rows[0].Text = "A distinct synthetic fixture description for a single contributor."
		}
		input, err := json.Marshal(map[string]any{"pages": rows})
		if err != nil {
			t.Fatal(err)
		}
		var last time.Time
		for _, p := range source.Pages {
			at, err := time.Parse(time.RFC3339, p.Generation.GeneratedAt)
			if err != nil {
				t.Fatal(err)
			}
			if at.After(last) {
				last = at
			}
		}
		next, err := i18n.AssembleCourseSourceDescriptions(cat, i18n.CourseSourceDescriptionAssemblyOptions{
			Provider: "engineering-fixture", Model: id, GeneratedAt: last.Add(time.Second).Format(time.RFC3339), Descriptions: input,
		})
		if err != nil {
			t.Fatal(err)
		}
		oldManifest := read(SourceManifestPath)
		oldCorpus := read(i18n.GlossaryCorpusPath)
		writeFixture(t, root, name, next)
		if err := CheckUnifiedCorpus(root); err == nil {
			t.Fatal("unregistered source accepted")
		}
		target := commit(id)
		o := SourceSuccessorOptions{ProjectBase: base, CorpusOnly: corpusOnly, Target: target, Prior: digest(oldManifest), PriorCorpus: digest(oldCorpus), Paths: []string{name}}
		if _, err := SourceSuccessor(root, o); err == nil {
			t.Fatal("unreviewed Course source accepted")
		}
		testCourseSourceReview(t, root, cat, next, id)
		if corpusOnly {
			strict := o
			strict.CorpusOnly = false
			if _, err := SourceSuccessor(root, strict); err == nil || !strings.Contains(err.Error(), asset) {
				t.Fatalf("full source publisher accepted drift or failed for another reason: %v", err)
			}
		}
		plan, err := SourceSuccessor(root, o)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Mutation != "none" || plan.Scope != original.Adoption.Scope || len(plan.Units) != 0 || plan.CorpusSHA == o.PriorCorpus || len(plan.Overrides) != 0 {
			t.Fatalf("wrong plan: %+v", plan)
		}
		o.Apply, o.Expected, o.ExpectedCorpus = true, plan.Manifest, plan.CorpusSHA
		bad := o
		bad.ExpectedCorpus = strings.Repeat("9", 64)
		if _, err := SourceSuccessor(root, bad); err == nil {
			t.Fatal("changed expected corpus accepted")
		}
		for _, path := range []string{name, i18n.TourUISourcePath, asset} {
			b := read(path)
			writeFixture(t, root, path, append(bytes.Clone(b), '\n'))
			if _, err := SourceSuccessor(root, o); err == nil {
				t.Fatalf("drift accepted: %s", path)
			}
			writeFixture(t, root, path, b)
		}
		if !bytes.Equal(oldManifest, read(SourceManifestPath)) || !bytes.Equal(oldCorpus, read(i18n.GlossaryCorpusPath)) {
			t.Fatal("preflight or refused apply wrote active inputs")
		}
		applied, err := SourceSuccessor(root, o)
		if err != nil || applied.Mutation != "applied" {
			t.Fatal("apply", err)
		}
		if _, err := SourceSuccessor(root, o); err == nil {
			t.Fatal("stale prior replay")
		}
		if err := CheckUnifiedCorpus(root); err != nil {
			t.Fatal("current projection", err)
		}
		_, frozenErr := CheckFrozenSources(root)
		if corpusOnly {
			now, err := os.Lstat(filepath.Join(root, SourceManifestPath))
			if err != nil || !os.SameFile(manifestFile, now) || !bytes.Equal(oldManifest, read(SourceManifestPath)) || plan.Manifest != original.Identity {
				t.Fatal("corpus-only publication altered the manifest", err)
			}
			if frozenErr == nil || !strings.Contains(frozenErr.Error(), asset) {
				t.Fatalf("full source audit must still reject drift: %v", frozenErr)
			}
		} else if frozenErr != nil {
			t.Fatal(frozenErr)
		}
		got, err := i18n.LoadUnifiedGlossaryCorpus(root)
		if err != nil || len(got.Contributors) != len(prior.Contributors) {
			t.Fatal("current corpus", err)
		}
		delta := 0
		for i, c := range got.Contributors {
			if !reflect.DeepEqual(c, prior.Contributors[i]) {
				if c.ID != "seo:"+rows[0].ID || c.Path != name || c.Contexts[0].Text != rows[0].Text {
					t.Fatal("unrelated delta", c.ID)
				}
				delta++
			}
		}
		if delta != n || (got.Identity == prior.Identity) != (n == 0) {
			t.Fatal("semantic and physical identities conflated", delta)
		}
		actual, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN")
		if n == 0 && (err != nil || actual != review) || n == 1 && err == nil {
			t.Fatal("wrong Review eligibility", err)
		}
		archived, err := i18n.LoadGlossaryCorpusAt(root, "data/glossary-corpus-history/"+o.PriorCorpus+".json")
		if err != nil || !reflect.DeepEqual(archived, prior) {
			t.Fatal("historical corpus", err)
		}
		history := sourcestorage.HistoryReference(old)
		if !bytes.Equal(read(history.Path), old) || !bytes.Equal(read(name), next) {
			t.Fatal("source archive or current bytes changed")
		}
		writeFixture(t, root, history.Path, append(bytes.Clone(old), ' '))
		if _, err := i18n.LoadGlossaryCorpusAt(root, "data/glossary-corpus-history/"+o.PriorCorpus+".json"); err == nil {
			t.Fatal("tampered history accepted")
		}
		writeFixture(t, root, history.Path, old)
		prior, base = got, target
	}
	if corpusOnly {
		// A newly committed runtime change cannot be smuggled in as
		// a previously registered language contributor.
		writeFixture(t, root, asset, append(read(asset), '\n'))
		gitOutput(t, root, "add", "--", asset)
		o := SourceSuccessorOptions{ProjectBase: base, Target: commit("runtime change"),
			Prior: digest(read(SourceManifestPath)), PriorCorpus: digest(read(i18n.GlossaryCorpusPath)),
			Paths: []string{asset}, CorpusOnly: true}
		if _, err := SourceSuccessor(root, o); err == nil || !strings.Contains(err.Error(), "corpus-only") {
			t.Fatal("presentation diff accepted in language-only mode", err)
		}
	}
}

func testCourseSourceReview(t *testing.T, root string, catalog *i18n.Catalog, source []byte, id string) {
	t.Helper()
	type page struct {
		ID    string `json:"page_id"`
		Route string `json:"route"`
		SHA   string `json:"source_sha256"`
	}
	var pages []page
	for _, p := range catalog.Pages {
		pages = append(pages, page{p.ID, p.Route, p.SourceSHA256})
	}
	raw, err := json.Marshal(pages)
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := i18n.CourseSourceDescriptionReviewEvidencePath("", id)
	if err != nil {
		t.Fatal(err)
	}
	const reviewer = "synthetic-independent"
	block, err := json.Marshal(map[string]any{"review_id": id, "decision": "passed", "reviewer": reviewer,
		"artifact_sha256": digest(source), "catalog_source_sha256": digest(raw), "source_description_schema_version": i18n.CourseSourceDescriptionsSchemaVersion,
		"generator_contract": i18n.CourseSourceDescriptionsGeneratorContract, "prompt_version": i18n.CourseSourceDescriptionsPromptVersion, "page_count": len(pages)})
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, evidence, []byte("<!-- course-source-description-review:start -->\n"+string(block)+"\n<!-- course-source-description-review:end -->\n"))
	gate, path, err := i18n.BuildCourseSourceDescriptionReviewGate(root, id, reviewer, catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(path) || !strings.HasPrefix(path, root+string(filepath.Separator)) {
		t.Fatal("gate escaped fixture")
	}
	if err := os.WriteFile(path, gate, 0644); err != nil {
		t.Fatal(err)
	}
}
