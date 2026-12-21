package sitecontent

import (
	"fmt"
	"os"
	"reflect"
	"sort"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func historicalSourcePackagePath(id, authority string) string {
	return sourcestorage.HistoryRoot + id + "-" + authority + ".json"
}

// AttachSourceSuccessorHistory supplies the adopted source history reader
// without registering any current content packages or changing the native
// Tour workflow scope.
func AttachSourceSuccessorHistory(root string, catalog *i18n.Catalog) (bool, error) {
	manifest, err := loadSourceManifest(root)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if manifest.Adoption == nil {
		return false, nil
	}
	catalog.HistoricalPackageReader = func(id, authority string) (*i18n.TranslationPackageDescriptor, error) {
		return historicalSourcePackage(root, id, authority)
	}
	return true, nil
}

// The active package chooses the accepted predecessor at Snapshot creation.
// The Snapshot then binds immutable evidence, independently of later activation.
func activeSourcePredecessorFinalization(root, locale, pkg string) (Reference, error) {
	g, err := LoadCurrent(root)
	if err != nil || g.UpstreamCommit == UpstreamCommit {
		return Reference{}, fmt.Errorf("active source predecessor needs the adopted scope: %v", err)
	}
	l, err := readLocaleAuthority(root, g, locale)
	if err != nil {
		return Reference{}, err
	}
	for _, completion := range l.Packages {
		if completion.Package != pkg || completion.EvidenceKind != "independent-package-closure/v1" || len(completion.Evidence) != 2 {
			continue
		}
		var closure PackageClosure
		if err := readReference(root, completion.Evidence[0], &closure); err != nil {
			return Reference{}, err
		}
		copy := closure
		copy.Identity = ""
		if closure.Schema != ClosureSchema || closure.Locale != locale || closure.Package != pkg || closure.Identity != identity(copy) || closure.PackageSHA != completion.PackageIdentity || closure.PageFinalization == nil || len(closure.PageComposition) != 0 {
			return Reference{}, fmt.Errorf("active source predecessor requires exact complete Page Finalization")
		}
		return *closure.PageFinalization, nil
	}
	return Reference{}, fmt.Errorf("active source predecessor package closure missing: %s", pkg)
}

// The historical package identity selects its frozen Content Scope directly.
// Only the source bytes for that requested package are parsed, with exact byte
// references for paths that have changed since the selected source version.
func historicalSourcePackage(root, id, authority string) (*i18n.TranslationPackageDescriptor, error) {
	if !validSHA(authority) {
		return nil, nil
	}
	if id == "docs-entry-v1" {
		return historicalDocsEntrySource(root, authority)
	}
	if id != "learn-docs-v1" {
		return nil, nil
	}
	b, err := readRegular(root, historicalSourcePackagePath(id, authority))
	var g Global
	if os.IsNotExist(err) {
		// The pre-composition 49-Page owner is already frozen in the
		// original Content Scope. Its bytes retain their original addressing.
		base, err := loadHistoricalGlobal(root)
		if err != nil {
			return nil, err
		}
		g = *base
	} else if err != nil {
		return nil, err
	} else if err := StrictJSON(b, &g); err != nil {
		return nil, err
	}
	if err := ValidateGlobal(g); err != nil {
		return nil, err
	}
	p, err := packageByID(&g, id)
	if err != nil || p.Identity != authority {
		return nil, fmt.Errorf("historical package authority differs")
	}
	if g.UpstreamCommit != UpstreamCommit {
		want := p
		bindGlobalPackageSources(&want, g.Sources)
		if want.SourceIdentity != p.SourceIdentity {
			return nil, fmt.Errorf("historical package source digest differs")
		}
	} else if g.Membership != nil {
		var membership PackageMembership
		if err := readReference(root, *g.Membership, &membership); err != nil {
			return nil, err
		}
		copy := membership
		copy.Identity = ""
		if membership.Schema != PackageMembershipSchema || membership.Package != id || membership.Identity != identity(copy) || membership.Identity != p.SourceIdentity ||
			g.Membership.Path != "data/content-package-memberships/receipts/"+membership.Identity+".json" {
			return nil, fmt.Errorf("historical membership identity differs")
		}
		registered := map[string]string{}
		for _, member := range membership.Predecessors {
			for _, s := range member.Sources {
				if registered[s.Path] != "" {
					return nil, fmt.Errorf("duplicate historical membership source: %s", s.Path)
				}
				registered[s.Path] = s.SHA256
			}
		}
		for _, s := range g.Sources {
			if s.Package == id && s.Kind == "page" {
				if registered[s.Path] != s.SHA256 {
					return nil, fmt.Errorf("historical source differs from frozen membership: %s", s.Path)
				}
				delete(registered, s.Path)
			}
		}
		if len(registered) != 0 {
			return nil, fmt.Errorf("historical membership has missing Pages")
		}
	}
	var r PageRegistry
	if g.Membership == nil {
		derived, err := FreezePageRegistry(&g)
		if err != nil {
			return nil, err
		}
		r = *derived
	} else {
		var membership PackageMembership
		if err := readReference(root, *g.Membership, &membership); err != nil {
			return nil, err
		}
		if err := readReference(root, membership.Registry, &r); err != nil {
			return nil, err
		}
	}
	if err := ValidatePageRegistry(r); err != nil {
		return nil, err
	}
	indices := map[string]int{}
	for _, page := range r.Pages {
		if !page.Retired {
			indices[page.Path] = page.Index
		}
	}
	docs := []Document{}
	raw := map[string][]byte{}
	for _, s := range g.Sources {
		if s.Package != id || s.Kind != "page" {
			continue
		}
		if indices[s.Path] == 0 {
			return nil, fmt.Errorf("historical Page missing stable index: %s", s.Path)
		}
		ref := currentSourceReference(s)
		b, err := readRegularReference(root, ref)
		if err != nil {
			b, err = sourcestorage.ReadHistoricalSource(root, ref)
			if err != nil {
				return nil, err
			}
		}
		d, err := ParseWorkflowDocument(s, b, indices[s.Path])
		if err != nil {
			return nil, err
		}
		docs = append(docs, *d)
		raw[s.Path] = b
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].StableIndex < docs[j].StableIndex })
	got := make([]string, 0, len(docs))
	want := make([]string, 0, len(docs))
	for _, d := range docs {
		got = append(got, d.Path)
	}
	for _, p := range r.Pages {
		if !p.Retired {
			want = append(want, p.Path)
		}
	}
	if !reflect.DeepEqual(got, want) {
		return nil, fmt.Errorf("historical Page source/registry exact-set mismatch")
	}
	d := learnDocsSourceDescriptor(root, p, docs, raw)
	return &d, nil
}

