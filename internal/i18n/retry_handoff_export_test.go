package i18n

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetryHandoffExportForUnitsMatchesCanonicalMembers(t *testing.T) {
	root, c, batch, singles, members := siblingRetryFixture(t)
	materializeSnapshotSources(t, root, c)
	want, _, err := ExportRetryHandoff(root, c, singles)
	if err != nil {
		t.Fatal(err)
	}
	targets := []RetryHandoffTarget{{members[2].ExpectedOutputs[0].UnitID, "ordinary"}, {members[0].ExpectedOutputs[0].UnitID, "ordinary"}, {members[1].ExpectedOutputs[0].UnitID, "ordinary"}}
	data, h, err := ExportRetryHandoffForUnits(root, c, "zh-CN", batch, 2, targets)
	if err != nil || !bytes.Equal(data, want) || len(h.Members) != len(targets) {
		t.Fatal("combined handoff changed canonical identities", err, h.Members)
	}
	_, actual, err := ReadRetryHandoff(data)
	if err != nil {
		t.Fatal(err)
	}
	for i, b := range actual {
		if !bytes.Equal(b, singles[i]) {
			t.Fatal("member changed", i)
		}
	}
	one, _, err := ExportRetryHandoffForUnits(root, c, "zh-CN", batch, 2, targets[:1])
	if err != nil {
		t.Fatal(err)
	}
	_, actual, err = ReadRetryHandoff(one)
	if err != nil || len(actual) != 1 || !bytes.Equal(actual[0], singles[2]) {
		t.Fatal("one-target handoff differs from single export", err)
	}

	dir := filepath.Join(root, "data", "retranslation-runs", "zh-CN", batch)
	before := map[string][]byte{}
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		before[path] = b
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"duplicate", "foreign", "wrong-attempt", "wrong-mode", "ws1-admission", "fresh-admission", "occupied", "unexpected-history", "stale-source", "stale-glossary", "exit-guard", "late-input-change"} {
		t.Run(name, func(t *testing.T) {
			bad := append([]RetryHandoffTarget(nil), targets...)
			local := *c
			attempt := 2
			var path string
			switch name {
			case "duplicate":
				bad[1].UnitID = bad[0].UnitID
			case "foreign":
				bad[1].UnitID = "foreign-unit"
			case "wrong-attempt":
				attempt = 3
			case "wrong-mode":
				bad[1].Mode = "automatic"
			case "ws1-admission":
				bad[1].Mode = "ws1"
			case "fresh-admission":
				bad[1].Mode = "fresh-surface"
			case "occupied", "unexpected-history":
				p := members[0].ExpectedOutputs[0].InstallPath
				if name == "unexpected-history" {
					p = strings.Replace(p, "attempt-002", "attempt-003", 1)
				}
				writeSnapshotSource(t, root, filepath.ToSlash(filepath.Join("data/retranslation-runs/zh-CN", batch, p)), []byte("occupied\n"))
				defer os.Remove(filepath.Join(dir, p))
			case "stale-source":
				path = "_content/tour/lesson.article"
			case "stale-glossary":
				path = "locales/zh-CN/glossary.yaml"
			case "exit-guard":
				local.ReadonlyInputContext = func(_ string, c *Catalog, work func(*Catalog) error) error {
					if err := work(c); err != nil {
						t.Fatal("unexpected preparation failure", err)
					}
					return os.ErrPermission
				}
			case "late-input-change":
				input := filepath.Join(dir, "result.json")
				original := before[input]
				defer writeSnapshotSource(t, dir, "result.json", original)
				local.ReadonlyInputContext = func(_ string, c *Catalog, work func(*Catalog) error) error {
					if err := work(c); err != nil {
						t.Fatal("unexpected preparation failure", err)
					}
					return os.WriteFile(input, append(bytes.Clone(original), ' '), 0644)
				}
			}
			if path != "" {
				b, err := os.ReadFile(filepath.Join(root, path))
				if err != nil {
					t.Fatal(err)
				}
				defer writeSnapshotSource(t, root, path, b)
				writeSnapshotSource(t, root, path, append(bytes.Clone(b), []byte("\nChanged input.\n")...))
			}
			if data, _, err := ExportRetryHandoffForUnits(root, &local, "zh-CN", batch, attempt, bad); err == nil || data != nil {
				t.Fatal("unsafe or partial handoff returned", name, err)
			}
		})
	}
	for path, want := range before {
		b, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(b, want) {
			t.Fatal("formal batch input changed", path, err)
		}
	}
}
