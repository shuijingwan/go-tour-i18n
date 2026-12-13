package sitecontent

// LocalCoverageFiles is the existing completion contract plus the exact
// reconstructed bytes it validates. A release invocation consumes these bytes
// directly instead of asking CompletedPackageFiles to revalidate all packages
// once for every selected package. No caller-provided completion is accepted.
func LocalCoverageFiles(root, locale string) (*Global, *Locale, map[string]map[string][]byte, error) {
	return loadLocalCoverage(root, locale, true)
}

func loadLocalCoverage(root, locale string, includeFiles bool) (*Global, *Locale, map[string]map[string][]byte, error) {
	v := newClosureValidation(root)
	var g *Global
	var l *Locale
	var files map[string]map[string][]byte
	err := v.withCoverageObservation(func() error {
		var err error
		g, l, err = v.localCoverage(root, locale)
		if err != nil || !includeFiles {
			return err
		}
		files = map[string]map[string][]byte{}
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
			files[c.Package] = payload
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	return g, l, files, nil
}
