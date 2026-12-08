package i18n

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// SourceOwnedArtifactIndentation proves physical code-block line ownership
// using the existing source adapter's coordinate inventory. Counts or matching
// indentation strings elsewhere in a document are not authority.
func SourceOwnedArtifactIndentation(source, candidate []byte, src, dst []CommentCodeBlock) (map[int]bool, error) {
	proved := map[int]bool{}
	wanted := map[int]bool{}
	for i, line := range bytes.Split(candidate, []byte{'\n'}) {
		if bytes.Contains(artifactIndent(line), []byte(" \t")) {
			wanted[i+1] = true
		}
	}
	if len(wanted) == 0 {
		return proved, nil
	}
	if len(src) != len(dst) {
		return nil, fmt.Errorf("source-owned indentation: code block count changed")
	}
	for i, t := range dst {
		if t.Start < 0 || t.Start >= t.End || t.End > len(candidate) {
			return nil, fmt.Errorf("source-owned indentation: invalid target block coordinates")
		}
		startLine := bytes.Count(candidate[:t.Start], []byte{'\n'}) + 1
		endLine := bytes.Count(candidate[:t.End-1], []byte{'\n'}) + 1
		affected := false
		for line := range wanted {
			affected = affected || (line >= startLine && line <= endLine)
		}
		if !affected {
			continue
		}
		s := src[i]
		if s.Coordinate == "" || s.Coordinate != t.Coordinate || s.EnclosingKind != t.EnclosingKind || s.DeclaredLanguage != t.DeclaredLanguage || s.Language != t.Language || s.Unsupported || t.Unsupported || s.Skeleton != t.Skeleton {
			return nil, fmt.Errorf("source-owned indentation: code identity changed at %s", t.Coordinate)
		}
		switch t.EnclosingKind {
		case "markdown-indented-code", "markdown-fenced-code", "present-preformatted", "go-example":
		default:
			return nil, fmt.Errorf("source-owned indentation: unsupported block %s", t.EnclosingKind)
		}
		sl, _, err := artifactBlockLines(source, s)
		if err != nil {
			return nil, err
		}
		tl, first, err := artifactBlockLines(candidate, t)
		if err != nil {
			return nil, err
		}
		if len(sl) != len(tl) {
			return nil, fmt.Errorf("source-owned indentation: physical line count changed at %s", t.Coordinate)
		}
		for j, line := range tl {
			if !bytes.Equal(artifactIndent(sl[j]), artifactIndent(line)) {
				return nil, fmt.Errorf("source-owned indentation: source prefix changed at candidate line %d", first+j)
			}
			n := first + j
			if wanted[n] {
				if proved[n] {
					return nil, fmt.Errorf("source-owned indentation: ambiguous ownership at line %d", n)
				}
				proved[n] = true
			}
		}
	}
	for n := range wanted {
		if !proved[n] {
			return nil, fmt.Errorf("source-owned indentation: no exact code owner at line %d", n)
		}
	}
	return proved, nil
}

func artifactIndent(line []byte) []byte {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}
	return line[:n]
}

func artifactBlockLines(raw []byte, b CommentCodeBlock) ([][]byte, int, error) {
	if b.Start < 0 || b.Start >= b.End || b.End > len(raw) {
		return nil, 0, fmt.Errorf("source-owned indentation: invalid block coordinates")
	}
	start := bytes.LastIndexByte(raw[:b.Start], '\n') + 1
	if len(artifactIndent(raw[start:b.Start])) != b.Start-start || (b.End < len(raw) && raw[b.End-1] != '\n' && raw[b.End] != '\n') {
		return nil, 0, fmt.Errorf("source-owned indentation: not a whole physical code line")
	}
	data := bytes.TrimSuffix(raw[start:b.End], []byte{'\n'})
	return bytes.Split(data, []byte{'\n'}), bytes.Count(raw[:start], []byte{'\n'}) + 1, nil
}

type StagedArtifactCheck struct {
	StagedFiles         int            `json:"staged_files"`
	SourceOwnedIndents  int            `json:"source_owned_indents"`
	IndexIdentitySHA256 string         `json:"index_identity_sha256"`
	ProvedFiles         map[string]int `json:"proved_files"`
	Mutation            string         `json:"mutation"`
}

func artifactGit(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if stderr.Len() != 0 {
		return nil, fmt.Errorf("Git diagnostic: %s: %v", stderr.String(), err)
	}
	return out, err
}

var mixedIndentDiagnostic = regexp.MustCompile(`^([^:\r\n]+):([1-9][0-9]*): space before tab in indent\.$`)

