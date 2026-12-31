package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Use the three committed deltas as immutable input to private Git fixtures.
// Stage JSON below is synthetic engineering output, never language evidence.
func TestCheckpointStageDeltas(t *testing.T) {
	if os.Getenv("GO_TOUR_UPGRADE_SCALE") != "1" {
		t.Skip("opt in to historical Git deltas with GO_TOUR_UPGRADE_SCALE=1")
	}
	for _, tc := range []struct {
		rev     string
		count   int
		batches []string
	}{
		{"fe3d96d6bcb5884658a07ad5aaccb9b7879d3ed5", 4, nil},
		{"f3c59cfafed1e598871233aa3529222140bb6760", 14, []string{"codex-ja-JP-019"}},
		{"815094f1614077ca28847a45377249eb719ea401", 61, []string{"codex-ja-JP-020", "codex-ja-JP-021"}},
	} {
		t.Run(tc.rev[:8], func(t *testing.T) {
			root, work := t.TempDir(), t.TempDir()
			git := func(args ...string) []byte { return checkpointGit(t, root, args...) }
			call := func(success bool, args ...string) []byte {
				t.Helper()
				var out bytes.Buffer
				err := gitCheckpointCommand(root, args, &out)
				if (err == nil) != success {
					t.Fatalf("checkpoint %v: %v %.500s", args, err, out.Bytes())
				}
				return out.Bytes()
			}
			git("init", "-q")
			courseContextWrite(t, root, "README", []byte("engineering fixture\n"))
			git("add", "--", "README")
			git("commit", "-qm", "fixture")
			before := filepath.Join(work, "git-before.z")
			start := call(true, "--start")
			if !bytes.Equal(start, git("status", "--porcelain=v2", "--branch", "--no-renames", "--untracked-files=all", "-z")) {
				t.Fatal("wrong baseline")
			}
			courseContextWrite(t, work, "git-before.z", start)
			raw := checkpointGit(t, "../..", "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", tc.rev)
			paths := strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
			if len(paths) != tc.count || !slices.IsSorted(paths) {
				t.Fatal("unexpected fixture delta")
			}
			upgradeEpoch(t, root, tc.rev, paths...)
			if len(call(false, "--start")) != 0 {
				t.Fatal("dirty baseline")
			}
			args := []string{"--before", before, "--locale", "ja-JP", "--scope", "tour", "--require-bound"}
			for _, batch := range tc.batches {
				args = append(args, "--batch-id", batch)
			}
			artifact := func(path string) stageArtifact {
				b := courseContextRead(t, root, path)
				return stageArtifact{path, hashCommandBytes(b), len(b)}
			}
			if tc.count == 4 {
				example, page, manifest, results := paths[0], paths[1], paths[2], paths[3]
				result := func(name string, arts ...stageArtifact) string {
					r := lifecycleStageResult{Stage: name, Locale: "ja-JP", Package: "tour-v1", Result: "PASS", Mutation: "known", Artifacts: arts}
					file := filepath.Join(work, name+arts[0].SHA256+".json")
					courseContextWrite(t, work, filepath.Base(file), courseContextJSON(t, r))
					return file
				}
				prepare := result("review-prepare", artifact(manifest))
				old := artifact(results)
				old.SHA256 = hashCommandBytes([]byte("engineering fixture: earlier Page results"))
				first := result("review-record", artifact(page), old)
				last := result("review-record", artifact(example), artifact(results))
				args = append(args, "--result", prepare, "--result", last)
				if !bytes.Contains(call(false, args...), []byte("unbound:")) {
					t.Fatal("missing Page declaration")
				}
				call(false, append(slices.Clone(args), "--result", first)...)
				args = append(args, "--expect", page)
			} else {
				for _, p := range paths {
					if strings.HasPrefix(p, "data/glossary-compatibility/") {
						args = append(args, "--expect", p)
					}
				}
			}
			var review gitCheckpoint
			if json.Unmarshal(call(true, args...), &review) != nil || len(review.Candidates) != tc.count || len(review.Modes) != tc.count || len(review.Unbound)+len(review.Conflicts) != 0 || !slices.Equal(review.Untracked, paths) || len(review.ReviewSHA) != 64 {
				t.Fatal("incomplete review")
			}
			for i, p := range paths {
				info, err := os.Lstat(filepath.Join(root, p))
				if err != nil || review.Candidates[i] != artifact(p) || review.Modes[i] != fmt.Sprintf("%04o", info.Mode().Perm()) {
					t.Fatal("file identity", p, review.Modes[i])
				}
			}
			call(false, append(slices.Clone(args), "--verify-staged")...)
			approved := append(slices.Clone(args), "--review-sha256", review.ReviewSHA)
			checked := append(slices.Clone(approved), "--verify-staged")
			call(false, checked...)
			call(false, replaceStageFlag(t, approved, "--review-sha256", strings.Repeat("0", 64))...)
			p := filepath.Join(root, paths[0])
			orig, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(p, orig.Mode().Perm()^0040); err != nil {
				t.Fatal(err)
			}
			if len(call(false, approved...)) != 0 {
				t.Fatal("mode drift emitted paths")
			}
			if err := os.Chmod(p, orig.Mode().Perm()); err != nil {
				t.Fatal(err)
			}
			b := courseContextRead(t, root, paths[0])
			courseContextWrite(t, root, paths[0], append(bytes.Clone(b), '!'))
			call(false, approved...)
			courseContextWrite(t, root, paths[0], b)
			if !bytes.Equal(call(true, approved...), raw) || len(git("diff", "--cached", "--name-only")) != 0 {
				t.Fatal("wrong path list or implicit stage")
			}
			courseContextWrite(t, work, "approved.z", raw)
			git("--literal-pathspecs", "add", "--pathspec-from-file="+filepath.Join(work, "approved.z"), "--pathspec-file-nul")
			call(false, approved...)
			var got struct {
				Result string
				Count  int `json:"staged_count"`
			}
			if json.Unmarshal(call(true, checked...), &got) != nil || got.Result != "PASS" || got.Count != tc.count {
				t.Fatal("index proof")
			}
			git("diff", "--cached", "--check")
			if err := os.Chmod(p, 0755); err != nil {
				t.Fatal(err)
			}
			call(false, checked...)
			if err := os.Chmod(p, orig.Mode().Perm()); err != nil {
				t.Fatal(err)
			}
			git("commit", "-qm", "fixture verified")
			call(false, checked...)
			t.Logf("%d exact candidates, SHA/mode/NUL/staged PASS digest=%s", tc.count, review.ReviewSHA)
		})
	}
}

