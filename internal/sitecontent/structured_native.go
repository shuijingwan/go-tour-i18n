package sitecontent

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

// The native structured groups consume only their own accepted language
// inputs. A Tour Stage A decision is historical evidence here; the complete
// current Tour checkpoint remains a requirement of Surface and activation.
func (v *closureValidation) nativeStructuredLanguageState(root string, p StructuredPlan, completion Completion, a StructuredAsset, target []byte) (string, []Reference, error) {
	dir := "data/locale-surface-reviews/" + p.Locale
	if err := v.observeDirectoryMembers(dir); err != nil {
		return "", nil, err
	}
	// The installed completion's immutable Stage A decision and Markdown
	// must retain their recorded identities even when another A supersedes it.
	for _, ref := range completion.Evidence {
		if strings.HasPrefix(ref.Path, dir+"/") {
			if err := v.bind(ref); err != nil {
				return "", nil, err
			}
		}
	}
	// Read only this native asset's formal source and target inventory.
	var englishSHA, catalogSHA string
	frozenArticles := true
	switch a.ID {
	case "tour-ui":
		source, err := v.readRegular(root, i18n.TourUISourcePath)
		if err != nil {
			return "", nil, err
		}
		englishSHA = digest(source)
	case "article-metadata":
		cat, err := checkedCatalog(root)
		if err != nil {
			return "", nil, err
		}
		catalogSHA = identity(cat)

		// Stage A's Catalog hash does not independently identify the article
		// header. The original frozen Tour source also has to match.
		historical, err := loadHistoricalGlobal(root, v.readonlySuccessors)
		if err != nil {
			return "", nil, err
		}
		original := map[string]string{}
		for _, source := range historical.Sources {
			original[source.Path] = source.SHA256
		}
		for _, path := range a.SourcePaths {
			b, err := v.readRegular(root, path)
			if err != nil {
				return "", nil, err
			}
			if !validSHA(original[path]) {
				frozenArticles = false
				continue
			}
			if original[path] != digest(b) {
				ref := Reference{Path: sourcestorage.HistoryRoot + original[path], SHA256: original[path]}
				old, err := sourcestorage.ReadHistory(root, ref)
				if err != nil {
					return "", nil, err
				}
				if err := v.bind(ref); err != nil {
					return "", nil, err
				}
				frozenArticles = frozenArticles && reflect.DeepEqual(articleHeaderLines(old), articleHeaderLines(b))
			}
		}
	default:
		return "", nil, fmt.Errorf("unknown native structured asset %s", a.ID)
	}

	// A scope-exact accepted decision wins over older, stale decisions.
	// Prefer an exact glossary match over a compatible archived glossary.
	var exact, compatible []Reference
	var exactReviewer, compatibleReviewer string
	var pairs []nativeStructuredPair
	affected := false
	names := append([]string(nil), v.dirs[dir]...)
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, name := range names {
		if !strings.HasSuffix(name, ".a-gate.json") {
			continue
		}
		path := dir + "/" + name
		b, err := v.readRegular(root, path)
		if err != nil {
			return "", nil, err
		}
		id := strings.TrimSuffix(name, ".a-gate.json")
		gate, err := i18n.DecodeHistoricalLocaleSurfaceReviewAGate(b, p.Locale, id)
		if err != nil {
			return "", nil, err
		}
		input := gate.Inputs
		exactSource, exactTarget := input.UIEnglishSHA256 == englishSHA, input.UILocaleSHA256 == a.TargetSHA
		if a.ID == "article-metadata" {
			legacyGate, legacyTarget := false, false
			for _, ref := range completion.Evidence {
				legacyGate = legacyGate || ref == (Reference{Path: path, SHA256: digest(b)})
				legacyTarget = legacyTarget || ref == (Reference{Path: a.TargetPath, SHA256: a.TargetSHA})
			}
			exactSource = frozenArticles && (input.CatalogSourceSHA256 == catalogSHA || legacyGate && legacyTarget)
			exactTarget = input.ArticleMetadataSHA256 == a.TargetSHA
		}
		if !exactTarget {
			continue
		}
		mdPath := dir + "/" + id + ".md"
		md, err := v.readRegular(root, mdPath)
		if err != nil || len(bytes.TrimSpace(md)) == 0 {
			return "", nil, fmt.Errorf("missing historical Tour Surface evidence: %s", mdPath)
		}
		if !exactSource {
			// Catalog body drift alone is insufficient evidence that an
			// unchanged header needs new language generation.
			affected = affected || a.ID == "tour-ui" || !frozenArticles
			continue
		}
		if pairs == nil {
			pairs, err = nativeStructuredPairs(root, p.Locale, a, target)
			if err != nil {
				return "", nil, err
			}
		}
		proof := []Reference{{path, digest(b)}, {mdPath, digest(md)}}
		if input.GlossarySHA256 == p.GlossarySHA {
			exact, exactReviewer = proof, gate.Reviewer
			break
		}
		if !validSHA(input.GlossarySHA256) {
			return "", nil, fmt.Errorf("invalid historical Tour glossary identity")
		}
		old, oldBytes, err := archivedGlossary(root, p.Locale, input.GlossarySHA256)
		if err != nil {
			if !os.IsNotExist(err) {
				return "", nil, err
			}
			// A receipt alone cannot establish compatibility across glossaries.
			// Another exact decision may establish this asset's eligibility.
			continue
		}
		if err := v.bind(old); err != nil {
			return "", nil, err
		}
		current, err := v.readRegular(root, "locales/"+p.Locale+"/glossary.yaml")
		if err != nil {
			return "", nil, err
		}
		delta, err := i18n.ParsedGlossaryDelta(p.Locale, oldBytes, current)
		if err != nil {
			return "", nil, err
		}
		ok := true
		for _, ctx := range pairs {
			exact, _ := i18n.ParsedGlossaryImpact(ctx.source, ctx.target, delta)
			ok = ok && exact
		}
		if ok {
			if compatible == nil {
				compatible, compatibleReviewer = append(proof, old), gate.Reviewer
			}
		} else {
			affected = true
		}
	}
	if exact == nil {
		exact, exactReviewer = compatible, compatibleReviewer
	}
	if exact != nil {
		if err := requireIndependentSession(root, p.Locale, exactReviewer, "reviewer"); err != nil {
			return "", nil, err
		}
		// Current language validation is local to the accepted asset.
		single := p
		single.Assets = []StructuredAsset{a}
		if _, err := structuredLanguageAttention(root, single, nil, map[string][]byte{a.TargetPath: target}); err != nil {
			var defect *languageaudit.DefectError
			if errors.As(err, &defect) {
				return "generation-required", nil, nil
			}
			return "", nil, err
		}
		return "carry", exact, nil
	}
	if affected {
		return "generation-required", nil, nil
	}
	return "stale", nil, nil
}

