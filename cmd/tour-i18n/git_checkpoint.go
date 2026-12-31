package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// A checkpoint is a review of a clean-start Git delta, never a lifecycle
// receipt. No Git index writes, staging, tree traversal or implicit locale add.
type gitCheckpoint struct {
	Head       string          `json:"head"`
	Locale     string          `json:"locale"`
	Scope      string          `json:"scope"`
	Candidates []stageArtifact `json:"candidates"`
	Untracked  []string        `json:"untracked"`
	Unbound    []string        `json:"unbound"`
	Conflicts  []string        `json:"conflicts"`
	Modes      []string        `json:"modes,omitempty"`
	ReviewSHA  string          `json:"review_sha256,omitempty"`
}

func checkpointStatus(root string) ([]byte, error) {
	cmd := exec.Command("git", "--no-optional-locks", "-c", "core.fsmonitor=false", "status", "--porcelain=v2", "--branch", "--no-renames", "--untracked-files=all", "-z")
	cmd.Dir = root
	return cmd.Output()
}

func checkpointDelta(raw []byte) (string, map[string]string, error) {
	head := ""
	files := map[string]string{}
	if len(raw) == 0 || raw[len(raw)-1] != 0 {
		return "", nil, fmt.Errorf("expected NUL-terminated Git status")
	}
	for _, line := range strings.Split(string(raw[:len(raw)-1]), "\x00") {
		switch {
		case strings.HasPrefix(line, "# branch.oid "):
			if head != "" {
				return "", nil, fmt.Errorf("duplicate Git head")
			}
			head = strings.TrimPrefix(line, "# branch.oid ")
		case strings.HasPrefix(line, "# branch."):
		case strings.HasPrefix(line, "? "):
			files[line[2:]] = "?"
		case strings.HasPrefix(line, "1 "):
			fields := strings.SplitN(line, " ", 9)
			if len(fields) != 9 {
				return "", nil, fmt.Errorf("malformed Git status")
			}
			state := fields[1]
			if fields[4] != fields[5] || fields[5] != "100644" || (fields[3] != "000000" && fields[3] != "100644") {
				state = "mode/" + state
			}
			files[fields[8]] = state
		default:
			return "", nil, fmt.Errorf("unmerged or unsupported Git record %q", line)
		}
	}
	if head == "" {
		return "", nil, fmt.Errorf("missing branch.oid")
	}
	return head, files, nil
}

func checkpointPatterns(locale, scope string) (*regexp.Regexp, error) {
	l := regexp.QuoteMeta(locale)
	sha := "[0-9a-f]{64}"
	id := "[a-zA-Z0-9][a-zA-Z0-9_.-]*"
	var patterns []string
	switch scope {
	case "policy":
		patterns = []string{"locales/" + l + "/locale\\.json"}
	case "activation":
		patterns = []string{"locales/" + l + "/content-scope\\.json"}
	case "tour", "packages":
		patterns = []string{
			"data/quality-check-review-evidence/" + l + "/" + id + "\\.md",
			"data/quality-check-snapshots/" + l + "/" + id + "/(manifest|quality-check-results|finalization)\\.json",
			"data/translation-authorizations/" + l + "/" + sha + "/" + id + "/" + sha + "\\.json",
		}
		if scope == "tour" {
			patterns = append(patterns,
				"internal/tour/ui/"+l+"\\.json",
				"locales/"+l+"/(glossary\\.yaml|article-metadata\\.json|course-metadata\\.json|status\\.tsv|candidates/("+id+"\\.(article|go)|\\.promotion-"+sha+"\\.json))",
				"data/(course-seo/(history|transitions)|glossary-compatibility)/"+l+"/"+sha+"\\.json",
				"data/glossary-history/"+l+"/"+sha+"\\.yaml",
				"data/unified-glossary-reviews/"+l+"/"+id+"\\.review\\.json",
				"data/unified-glossary-reviews/"+l+"-bundles/"+sha+"\\.zip",
				"data/locale-surface-reviews/"+l+"/"+id+"\\.(md|a-gate\\.json)")
		} else {
			patterns = append(patterns,
				"data/locale-language/"+l+"/(structured-bundles/"+sha+"\\.zip|structured-generation/"+sha+"\\.json|surface-evidence/"+id+"\\.md|surface/"+id+"\\.json)",
				"data/page-seo/learn-docs-v1/locales/"+l+"/"+sha+"\\.json",
				"data/site-workflow/"+l+"/(learn-docs-v1|site-v2-shell)/closure/"+sha+"\\.json")
		}
	default:
		return nil, fmt.Errorf("expected policy, tour, packages or activation")
	}
	return regexp.Compile("^(" + strings.Join(patterns, "|") + ")$")
}

