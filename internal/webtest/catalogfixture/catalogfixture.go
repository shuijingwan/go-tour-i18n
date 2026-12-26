// Package catalogfixture supplies embedded UI fixtures to renderer tests.
package catalogfixture

import (
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
	"github.com/shuijingwan/go-tour-i18n/internal/tour/ui"
)

const fixtureEnvironment = "GO_TOUR_TEST_EMBEDDED_UI_FIXTURE"

// Run exercises handlers that read Go-embedded catalogs. A separate test
// binary uses an overlay so the checked-in catalogs and normal tests continue
// to observe the actual files. Only the five additions to the archived
// English inventory get sample text. Tests assert legacy labels and rendering
// behavior, and the UI package separately verifies real release eligibility.
func Run(t *testing.T, repository string, cases func()) {
	t.Helper()
	if os.Getenv(fixtureEnvironment) == t.Name() {
		cases()
		return
	}
	cache := t.TempDir()
	repository, err := filepath.Abs(repository)
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(repository, "internal", "tour", "ui")
	files := os.DirFS(directory)
	english, err := ui.LoadFromFS("en", files)
	if err != nil {
		t.Fatal(err)
	}
	source, err := fs.ReadFile(files, "en.json")
	if err != nil {
		t.Fatal(err)
	}
	const archive = "a5af198a9eeae959486a4cb4d270cf0223fafb9835b9688091e36d6cf45e2fff"
	prior, err := sourcestorage.ReadHistory(repository, contentidentity.Reference{Path: sourcestorage.HistoryRoot + archive, SHA256: archive})
	if err != nil {
		t.Fatal(err)
	}

	entries, err := fs.Glob(files, "*.json")
	if err != nil {
		t.Fatal(err)
	}
	replace := make(map[string]string)
	for _, name := range entries {
		locale := strings.TrimSuffix(name, ".json")
		if _, err := ui.LoadFromFS(locale, files); err == nil {
			continue
		}
		target, err := fs.ReadFile(files, name)
		if err != nil {
			t.Fatal(err)
		}
		catalog, err := ui.LoadFromFS(locale, fstest.MapFS{"en.json": {Data: prior}, name: {Data: target}})
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{
			"execution.exited_with_status", "execution.timed_out", "image.equivalent_binary_trees",
			"navigation.next_page", "navigation.previous_page",
		} {
			catalog.Messages[key] = english.Messages[key]
		}
		fixture, err := json.Marshal(catalog)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ui.LoadFromFS(locale, fstest.MapFS{"en.json": {Data: source}, name: {Data: fixture}}); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(cache, name)
		if err := os.WriteFile(path, fixture, 0600); err != nil {
			t.Fatal(err)
		}
		replace[filepath.Join(directory, name)] = path
	}
	overlay, err := json.Marshal(struct{ Replace map[string]string }{replace})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cache, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	run := "^" + t.Name() + "$"
	if selected := flag.Lookup("test.run").Value.String(); strings.Contains(selected, "/") {
		run = selected
	}
	args := []string{"test", "-mod=readonly", "-p=1", "-count=1", "-v", "-overlay", path, "-run", run}
	if testing.Short() {
		args = append(args, "-short")
	}
	command := exec.CommandContext(t.Context(), "go", append(args, ".")...)
	command.Env = append(os.Environ(), fixtureEnvironment+"="+t.Name())
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("embedded UI rendering fixture: %v\n%s", err, output)
	}
	t.Logf("embedded UI rendering fixture:\n%s", output)
}