// Article metadata consumes the two formal header lines, independently of
// source body and code changes in the same physical article.
func articleHeaderLines(b []byte) []string {
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	lines := strings.SplitN(text, "\n", 3)
	return lines[:min(2, len(lines))]
}

type nativeStructuredPair struct{ source, target string }

// The same exact native parser serves carry assessment and current output
// eligibility after an independent glossary successor.
func nativeStructuredPairs(root, locale string, a StructuredAsset, target []byte) ([]nativeStructuredPair, error) {
	var pairs []nativeStructuredPair
	switch a.ID {
	case "tour-ui":
		source, err := readRegular(root, i18n.TourUISourcePath)
		if err != nil {
			return nil, err
		}
		if err := ui.ValidateLocalizedBytes(locale, source, target); err != nil {
			return nil, err
		}
		var src, dst ui.Catalog
		if err := StrictJSON(source, &src); err != nil {
			return nil, err
		}
		if err := StrictJSON(target, &dst); err != nil {
			return nil, err
		}
		for key, message := range src.Messages {
			s, err := ui.VisibleMessageText(message)
			if err != nil {
				return nil, err
			}
			t, err := ui.VisibleMessageText(dst.Messages[key])
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, nativeStructuredPair{s, t})
		}
	case "article-metadata":
		cat, err := checkedCatalog(root)
		if err != nil {
			return nil, err
		}
		src, err := i18n.ReadTourArticleAuditHeaders(root, cat)
		if err != nil {
			return nil, err
		}
		dst, err := i18n.ValidateArticleMetadataBytes(locale, cat, target)
		if err != nil {
			return nil, err
		}
		for name, header := range src {
			pairs = append(pairs, nativeStructuredPair{header.Title + "\n" + header.Subtitle, dst[name].Title + "\n" + dst[name].Subtitle})
		}
	default:
		return nil, fmt.Errorf("unknown native structured asset %s", a.ID)
	}
	return pairs, nil
}