// The large fan-out is the completed TU batch. Derive its actual inventory
// from manifest, result and validation, including retries and import archives.
func checkpointBatch(root, locale, scope, id string, want map[string]string) error {
	if !i18n.ValidReviewID(id) {
		return fmt.Errorf("invalid batch ID")
	}
	dir := "data/retranslation-runs/" + locale + "/" + id + "/"
	read := func(name string, dst any) error {
		full := dir + name
		if path.Clean(full) != full || !filepath.IsLocal(full) {
			return fmt.Errorf("unsafe batch member")
		}
		b, err := readRegularBundleFile(filepath.Join(root, full))
		if err != nil {
			return err
		}
		want[full] = hashCommandBytes(b)
		return contentidentity.StrictJSON(b, dst)
	}
	var m i18n.RetranslationBatchManifest
	var res i18n.RetranslationProcessResult
	if err := read("manifest.json", &m); err != nil {
		return err
	}
	if err := read("result.json", &res); err != nil {
		return err
	}
	n := len(m.Units)
	if n == 0 || m.Locale != locale || res.Locale != locale || m.BatchID != id || res.BatchID != id || n != m.UnitCount || n != res.UnitCount || n != res.ValidationPassed || n != len(res.Units) {
		return fmt.Errorf("incomplete or foreign batch %s", id)
	}
	type imported struct {
		attempt int
		outputs map[string]string
	}
	first := imported{1, map[string]string{}}
	imports := map[string]imported{"initial-manifest.json": first}
	for i, u := range m.Units {
		r := res.Units[i]
		tour := strings.HasPrefix(u.SourcePath, "_content/tour/")
		if !strings.HasPrefix(u.SourcePath, "_content/") || path.Clean(u.SourcePath) != u.SourcePath || tour != (scope == "tour") {
			return fmt.Errorf("batch %s source outside %s: %s", id, scope, u.SourcePath)
		}
		name := path.Base(u.InputPath)
		ext := path.Ext(name)
		flat := strings.TrimSuffix(name, ext)
		// Example Generation transports protected text. Only restoration
		// produces a Go candidate. Retries keep the input extension.
		candidate := flat + ".article"
		if m.UnitKind == i18n.UnitKindExample && tour && ext == ".txt" {
			candidate = flat + ".go"
		} else if m.UnitKind != i18n.UnitKindPage || ext != ".article" {
			return fmt.Errorf("unexpected input for %s: %s", m.UnitKind, name)
		}
		if u.UnitKind != m.UnitKind || r.UnitKind != m.UnitKind || u.UnitID != r.UnitID || !i18n.ValidReviewID(flat) || u.InputPath != "inputs/"+name || r.CandidatePath != "candidates/"+candidate || r.ValidationPath != "validation/"+flat+".json" || r.Status != "passed" {
			return fmt.Errorf("invalid batch paths or result %s", u.UnitID)
		}
		var v i18n.RetranslationValidation
		if err := read(r.ValidationPath, &v); err != nil {
			return err
		}
		if v.Locale != locale || v.BatchID != id || v.UnitID != u.UnitID || v.UnitKind != m.UnitKind || v.InputPath != u.InputPath || v.Status != "passed" || v.CandidatePath != r.CandidatePath || v.Attempt < 1 || v.Attempt > 999 {
			return fmt.Errorf("invalid validation %s", u.UnitID)
		}
		want[dir+u.InputPath] = u.InputSHA256
		want[dir+r.CandidatePath] = v.CandidateSHA256
		if _, dup := first.outputs["outputs/"+name]; dup || len(v.CandidateSHA256) != 64 || len(u.InputSHA256) != 64 {
			return fmt.Errorf("invalid batch member or missing digest %s", name)
		}
		raw := "raw-responses/" + name
		first.outputs["outputs/"+name] = dir + raw
		for j := 2; j <= v.Attempt; j++ {
			prefix := "retries/" + flat + "/"
			want[dir+prefix+fmt.Sprintf("attempt-%03d-validation.json", j-1)] = ""
			raw = prefix + fmt.Sprintf("attempt-%03d", j) + ext
			imports[fmt.Sprintf("%s-attempt-%03d-manifest.json", flat, j)] = imported{j, map[string]string{"outputs/" + name: dir + raw}}
		}
		if v.RawResponsePath != raw {
			return fmt.Errorf("wrong raw response for %s", u.UnitID)
		}
	}
	for name, imp := range imports {
		var receipt i18n.GenerationResultBundleManifest
		if err := read("generation-imports/"+name, &receipt); err != nil {
			return err
		}
		sha := receipt.GenerationBundleSHA256
		if receipt.Locale != locale || receipt.BatchID != id || receipt.Attempt != imp.attempt || len(receipt.Outputs) != len(imp.outputs) || len(sha) != 64 || !i18n.ValidReviewID(sha) {
			return fmt.Errorf("invalid import receipt %s", name)
		}
		if imp.attempt == 1 {
			// A reopen is eligible only through the selected batch, never
			// through checkpointPatterns, --expect or an unrelated stage.
			ref, err := i18n.ImportedBatchReopenReference(root, &m, want[dir+"manifest.json"], want[dir+"generation-imports/"+name])
			if err != nil {
				return err
			}
			if ref != nil {
				if _, exists := want[ref.Path]; exists {
					return fmt.Errorf("reopen claimed by multiple batches: %s", ref.Path)
				}
				want[ref.Path] = ref.SHA256
			}
		}
		for _, out := range receipt.Outputs {
			dst, ok := imp.outputs[out.BundlePath]
			if !ok || len(out.SHA256) != 64 {
				return fmt.Errorf("unexpected import output %s", out.BundlePath)
			}
			delete(imp.outputs, out.BundlePath)
			want[dst] = out.SHA256
		}
		want["data/generation-archives/"+locale+"/"+sha+".zip"] = sha
	}
	return nil
}

