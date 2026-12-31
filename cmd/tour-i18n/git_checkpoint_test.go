package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func checkpointGit(t *testing.T, root string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err, string(b))
	}
	return b
}

func checkpointStart(t *testing.T, root string) string {
	t.Helper()
	status, err := checkpointStatus(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	courseContextWrite(t, dir, "before.z", status)
	return filepath.Join(dir, "before.z")
}

// Start a new checkpoint in a clean repository, then introduce the original
// bytes of the completed engineering batch. No regeneration or re-import.
func checkMixedTourCheckpoint(t *testing.T, source, locale, batch, reopen, compatibility string, land []byte) {
	t.Helper()
	root := t.TempDir()
	checkpointGit(t, root, "init", "-q")
	courseContextWrite(t, root, "AGENTS.md", courseContextRead(t, source, "AGENTS.md"))
	checkpointGit(t, root, "add", "--", "AGENTS.md")
	checkpointGit(t, root, "commit", "-qm", "fixture baseline")
	before := checkpointStart(t, root)
	head := strings.TrimSpace(string(checkpointGit(t, root, "rev-parse", "HEAD")))
	base := "data/retranslation-runs/" + locale + "/" + batch + "/"
	receipt := "data/quality-check-reopens/" + locale + "/" + reopen + ".json"
	imp := base + "generation-imports/initial-manifest.json"
	var initial i18n.GenerationResultBundleManifest
	if err := json.Unmarshal(courseContextRead(t, source, imp), &initial); err != nil {
		t.Fatal(err)
	}
	paths := []string{receipt, compatibility, "data/generation-archives/" + locale + "/" + initial.GenerationBundleSHA256 + ".zip", imp, base + "manifest.json", base + "result.json"}
	for _, name := range []string{"welcome-3", "concurrency-11"} {
		for _, dir := range []string{"inputs", "raw-responses", "candidates"} {
			paths = append(paths, base+dir+"/"+name+".article")
		}
		paths = append(paths, base+"validation/"+name+".json")
	}
	slices.Sort(paths)
	for _, p := range paths {
		courseContextWrite(t, root, p, courseContextRead(t, source, p))
	}
	work := t.TempDir()
	courseContextWrite(t, work, "land.json", land)
	args := []string{"git-checkpoint", "--before", before, "--locale", locale, "--scope", "tour", "--batch-id", batch, "--expect", compatibility}
	t.Chdir(root)
	call := func(args ...string) []byte {
		t.Helper()
		raw, err := authorizationDiagnosisOutput(t, func() error { return run(args) })
		if err != nil {
			t.Fatalf("checkpoint: %v %.800s", err, raw)
		}
		return raw
	}
	index := courseContextRead(t, root, ".git/index")
	status, err := checkpointStatus(root)
	if err != nil {
		t.Fatal(err)
	}
	raw := call(args...)
	args = append(args, "--result", filepath.Join(work, "land.json"))
	if !bytes.Equal(call(args...), raw) {
		t.Fatal("matching stage artifacts changed checkpoint")
	}
	var review gitCheckpoint
	if err := json.Unmarshal(raw, &review); err != nil || review.Head != head || len(review.Candidates) != 14 ||
		!slices.Equal(paths, review.Untracked) || len(review.Unbound)+len(review.Conflicts) != 0 || len(review.ReviewSHA) != 64 {
		t.Fatal("unexpected checkpoint", err, string(raw))
	}
	for i, p := range paths {
		b := courseContextRead(t, source, p)
		if review.Candidates[i] != (stageArtifact{p, hashCommandBytes(b), len(b)}) {
			t.Fatal("unexpected artifact", p)
		}
	}
	list := call(append(args, "--review-sha256", review.ReviewSHA)...)
	if string(list) != strings.Join(paths, "\x00")+"\x00" {
		t.Fatal("review did not reproduce exact sorted NUL paths")
	}
	after, err := checkpointStatus(root)
	if err != nil || !bytes.Equal(after, status) || !bytes.Equal(index, courseContextRead(t, root, ".git/index")) {
		t.Fatal("checkpoint changed Git state", err)
	}
	for _, p := range paths {
		if !bytes.Equal(courseContextRead(t, source, p), courseContextRead(t, root, p)) {
			t.Fatal("checkpoint changed evidence", p)
		}
	}
	t.Logf("14 exact paths, unbound=0 conflicts=0, review_sha256=%s, sorted NUL list and original bytes verified", review.ReviewSHA)
}

func TestGitCheckpointReopenSources(t *testing.T) {
	const epoch = "400158d0de5a7b5bb40115cad0fff068f2ac57fb"
	for _, tc := range []struct {
		suffix, scope string
		count         int
	}{
		{"063", "tour", 9},      // current validation
		{"080", "packages", 13}, // representation with retry
		{"090", "packages", 9},  // QC representation
		{"096", "tour", 9},      // fresh Surface
	} {
		t.Run(tc.suffix, func(t *testing.T) {
			root := t.TempDir()
			checkpointGit(t, root, "init", "-q")
			batch := "chatgpt-zh-CN-" + tc.suffix
			args := []string{"--before", checkpointStart(t, root), "--scope", tc.scope, "--locale", "zh-CN", "--batch-id", batch}
			base := "data/retranslation-runs/zh-CN/" + batch
			upgradeEpoch(t, root, epoch, base)
			var m i18n.RetranslationBatchManifest
			if err := json.Unmarshal(courseContextRead(t, root, base+"/manifest.json"), &m); err != nil {
				t.Fatal(err)
			}
			reopen := "data/quality-check-reopens/zh-CN/" + m.Units[0].RevisionAuthorizationID + ".json"
			paths := []string{reopen}
			imports, err := os.ReadDir(filepath.Join(root, base, "generation-imports"))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range imports {
				var r i18n.GenerationResultBundleManifest
				if err := json.Unmarshal(courseContextRead(t, root, base+"/generation-imports/"+f.Name()), &r); err != nil {
					t.Fatal(err)
				}
				paths = append(paths, "data/generation-archives/zh-CN/"+r.GenerationBundleSHA256+".zip")
			}
			upgradeEpoch(t, root, epoch, paths...)
			var buf bytes.Buffer
			var review gitCheckpoint
			if err := gitCheckpointCommand(root, args, &buf); err != nil || json.Unmarshal(buf.Bytes(), &review) != nil ||
				len(review.Candidates) != tc.count || len(review.Unbound) != 0 || !slices.Contains(review.Untracked, reopen) || review.ReviewSHA == "" {
				t.Fatal(err, buf.String())
			}
			if tc.suffix != "063" {
				return
			}
			testCheckpointReopenConflicts(t, root, base, reopen, args, review.ReviewSHA)

			// Reuse immutable evidence already committed at a genuine clean start.
			reuse := t.TempDir()
			checkpointGit(t, reuse, "init", "-q")
			upgradeEpoch(t, reuse, epoch, paths...)
			checkpointGit(t, reuse, append([]string{"add", "--"}, paths...)...)
			checkpointGit(t, reuse, "commit", "-qm", "fixture evidence")
			args = replaceStageFlag(t, args, "--before", checkpointStart(t, reuse))
			upgradeEpoch(t, reuse, epoch, base)
			buf.Reset()
			if err := gitCheckpointCommand(reuse, args, &buf); err != nil || json.Unmarshal(buf.Bytes(), &review) != nil ||
				len(review.Candidates) != 7 || slices.Contains(review.Untracked, reopen) || len(review.Unbound) != 0 {
				t.Fatal(err, buf.String())
			}
			courseContextWrite(t, reuse, reopen, []byte("changed historical evidence"))
			if err := gitCheckpointCommand(reuse, args, &buf); err == nil {
				t.Fatal("accepted modified tracked receipt")
			}
		})
	}
}

func testCheckpointReopenConflicts(t *testing.T, root, base, reopen string, args []string, digest string) {
	t.Helper()
	deny := func(t *testing.T, a ...string) {
		t.Helper()
		var out bytes.Buffer
		if err := gitCheckpointCommand(root, a, &out); err == nil || bytes.Contains(out.Bytes(), []byte("review_sha256")) {
			t.Fatal("accepted invalid checkpoint", a, out.String())
		}
		out.Reset()
		if err := gitCheckpointCommand(root, append(slices.Clone(a), "--review-sha256", digest), &out); err == nil || out.Len() != 0 {
			t.Fatal("leaked paths on rejected recheck", a)
		}
	}
	for _, b := range [][]byte{nil, []byte("# branch.head main\x00")} {
		d := t.TempDir()
		courseContextWrite(t, d, "invalid", b)
		deny(t, replaceStageFlag(t, args, "--before", filepath.Join(d, "invalid"))...)
	}
	deny(t, replaceStageFlag(t, args, "--before", checkpointStart(t, root))...)
	deny(t, replaceStageFlag(t, args, "--scope", "packages")...)
	deny(t, replaceStageFlag(t, args, "--locale", "en-GB")...)
	deny(t, append(slices.Clone(args), "--batch-id", args[len(args)-1])...)
	// A real import from a different Tour batch cannot select its authority.
	t.Run("foreign-import", func(t *testing.T) {
		importPath := base + "/generation-imports/initial-manifest.json"
		saved := courseContextRead(t, root, importPath)
		const foreign = "data/retranslation-runs/zh-CN/chatgpt-zh-CN-096/generation-imports/initial-manifest.json"
		courseContextWrite(t, root, importPath, courseContextRead(t, "../..", foreign))
		deny(t, args...)
		courseContextWrite(t, root, importPath, saved)
	})
	// Even an explicit request or stage output must not admit another receipt.
	raw := courseContextRead(t, root, reopen)
	extra := "data/quality-check-reopens/zh-CN/other.json"
	courseContextWrite(t, root, extra, raw)
	deny(t, args...)
	deny(t, append(slices.Clone(args), "--expect", extra)...)
	stage := lifecycleStageResult{Locale: "zh-CN", Package: "tour-v1", Result: "PASS", Mutation: "known",
		Artifacts: []stageArtifact{{extra, hashCommandBytes(raw), len(raw)}}}
	dir := t.TempDir()
	courseContextWrite(t, dir, "stage.json", courseContextJSON(t, stage))
	deny(t, append(slices.Clone(args), "--result", filepath.Join(dir, "stage.json"))...)
	if err := os.Remove(filepath.Join(root, extra)); err != nil {
		t.Fatal(err)
	}
	manifest := base + "/manifest.json"
	original := courseContextRead(t, root, manifest)
	for name, edit := range map[string]func(*i18n.RetranslationBatchUnit){
		"escape":   func(u *i18n.RetranslationBatchUnit) { u.PreviousReviewPath = "../outside.json" },
		"absolute": func(u *i18n.RetranslationBatchUnit) { u.PreviousReviewPath = filepath.Join(root, reopen) },
		"locale": func(u *i18n.RetranslationBatchUnit) {
			u.PreviousReviewPath = strings.Replace(reopen, "zh-CN", "en-GB", 1)
		},
		"authorization": func(u *i18n.RetranslationBatchUnit) { u.RevisionAuthorizationID = "other" },
		"source":        func(u *i18n.RetranslationBatchUnit) { u.RevisionFeedbackSource = "quality_check" },
		"predecessor":   func(u *i18n.RetranslationBatchUnit) { u.PreviousSnapshotID = "other" },
		"scope":         func(u *i18n.RetranslationBatchUnit) { u.SourcePath = "_content/doc/other.md" },
		"digest":        func(u *i18n.RetranslationBatchUnit) { u.PreviousReviewSHA256 = strings.Repeat("0", 64) },
	} {
		t.Run(name, func(t *testing.T) {
			var m i18n.RetranslationBatchManifest
			if err := json.Unmarshal(original, &m); err != nil {
				t.Fatal(err)
			}
			edit(&m.Units[0])
			b, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			courseContextWrite(t, root, manifest, append(b, '\n'))
			deny(t, args...)
			courseContextWrite(t, root, manifest, original)
		})
	}
	full := filepath.Join(root, reopen)
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	deny(t, args...)
	outside := t.TempDir()
	courseContextWrite(t, outside, "copy", raw)
	if err := os.Symlink(filepath.Join(outside, "copy"), full); err != nil {
		t.Fatal(err)
	}
	deny(t, args...)
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	courseContextWrite(t, root, reopen, append(bytes.Clone(raw), ' '))
	deny(t, args...)
	courseContextWrite(t, root, reopen, raw)
	candidate := base + "/candidates/concurrency-11.article"
	saved := courseContextRead(t, root, candidate)
	courseContextWrite(t, root, candidate, []byte("changed candidate"))
	deny(t, args...)
	courseContextWrite(t, root, candidate, saved)
	checkpointGit(t, root, "add", "--", reopen)
	index := courseContextRead(t, root, ".git/index")
	deny(t, args...)
	if !bytes.Equal(index, courseContextRead(t, root, ".git/index")) {
		t.Fatal("changed staged receipt")
	}
}

func TestGitCheckpointExactBatchPaths(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) []byte {
		t.Helper()
		return checkpointGit(t, root, args...)
	}
	git("init", "-q")
	before := checkpointStart(t, root)
	const epoch = "9e91c5394db7cbf599f06a6e85685427fa4a6187"
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", epoch)
	cmd.Dir = "../.."
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	files := strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
	if len(files) != 268 {
		t.Fatal(len(files))
	}
	upgradeEpoch(t, root, epoch, files...)
	args := []string{"--locale", "en-GB", "--before", before, "--scope", "packages", "--expect", files[len(files)-1]}
	for _, id := range []string{"005", "006", "007", "008"} {
		args = append(args, "--batch-id", "codex-en-GB-"+id)
	}
	call := func(success bool, a ...string) []byte {
		t.Helper()
		var output bytes.Buffer
		if e := gitCheckpointCommand(root, a, &output); (e == nil) != success {
			t.Fatalf("checkpoint: %v %.600s", e, output.String())
		}
		return output.Bytes()
	}
	var r gitCheckpoint
	if err := json.Unmarshal(call(true, args...), &r); err != nil || len(r.Candidates) != len(files) || len(r.Untracked) != len(files) || r.ReviewSHA == "" || len(r.Unbound) == 0 {
		t.Fatal(err, len(r.Candidates), r.Conflicts)
	}
	verified := append(append([]string{}, args...), "--review-sha256", r.ReviewSHA)
	if !bytes.Equal(call(true, verified...), b) {
		t.Fatal("did not reproduce exact 268 paths")
	}
	if len(git("ls-files", "--stage")) != 0 {
		t.Fatal("unexpected index writes")
	}
	t.Log("reviewed exact paths", len(files))
	call(false, append(args, "--scope", "packages")...)
	call(false, append(args, "--apply")...)
	call(false, append(args, "--review-sha256=")...)
	call(false, append(args, "--expect", "locales/en-GB/locale.json")...)
	call(false, append(args, "--expect", "data/quality-check-review-evidence/en-GB/missing.md")...)
	archive := filepath.Join(root, files[0])
	if err := os.Rename(archive, archive+".extra"); err != nil {
		t.Fatal(err)
	}
	missing := string(call(false, args...))
	if !strings.Contains(missing, "missing: "+files[0]) || !strings.Contains(missing, files[0]+".extra") {
		t.Fatal("missing/extra not distinguished")
	}
	if err := os.Rename(archive+".extra", archive); err != nil {
		t.Fatal(err)
	}
	// Even an in-scope pre-existing untracked artifact cannot be claimed.
	other := checkpointStart(t, root)
	if !bytes.Contains(call(false, replaceStageFlag(t, args, "--before", other)...), []byte("pre-existing:")) {
		t.Fatal("lost prior conflict")
	}
	courseContextWrite(t, root, files[len(files)-1], []byte("changed since review"))
	if len(call(false, verified...)) != 0 {
		t.Fatal("leaked stale staging list")
	}
	courseContextWrite(t, root, "locales/en-GB/unrelated.txt", []byte("unrelated"))
	courseContextWrite(t, root, "locales/fr-FR/locale.json", []byte("another session"))
	git("update-index", "--add", "--", "locales/fr-FR/locale.json")
	index := git("ls-files", "--stage")
	got := string(call(false, args...))
	if !strings.Contains(got, "unrelated.txt") || !strings.Contains(got, "locales/fr-FR/locale.json") || !bytes.Equal(index, git("ls-files", "--stage")) {
		t.Fatal("dirty/staged conflict lost")
	}
}

