package sitecontent

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

// NativeReplacement is a transient Generation input. It grants neither
// Structured ownership nor Surface eligibility.
type NativeReplacement struct {
	Locale         string                        `json:"locale"`
	Asset          string                        `json:"asset"`
	Target         string                        `json:"target"`
	Prior          string                        `json:"prior_sha256"`
	Evidence       Reference                     `json:"stage_a_evidence"`
	Review         Reference                     `json:"stage_a"`
	GlossaryReview i18n.GlossaryArchiveReference `json:"unified_review"`
	Added          []string                      `json:"added"`
	Changed        []string                      `json:"changed"`
	Removed        []string                      `json:"removed"`
	SurfaceSHA     string                        `json:"surface_sha256,omitempty"`
	Finding        string                        `json:"finding,omitempty"`
	Keys           []string                      `json:"finding_keys,omitempty"`
	before         map[string]ui.Message
	current        map[string]ui.Message
	prior          map[string]ui.Message
	catalog        *i18n.Catalog
}

func (p *NativeReplacement) HasWork() bool {
	return len(p.Added)+len(p.Changed)+len(p.Removed)+len(p.Keys) != 0
}

// Before source registration existed, the Stage A digest was recorded but
// its English file was not archived. Git supplies bytes only, never authority.
func previousEnglishUI(root, sha string, current []byte) ([]byte, error) {
	if digest(current) == sha {
		return current, nil
	}
	name := sourcestorage.HistoryRoot + sha
	if _, err := readRegular(root, name); !os.IsNotExist(err) {
		return sourcestorage.ReadHistory(root, Reference{Path: name, SHA256: sha})
	}
	log, err := sourceGit(root, "log", "--format=%H", "HEAD", "--", i18n.TourUISourcePath)
	if err != nil {
		return nil, fmt.Errorf("missing historical English UI %s: %w", sha, err)
	}
	for _, revision := range strings.Fields(string(log)) {
		if !gitObjectID(revision) {
			return nil, fmt.Errorf("invalid UI history revision")
		}
		b, err := sourceGit(root, "cat-file", "blob", revision+":"+i18n.TourUISourcePath)
		if err == nil && digest(b) == sha {
			return b, nil
		}
	}
	return nil, fmt.Errorf("missing historical English UI %s", sha)
}

// An explicit later review can select an accepted target after a previous
// maintenance cycle. The original completion remains immutable.
func (p *NativeReplacement) baseline(root, reviewID string, l *Locale) (i18n.LocaleSurfaceReviewAInputs, error) {
	var zero i18n.LocaleSurfaceReviewAInputs
	dir := "data/locale-surface-reviews/" + p.Locale + "/"
	var original, markdown Reference
	var target string
	for _, c := range l.Packages {
		if c.Package != "tour-v1" || c.State != "complete" {
			continue
		}
		for _, ref := range c.Evidence {
			if ref.Path == p.Target {
				target = ref.SHA256
			}
			if !strings.HasPrefix(ref.Path, dir) {
				continue
			}
			if _, err := readRegularReference(root, ref); err != nil {
				return zero, err
			}
			if strings.HasSuffix(ref.Path, ".a-gate.json") {
				original = ref
			}
			if strings.HasSuffix(ref.Path, ".md") {
				markdown = ref
			}
		}
	}
	if original.Path == "" || target == "" || markdown.Path != strings.TrimSuffix(original.Path, ".a-gate.json")+".md" {
		return zero, fmt.Errorf("missing trusted Tour completion")
	}
	p.Review = original
	if reviewID != "" {
		if !component(reviewID) {
			return zero, fmt.Errorf("invalid Stage A review ID")
		}
		ref, err := ReferenceFile(root, dir+reviewID+".a-gate.json")
		if err != nil {
			return zero, err
		}
		p.Review = ref
	}
	id := strings.TrimSuffix(path.Base(p.Review.Path), ".a-gate.json")
	b, err := readRegularReference(root, p.Review)
	if err != nil {
		return zero, err
	}
	gate, err := i18n.DecodeHistoricalLocaleSurfaceReviewAGate(b, p.Locale, id)
	if err != nil {
		return zero, err
	}
	md, err := readRegular(root, dir+id+".md")
	if err != nil || len(bytes.TrimSpace(md)) == 0 {
		return zero, fmt.Errorf("missing Stage A evidence")
	}
	p.Evidence = Reference{Path: dir + id + ".md", SHA256: digest(md)}
	want := gate.Inputs.UILocaleSHA256
	if p.Asset == "article-metadata" {
		want = gate.Inputs.ArticleMetadataSHA256
	}
	if p.Finding == "" && (p.Prior != want || (original == p.Review && p.Prior != target)) {
		return zero, fmt.Errorf("installed %s differs from historical Stage A, preserve and diagnose", p.Target)
	}
	return gate.Inputs, nil
}

func articleFields(data map[string]i18n.ArticleMetadata) map[string]ui.Message {
	out := map[string]ui.Message{}
	for k, h := range data {
		out[k+"/title"] = ui.Message{Kind: "plain", Text: h.Title}
		out[k+"/subtitle"] = ui.Message{Kind: "plain", Text: h.Subtitle}
	}
	return out
}

