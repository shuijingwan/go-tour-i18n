package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRetryHandoffImportMatchesIndividualAfterSiblingProcess(t *testing.T) {
	root, c, batch, bundles, manifests := siblingRetryFixture(t)
	materializeSnapshotSources(t, root, c)
	outputs := t.TempDir()
	writeGenerationFixtureOutputs(t, root, batch, outputs, manifests[0])
	if _, err := ImportGenerationOutputDirectory(root, c, bundles[0], "codex", FormalGenerationModel, outputs); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: "zh-CN", BatchID: batch, UnitID: retryUnitID(manifests[0])}); err != nil {
		t.Fatal(err)
	}
	serial := t.TempDir()
	if err := copyTestTree(root, serial); err != nil {
		t.Fatal(err)
	}
	handoff, _, err := packRetryHandoff(bundles[1:])
	if err != nil {
		t.Fatal(err)
	}
	staging := t.TempDir()
	owners := 0
	c.ReadonlyInputContext = func(_ string, c *Catalog, work func(*Catalog) error) error {
		owners++
		return work(c)
	}
	var want []GenerationImportResult
	for i, b := range bundles[1:] {
		dir := t.TempDir()
		writeGenerationFixtureOutputs(t, serial, batch, dir, manifests[i+1])
		writeGenerationFixtureOutputs(t, root, batch, staging, manifests[i+1])
		item, err := ImportGenerationOutputDirectory(serial, c, b, "codex", FormalGenerationModel, dir)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, *item)
	}
	if owners != len(want) {
		t.Fatal("serial preparation count", owners)
	}
	history := filepath.Join(root, "data/retranslation-runs/zh-CN", batch, filepath.Dir(manifests[0].ExpectedOutputs[0].InstallPath), "attempt-001-validation.json")
	prior, err := os.ReadFile(history)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(history, []byte("tampered\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got, err := ImportRetryHandoffOutputDirectory(root, c, handoff, "codex", FormalGenerationModel, staging); err == nil || len(got) != 0 {
		t.Fatal("unauthenticated sibling history admitted", got, err)
	}
	if err := os.WriteFile(history, prior, 0644); err != nil {
		t.Fatal(err)
	}
	owners = 0
	got, err := ImportRetryHandoffOutputDirectory(root, c, handoff, "codex", FormalGenerationModel, staging)
	if err != nil || owners != 1 || !reflect.DeepEqual(got, want) {
		t.Fatal("single shared owner and identical formal receipt identity expected", owners, got, err)
	}
	formalDir := filepath.Join(root, "data/retranslation-runs/zh-CN", batch)
	for i, item := range got {
		m := manifests[i+1]
		receipt := generationImportReceiptPath(formalDir, m)
		rel, err := filepath.Rel(root, receipt)
		if err != nil {
			t.Fatal(err)
		}
		paths := append([]string{rel, importedGenerationArchive(m.Locale, sum(bundles[i+1]))}, item.InstalledPaths...)
		for _, p := range paths {
			if !bytes.Equal(mustReadRetryImportFile(t, root, p), mustReadRetryImportFile(t, serial, p)) {
				t.Fatalf("different artifact %s", p)
			}
		}
	}
	if again, err := ImportRetryHandoffOutputDirectory(root, c, handoff, "codex", FormalGenerationModel, staging); err == nil || len(again) != 0 {
		t.Fatal("republished existing attempt", again, err)
	}
}

