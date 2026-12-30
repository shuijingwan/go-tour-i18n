package i18n

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGlossaryReplacementAuthority(t *testing.T) {
	root, _, prior := compatibilityFixture(t)
	b, _, err := ExportUnifiedGlossaryBundle(root, "zh-CN", "generation")
	if err != nil {
		t.Fatal(err)
	}
	rev, _, err := ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	old := []byte(compatibilityFixtureGlossary)
	next := append(bytes.Clone(old), []byte("# synthetic replacement\n")...)
	if err := CheckGlossaryReplacement(root, "zh-CN", prior, b, next); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		locale, sha   string
		bundle, input []byte
	}{
		{"zh-CN", prior, rev, next}, {"ja-JP", prior, b, next}, {"zh-CN", prior, b, []byte("locale: fr-FR\nmandatory:\n  A: B\n")}, {"zh-CN", prior, b, []byte("not yaml")},
		{"zh-CN", prior, b, append(next, []byte("locale: zh-CN\n")...)}, {"zh-CN", sum(next), b, next}, {"zh-CN", prior, b[:len(b)-10], next},
	} {
		if CheckGlossaryReplacement(root, test.locale, test.sha, test.bundle, test.input) == nil {
			t.Fatal("invalid replacement accepted", test.locale)
		}
	}
	name, _ := glossaryArchivePath("zh-CN", prior)
	writeSnapshotSource(t, root, name, []byte("bad archive"))
	if CheckGlossaryReplacement(root, "zh-CN", prior, b, next) == nil {
		t.Fatal("corrupt archive accepted")
	}
	writeSnapshotSource(t, root, name, old)
	writeSnapshotSource(t, root, "docs/GLOSSARY_REVIEW.md", []byte("authority drift"))
	if CheckGlossaryReplacement(root, "zh-CN", prior, b, next) == nil {
		t.Fatal("stale transport accepted")
	}
}

func TestLocaleReplacementCAS(t *testing.T) {
	root := t.TempDir()
	const p = "locales/zh-CN/glossary.yaml"
	original := []byte("original")
	next := []byte("next")
	writeSnapshotSource(t, root, p, original)
	file := filepath.Join(root, p)
	noop := func() error { return nil }
	if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(original), original, noop); m != "none" || e != nil {
		t.Fatal(m, e)
	}
	for _, check := range []func() error{
		func() error { return errors.New("input changed") },
		func() error {
			names, err := filepath.Glob(filepath.Join(filepath.Dir(file), ".locale-replacement-*"))
			if err != nil || len(names) != 1 {
				t.Fatal(names, err)
			}
			return os.WriteFile(names[0], []byte("tampered"), 0644)
		},
		func() error { return os.WriteFile(file, []byte("concurrent"), 0644) },
		func() error {
			if err := os.Rename(file, file+".previous"); err != nil {
				return err
			}
			return os.WriteFile(file, original, 0644)
		},
	} {
		writeSnapshotSource(t, root, p, original)
		if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(original), next, check); m != "none" || e == nil {
			t.Fatal(m, e)
		}
		if b, _ := os.ReadFile(file); bytes.Equal(b, next) {
			t.Fatal("overwrote concurrent change")
		}
	}
	if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(original), next, noop); m != "known" || e != nil {
		t.Fatal(m, e)
	}
	if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(original), next, noop); m != "none" || e == nil {
		t.Fatal("replayed", m, e)
	}
	if m, e := ReplaceLocaleAsset(root, "fr-FR", p, sum(next), original, noop); m != "none" || e == nil {
		t.Fatal("foreign target", m, e)
	}
	if err := os.Rename(file, file+".saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file+".saved", file); err != nil {
		t.Fatal(err)
	}
	if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(next), original, noop); m != "none" || e == nil {
		t.Fatal("symlink", m, e)
	}
}

func TestLocaleReplacementUnconfirmedCleanup(t *testing.T) {
	root := t.TempDir()
	const p = "locales/zh-CN/article-metadata.json"
	old := []byte("original")
	writeSnapshotSource(t, root, p, old)
	interrupt := func() error {
		staged, err := filepath.Glob(filepath.Join(root, "locales/zh-CN/.locale-replacement-*"))
		if err != nil || len(staged) != 1 {
			t.Fatal(staged, err)
		}
		if err := os.Rename(staged[0], staged[0]+".other"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(staged[0], 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(staged[0], "unknown"), old, 0600); err != nil {
			t.Fatal(err)
		}
		return errors.New("interrupted")
	}
	if m, e := ReplaceLocaleAsset(root, "zh-CN", p, sum(old), []byte("next"), interrupt); m != "unknown" || e == nil {
		t.Fatal(m, e)
	}
	if b, e := os.ReadFile(filepath.Join(root, p)); e != nil || !bytes.Equal(b, old) {
		t.Fatal("target drift", e)
	}
}
