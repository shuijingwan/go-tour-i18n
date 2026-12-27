package i18n

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func aliasBatchFixture(t *testing.T, path string) string {
	t.Helper()
	moved := filepath.Join(t.TempDir(), "unchanged")
	if err := os.Rename(path, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, path); err != nil {
		t.Fatal(err)
	}
	return moved
}

func TestRetranslationBatchRefusesAliasedInputsAndOutputs(t *testing.T) {
	for _, member := range []string{"..", ".", "manifest.json", "inputs", "inputs/lesson-1.article", "raw-responses", "raw-responses/lesson-1.article", "dangling-result"} {
		t.Run(member, func(t *testing.T) {
			root, c, id := makeRetranslationProcessBatch(t, 1)
			dir := filepath.Join(root, retranslationBranchPath("zh-CN", id))
			if member == "dangling-result" {
				if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), filepath.Join(dir, "result.json")); err != nil {
					t.Fatal(err)
				}
			} else {
				aliasBatchFixture(t, filepath.Join(dir, member))
			}
			if _, err := ProcessRetranslationBatch(root, c, RetranslationProcessOptions{Locale: "zh-CN", BatchID: id}); err == nil {
				t.Error("aliased process input or destination admitted")
			}
			for _, name := range []string{"validation", "candidates", "result.json"} {
				info, err := os.Lstat(filepath.Join(dir, name))
				if member == "dangling-result" && name == "result.json" {
					if err != nil || info.Mode()&os.ModeSymlink == 0 {
						t.Fatal("occupied output replaced", err)
					}
				} else if !os.IsNotExist(err) {
					t.Error("aliased input led to publication", name, err)
				}
			}
		})
	}
}

func TestRetranslationExportCannotLeaveRepository(t *testing.T) {
	root := t.TempDir()
	writeRetranslationExportFixture(t, root, "zh-CN")
	base := filepath.Join(root, "data", "retranslation-runs")
	if err := os.MkdirAll(filepath.Dir(base), 0755); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := os.Symlink(dst, base); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportRetranslationBatch(root, retranslationTestCatalog(1), RetranslationExportOptions{Locale: "zh-CN", Limit: 1}); err == nil {
		t.Error("aliased export destination accepted")
	}
	if files, err := os.ReadDir(dst); err != nil || len(files) != 0 {
		t.Fatal("export left repository", files, err)
	}
}

func TestRetranslationRetryRejectsAliasedEvidence(t *testing.T) {
	for _, member := range []string{"retries", "retries/lesson-1/attempt-002.article", "candidates", "validation", "result.json"} {
		t.Run(member, func(t *testing.T) {
			root, c, id := processRetryFixture(t, 1, func(raw string) string { return appendBeforeRetranslationArtifactEOF(raw, " `bad`") })
			dir := filepath.Join(root, retranslationBranchPath("zh-CN", id))
			read := func(name string) []byte {
				b, e := os.ReadFile(filepath.Join(dir, name))
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			writeRetryRaw(t, root, id, "lesson/1", 2, string(read("inputs/lesson-1.article")))
			before := map[string][]byte{}
			for _, name := range []string{"result.json", "validation/lesson-1.json", "candidates/lesson-1.article", "retries/lesson-1/attempt-002.article"} {
				before[name] = read(name)
			}
			aliasBatchFixture(t, filepath.Join(dir, member))
			if _, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: "zh-CN", BatchID: id, UnitID: "lesson/1"}); err == nil {
				t.Error("aliased retry evidence admitted")
			}
			for name, b := range before {
				if !bytes.Equal(b, read(name)) {
					t.Error("retry changed previous evidence", name)
				}
			}
			if _, err := os.Lstat(filepath.Join(dir, "retries/lesson-1/attempt-001-validation.json")); !os.IsNotExist(err) {
				t.Error("partial retry history", err)
			}
		})
	}
}