func TestGitCheckpointTourAndStageArtifacts(t *testing.T) {
	root := t.TempDir()
	checkpointGit(t, root, "init", "-q")
	before := checkpointStart(t, root)
	const epoch = "87c674fb805543349986c7d62933c64dd4cf954b"
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", epoch)
	cmd.Dir = "../.."
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	files := strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
	upgradeEpoch(t, root, epoch, files...)
	result := filepath.Join(t.TempDir(), "stage.json")
	a := stageArtifact{Path: "locales/en-GB/course-metadata.json"}
	data := courseContextRead(t, root, a.Path)
	a.Bytes, a.SHA256 = len(data), courseContextSHA(data)
	write := func(pkg string) {
		stage := lifecycleStageResult{Locale: "en-GB", Stage: "seo-land", Package: pkg, Result: "PASS", Mutation: "known", Artifacts: []stageArtifact{a}}
		courseContextWrite(t, filepath.Dir(result), filepath.Base(result), courseContextJSON(t, stage))
	}
	write("tour-v1")
	args := []string{"--locale", "en-GB", "--before", before, "--scope", "tour", "--batch-id", "codex-en-GB-004", "--result", result}
	t.Chdir(root)
	raw, err := authorizationDiagnosisOutput(t, func() error { return run(append([]string{"git-checkpoint"}, args...)) })
	var r gitCheckpoint
	if json.Unmarshal(raw, &r) != nil || err != nil || len(r.Candidates) != len(files) {
		t.Fatal(err, r.Conflicts, len(r.Candidates), len(files))
	}
	var out bytes.Buffer
	write("learn-docs-v1")
	if err := gitCheckpointCommand(root, args, &out); err == nil || out.Len() != 0 {
		t.Fatal("wrong package stage accepted", err)
	}
	a.SHA256 = strings.Repeat("0", 64)
	write("tour-v1")
	if err := gitCheckpointCommand(root, args, &out); err == nil || !strings.Contains(out.String(), "SHA mismatch") {
		t.Fatal(err)
	}
	t.Log("Tour paths", len(files))
}