func (p *NativeReplacement) articleInputs(root string, target []byte) error {
	g, err := loadHistoricalGlobal(root)
	if err != nil {
		return err
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		return err
	}
	p.catalog = cat
	headers, err := i18n.ReadTourArticleAuditHeaders(root, cat)
	if err != nil {
		return err
	}
	p.current = articleFields(headers)
	if p.Finding != "" {
		prev, err := i18n.ValidateArticleMetadataBytes(p.Locale, cat, target)
		if err != nil {
			return err
		}
		p.before, p.prior = p.current, articleFields(prev)
		return nil
	}
	old := map[string]i18n.ArticleMetadata{}
	oldCat := &i18n.Catalog{}
	for _, s := range g.Sources {
		if s.Package != "tour-v1" || !strings.HasSuffix(s.Path, ".article") {
			continue
		}
		b, e := readRegular(root, s.Path)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		if digest(b) != s.SHA256 {
			b, e = sourcestorage.ReadHistory(root, Reference{Path: sourcestorage.HistoryRoot + s.SHA256, SHA256: s.SHA256})
			if e != nil {
				return e
			}
		}
		h := articleHeaderLines(b)
		if len(h) != 2 {
			return fmt.Errorf("invalid frozen article header")
		}
		k := path.Base(s.Path)
		old[k] = i18n.ArticleMetadata{Article: k, Title: h[0], Subtitle: h[1]}
		oldCat.Pages = append(oldCat.Pages, i18n.Page{Article: k})
	}
	prev, err := i18n.ValidateArticleMetadataBytes(p.Locale, oldCat, target)
	if err != nil {
		return err
	}
	p.before, p.prior = articleFields(old), articleFields(prev)
	return nil
}

func (p *NativeReplacement) uiInputs(old, current, target []byte) error {
	if err := ui.ValidateLocalizedBytes(p.Locale, old, target); err != nil {
		return err
	}
	if _, err := ui.ParseEnglishSource(current); err != nil {
		return err
	}
	for dst, b := range map[*map[string]ui.Message][]byte{&p.before: old, &p.current: current, &p.prior: target} {
		var c ui.Catalog
		if err := StrictJSON(b, &c); err != nil {
			return err
		}
		*dst = c.Messages
	}
	return nil
}

