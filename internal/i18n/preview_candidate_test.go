package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildCandidatePreviewDoesNotModifyEnglishSource(t *testing.T) {
	root := repoRoot(t)
	catalog, err := BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	committed, err := ReadCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := HydrateCatalogSources(committed, catalog); err != nil {
		t.Fatal(err)
	}
	originalPath := filepath.Join(root, "_content", "tour", "welcome.article")
	original, err := os.ReadFile(originalPath)
	if err != nil {
		t.Fatal(err)
	}
	tempBase := t.TempDir()
	t.Setenv("TMPDIR", tempBase)
	preview, err := BuildCandidatePreview(root, committed, "welcome/1", "zh-CN", filepath.Join(tempBase, "preview"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(originalPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatal("repository English source was modified")
	}
	temporary, err := os.ReadFile(filepath.Join(preview.ContentDir, "tour", "welcome.article"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][]byte{[]byte("欢迎！"), []byte("了解如何使用本教程：如何在不同课程之间导航，以及如何运行代码。"), []byte("Go 语言之旅"), []byte("本教程"), []byte("* Go local")} {
		if !bytes.Contains(temporary, want) {
			t.Fatalf("temporary preview missing %q", want)
		}
	}
	if bytes.Contains(original, []byte("Go 语言之旅")) {
		t.Fatal("repository English source unexpectedly contains candidate text")
	}
	if bytes.Contains(temporary, []byte("#appengine:")) {
		t.Fatal("temporary preview contains appengine markers")
	}
	if !bytes.Contains(temporary, []byte("在远程服务器上")) || bytes.Contains(temporary, []byte("在你的电脑上")) {
		t.Fatal("temporary preview did not select the translated remote execution branch")
	}
	candidate, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(canonicalCandidatePath("zh-CN", "welcome/1"))))
	if err != nil {
		t.Fatal(err)
	}
	candidateTitle := bytes.SplitN(candidate, []byte("\n"), 2)[0]
	wantTitles := [][]byte{
		candidateTitle,
		[]byte("* Go local"),
		[]byte("* Go offline (optional)"),
		[]byte("* The Go Playground"),
		[]byte("* Congratulations"),
	}
	previous := -1
	for _, title := range wantTitles {
		index := bytes.Index(temporary, title)
		if index <= previous {
			t.Fatalf("temporary preview publication order is wrong at %q", title)
		}
		previous = index
	}
}