func TestRetranslationUpdatePreflightsEveryDestination(t *testing.T) {
	dir := t.TempDir()
	one := filepath.Join(dir, "one.json")
	if err := os.WriteFile(one, []byte("prior"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{one, filepath.Join(t.TempDir(), "outside.json"), filepath.Join(dir, "occupied")} {
		if filepath.Base(dest) == "occupied" {
			if err := os.Mkdir(dest, 0755); err != nil {
				t.Fatal(err)
			}
		}
		if err := commitRetranslationFileUpdates(dir, []retranslationFileUpdate{{target: one, data: []byte("change")}, {target: dest, data: []byte("wrong")}}); err == nil {
			t.Error("bad destination committed", dest)
		}
		if b, err := os.ReadFile(one); err != nil || string(b) != "prior" {
			t.Fatal("earlier result overwritten", err, string(b))
		}
	}
}

func TestRetranslationUpdateFailureKeepsPriorEvidence(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "current")
	if err := os.WriteFile(existing, []byte("previous"), 0644); err != nil {
		t.Fatal(err)
	}
	created := filepath.Join(dir, "new")
	err := commitRetranslationFileUpdates(dir, []retranslationFileUpdate{
		{target: existing, data: []byte("changed")},
		{target: created, data: []byte("test"), requireMissing: true},
		{target: filepath.Join(created, "invalid"), data: []byte("test"), requireMissing: true},
	})
	if err == nil {
		t.Fatal("cannot install a child under a file")
	}
	if b, err := os.ReadFile(existing); err != nil || string(b) != "previous" {
		t.Fatal("previous bytes not restored", err, b)
	}
	if _, err := os.Lstat(created); !os.IsNotExist(err) {
		t.Fatal("partial new evidence remains", err)
	}
}

// A one-unit replacement republishes the whole result.json. It must never
// legitimize a damaged sibling or hide a gap in an attempt sequence.
func TestRetranslationSingleUpdateRejectsInvalidBatch(t *testing.T) {
	for _, op := range []string{"retry", "revalidate"} {
		for _, damage := range []string{"repeated-unit", "counts", "sibling-status", "wrong-validation", "attempt", "source", "path", "pending-update"} {
			t.Run(op+"/"+damage, func(t *testing.T) {
				root, c, id := processRetryFixture(t, 2, func(raw string) string {
					return appendBeforeRetranslationArtifactEOF(raw, " `bad`")
				})
				dir := filepath.Join(root, retranslationBranchPath("zh-CN", id))
				read := func(name string) []byte {
					b, err := os.ReadFile(filepath.Join(dir, name))
					if err != nil {
						t.Fatal(err)
					}
					return b
				}
				write := func(name string, obj any) {
					b, err := json.MarshalIndent(obj, "", "  ")
					if err != nil {
						t.Fatal(err)
					}
					if err = os.WriteFile(filepath.Join(dir, name), append(b, '\n'), 0644); err != nil {
						t.Fatal(err)
					}
				}
				if op == "retry" {
					writeRetryRaw(t, root, id, "lesson/1", 2, string(read("inputs/lesson-1.article")))
				}
				r, err := decodeRetranslationProcessResult(read("result.json"))
				if err != nil {
					t.Fatal(err)
				}
				var v RetranslationValidation
				const validation = "validation/lesson-1.json"
				if err := json.Unmarshal(read(validation), &v); err != nil {
					t.Fatal(err)
				}
				switch damage {
				case "pending-update":
					preserveUpdateBackup(t, dir)
				case "repeated-unit":
					r.Units[1].UnitID = "lesson/1"
				case "counts":
					r.RestorePassed++
				case "sibling-status":
					r.Units[1].Status, r.Units[1].Error = "validation_failed", "unauthorized"
					recountRetranslationResult(r)
				case "wrong-validation":
					r.Units[1].ValidationPath = validation
				case "attempt":
					v.Attempt++
				case "source":
					v.SourceSHA256 = sum([]byte("different"))
				case "path":
					r.Units[0].CandidatePath = r.Units[1].CandidatePath
					v.CandidatePath = r.Units[0].CandidatePath
				}
				write("result.json", r)
				write(validation, v)
				before := map[string][]byte{}
				for _, name := range []string{"result.json", validation, "validation/lesson-2.json", "candidates/lesson-1.article", "candidates/lesson-2.article"} {
					before[name] = read(name)
				}
				if op == "retry" {
					_, err = ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: "zh-CN", BatchID: id, UnitID: "lesson/1"})
				} else {
					_, err = RevalidateRetranslationCandidate(root, c, RetranslationRevalidateOptions{Locale: "zh-CN", BatchID: id, UnitID: "lesson/1"})
				}
				if err == nil {
					t.Error("published despite corrupt evidence")
				}
				if damage == "pending-update" && (err == nil || !strings.Contains(err.Error(), "pending or unknown mutation")) {
					t.Errorf("failed to report interrupted transaction: %v", err)
				}
				for name, b := range before {
					if !bytes.Equal(read(name), b) {
						t.Errorf("%s changed", name)
					}
				}
				for _, name := range []string{"retries/lesson-1/attempt-001-validation.json", "revalidation-history"} {
					if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
						t.Error("partial archive", name, err)
					}
				}
			})
		}
	}
}