func TestCheckpointIndexFilterAndTrackedArchive(t *testing.T) {
	root := t.TempDir()
	git := func(args ...string) []byte { return checkpointGit(t, root, args...) }
	git("init", "-q")
	const p = "locales/en-GB/glossary.yaml"
	const sha = "52f0"
	archive := "data/glossary-history/en-GB/" + hashCommandBytes([]byte(sha)) + ".yaml"
	courseContextWrite(t, root, archive, []byte(sha))
	courseContextWrite(t, root, p, []byte("initial\n"))
	git("add", "--", archive, p)
	git("commit", "-qm", "fixture")
	args := []string{"--before", checkpointStart(t, root), "--locale", "en-GB", "--scope", "tour", "--require-bound"}
	courseContextWrite(t, root, p, []byte("updated\n"))
	output := filepath.Join(t.TempDir(), "stage.json")
	r := lifecycleStageResult{Locale: "en-GB", Package: "tour-v1", Mutation: "known", Result: "PASS", Artifacts: []stageArtifact{{archive, hashCommandBytes([]byte(sha)), len(sha)}, {p, hashCommandBytes([]byte("updated\n")), 8}}}
	courseContextWrite(t, filepath.Dir(output), filepath.Base(output), courseContextJSON(t, r))
	args = append(args, "--result", output)
	var out bytes.Buffer
	var review gitCheckpoint
	if err := gitCheckpointCommand(root, args, &out); err != nil || json.Unmarshal(out.Bytes(), &review) != nil || len(review.Candidates) != 1 || review.Candidates[0].Path != p {
		t.Fatal(err, out.String())
	}
	git("add", "--", p)
	args = append(args, "--review-sha256", review.ReviewSHA, "--verify-staged")
	if err := gitCheckpointCommand(root, args, &out); err != nil {
		t.Fatal(err)
	}
	// Even when Git hides a worktree difference, verify the stage-zero blob.
	cmd := exec.Command("git", "-C", root, "hash-object", "-w", "--stdin")
	cmd.Stdin = strings.NewReader("other\n")
	id, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	git("update-index", "--cacheinfo", "100644,"+strings.TrimSpace(string(id))+","+p)
	git("update-index", "--assume-unchanged", "--", p)
	if err := gitCheckpointCommand(root, args, &out); err == nil || !strings.Contains(err.Error(), "staged blob mismatch") {
		t.Fatal("index mismatch", err)
	}
}