func TestGitCheckpointExampleAndRetry(t *testing.T) {
	const epoch = "400158d0de5a7b5bb40115cad0fff068f2ac57fb"
	for _, tc := range []struct {
		batch, scope, other string
		count               int
		archives            []string
	}{
		{"codex-zh-CN-107", "tour", "packages", 8, []string{"6e1a19e379f380cd88f2f5a07af5b5ccad8201b64c3a37b161983bc6b5d7f107"}},
		{"codex-zh-CN-101", "packages", "tour", 16, []string{"06f4496f4af3bb0a76d4a0ac7be6d52a29b397a9362d6b6ec86d704501d75a1c", "104e2c762a8da80e6d1c1af0d62f4f37117dfde772fc5ddbaedeaf10d1f091ec"}},
	} {
		t.Run(tc.batch, func(t *testing.T) {
			root := t.TempDir()
			checkpointGit(t, root, "init", "-q")
			before := checkpointStart(t, root)
			paths := []string{"data/retranslation-runs/zh-CN/" + tc.batch}
			for _, sha := range tc.archives {
				paths = append(paths, "data/generation-archives/zh-CN/"+sha+".zip")
			}
			upgradeEpoch(t, root, epoch, paths...)
			args := []string{"--locale", "zh-CN", "--before", before, "--batch-id", tc.batch, "--scope", tc.scope}
			var out bytes.Buffer
			if err := gitCheckpointCommand(root, args, &out); err != nil {
				t.Fatal(err, out.String())
			}
			var r gitCheckpoint
			if err := json.Unmarshal(out.Bytes(), &r); err != nil || len(r.Candidates) != tc.count || len(r.Unbound) != 0 || r.ReviewSHA == "" {
				t.Fatal(err, r)
			}
			out.Reset()
			if err := gitCheckpointCommand(root, replaceStageFlag(t, args, "--scope", tc.other), &out); err == nil || out.Len() != 0 {
				t.Fatal("cross-scope batch accepted", err)
			}
			t.Log("exact bound paths", len(r.Candidates))
		})
	}
}