func gitCheckpointCommand(root string, args []string, out io.Writer) error {
	if slices.Equal(args, []string{"--start"}) {
		raw, err := checkpointStatus(root)
		if err != nil {
			return err
		}
		head, files, err := checkpointDelta(raw)
		if err != nil || head == "(initial)" || len(files) != 0 {
			return fmt.Errorf("checkpoint requires a clean committed starting point")
		}
		_, err = out.Write(raw)
		return err
	}
	fs := flag.NewFlagSet("git-checkpoint", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	locale := fs.String("locale", "", "checkpoint locale")
	scope := fs.String("scope", "", "policy, tour, packages or activation")
	before := fs.String("before", "", "clean-start porcelain v2 status")
	bound := fs.Bool("require-bound", false, "reject undeclared paths and include reviewed file modes")
	staged := fs.Bool("verify-staged", false, "verify the exact approved index after manual staging")
	var review string
	fs.Func("review-sha256", "emit NUL-separated paths for this exact reviewed result", func(value string) error {
		if review != "" || len(value) != 64 {
			return fmt.Errorf("expected one exact review digest")
		}
		review = value
		return nil
	})
	var batches, expected, results repeatedStrings
	fs.Var(&batches, "batch-id", "completed batch (repeatable)")
	fs.Var(&expected, "expect", "required changed path (repeatable)")
	fs.Var(&results, "result", "stage JSON with repository artifacts (repeatable)")
	if err := parseStageOrRecordFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 || i18n.ValidateLocaleName(*locale) != nil || *before == "" || *staged && review == "" || len(batches) > 0 && *scope != "tour" && *scope != "packages" {
		return fmt.Errorf("invalid checkpoint arguments")
	}
	allowed, err := checkpointPatterns(*locale, *scope)
	if err != nil {
		return err
	}
	old, err := readRegularBundleFile(*before)
	if err != nil {
		return err
	}
	head, prior, err := checkpointDelta(old)
	if err != nil {
		return err
	}
	status, err := checkpointStatus(root)
	if err != nil {
		return err
	}
	now, files, err := checkpointDelta(status)
	if err != nil {
		return err
	}
	if head != now {
		return fmt.Errorf("checkpoint HEAD changed")
	}
	r := gitCheckpoint{Head: head, Locale: *locale, Scope: *scope, Candidates: []stageArtifact{}, Untracked: []string{}, Unbound: []string{}, Conflicts: []string{}}
	for p := range prior {
		r.Conflicts = append(r.Conflicts, "pre-existing: "+p)
	}
	want := map[string]string{}
	for _, id := range batches {
		if err := checkpointBatch(root, *locale, *scope, id, want); err != nil {
			return err
		}
	}
	for _, p := range expected {
		if !allowed.MatchString(p) {
			return fmt.Errorf("out of scope expectation: %q", p)
		}
		if _, ok := want[p]; !ok {
			want[p] = ""
		}
	}
	for _, name := range results {
		b, e := readRegularBundleFile(name)
		if e != nil {
			return e
		}
		var stage lifecycleStageResult
		if err := contentidentity.StrictJSON(b, &stage); err != nil {
			return err
		}
		if stage.Locale != *locale || stage.Result != "PASS" || stage.Mutation != "known" {
			return fmt.Errorf("expected completed same-locale stage write")
		}
		if *scope == "tour" && stage.Package != "tour-v1" || *scope == "packages" && stage.Package != "site-v2-shell" && stage.Package != "learn-docs-v1" {
			return fmt.Errorf("stage package %q outside %s", stage.Package, *scope)
		}
		bound := false
		for _, a := range stage.Artifacts {
			if filepath.IsAbs(a.Path) || strings.HasPrefix(a.Path, "tmp/") {
				continue
			}
			if _, ok := want[a.Path]; !ok && !allowed.MatchString(a.Path) {
				return fmt.Errorf("unselected stage artifact %q", a.Path)
			}
			if len(a.SHA256) != 64 || (want[a.Path] != "" && want[a.Path] != a.SHA256) {
				return fmt.Errorf("missing or conflicting digest %q", a.Path)
			}
			bound = true
			want[a.Path] = a.SHA256
		}
		if !bound {
			return fmt.Errorf("stage result contains no repository artifacts")
		}
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		state := files[p]
		if *staged {
			// Reconstruct the original review only for fully staged changes.
			// Any residual edit, untracked file or deletion must stop here.
			switch state {
			case "A.":
				state = "?"
			case "M.":
				state = ".M"
			default:
				return fmt.Errorf("not exactly staged: %s %s", state, p)
			}
		}
		sha, selected := want[p]
		mutable := strings.HasPrefix(p, "locales/") || strings.HasPrefix(p, "internal/tour/ui/")
		if state != "?" && (state != ".M" || !mutable || strings.Contains(p, "/.promotion-")) || !selected && !allowed.MatchString(p) {
			r.Conflicts = append(r.Conflicts, state+": "+p)
			continue
		}
		full := filepath.Join(root, p)
		info, e := os.Lstat(full)
		if e != nil || !info.Mode().IsRegular() || info.Mode()&^0664 != 0 {
			r.Conflicts = append(r.Conflicts, "unsafe mode: "+p)
			continue
		}
		b, e := readRegularBundleFile(full)
		if e != nil {
			return e
		}
		h := hashCommandBytes(b)
		if sha != "" && sha != h {
			r.Conflicts = append(r.Conflicts, "SHA mismatch: "+p)
			continue
		}
		if !selected {
			r.Unbound = append(r.Unbound, p)
			if *bound || *staged {
				r.Conflicts = append(r.Conflicts, "unbound: "+p)
			}
		}
		if state == "?" {
			r.Untracked = append(r.Untracked, p)
		}
		r.Candidates = append(r.Candidates, stageArtifact{p, h, len(b)})
		r.Modes = append(r.Modes, fmt.Sprintf("%04o", info.Mode().Perm()))
	}
	for p, sha := range want {
		if _, ok := files[p]; ok {
			continue
		}
		// Content-addressed archives can already be tracked. Require exact
		// bytes and index membership instead of staging them again.
		if sha != "" && !slices.Contains(expected, p) {
			b, e := readRegularBundleFile(filepath.Join(root, p))
			if e == nil && hashCommandBytes(b) == sha && exec.Command("git", "--no-optional-locks", "-C", root, "ls-files", "--error-unmatch", "--", p).Run() == nil {
				continue
			}
		}
		r.Conflicts = append(r.Conflicts, "missing: "+p)
	}
	slices.Sort(r.Conflicts)
	if *staged && len(r.Conflicts) == 0 {
		if err := checkStagedBlobs(root, r.Candidates); err != nil {
			return err
		}
	}
	final, err := checkpointStatus(root)
	if err != nil || !bytes.Equal(status, final) {
		return fmt.Errorf("Git status changed during checkpoint")
	}
	if len(r.Conflicts) == 0 && len(r.Candidates) > 0 {
		b, _ := json.Marshal(r)
		r.ReviewSHA = hashCommandBytes(b)
	}
	if review != "" {
		if r.ReviewSHA != review {
			return fmt.Errorf("review missing, conflicted or stale")
		}
		if *staged {
			return json.NewEncoder(out).Encode(map[string]any{"head": head, "review_sha256": review, "staged_count": len(r.Candidates), "mutation": "none", "result": "PASS"})
		}
		var buf bytes.Buffer
		for _, a := range r.Candidates {
			buf.WriteString(a.Path)
			buf.WriteByte(0)
		}
		_, err = out.Write(buf.Bytes())
		return err
	}
	if !*bound {
		r.Modes = nil // Preserve the original stdout shape for existing readers.
	}
	if err := json.NewEncoder(out).Encode(r); err != nil {
		return err
	}
	if len(r.Conflicts) > 0 {
		return fmt.Errorf("checkpoint conflicts")
	}
	return nil
}

// Compare the index itself. Git status and the worktree can agree even when
// a clean filter changed the blob. Resolve all stage-zero entries in one call.
func checkStagedBlobs(root string, candidates []stageArtifact) error {
	var names strings.Builder
	for _, a := range candidates {
		fmt.Fprintf(&names, ":%s\n", a.Path)
	}
	cmd := exec.Command("git", "--no-optional-locks", "--no-replace-objects", "-C", root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(names.String())
	raw, err := cmd.Output()
	if err != nil {
		return err
	}
	for _, a := range candidates {
		header, data, ok := bytes.Cut(raw, []byte{'\n'})
		if !ok || !strings.HasSuffix(string(header), fmt.Sprintf(" blob %d", a.Bytes)) || len(data) <= a.Bytes || data[a.Bytes] != '\n' || hashCommandBytes(data[:a.Bytes]) != a.SHA256 {
			return fmt.Errorf("staged blob mismatch: %s", a.Path)
		}
		raw = data[a.Bytes+1:]
	}
	if len(raw) != 0 {
		return fmt.Errorf("unexpected staged blob data")
	}
	return nil
}
