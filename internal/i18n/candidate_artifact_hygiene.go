package i18n

import (
	"bytes"
	"fmt"
)

// validateRetranslationCandidateArtifact is workflow eligibility, separate from
// translation/representation authority. Match Git's default blank-at-eol bytes,
// not Unicode whitespace; reject rather than rewrite semantic whitespace.
func validateRetranslationCandidateArtifact(candidate []byte) error {
	return validateRetranslationCandidateArtifactWithSource(candidate, nil)
}

// A source adapter may prove that an exact physical line suffix belongs to
// the current source representation. The artifact gate still rejects every
// unproved suffix, and this proof does not replace canonical validation.
func validateRetranslationCandidateArtifactWithSource(candidate []byte, adapter TranslationUnitAdapter) error {
	var proved map[int]bool
	checked := false
	for i, line := range bytes.Split(candidate, []byte{'\n'}) {
		if bytes.Equal(bytes.TrimRight(line, " \t\r"), line) {
			continue
		}
		if !checked {
			checked = true
			if owner, ok := adapter.(interface {
				SourceOwnedTrailingWhitespace([]byte) (map[int]bool, error)
			}); ok {
				var err error
				proved, err = owner.SourceOwnedTrailingWhitespace(candidate)
				if err != nil {
					return fmt.Errorf("candidate has trailing whitespace at line %d: %w", i+1, err)
				}
			}
		}
		if !proved[i+1] {
			return fmt.Errorf("candidate has trailing whitespace at line %d", i+1)
		}
	}
	return nil
}
