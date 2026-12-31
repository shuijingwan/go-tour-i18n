package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestStageReportContract(t *testing.T) {
	f := makeNativeGenerationFixture(t, true)
	root, c, work := f.f.root, f.f.catalog, t.TempDir()
	zip, report := filepath.Join(work, "new.zip"), filepath.Join(work, "stage.json")
	args := []string{"--locale", "zh-CN", "--batch-id", f.batch.BatchID, "--unit-kind", "page", "--mode", "existing", "--output", zip, "--report", report}
	alias := filepath.Join(work, "link")
	if err := os.Symlink(work, alias); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	call := func(a []string, out io.Writer) error {
		return lifecycleStageCommand(root, c, "generation-prepare", "tour-v1", a, out)
	}
	for _, a := range [][]string{
		append(slices.Clone(args), "--report", report),
		replaceStageFlag(t, args, "--report", ""),
		replaceStageFlag(t, args, "--report", "relative.json"),
		replaceStageFlag(t, args, "--report", filepath.Join(alias, "report.json")),
		replaceStageFlag(t, args, "--report", filepath.Join(root, "inside.json")),
		replaceStageFlag(t, args, "--output", report),
	} {
		stdout.Reset()
		var r lifecycleStageResult
		if err := call(a, &stdout); err == nil || contentidentity.StrictJSON(stdout.Bytes(), &r) != nil || r.Mutation != "none" || len(r.Completed) > 0 {
			t.Fatal("invalid path", a, err)
		}
	}
	stdout.Reset()
	if err := call(args, &stdout); err != nil {
		t.Fatal(err)
	}
	var summary map[string]any
	var r lifecycleStageResult
	b := courseContextRead(t, work, "stage.json")
	info, err := os.Lstat(report)
	if err != nil || info.Mode().Perm() != 0600 || contentidentity.StrictJSON(b, &r) != nil || r.Result != "PASS" || r.Stop != "language_generation" || len(r.Artifacts) != 1 || r.Artifacts[0].Path != zip || r.Artifacts[0].SHA256 != hashCommandBytes(courseContextRead(t, work, "new.zip")) {
		t.Fatal("full report", err)
	}
	if json.Unmarshal(stdout.Bytes(), &summary) != nil || summary["report"] != report || summary["batch_id"] != f.batch.BatchID || summary["input_identity_sha256"] != f.manifest.InputIdentitySHA256 || summary["unit_ids"] == nil || r.Facts["unit_ids"] != nil || contentidentity.StrictJSON(stdout.Bytes(), &r) == nil {
		t.Fatal("ambiguous handoff", stdout.String())
	}
	if err := call(replaceStageFlag(t, args, "--output", filepath.Join(work, "another.zip")), io.Discard); err == nil || !bytes.Equal(b, courseContextRead(t, work, "stage.json")) {
		t.Fatal("report overwritten")
	}
	// A missing stdout never means the transport or the report was not saved.
	closed := &bytes.Buffer{}
	lost := replaceStageFlag(t, args, "--output", filepath.Join(work, "lost.zip"))
	lost = replaceStageFlag(t, lost, "--report", filepath.Join(work, "lost.json"))
	if err := call(lost, failedStageWriter{closed}); err == nil || closed.Len() != 0 || len(courseContextRead(t, work, "lost.json")) == 0 {
		t.Fatal("lost stdout", err)
	}
	if os.Geteuid() != 0 {
		// Deny only the last publication. The ZIP must survive this error.
		locked := t.TempDir()
		if err := os.Chmod(locked, 0500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0700) })
		bad := replaceStageFlag(t, args, "--report", filepath.Join(locked, "bad.json"))
		bad = replaceStageFlag(t, bad, "--output", filepath.Join(work, "surviving.zip"))
		stdout.Reset()
		var partial lifecycleStageResult
		if err := call(bad, &stdout); err == nil || contentidentity.StrictJSON(stdout.Bytes(), &partial) != nil || partial.Result != "PARTIAL" || partial.Mutation != "none" || partial.FailedStep != "report" || len(partial.Artifacts) != 1 || len(courseContextRead(t, work, "surviving.zip")) == 0 {
			t.Fatal("report publication failure", err, stdout.String())
		}
	}
}

type failedStageWriter struct{ *bytes.Buffer }

func (failedStageWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestStageLandUnknownAndAssessmentFlags(t *testing.T) {
	f := makeNativeGenerationFixture(t, true)
	dir := t.TempDir()
	b, err := os.ReadFile(f.output)
	if err != nil {
		t.Fatal(err)
	}
	files, err := i18n.ReadTransportBundle(b, 8192, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(f.manifest.ExpectedOutputs[0].BundlePath)
	raw := bytes.ReplaceAll(files["formal/protected-candidates/"+name], []byte(" !!"), nil)
	courseContextWrite(t, dir, name, raw)
	sha := hashCommandBytes(b)
	args := []string{"--apply", "--bundle", f.output, "--bundle-sha256", sha, "--batch-id", f.batch.BatchID, "--unit-kind", "page", "--attempt", "1", "--input-dir", dir, "--provider", "chatgpt", "--model", i18n.FormalChatGPTGenerationModel}
	land := func(a []string) lifecycleStageResult {
		t.Helper()
		r, err := runStageFixture(t, f.f.root, f.f.catalog, "tour-v1", "generation-land", a...)
		if err == nil {
			t.Fatal("unexpected install")
		}
		return r
	}
	const opt = "--assess-compatibility-from"
	for _, a := range [][]string{append(slices.Clone(args), opt, sha, opt, sha), append(slices.Clone(args), opt, "bad"), replaceStageFlag(t, args, "--attempt", "2")} {
		if r := land(a); r.Mutation != "none" || len(r.Completed) != 0 {
			t.Fatal(r)
		}
	}
	// Force a collision inside the installer, beyond the read-only preflight.
	archive := "data/generation-archives/zh-CN/" + sha + ".zip"
	courseContextWrite(t, f.f.root, archive, []byte("ENGINEERING FIXTURE: conflicting archive"))
	r := land(append(args, opt, sha))
	if r.Stop != "preserve_and_diagnose_mutation" || r.Mutation != "unknown" || r.FailedStep != "generation_import" || len(r.Completed) != 0 || r.Facts["compatibility"] != nil {
		t.Fatal(r)
	}
}
