package i18n

import (
	"fmt"
	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const GlossaryCorpusSchema = "go-learning/glossary-source-corpus/v1"
const GlossaryCorpusSchemaV2 = "go-learning/glossary-source-corpus/v2"
const GlossaryCorpusPath = "data/glossary-source-corpus.json"
const TourUISourcePath = "internal/tour/ui/en.json"

type ContributorPurpose string

const (
	ContributorPurposeActiveContent        ContributorPurpose = "active-content"
	ContributorPurposeTerminologyDiscovery ContributorPurpose = "terminology-discovery"
)

type LanguageContext struct {
	ID        string   `json:"id"`
	Text      string   `json:"text"`
	Protected []string `json:"protected"`
}
type LanguageContributor struct {
	ID         string             `json:"id"`
	Parser     string             `json:"parser"`
	Package    string             `json:"package"`
	Path       string             `json:"path"`
	Route      string             `json:"route"`
	Structured bool               `json:"structured"`
	Purpose    ContributorPurpose `json:"purpose,omitempty"`
	SourceSHA  string             `json:"projected_source_sha256"`
	Contexts   []LanguageContext  `json:"contexts"`
}
type GlossarySourceCorpus struct {
	PackageAuthorities []GlossaryCorpusPackageAuthority `json:"package_authorities,omitempty"`
	Schema             string                           `json:"schema"`
	Contributors       []LanguageContributor            `json:"contributors"`
	Sources            []GlossaryArchiveReference       `json:"source_files"`
	Identity           string                           `json:"identity_sha256"`
}

// Source registration only; candidate/QC/finalization remain in the shared
// TranslationPackageDescriptor lifecycle. The current source projector must
// reproduce this binding, and the corpus inventory freezes its exact receipt.
type GlossaryCorpusPackageAuthority struct {
	Package     string                   `json:"package"`
	Authority   GlossaryArchiveReference `json:"authority"`
	SourcePaths []string                 `json:"source_paths"`
}

func CorpusIdentity(c GlossarySourceCorpus) string {
	c.Sources = nil
	c.Identity = ""
	return sum(mustJSON(c))
}
func ContributorIdentity(c LanguageContributor) string { c.SourceSHA = ""; return sum(mustJSON(c)) }
func EffectiveContributorPurpose(c LanguageContributor) ContributorPurpose {
	if c.Purpose == "" {
		return ContributorPurposeActiveContent
	}
	return c.Purpose
}
func ValidateGlossaryCorpus(c *GlossarySourceCorpus) error {
	if (c.Schema != GlossaryCorpusSchema && c.Schema != GlossaryCorpusSchemaV2) || len(c.Contributors) == 0 || c.Identity != CorpusIdentity(*c) {
		return fmt.Errorf("invalid unified corpus identity")
	}
	last := ""
	registered := map[string]map[string]bool{}
	for _, p := range c.PackageAuthorities {
		if p.Package == "" || validateGenerationInstallPath(p.Package) != nil || strings.ContainsAny(p.Package, "/\\\x00") || p.Package <= last || p.Package == "tour-v1" || p.Package == "site-v2-shell" || p.Package == "learn-docs-v1" || len(p.SourcePaths) == 0 || validateGenerationInstallPath(p.Authority.Path) != nil || !strings.HasPrefix(p.Authority.Path, "data/content-package-adoptions/receipts/") || !validSHA256(p.Authority.SHA256) {
			return fmt.Errorf("invalid source package corpus authority")
		}
		last = p.Package
		found := false
		for _, ref := range c.Sources {
			found = found || ref == p.Authority
		}
		if !found {
			return fmt.Errorf("source package receipt missing from corpus inventory")
		}
		paths := map[string]bool{}
		previous := ""
		for _, name := range p.SourcePaths {
			if name <= previous || validateGenerationInstallPath(name) != nil {
				return fmt.Errorf("invalid source package exact paths")
			}
			paths[name] = true
			previous = name
		}
		registered[p.Package] = paths
	}
	last = ""
	used := map[string]map[string]bool{}
	for _, v := range c.Contributors {
		if v.ID <= last || v.SourceSHA != ContributorIdentity(v) || len(v.Contexts) == 0 {
			return fmt.Errorf("invalid corpus contributor")
		}
		last = v.ID
		purpose := EffectiveContributorPurpose(v)
		if c.Schema == GlossaryCorpusSchema {
			if v.Purpose != "" || purpose != ContributorPurposeActiveContent {
				return fmt.Errorf("v1 corpus contributor purpose must remain implicit active-content")
			}
		} else if v.Purpose == "" {
			return fmt.Errorf("v2 corpus contributor purpose is required")
		}
		switch purpose {
		case ContributorPurposeActiveContent:
			switch v.Parser {
			case "present-visible/v1", "go-comment-visible/v1", "ui-visible/v1", "article-header/v1", "canonical-description/v1", "go-learning/content-units/v2":
			case "go-learning/shell-language-source/v1":
				page := v.Path == "_content/index.md"
				structured := v.Path == "_content/site.tmpl" || v.Path == "_content/menus.yaml" || v.Path == "_content/resources.yaml" || v.Path == "_content/testimonials.yaml"
				if v.Package != "site-v2-shell" || (!page && !structured) || v.Structured != structured || (page && v.Route != "/") || (structured && v.Route != "") {
					return fmt.Errorf("invalid shell successor contributor")
				}
			default:
				return fmt.Errorf("unknown active-content corpus parser %s", v.Parser)
			}
			if v.Package != "tour-v1" && v.Package != "site-v2-shell" && v.Package != "learn-docs-v1" {
				if !registered[v.Package][v.Path] || v.ID != "source:"+v.Path || v.Parser != "go-learning/content-units/v2" || v.Structured || v.Route == "" {
					return fmt.Errorf("unknown active-content corpus package %s", v.Package)
				}
				if used[v.Package] == nil {
					used[v.Package] = map[string]bool{}
				}
				used[v.Package][v.Path] = true
			}
		case ContributorPurposeTerminologyDiscovery:
			if c.Schema != GlossaryCorpusSchemaV2 || v.Structured || v.Route != "" || v.Package != "terminology-discovery" {
				return fmt.Errorf("invalid terminology-discovery contributor isolation")
			}
			switch v.Parser {
			case "markdown-visible/v1", "html-visible/v1", "go-doc-visible/v1":
			default:
				return fmt.Errorf("unknown terminology-discovery corpus parser %s", v.Parser)
			}
		default:
			return fmt.Errorf("unknown corpus contributor purpose %s", v.Purpose)
		}
		if err := validateGenerationInstallPath(v.Path); err != nil {
			return err
		}
		prev := ""
		for _, x := range v.Contexts {
			if x.ID <= prev || strings.TrimSpace(x.Text) == "" || !utf8.ValidString(x.Text) || strings.ContainsRune(x.Text, 0) {
				return fmt.Errorf("invalid corpus context")
			}
			prev = x.ID
		}
	}
	for pkg, paths := range registered {
		for name := range paths {
			if !used[pkg][name] {
				return fmt.Errorf("registered package contributor exact set incomplete")
			}
		}
	}
	return nil
}
func LoadUnifiedGlossaryCorpus(root string) (*GlossarySourceCorpus, error) {
	return LoadGlossaryCorpusAt(root, GlossaryCorpusPath)
}

// LoadGlossaryCorpusAt verifies both current and immutable archived corpora.
// Only the retired source ZIP has a storage-resolution layer; every other
// source keeps its original physical path and exact SHA validation.
func LoadGlossaryCorpusAt(root, corpusPath string) (*GlossarySourceCorpus, error) {
	return loadGlossaryCorpusAt(root, corpusPath, "", nil)
}

// LoadProjectSourcePredecessor is confined to the existing project publisher.
// Only the two first-party English inputs may be read from the pinned Git
// predecessor, and both must match the installed corpus by path and SHA.
func LoadProjectSourcePredecessor(root, priorSHA string, previous map[string][]byte) (*GlossarySourceCorpus, error) {
	if !validSHA256(priorSHA) {
		return nil, fmt.Errorf("exact predecessor corpus SHA required")
	}
	for path, b := range previous {
		if (path != TourUISourcePath && path != courseSourceDescriptionsRelativePath) || len(b) == 0 {
			return nil, fmt.Errorf("invalid project predecessor input: %s", path)
		}
	}
	return loadGlossaryCorpusAt(root, GlossaryCorpusPath, priorSHA, previous)
}

func loadGlossaryCorpusAt(root, corpusPath, priorSHA string, previous map[string][]byte) (*GlossarySourceCorpus, error) {
	if _, err := os.Lstat(filepath.Join(root, sourcestorage.MigrationLock)); !os.IsNotExist(err) {
		return nil, fmt.Errorf("mutation=unknown: source publication pending")
	}
	if _, err := os.Lstat(filepath.Join(root, "data/.corpus-successor-pending")); !os.IsNotExist(err) {
		return nil, fmt.Errorf("mutation=unknown: corpus successor publication pending")
	}
	c, b, err := readGlossaryCorpusAt(root, corpusPath)
	if err != nil {
		return nil, err
	}
	if priorSHA != "" && sum(b) != priorSHA {
		return nil, fmt.Errorf("predecessor corpus SHA mismatch")
	}
	corpusRef := contentidentity.Reference{Path: corpusPath, SHA256: sum(b)}
	last := ""
	found := 0
	for _, r := range c.Sources {
		if r.Path <= last || !validSHA256(r.SHA256) {
			return nil, fmt.Errorf("invalid corpus source registry")
		}
		last = r.Path
		if input, ok := previous[r.Path]; ok {
			if sum(input) != r.SHA256 {
				return nil, fmt.Errorf("project predecessor source SHA mismatch: %s", r.Path)
			}
			found++
			continue
		}
		if r.Path == sourcestorage.LegacyZIPPath {
			required, err := CorpusStorageRequirements(c)
			if err != nil {
				return nil, err
			}
			if err := sourcestorage.CheckCorpusReference(root, corpusRef, c.Identity, contentidentity.Reference{Path: r.Path, SHA256: r.SHA256}, required); err != nil {
				return nil, err
			}
			continue
		}
		b, err := readCompatibilityFile(root, r.Path)
		if (err != nil || sum(b) != r.SHA256) && corpusPath != GlossaryCorpusPath {
			b, err = sourcestorage.ReadHistoricalSource(root, contentidentity.Reference{Path: r.Path, SHA256: r.SHA256})
		}
		if err != nil || sum(b) != r.SHA256 {
			return nil, fmt.Errorf("corpus source stale: %s", r.Path)
		}
	}
	if found != len(previous) {
		return nil, fmt.Errorf("predecessor corpus omitted a selected English source")
	}
	return c, nil
}

// TourPageContributor uses the same language projection as Tour's full corpus
// builder, without requiring unrelated UI, article or SEO inputs to be rebuilt.
func TourPageContributor(p Page, purpose ContributorPurpose) (LanguageContributor, error) {
	const parser = "present-visible/v1"
	id := "tour:page:" + p.ID
	text, _, err := compatibilityVisiblePair(GlossaryCompatibilityContext{Parser: parser, Source: string(p.Source), Target: string(p.Source)})
	if err != nil {
		return LanguageContributor{}, err
	}
	c := tourLanguageContributor(id, parser, "_content/tour/"+p.Article, "/tour"+p.Route, text, false)
	c.Purpose = purpose
	c.SourceSHA = ContributorIdentity(c)
	return c, nil
}

func tourLanguageContributor(id, parser, path, route, text string, structured bool) LanguageContributor {
	lines := []string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	c := LanguageContributor{ID: id, Parser: parser, Package: "tour-v1", Path: path, Route: route, Structured: structured, Contexts: []LanguageContext{{ID: id, Text: strings.Join(lines, "\n"), Protected: []string{}}}}
	c.SourceSHA = ContributorIdentity(c)
	return c
}

func readGlossaryCorpusAt(root, corpusPath string) (*GlossarySourceCorpus, []byte, error) {
	b, err := readCompatibilityFile(root, corpusPath)
	if err != nil {
		return nil, nil, err
	}
	if !utf8.Valid(b) {
		return nil, nil, fmt.Errorf("invalid corpus UTF-8")
	}
	var c GlossarySourceCorpus
	if err := contentidentity.StrictJSON(b, &c); err != nil {
		return nil, nil, err
	}
	if err := ValidateGlossaryCorpus(&c); err != nil {
		return nil, nil, err
	}
	if corpusPath != GlossaryCorpusPath && corpusPath != "data/glossary-corpus-history/"+sum(b)+".json" {
		return nil, nil, fmt.Errorf("non-canonical archived corpus path")
	}
	return &c, b, nil
}

// CorpusStorageRequirements follows the registered parser/source contract,
// never directory globs or the presence of unrelated mirror files.
func CorpusStorageRequirements(c *GlossarySourceCorpus) ([]string, error) {
	if err := ValidateGlossaryCorpus(c); err != nil {
		return nil, err
	}
	paths := []string{}
	seen := map[string]bool{}
	for _, v := range c.Contributors {
		if v.Package != "learn-docs-v1" {
			continue
		}
		if v.Parser != "go-learning/content-units/v2" || EffectiveContributorPurpose(v) != ContributorPurposeActiveContent || seen[v.Path] || !strings.HasPrefix(v.Path, "_content/") {
			return nil, fmt.Errorf("ambiguous corpus storage consumer")
		}
		seen[v.Path] = true
		paths = append(paths, v.Path)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("ZIP corpus reference has no exact registered consumer set")
	}
	sort.Strings(paths)
	return paths, nil
}

// CorpusStorageReference returns the declared historical SHA after strict
// storage verification. It never invents a new reference or semantic identity.
func CorpusStorageReference(root string) (GlossaryArchiveReference, error) {
	c, b, err := readGlossaryCorpusAt(root, GlossaryCorpusPath)
	if err != nil {
		return GlossaryArchiveReference{}, err
	}
	for _, ref := range c.Sources {
		if ref.Path == sourcestorage.LegacyZIPPath {
			required, err := CorpusStorageRequirements(c)
			if err != nil {
				return GlossaryArchiveReference{}, err
			}
			if err := sourcestorage.CheckCorpusReference(root, contentidentity.Reference{Path: GlossaryCorpusPath, SHA256: sum(b)}, c.Identity, contentidentity.Reference{Path: ref.Path, SHA256: ref.SHA256}, required); err != nil {
				return GlossaryArchiveReference{}, err
			}
			return ref, nil
		}
	}
	return GlossaryArchiveReference{}, fmt.Errorf("current corpus has no registered ZIP storage reference")
}

// TourUIContributors is the shared projection of the canonical English UI
// catalog for both whole-corpus construction and exact UI source successors.
func TourUIContributors(catalog ui.Catalog) ([]LanguageContributor, error) {
	if catalog.Locale != "en" {
		return nil, fmt.Errorf("English UI source required")
	}
	keys := make([]string, 0, len(catalog.Messages))
	for key := range catalog.Messages {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]LanguageContributor, 0, len(keys))
	for _, key := range keys {
		text, err := ui.VisibleMessageText(catalog.Messages[key])
		if err != nil {
			return nil, err
		}
		out = append(out, tourLanguageContributor("ui:"+key, "ui-visible/v1", TourUISourcePath, "", text, true))
	}
	return out, nil
}

