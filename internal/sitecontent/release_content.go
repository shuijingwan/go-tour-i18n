package sitecontent

// CoveredPackage contains the materialized targets and the source inventory
// observed under the same two guards. It is not a persisted proof.
type CoveredPackage struct {
	Files     map[string][]byte
	Documents []CoveredDocument
}

// RepositorySHA256 binds the file at Path, not the selected document's
// logical body. A structured successor can have a different, verified body.
type CoveredDocument struct {
	Path, Kind, Route string
	RepositorySHA256  string
}

func (v *closureValidation) coveredDocuments(g *Global, pkg string) ([]CoveredDocument, error) {
	docs, _, err := CurrentPackageDocuments(v.root, g, pkg, v.readonlySuccessors)
	if err != nil {
		return nil, err
	}
	result := make([]CoveredDocument, 0, len(docs))
	for _, d := range docs {
		// Preview may read a source from the frozen ZIP only. Export still
		// requires a physical file and checks it again when binding inputs.
		if err := v.optional(d.Path); err != nil {
			return nil, err
		}
		result = append(result, CoveredDocument{d.Path, d.Kind, d.Route, v.deps[d.Path]})
	}
	return result, nil
}

// LocalCoverageFiles is the existing completion contract plus the exact
// reconstructed bytes it validates. A release invocation consumes these bytes
// directly instead of asking CompletedPackageFiles to revalidate all packages
// once for every selected package. No caller-provided completion is accepted.
func LocalCoverageFiles(root, locale string) (*Global, *Locale, map[string]CoveredPackage, error) {
	return loadLocalCoverage(root, locale, true)
}

func loadLocalCoverage(root, locale string, includeFiles bool) (*Global, *Locale, map[string]CoveredPackage, error) {
	v := newClosureValidation(root)
	var g *Global
	var l *Locale
	var files map[string]CoveredPackage
	err := v.withClosureObservation(func() error {
		var err error
		g, l, err = v.localCoverage(root, locale)
		if err != nil || !includeFiles {
			return err
		}
		files = map[string]CoveredPackage{}
		for _, c := range l.Packages {
			if c.Package == "tour-v1" {
				continue
			}
			closure, payload, err := v.checkedPackageClosure(root, c.Evidence[0])
			if err != nil {
				return err
			}
			if closure.PageSEO != nil {
				data, err := v.readRegular(root, closure.PageSEO.Path)
				if err != nil {
					return err
				}
				projected := make(map[string][]byte, len(payload)+1)
				for name, contents := range payload {
					projected[name] = contents
				}
				projected[PageSEOProjection] = data
				payload = projected
			}
			docs, err := v.coveredDocuments(g, c.Package)
			if err != nil {
				return err
			}
			files[c.Package] = CoveredPackage{Files: payload, Documents: docs}
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	return g, l, files, nil
}