func TestRetryHandoffImportFailureBoundaries(t *testing.T) {
	root, c, batch, bundles, manifests := siblingRetryFixture(t)
	materializeSnapshotSources(t, root, c)
	handoff, _, err := packRetryHandoff(bundles)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, m := range manifests {
		writeGenerationFixtureOutputs(t, root, batch, dir, m)
	}
	const formal = "data/retranslation-runs/zh-CN/"
	for _, bad := range []string{"provider", "mixed-attempt", "extra-output", "missing-output", "stale-glossary", "stale-post-guard", "raw-conflict", "receipt-conflict"} {
		t.Run(bad, func(t *testing.T) {
			local := t.TempDir()
			if err := copyTestTree(root, local); err != nil {
				t.Fatal(err)
			}
			staging := t.TempDir()
			if err := copyTestTree(dir, staging); err != nil {
				t.Fatal(err)
			}
			copyCatalog := *c
			provider := "codex"
			request := handoff
			switch bad {
			case "provider":
				provider = "chatgpt"
			case "mixed-attempt":
				m, files, err := readGenerationBundle(bundles[1])
				if err != nil {
					t.Fatal(err)
				}
				m.Attempt++
				next, err := bindCanonicalRetryResult(m, files, files["formal/retry/result.json"])
				if err != nil {
					t.Fatal(err)
				}
				request, _, err = packRetryHandoff([][]byte{bundles[0], next})
				if err != nil {
					t.Fatal(err)
				}
			case "extra-output":
				writeSnapshotSource(t, staging, "extra.article", []byte("extra\n"))
			case "missing-output":
				if err := os.Remove(filepath.Join(staging, filepath.Base(manifests[2].ExpectedOutputs[0].BundlePath))); err != nil {
					t.Fatal(err)
				}
			case "stale-glossary":
				p := glossaryReviewGlossaryPath("zh-CN")
				old := mustReadRetryImportFile(t, local, p)
				writeSnapshotSource(t, local, p, append(old, []byte("\n# drift\n")...))
			case "stale-post-guard":
				copyCatalog.ReadonlyInputContext = func(r string, scoped *Catalog, work func(*Catalog) error) error {
					if err := work(scoped); err != nil {
						return err
					}
					return os.WriteFile(filepath.Join(r, "_content/tour/lesson.article"), []byte("changed source\n"), 0644)
				}
			case "raw-conflict":
				writeSnapshotSource(t, local, formal+batch+"/"+manifests[1].ExpectedOutputs[0].InstallPath, []byte("conflicting raw\n"))
			case "receipt-conflict":
				base := filepath.Join(local, formal, batch)
				p := generationImportReceiptPath(base, manifests[1])
				writeSnapshotSource(t, base, "generation-imports/"+filepath.Base(p), []byte("conflicting receipt\n"))
			}
			got, err := ImportRetryHandoffOutputDirectory(local, &copyCatalog, request, provider, FormalGenerationModel, staging)
			if len(got) != 0 || err == nil || !strings.Contains(err.Error(), "mutation=none") {
				t.Fatal("unsafe batch import", got, err)
			}
			for _, i := range []int{0, 2} {
				if _, err := os.Lstat(filepath.Join(local, formal+batch, manifests[i].ExpectedOutputs[0].InstallPath)); !os.IsNotExist(err) {
					t.Fatal("attempt was published", i, err)
				}
			}
		})
	}
	t.Run("publisher failure preserves predecessor and stops later members", func(t *testing.T) {
		// A conflicting immutable archive fails in the existing publisher.
		secondArchive := importedGenerationArchive("zh-CN", sum(bundles[1]))
		writeSnapshotSource(t, root, secondArchive, []byte("conflict\n"))
		got, err := ImportRetryHandoffOutputDirectory(root, c, handoff, "codex", FormalGenerationModel, dir)
		if len(got) != 1 || err == nil || !strings.Contains(err.Error(), "imported=1 failed_unit="+retryUnitID(manifests[1])+" unattempted=1 mutation=unknown") {
			t.Fatal("wrong partial result", got, err)
		}
		if !bytes.Equal(mustReadRetryImportFile(t, root, importedGenerationArchive("zh-CN", sum(bundles[0]))), bundles[0]) ||
			string(mustReadRetryImportFile(t, root, secondArchive)) != "conflict\n" {
			t.Fatal("publisher overwrote immutable archive")
		}
		for _, i := range []int{1, 2} {
			if _, err := os.Lstat(filepath.Join(root, formal+batch, manifests[i].ExpectedOutputs[0].InstallPath)); !os.IsNotExist(err) {
				t.Fatal("attempt was published after failure", i, err)
			}
		}
	})
}

func TestRetryHandoffImportContinuousThirdAttempt(t *testing.T) {
	root, c, batch, bundles, manifests := siblingRetryFixture(t)
	materializeSnapshotSources(t, root, c)
	m := manifests[0]
	name := filepath.Base(m.ExpectedOutputs[0].BundlePath)
	raw := mustReadRetryImportFile(t, root, "data/retranslation-runs/zh-CN/"+batch+"/raw-responses/"+name)
	staging := t.TempDir()
	writeSnapshotSource(t, staging, name, raw)
	if _, err := ImportGenerationOutputDirectory(root, c, bundles[0], "codex", FormalGenerationModel, staging); err != nil {
		t.Fatal(err)
	}
	id := retryUnitID(m)
	if _, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: "zh-CN", BatchID: batch, UnitID: id}); err != nil {
		t.Fatal(err)
	}
	handoff, _, err := ExportRetryHandoffForUnits(root, c, "zh-CN", batch, 3, []RetryHandoffTarget{{UnitID: id, Mode: "ordinary"}})
	if err != nil {
		t.Fatal(err)
	}
	writeGenerationFixtureOutputs(t, root, batch, staging, m)
	got, err := ImportRetryHandoffOutputDirectory(root, c, handoff, "codex", FormalGenerationModel, staging)
	if err != nil || len(got) != 1 || got[0].Attempt != 3 {
		t.Fatal("next continuous attempt rejected", got, err)
	}
}

func mustReadRetryImportFile(t *testing.T, root, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