// Tour keeps its own source parsers. This adapter projects language only;
// code never becomes an eligible Example context.
func TourLanguageContributors(root string, catalog *Catalog) ([]LanguageContributor, error) {
	units, _, _, err := localeWorkflowUnitList(catalog)
	if err != nil {
		return nil, err
	}
	out := []LanguageContributor{}
	add := func(id, parser, path, route, text string, structured bool) {
		out = append(out, tourLanguageContributor(id, parser, path, route, text, structured))
	}
	for _, u := range units {
		p := "present-visible/v1"
		if u.Kind == UnitKindExample {
			p = "go-comment-visible/v1"
		}
		text, _, err := compatibilityVisiblePair(GlossaryCompatibilityContext{Parser: p, Source: string(u.Source), Target: string(u.Source)})
		if err != nil {
			return nil, err
		}
		route := ""
		if u.Kind == UnitKindPage {
			page, err := catalog.Page(u.ID)
			if err != nil {
				return nil, err
			}
			route = "/tour" + page.Route
		}
		add("tour:"+string(u.Kind)+":"+u.ID, p, u.SourcePath, route, text, false)
	}
	catalogUI, err := ui.LoadFromFS("en", os.DirFS(filepath.Join(root, "internal/tour/ui")))
	if err != nil {
		return nil, err
	}
	uiContributors, err := TourUIContributors(catalogUI)
	if err != nil {
		return nil, err
	}
	out = append(out, uiContributors...)
	articles := catalogArticleSet(catalog)
	names := []string{}
	for name := range articles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := "_content/tour/" + name
		t, s, err := sourceArticleHeader(filepath.Join(root, p))
		if err != nil {
			return nil, err
		}
		add("article:"+name, "article-header/v1", p, "", t+"\n"+s, true)
	}
	seo, err := LoadCourseSourceDescriptions(root, catalog)
	if err != nil {
		return nil, err
	}
	return append(out, courseContributors(seo)...), nil
}

