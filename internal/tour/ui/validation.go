package ui

import "fmt"

// ParseEnglishSource validates the canonical English catalog bytes, including
// its locale identity, for source-publication consumers.
func ParseEnglishSource(english []byte) (Catalog, error) {
	source, err := parseCatalog(english)
	if err != nil {
		return Catalog{}, err
	}
	if source.Locale != "en" {
		return Catalog{}, fmt.Errorf("catalog locale mismatch")
	}
	return source, nil
}

// ValidateLocalizedBytes applies the existing catalog and placeholder/markup
// contract without installing a target file or falling back to English.
func ValidateLocalizedBytes(locale string, english, target []byte) error {
	source, err := ParseEnglishSource(english)
	if err != nil {
		return err
	}
	candidate, err := parseCatalog(target)
	if err != nil {
		return err
	}
	if candidate.Locale != locale {
		return fmt.Errorf("catalog locale mismatch")
	}
	return validateCoverage(source, candidate)
}