// Old v1 summaries have no per-page error, but the validation does.
// A legitimate single retry preserves the exact validation bytes.
func TestRetranslationSingleRetryLegacyPageError(t *testing.T) {
	root, c, id := processRetryFixture(t, 1, func(raw string) string {
		return appendBeforeRetranslationArtifactEOF(raw, " `bad`")
	})
	dir := filepath.Join(root, retranslationBranchPath("zh-CN", id))
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var v RetranslationValidation
	if err := json.Unmarshal(read("validation/lesson-1.json"), &v); err != nil || v.Status != "validation_failed" || v.Error == "" {
		t.Fatal(v, err)
	}
	legacy, err := json.Marshal(legacyRetranslationValidation{SchemaVersion: 1, BatchID: id, Locale: v.Locale, PageID: v.UnitID, Status: v.Status, InputPath: v.InputPath, RawResponsePath: v.RawResponsePath, CandidatePath: v.CandidatePath, Error: v.Error})
	if err != nil {
		t.Fatal(err)
	}
	oldResult, err := json.Marshal(map[string]any{"schema_version": 1, "batch_id": id, "locale": v.Locale, "page_count": 1, "restore_passed": 1, "validation_failed": 1,
		"pages": []any{map[string]any{"page_id": v.UnitID, "status": v.Status, "candidate_path": v.CandidatePath, "validation_path": "validation/lesson-1.json"}}})
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"validation/lesson-1.json": legacy, "result.json": oldResult} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeRetryRaw(t, root, id, v.UnitID, 2, string(read(v.InputPath)))
	r, err := ProcessRetranslationRetry(root, c, RetranslationRetryOptions{Locale: v.Locale, BatchID: id, UnitID: v.UnitID})
	if err != nil || r.RetryAttempt != 2 || r.ValidationPassed != 1 || !bytes.Equal(legacy, read("retries/lesson-1/attempt-001-validation.json")) {
		t.Fatal("legacy retry", r, err)
	}
}

func preserveUpdateBackup(t *testing.T, dir string) {
	t.Helper()
	staging := filepath.Join(dir, ".update-staging-interrupted")
	if err := os.Mkdir(staging, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(staging, "old-001")
	if err := os.WriteFile(path, []byte("last original"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if b, err := os.ReadFile(path); err != nil || string(b) != "last original" {
			t.Error("unresolved backup was changed", err)
		}
	})
}

func TestRetryGenerationStopsOnUnresolvedUpdate(t *testing.T) {
	root, c, batch, bundles, manifests := siblingRetryFixture(t)
	dir := filepath.Join(root, retranslationBranchPath("zh-CN", batch))
	outputs := t.TempDir()
	writeGenerationFixtureOutputs(t, root, batch, outputs, manifests[0])
	preserveUpdateBackup(t, dir)
	if _, err := VerifyCurrentTranslationUnitGenerationBundle(root, c, bundles[0]); err == nil || !strings.Contains(err.Error(), "pending or unknown mutation") {
		t.Error("offered current retry despite unresolved update", err)
	}
	if _, err := ImportGenerationOutputDirectory(root, c, bundles[0], "codex", FormalGenerationModel, outputs); err == nil || !strings.Contains(err.Error(), "pending or unknown mutation") {
		t.Error("import missed unresolved update", err)
	}
	for _, name := range []string{"generation-imports", "retries"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Error("unexpected publication", name, err)
		}
	}
}