func courseContributors(asset *CourseSourceDescriptions) []LanguageContributor {
	out := make([]LanguageContributor, 0, len(asset.Pages))
	for _, p := range asset.Pages {
		out = append(out, tourLanguageContributor("seo:"+p.PageID, "canonical-description/v1", courseSourceDescriptionsRelativePath, p.Route, p.Description, false))
	}
	return out
}

// ProjectCourseContributors binds an already authenticated previous input to
// its frozen contributor set. Its Page hashes may be historical. Only the new
// bytes must match the complete current native Catalog and independent review.
func ProjectCourseContributors(root string, catalog *Catalog, before, after []byte) ([]LanguageContributor, []LanguageContributor, error) {
	if catalog == nil || catalog.pageSEO != nil {
		return nil, nil, fmt.Errorf("native Course source catalog required")
	}
	current, _, err := reviewedCourseSource(root, catalog, after)
	if err != nil {
		return nil, nil, err
	}
	var old CourseSourceDescriptions
	if err := decodeCourseJSON(before, &old); err != nil {
		return nil, nil, err
	}
	if old.SchemaVersion != current.SchemaVersion || old.GeneratorContract != current.GeneratorContract || len(old.Pages) != len(current.Pages) {
		return nil, nil, fmt.Errorf("project Course predecessor contract or membership changed")
	}
	for i, p := range old.Pages {
		if p.PageID != current.Pages[i].PageID || p.Route != current.Pages[i].Route || !validSHA256(p.SourceSHA256) {
			return nil, nil, fmt.Errorf("project Course predecessor Page mismatch: %s", p.PageID)
		}
	}
	if err := checkCourseSourceGeneration(&old, current); err != nil {
		return nil, nil, err
	}
	// A full assembly has a single invocation. A mixed successor may only
	// obtain historical entries from the exact independently reviewed base.
	for _, p := range current.Pages {
		if p.Generation != current.Pages[0].Generation {
			if _, _, err := PrepareCourseSourceUpdate(root, catalog, before); err != nil {
				return nil, nil, err
			}
			if err := checkCourseSourceCarry(&old, current); err != nil {
				return nil, nil, err
			}
			break
		}
	}
	return courseContributors(&old), courseContributors(current), nil
}

func checkCourseSourceCarry(old, current *CourseSourceDescriptions) error {
	for i, page := range current.Pages {
		prior := old.Pages[i]
		if page.SourceSHA256 == prior.SourceSHA256 && page.Description == prior.Description && page.Generation != prior.Generation {
			return fmt.Errorf("%s: unchanged course description was relabeled", page.PageID)
		}
	}
	return nil
}