// Only this exact diagnostic is eligible for proof. All other Git diagnostics
// retain their ordinary failure semantics, including compound diagnostics.
func artifactGitWarnings(out []byte) (map[string]map[int][]byte, error) {
	warnings := map[string]map[int][]byte{}
	lines := bytes.Split(bytes.TrimSuffix(out, []byte{'\n'}), []byte{'\n'})
	for i := 0; i < len(lines); i += 2 {
		m := mixedIndentDiagnostic.FindSubmatch(lines[i])
		if m == nil || i+1 >= len(lines) || !bytes.HasPrefix(lines[i+1], []byte("+")) {
			return nil, fmt.Errorf("unaccepted Git whitespace diagnostic: %s", lines[i])
		}
		n, err := strconv.Atoi(string(m[2]))
		if err != nil {
			return nil, err
		}
		p := string(m[1])
		if warnings[p] == nil {
			warnings[p] = map[int][]byte{}
		}
		if _, ok := warnings[p][n]; ok {
			return nil, fmt.Errorf("duplicate Git diagnostic")
		}
		warnings[p][n] = bytes.Clone(lines[i+1][1:])
	}
	return warnings, nil
}

func artifactStagedBytes(root, path string) ([]byte, error) {
	data, err := readSnapshotReferencedFile(root, path)
	if err != nil {
		return nil, err
	}
	index, err := artifactGit(root, "show", ":"+path)
	if err != nil || !bytes.Equal(index, data) {
		return nil, fmt.Errorf("staged evidence differs from repository bytes: %s: %v", path, err)
	}
	return index, nil
}

