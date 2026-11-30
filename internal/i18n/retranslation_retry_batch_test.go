package i18n

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func retryBatchFixture(t *testing.T, failValidation bool) (string, *Catalog, string, string) {
	t.Helper()
	root, catalog, batch := makeRetranslationProcessBatch(t, 4)
	dir := filepath.Join(root, "data", "retranslation-runs", "zh-CN", batch)
	for i, id := range []string{"lesson/1", "lesson/2", "lesson/3"} {
		path := filepath.Join(dir, "raw-responses", flattenedPageArticleName(id))
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		output := string(raw)
		if i == 0 && failValidation {
			output = appendBeforeRetranslationArtifactEOF(output, " `bad`")
		}
		writeRetryRaw(t, root, batch, id, 2, output)
		if err := os.WriteFile(path, []byte("missing protected tokens\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ProcessRetranslationBatch(root, catalog, RetranslationProcessOptions{Locale: "zh-CN", BatchID: batch}); err != nil {
		t.Fatal(err)
	}
	return root, catalog, batch, dir
}

func retryBatchBytes(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	contents := map[string][]byte{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(filepath.Join(dir, path))
		contents[path] = b
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

func TestRetranslationRetryBatchMatchesSerial(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		failed bool
	}{{"all-pass", false}, {"validation-failure", true}} {
		t.Run(scenario.name, func(t *testing.T) {
			root, catalog, batch, dir := retryBatchFixture(t, scenario.failed)
			before := retryBatchBytes(t, dir)
			calls := 0
			catalog.ReadonlyInputContext = func(_ string, c *Catalog, work func(*Catalog) error) error {
				calls++
				err := work(c)
				if got := retryBatchBytes(t, dir); !reflect.DeepEqual(got, before) {
					t.Fatal("publication occurred inside readonly preparation")
				}
				return err
			}
			got, err := ProcessRetranslationRetryBatch(root, catalog, "zh-CN", batch, []string{"lesson/1", "lesson/2"}, 2)
			if err != nil || calls != 1 {
				t.Fatal("retry batch", err, calls)
			}
			if got.Units[1].Status != "passed" || (got.Units[0].Status == "validation_failed") != scenario.failed {
				t.Fatal(got.Units)
			}
			after := retryBatchBytes(t, dir)
			for path, want := range before {
				if path == "result.json" || strings.HasPrefix(path, "validation/lesson-1.") || strings.HasPrefix(path, "validation/lesson-2.") {
					continue
				}
				if !bytes.Equal(after[path], want) {
					t.Fatalf("non-target or immutable file changed: %s", path)
				}
			}
			for _, id := range []string{"lesson-1", "lesson-2"} {
				if !bytes.Equal(after["retries/"+id+"/attempt-001-validation.json"], before["validation/"+id+".json"]) {
					t.Fatalf("original validation missing in history: %s", id)
				}
			}
			serialRoot, serialC, serialBatch, serialDir := retryBatchFixture(t, scenario.failed)
			for _, id := range []string{"lesson/1", "lesson/2"} {
				if _, err := ProcessRetranslationRetry(serialRoot, serialC, RetranslationRetryOptions{"zh-CN", serialBatch, id}); err != nil {
					t.Fatal(err)
				}
			}
			if !reflect.DeepEqual(after, retryBatchBytes(t, serialDir)) {
				t.Fatal("batch evidence differs from serial retry")
			}
			if scenario.failed {
				catalog.ReadonlyInputContext = nil
				if _, err := ProcessRetranslationRetryBatch(root, catalog, "zh-CN", batch, []string{"lesson/1", "lesson/3"}, 2); err == nil || !strings.Contains(err.Error(), "not the next unconsumed attempt") {
					t.Fatal("consumed failed attempt accepted", err)
				}
				if !reflect.DeepEqual(after, retryBatchBytes(t, dir)) {
					t.Fatal("consumed attempt changed evidence")
				}
			}
		})
	}
}

func TestRetranslationRetryBatchStopsBeforePublication(t *testing.T) {
	for _, name := range []string{"duplicate", "foreign", "wrong-package", "passed", "wrong-attempt", "unexpected-attempt", "middle-missing-raw", "guard-error", "target-drift", "shared-input-drift", "result-drift"} {
		t.Run(name, func(t *testing.T) {
			root, c, batch, dir := retryBatchFixture(t, false)
			ids := []string{"lesson/1", "lesson/2", "lesson/3"}
			attempt := 2
			switch name {
			case "duplicate":
				ids[1] = ids[0]
			case "foreign":
				ids[1] = "foreign/1"
			case "wrong-package":
				c.Pages = c.Pages[1:]
			case "passed":
				ids[1] = "lesson/4"
			case "wrong-attempt":
				attempt = 3
			case "unexpected-attempt":
				writeRetryRaw(t, root, batch, ids[1], 3, "unexpected later attempt\n")
			case "middle-missing-raw":
				if err := os.Remove(filepath.Join(dir, "retries/lesson-2/attempt-002.article")); err != nil {
					t.Fatal(err)
				}
			}
			before := retryBatchBytes(t, dir)
			c.ReadonlyInputContext = func(_ string, c *Catalog, work func(*Catalog) error) error {
				if err := work(c); err != nil {
					return err
				}
				switch name {
				case "guard-error":
					return fs.ErrPermission
				case "target-drift", "shared-input-drift", "result-drift":
					path := "validation/lesson-2.json"
					if name == "shared-input-drift" {
						path = "inputs/lesson-1.article"
					}
					if name == "result-drift" {
						path = "result.json"
					}
					b := append(bytes.Clone(before[path]), ' ')
					before[path] = b
					return os.WriteFile(filepath.Join(dir, path), b, 0644)
				}
				return nil
			}
			if _, err := ProcessRetranslationRetryBatch(root, c, "zh-CN", batch, ids, attempt); err == nil {
				t.Fatal("unsafe batch attempt accepted")
			}
			if !reflect.DeepEqual(before, retryBatchBytes(t, dir)) {
				t.Fatal("failed batch published some Units")
			}
		})
	}
}
