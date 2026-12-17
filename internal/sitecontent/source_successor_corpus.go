package sitecontent

import (
	"fmt"
	"os"
	"sort"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func prepareSourceSuccessorCorpus(root string, scope Reference, changes map[string]sourceUpdate, contributors []i18n.LanguageContributor) (*sourceUpdate, error) {
	before, err := i18n.LoadUnifiedGlossaryCorpus(root)
	if os.IsNotExist(err) && len(contributors) == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	replacement := make(map[string]i18n.LanguageContributor, len(contributors))
	for _, c := range contributors {
		if _, duplicate := replacement[c.ID]; duplicate {
			return nil, fmt.Errorf("duplicate source contributor %s", c.ID)
		}
		replacement[c.ID] = c
	}
	next := *before
	next.Contributors = append([]i18n.LanguageContributor(nil), before.Contributors...)
	for i, old := range next.Contributors {
		c, ok := replacement[old.ID]
		if !ok {
			continue
		}
		if c.Package != old.Package || c.Parser != old.Parser || c.Path != old.Path || c.Route != old.Route || c.Structured != old.Structured {
			return nil, fmt.Errorf("source successor changed contributor membership: %s", old.ID)
		}
		c.Purpose = old.Purpose
		c.SourceSHA = i18n.ContributorIdentity(c)
		next.Contributors[i] = c
		delete(replacement, c.ID)
	}
	if len(replacement) != 0 {
		return nil, fmt.Errorf("source successor introduced unregistered contributors")
	}

	m, err := loadSourceManifest(root)
	if err != nil {
		return nil, err
	}
	next.Sources = []i18n.GlossaryArchiveReference{{Path: scope.Path, SHA256: scope.SHA256}}
	for _, ref := range before.Sources {
		if ref.Path == SourceManifestPath || ref.Path == SnapshotPath {
			continue
		}
		// The previous current projection is superseded, while the immutable
		// historical corpus keeps its own exact projection reference.
		if m.Adoption != nil && ref.Path == m.Adoption.Scope.Path && ref.SHA256 == m.Adoption.Scope.SHA256 {
			continue
		}
		if change, updated := changes[ref.Path]; updated {
			if change.next == nil {
				return nil, fmt.Errorf("source successor removed a registered corpus dependency: %s", ref.Path)
			}
			ref.SHA256 = digest(change.next)
		}
		next.Sources = append(next.Sources, ref)
	}
	sort.Slice(next.Sources, func(i, j int) bool { return next.Sources[i].Path < next.Sources[j].Path })
	next.Identity = i18n.CorpusIdentity(next)
	if err := i18n.ValidateGlossaryCorpus(&next); err != nil {
		return nil, err
	}
	encoded, err := Encode(next)
	if err != nil {
		return nil, err
	}
	update, err := existingSourceUpdate(root, i18n.GlossaryCorpusPath, encoded)
	if err != nil {
		return nil, err
	}
	return &update, nil
}
