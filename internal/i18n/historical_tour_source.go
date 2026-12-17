package i18n

import (
	"fmt"
	"path/filepath"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Native Tour Snapshots already freeze the section's identity, locator and
// SHA. Source publication archives a changed section itself, so a historical
// reader need not reconstruct the article tree at each earlier version.
func historicalNativeSourceCatalog(root string, catalog *Catalog, s *QualityCheckSnapshotManifest) (*Catalog, error) {
	h := *catalog
	h.TranslationScope = nil
	h.Pages = append([]Page(nil), catalog.Pages...)
	if snapshotMatchesNativeWorkflow(s, &h) {
		return &h, nil
	}
	if len(s.Units) < len(h.Pages) {
		return nil, fmt.Errorf("historical Tour source requires complete stable Page membership")
	}
	for i := range h.Pages {
		old := s.Units[i]
		p := &h.Pages[i]
		section := old.PageSection
		if section == nil || old.UnitKind != UnitKindPage || old.UnitID != p.ID || section.Article != p.Article ||
			section.SectionNumber != p.SectionNumber || section.Route != p.Route ||
			old.SourcePath != filepath.ToSlash(filepath.Join("_content", "tour", p.Article)) {
			return nil, fmt.Errorf("historical Tour stable Page mapping mismatch: %s", p.ID)
		}
		if old.SourceSHA256 == p.SourceSHA256 {
			continue
		}
		b, err := sourcestorage.ReadHistoricalSource(root, contentidentity.Reference{Path: old.SourcePath, SHA256: old.SourceSHA256})
		if err != nil || pageTitle(b) != section.SourceTitle {
			return nil, fmt.Errorf("historical Tour section unavailable: %s: %v", p.ID, err)
		}
		p.Source, p.SourceSHA256, p.SourceTitle = b, old.SourceSHA256, section.SourceTitle
		p.PlayCount = countDirective(b, ".play")
		p.ImageCount = countDirective(b, ".image")
	}
	if !snapshotMatchesNativeWorkflow(s, &h) {
		return nil, fmt.Errorf("historical Tour source scope mismatch")
	}
	return &h, nil
}