func (p *NativeReplacement) selectKeys() error {
	for _, k := range slices.Sorted(maps.Keys(p.current)) {
		if old, ok := p.before[k]; !ok {
			p.Added = append(p.Added, k)
		} else if old != p.current[k] {
			p.Changed = append(p.Changed, k)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(p.before)) {
		if _, ok := p.current[k]; !ok {
			p.Removed = append(p.Removed, k)
		}
	}
	if (p.Finding == "") != (len(p.Keys) == 0) {
		return fmt.Errorf("finding and exact keys must be supplied together")
	}
	slices.Sort(p.Keys)
	for i, k := range p.Keys {
		if _, ok := p.current[k]; !ok || (i > 0 && p.Keys[i-1] == k) {
			return fmt.Errorf("unknown or duplicate finding key %q", k)
		}
	}
	return nil
}

func PrepareNativeReplacement(root, locale, asset, reviewID, finding, surfaceSHA string, keys []string) (*NativeReplacement, []byte, error) {
	p := &NativeReplacement{Locale: locale, Asset: asset, Finding: finding, SurfaceSHA: surfaceSHA, Keys: slices.Clone(keys)}
	if err := i18n.ValidateLocaleName(locale); err != nil {
		return nil, nil, err
	}
	if locale == "en" || (finding == "") != (surfaceSHA == "") || finding != "" && reviewID != "" {
		return nil, nil, fmt.Errorf("expected target locale and either a Stage A baseline or finding with exact reviewed Surface SHA")
	}
	switch asset {
	case "tour-ui":
		p.Target = "internal/tour/ui/" + locale + ".json"
	case "article-metadata":
		p.Target = "locales/" + locale + "/article-metadata.json"
	default:
		return nil, nil, fmt.Errorf("expected tour-ui or article-metadata")
	}
	if err := i18n.CheckPromotionTransactionState(root, locale); err != nil {
		return nil, nil, err
	}
	if err := i18n.CheckCourseRefreshTransactionState(root, locale); err != nil {
		return nil, nil, err
	}
	if _, _, err := i18n.LoadLanguageAuditPolicy(root, locale, nil); err != nil {
		return nil, nil, err
	}
	// One readonly source observation per preparation. Land starts a fresh
	// observation at each pre-write check, including the one under lock.
	var g *Global
	err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		if err := CheckUnifiedCorpus(root, v); err != nil {
			return err
		}
		var err error
		g, err = LoadCurrent(root, v)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	review, err := i18n.RequireUnifiedGlossaryReview(root, locale)
	if err != nil {
		return nil, nil, err
	}
	p.GlossaryReview = review
	l, err := readLocaleAuthority(root, g, locale)
	if err != nil {
		return nil, nil, err
	}
	target, err := readRegular(root, p.Target)
	if err != nil {
		return nil, nil, err
	}
	p.Prior = digest(target)
	in, err := p.baseline(root, reviewID, l)
	if err != nil {
		return nil, nil, err
	}
	if finding != "" {
		// A finding may concern a newly installed target which has never
		// passed Stage A. Bind the actual independent review input here.
		if path.Dir(finding) != "data/locale-surface-reviews/"+locale || !strings.HasSuffix(finding, ".md") || !component(strings.TrimSuffix(path.Base(finding), ".md")) {
			return nil, nil, fmt.Errorf("expected locale Surface finding Markdown")
		}
		cat, e := checkedCatalog(root)
		if e != nil {
			return nil, nil, e
		}
		reviewed, _, e := i18n.ExportLocaleSurfaceReviewReviewerBundle(root, locale, cat)
		if e != nil {
			return nil, nil, e
		}
		if digest(reviewed) != surfaceSHA {
			return nil, nil, fmt.Errorf("stale Surface finding input")
		}
	}
	if asset == "tour-ui" {
		current, e := readRegular(root, i18n.TourUISourcePath)
		if e != nil {
			return nil, nil, e
		}
		old := current
		if finding == "" {
			old, e = previousEnglishUI(root, in.UIEnglishSHA256, current)
		}
		if e != nil {
			return nil, nil, e
		}
		err = p.uiInputs(old, current, target)
	} else {
		err = p.articleInputs(root, target)
	}
	if err != nil {
		return nil, nil, err
	}
	if err := p.selectKeys(); err != nil {
		return nil, nil, err
	}
	if !p.HasWork() {
		_, err = p.Validate(root, target)
		return p, nil, err
	}
	paths, err := i18n.NativeTourGenerationContext(root, slices.Sorted(maps.Keys(p.current)))
	if err != nil {
		return nil, nil, err
	}
	paths = append(paths, "locales/"+locale+"/glossary.yaml", "locales/"+locale+"/locale.json", "docs/SITE_V2_WORKFLOW.md", i18n.TourUISourcePath)
	if finding != "" {
		paths = append(paths, finding)
	}
	if p.catalog != nil {
		seen := map[string]bool{}
		for _, page := range p.catalog.Pages {
			if !seen[page.Article] {
				paths = append(paths, "_content/tour/"+page.Article)
				seen[page.Article] = true
			}
		}
	}
	entries := []i18n.TransportBundleEntry{{Path: "inputs/" + p.Target, Data: target}}
	for _, name := range paths {
		b, e := readRegular(root, name)
		if e != nil {
			return nil, nil, e
		}
		if name == finding && len(bytes.TrimSpace(b)) == 0 {
			return nil, nil, fmt.Errorf("empty finding")
		}
		entries = append(entries, i18n.TransportBundleEntry{Path: "inputs/" + name, Data: b})
	}
	manifest, err := Encode(struct {
		*NativeReplacement
		Instruction string                `json:"instruction"`
		Previous    map[string]ui.Message `json:"previous_source"`
		Current     map[string]ui.Message `json:"current_source"`
	}{p, "Read all inputs. Return only the complete target file. Preserve every unselected field. Limit changes to the authorized source delta or exact finding keys. No approval or repository writes.", p.before, p.current})
	if err != nil {
		return nil, nil, err
	}
	b, err := i18n.WriteDeterministicTransportBundle(manifest, entries)
	return p, b, err
}

// Compare values rather than JSON layout. Require current full coverage and
// preserve every unselected message and each unaffected header field.
func (p *NativeReplacement) Validate(root string, next []byte) (bool, error) {
	var values map[string]ui.Message
	if err := textBytes(next); err != nil {
		return false, err
	}
	if p.Asset == "tour-ui" {
		source, err := readRegular(root, i18n.TourUISourcePath)
		if err != nil {
			return false, err
		}
		if err := ui.ValidateLocalizedBytes(p.Locale, source, next); err != nil {
			return false, err
		}
		var dst ui.Catalog
		if err := StrictJSON(next, &dst); err != nil {
			return false, err
		}
		values = dst.Messages
		for k, m := range values {
			if m.Kind == "rich" && !ui.SameRichMarkup(p.current[k], m) {
				return false, fmt.Errorf("markup mismatch %s", k)
			}
		}
	} else {
		dst, err := i18n.ValidateArticleMetadataBytes(p.Locale, p.catalog, next)
		if err != nil {
			return false, err
		}
		values = articleFields(dst)
	}
	for _, k := range p.Keys {
		if values[k] == p.prior[k] {
			return false, fmt.Errorf("unchanged finding key: %s", k)
		}
	}
	for k, v := range values {
		if old, ok := p.prior[k]; ok && old != v && !slices.Contains(p.Changed, k) && !slices.Contains(p.Keys, k) {
			return false, fmt.Errorf("outside authorized native scope: %s", k)
		}
	}
	plan := StructuredPlan{Locale: p.Locale, Assets: []StructuredAsset{{ID: p.Asset, TargetPath: p.Target}}}
	_, err := structuredLanguageAttention(root, plan, nil, map[string][]byte{p.Target: next})
	return !maps.Equal(values, p.prior), err
}
