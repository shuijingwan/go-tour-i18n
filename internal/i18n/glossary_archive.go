package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GlossaryArchiveReference identifies exact immutable bytes, never a Git revision.
type GlossaryArchiveReference struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func glossaryArchivePath(locale, sha string) (string, error) {
	if err := ValidateLocaleName(locale); err != nil {
		return "", err
	}
	if !validSHA256(sha) {
		return "", fmt.Errorf("invalid glossary archive SHA-256")
	}
	return "data/glossary-history/" + locale + "/" + sha + ".yaml", nil
}

// compatibilityPath checks every path component, including parent symlinks.
func compatibilityPath(root, relative string, createParents bool) (string, error) {
	if err := validateGenerationInstallPath(relative); err != nil {
		return "", err
	}
	parent, err := compatibilityDirectory(root, filepath.ToSlash(filepath.Dir(relative)), createParents)
	if err != nil {
		return "", err
	}
	current := filepath.Join(parent, filepath.Base(relative))
	info, err := os.Lstat(current)
	if os.IsNotExist(err) {
		return current, nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("unsafe compatibility path %s", relative)
	}
	return current, nil
}

// Check the directory itself before enumerating records. Otherwise an empty
// directory alias can look identical to an absent Review inventory.
func compatibilityDirectory(root, relative string, create bool) (string, error) {
	if relative == "." {
		return root, nil
	}
	if err := validateGenerationInstallPath(relative); err != nil {
		return "", err
	}
	current := root
	for _, part := range strings.Split(relative, "/") {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) && create {
			if err := os.Mkdir(current, 0755); err != nil && !os.IsExist(err) {
				return "", err
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("unsafe compatibility path %s", relative)
		}
	}
	return current, nil
}

func readCompatibilityDir(root, relative string) ([]os.DirEntry, error) {
	name, err := compatibilityDirectory(root, relative, false)
	if err != nil {
		return nil, err
	}
	return os.ReadDir(name)
}

func readCompatibilityFile(root, relative string) ([]byte, error) {
	path, err := compatibilityPath(root, relative, false)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func writeCompatibilityImmutable(root, relative string, data []byte) error {
	path, err := compatibilityPath(root, relative, true)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if err == nil {
		if bytes.Equal(old, data) {
			return nil
		}
		return fmt.Errorf("immutable compatibility artifact differs: %s", relative)
	}
	if !os.IsNotExist(err) {
		return err
	}
	// The shared primitive links a complete temporary file without replacement.
	return writeNewGenerationFile(path, data)
}

func archiveGlossaryBytes(root, locale string, data []byte) (GlossaryArchiveReference, error) {
	sha := sum(data)
	path, err := glossaryArchivePath(locale, sha)
	if err != nil {
		return GlossaryArchiveReference{}, err
	}
	if err := writeCompatibilityImmutable(root, path, data); err != nil {
		return GlossaryArchiveReference{}, err
	}
	return GlossaryArchiveReference{Path: path, SHA256: sha}, nil
}

// ArchiveCurrentGlossary is the required prepare step before overwriting a
// reviewed glossary. It preserves the full-byte Review gate unchanged.
func ArchiveCurrentGlossary(root, locale string) (GlossaryArchiveReference, error) {
	if err := RequireCurrentGlossaryReview(root, locale); err != nil {
		return GlossaryArchiveReference{}, err
	}
	data, err := readCompatibilityFile(root, glossaryReviewGlossaryPath(locale))
	if err != nil {
		return GlossaryArchiveReference{}, err
	}
	return archiveGlossaryBytes(root, locale, data)
}

func readArchivedGlossary(root, locale, sha string) ([]byte, error) {
	path, err := glossaryArchivePath(locale, sha)
	if err != nil {
		return nil, err
	}
	data, err := readCompatibilityFile(root, path)
	if err != nil {
		return nil, err
	}
	if sum(data) != sha {
		return nil, fmt.Errorf("glossary archive hash mismatch: %s", path)
	}
	return data, nil
}

// Frozen evidence can name either the original glossary or its archive.
// Reserve both namespaces before trying direct bytes or adapter fallbacks.
func isHistoricalGlossaryPath(path string) bool {
	return strings.HasPrefix(path, "data/glossary-history/") ||
		strings.HasPrefix(path, "locales/") && strings.HasSuffix(path, "/glossary.yaml")
}

func readHistoricalGlossaryReference(root, locale string, ref GlossaryArchiveReference) (GlossaryArchiveReference, []byte, error) {
	path, err := glossaryArchivePath(locale, ref.SHA256)
	if err != nil {
		return ref, nil, err
	}
	if ref.Path != glossaryReviewGlossaryPath(locale) && ref.Path != path {
		return ref, nil, fmt.Errorf("historical glossary archive scope/path mismatch: %s", ref.Path)
	}
	b, err := readArchivedGlossary(root, locale, ref.SHA256)
	return GlossaryArchiveReference{path, ref.SHA256}, b, err
}
