package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitCheckpointExactBatchPaths(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) []byte {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(b))
		}
		return b
	}
	git("init", "-q")
	before := filepath.Join(t.TempDir(), "start")
	capture := func(p string) {
		b, err := checkpointStatus(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	capture(before)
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
	other := filepath.Join(t.TempDir(), "dirty")
	capture(other)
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
	if err := exec.Command("git", "-C", root, "init", "-q").Run(); err != nil {
		t.Fatal(err)
	}
	before := filepath.Join(t.TempDir(), "clean")
	initial, err := checkpointStatus(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(before, initial, 0600); err != nil {
		t.Fatal(err)
	}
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
			if err := exec.Command("git", "-C", root, "init", "-q").Run(); err != nil {
				t.Fatal(err)
			}
			before := filepath.Join(t.TempDir(), "clean")
			status, err := checkpointStatus(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(before, status, 0600); err != nil {
				t.Fatal(err)
			}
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