func historicalDocsEntrySource(root, authority string) (*i18n.TranslationPackageDescriptor, error) {
	g, err := readAdoptedScope(root)
	if err != nil || g == nil {
		return nil, err
	}
	for _, ref := range g.PackageAdoptions {
		var a PagePackageAdoption
		if err := readReference(root, ref, &a); err != nil {
			return nil, err
		}
		if a.Package.ID != "docs-entry-v1" || a.Package.Identity != authority {
			continue
		}
		must, err := CheckPagePackageAdoption(root, ref)
		if err != nil {
			return nil, err
		}
		raw := map[string][]byte{}
		for _, s := range must.Sources {
			b, err := readRegularReference(root, currentSourceReference(s))
			if err != nil {
				return nil, err
			}
			raw[s.Path] = b
		}
		d := learnDocsSourceDescriptor(root, must.Package, must.Documents, raw)
		return &d, nil
	}
	return nil, nil
}

// Recognize retired source IDs only while enumerating old batch history. This
// proof cannot register a current Unit or associate the old batch with its
// successor. It uses the record's exact source SHA, not a version scan.
func matchArchivedPageSource(root string, current i18n.AdaptedTranslationUnit, record i18n.RetranslationBatchUnit) (bool, error) {
	if current.Unit.Kind != i18n.UnitKindPage || record.UnitKind != current.Unit.Kind || record.SourcePath != current.Unit.SourcePath {
		return false, nil
	}
	adapter, ok := current.Adapter.(PageAdapter)
	if !ok {
		return false, nil
	}
	raw, err := sourcestorage.ReadHistoricalSource(root, Reference{Path: record.SourcePath, SHA256: record.SourceSHA256})
	if err != nil {
		return false, err
	}
	source := documentSource(adapter.Document)
	source.SHA256 = record.SourceSHA256
	historical, err := ParseWorkflowDocument(source, raw, current.StableIndex)
	if err != nil {
		return false, err
	}
	return historical.Units[0].ID == record.UnitID, nil
}