// CheckStagedRetranslationArtifacts is a commit-time hygiene gate, not a
// translation validation or historical-authority mutation. It never changes
// Git configuration, index, artifact bytes, or persisted validation.
func CheckStagedRetranslationArtifacts(root string, c *Catalog, locale, batch, packageID string) (*StagedArtifactCheck, error) {
	if c == nil {
		return nil, fmt.Errorf("translation catalog is required")
	}
	if err := ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	if err := validateBatchID(batch); err != nil {
		return nil, err
	}
	pkg, _, _, units, err := translationAuthorizationScope(c)
	if err != nil || pkg != packageID {
		return nil, fmt.Errorf("explicit package scope mismatch: %v", err)
	}
	byID := map[string]*TranslationUnit{}
	for _, u := range units {
		byID[u.ID] = u
	}
	index := func() ([]byte, error) {
		return artifactGit(root, "diff", "--cached", "--raw", "--no-abbrev", "--no-renames", "-z")
	}
	before, err := index()
	if err != nil {
		return nil, err
	}
	head, err := artifactGit(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	names, err := artifactGit(root, "diff", "--cached", "--name-only", "--no-renames", "-z")
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("empty staged scope")
	}
	res := &StagedArtifactCheck{StagedFiles: bytes.Count(names, []byte{0}), IndexIdentitySHA256: sum(append(bytes.Clone(head), before...)), ProvedFiles: map[string]int{}, Mutation: "none"}
	base := "data/retranslation-runs/" + locale + "/" + batch + "/"
	dir := filepath.Join(root, filepath.FromSlash(base))
	if err := ensureNoGenerationImportPending(dir); err != nil {
		return nil, err
	}
	m, err := readRetranslationProcessManifest(dir, locale, batch)
	if err != nil {
		return nil, err
	}
	r, err := readPromotionResult(dir, locale, batch, len(m.Units))
	if err != nil {
		return nil, err
	}
	for _, p := range []string{base + "manifest.json", base + "result.json"} {
		if _, err := artifactStagedBytes(root, p); err != nil {
			return nil, err
		}
	}
	adds, err := artifactGit(root, "diff", "--cached", "--name-only", "--diff-filter=A", "--no-renames", "-z")
	if err != nil {
		return nil, err
	}
	added := map[string]bool{}
	for _, p := range strings.Split(string(adds), "\x00") {
		added[p] = true
	}
	// Keep the actual repository Git rules and independently enforce the default
	// checks even if a local preference has disabled one. No rule is disabled.
	warnings := map[string]map[int][]byte{}
	for _, cfg := range [][]string{nil, {"-c", "core.whitespace=blank-at-eol,blank-at-eof,space-before-tab"}} {
		args := append(append([]string{}, cfg...), "diff", "--cached", "--check", "--no-color", "--no-ext-diff", "--no-textconv")
		out, gitErr := artifactGit(root, args...)
		if gitErr == nil && len(out) == 0 {
			continue
		}
		e, ok := gitErr.(*exec.ExitError)
		if !ok || (e.ExitCode() != 2 && e.ExitCode() != 3) || len(out) == 0 {
			return nil, fmt.Errorf("Git whitespace check failed: %v", gitErr)
		}
		w, err := artifactGitWarnings(out)
		if err != nil {
			return nil, err
		}
		for p, rows := range w {
			if warnings[p] == nil {
				warnings[p] = map[int][]byte{}
			}
			for n, line := range rows {
				if old, ok := warnings[p][n]; ok && !bytes.Equal(old, line) {
					return nil, fmt.Errorf("inconsistent Git warning")
				}
				warnings[p][n] = line
			}
		}
	}
	// Also enumerate mixed indentation in every newly staged candidate of
	// this batch, so an attribute or a local Git setting cannot hide it.
	for _, p := range strings.Split(string(adds), "\x00") {
		if !strings.HasPrefix(p, base+"candidates/") {
			continue
		}
		data, err := artifactStagedBytes(root, p)
		if err != nil {
			return nil, err
		}
		for i, line := range bytes.Split(data, []byte{'\n'}) {
			if bytes.Contains(artifactIndent(line), []byte(" \t")) {
				if warnings[p] == nil {
					warnings[p] = map[int][]byte{}
				}
				if old, ok := warnings[p][i+1]; ok && !bytes.Equal(old, line) {
					return nil, fmt.Errorf("Git warning does not match staged line")
				}
				warnings[p][i+1] = bytes.Clone(line)
			}
		}
	}
	for p, rows := range warnings {
		if !added[p] || !strings.HasPrefix(p, base+"candidates/") {
			return nil, fmt.Errorf("Git whitespace outside new validated candidate: %s", p)
		}
		var record *RetranslationBatchUnit
		var result *RetranslationUnitResult
		for i := range m.Units {
			for j := range r.Units {
				if m.Units[i].UnitID == r.Units[j].UnitID && base+r.Units[j].CandidatePath == p {
					if record != nil {
						return nil, fmt.Errorf("ambiguous candidate record")
					}
					record = &m.Units[i]
					result = &r.Units[j]
				}
			}
		}
		if record == nil || result.Status != "passed" {
			return nil, fmt.Errorf("candidate lacks exact passed evidence: %s", p)
		}
		u := byID[record.UnitID]
		if u == nil || u.Kind != record.UnitKind || u.SourcePath != record.SourcePath || u.SourceSHA256 != record.SourceSHA256 {
			return nil, fmt.Errorf("candidate source/package mismatch: %s", p)
		}
		source, err := readSnapshotReferencedFile(root, u.SourcePath)
		if err != nil {
			return nil, err
		}
		if err := validateSnapshotSourceIdentity(c, u, source); err != nil {
			return nil, err
		}
		v, err := readPromotionValidation(dir, batch, locale, *record, *result)
		if err != nil {
			return nil, err
		}
		if _, err := artifactStagedBytes(root, base+result.ValidationPath); err != nil {
			return nil, err
		}
		data, err := artifactStagedBytes(root, p)
		if err != nil || sum(data) != v.CandidateSHA256 {
			return nil, fmt.Errorf("candidate validation SHA mismatch: %s: %v", p, err)
		}
		if m.ArtifactEOF != retranslationArtifactEOFSingleLF {
			return nil, fmt.Errorf("single_lf contract required")
		}
		if err := validateRetranslationArtifactEOF(data); err != nil {
			return nil, err
		}
		if err := validateRetranslationCandidateArtifact(data); err != nil {
			return nil, err
		}
		// Reuse the active source/structure/coverage validator; do not rerun
		// Generation, restore or change the existing validation receipt.
		if err := ValidateTranslationUnitCandidate(root, c, u.ID, locale, data); err != nil {
			return nil, err
		}
		var src, dst []CommentCodeBlock
		if a, ok := u.Adapter.(TranslationCommentAdapter); ok {
			src, _, err = a.CommentSourceBlocks()
			if err == nil {
				dst, err = a.CommentTargetBlocks(data)
			}
		} else if u.Adapter == nil && u.Kind == UnitKindPage {
			src, dst = TourPageCommentBlocks(u.Source), TourPageCommentBlocks(data)
		} else if u.Adapter == nil && u.Kind == UnitKindExample {
			block := func(b []byte) CommentCodeBlock {
				v := AnalyzeCommentCode(string(b), "go", "example/1", true)
				v.EnclosingKind = "go-example"
				v.Start = 0
				v.End = len(b)
				return v
			}
			src, dst = []CommentCodeBlock{block(u.Source)}, []CommentCodeBlock{block(data)}
		} else {
			return nil, fmt.Errorf("candidate adapter lacks code-coordinate authority: %s", p)
		}
		if err != nil {
			return nil, err
		}
		proved, err := SourceOwnedArtifactIndentation(u.Source, data, src, dst)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		lines := bytes.Split(data, []byte{'\n'})
		for n, line := range rows {
			if !proved[n] || n > len(lines) || !bytes.Equal(lines[n-1], line) {
				return nil, fmt.Errorf("unproved Git diagnostic: %s:%d", p, n)
			}
		}
		if len(proved) != len(rows) {
			return nil, fmt.Errorf("mixed indentation proof is not exact-set")
		}
		res.ProvedFiles[p] = len(rows)
		res.SourceOwnedIndents += len(rows)
	}
	after, err := index()
	if err != nil || !bytes.Equal(before, after) {
		return nil, fmt.Errorf("staged scope changed: %v", err)
	}
	currentHead, err := artifactGit(root, "rev-parse", "HEAD")
	if err != nil || !bytes.Equal(head, currentHead) {
		return nil, fmt.Errorf("HEAD changed during commit check")
	}
	return res, nil
}
