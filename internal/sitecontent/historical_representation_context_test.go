package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestHistoricalSurfaceReadsCanonicalProjectionAfterPromotion(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	var r IntegratedSurfaceReceipt
	const receiptPath = "data/locale-language/zh-CN/surface/20261119-zh-CN-integrated-surface-002.json"
	b, err := readRegular(root, receiptPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(b, &r); err != nil {
		t.Fatal(err)
	}
	c, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	surface := i18n.GlossaryArchiveReference{Path: receiptPath, SHA256: digest(b)}
	for _, id := range []string{"tu:moretypes/1", "tu:welcome/1"} {
		t.Run(id, func(t *testing.T) {
			for _, a := range r.Scope.Carried {
				if a.ID != id || len(a.CandidateArtifacts) != 1 {
					continue
				}
				u := a.CandidateArtifacts[0].Unit
				for _, ref := range a.Evidence {
					if ref.Path != path.Join("locales", r.Scope.Locale, "candidates", path.Base(u.CandidatePath)) {
						continue
					}
					current, err := readRegular(root, ref.Path)
					if err != nil || digest(current) == ref.SHA256 || u.CandidateSHA256 == ref.SHA256 {
						t.Fatal("fixture must bind a changed canonical file and distinct original Snapshot bytes", err)
					}
					// The full finding reader must not participate in reading
					// the exact already-consumed Candidate context.
					historical, err := readConsumedSurfaceCandidateContext(root, r.Scope.Locale, surface, i18n.GlossaryArchiveReference(ref), c)
					if err != nil || digest(historical) != ref.SHA256 {
						t.Fatal("historical canonical projection mismatch", err)
					}
					bad := i18n.GlossaryArchiveReference{Path: ref.Path, SHA256: digest(current)}
					if _, err := readConsumedSurfaceCandidateContext(root, r.Scope.Locale, surface, bad, c); err == nil {
						t.Fatal("current bytes accepted as original Surface context")
					}
					wrong := surface
					wrong.SHA256 = digest([]byte("wrong receipt"))
					if _, err := readConsumedSurfaceCandidateContext(root, r.Scope.Locale, wrong, i18n.GlossaryArchiveReference(ref), c); err == nil {
						t.Fatal("foreign receipt accepted")
					}
					return
				}
			}
			t.Fatal("missing exact original Surface binding")
		})
	}
}

func TestHistoricalSurfaceTourCandidateContext(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	const (
		locale        = "zh-CN"
		receipt       = "data/locale-language/zh-CN/surface/20261026-zh-CN-integrated-surface-005.json"
		checkpoint    = "data/translation-authorizations/zh-CN/88337426ad44d3e7193d668a062bed7022c230691d97412be70a49703652b1a6/qc-010/30e846f84bf779df3646393116907b8f1372fb16165d897fc92be54f39d97f13.json"
		oldSHA        = "b855c2bacecead2d703c5a0e004bc704c47d55a63d86aaf4ae83014cf15b8677"
		currentSHA    = "10f9699f6c67a0258d03e18fd9acd11b686f49111245513f97f64cee765cb931"
		candidate     = "data/retranslation-runs/zh-CN/chatgpt-zh-CN-042/candidates/concurrency-11.article"
		validation    = "data/retranslation-runs/zh-CN/chatgpt-zh-CN-042/validation/concurrency-11.json"
		validationSHA = "b8e11126d823bb047b194cb699bf7a2ecf6a6da9181a015856b61a1260c3e2c8"
	)
	root := repositoryRoot(t)
	read := func(path string) []byte {
		t.Helper()
		b, err := readRegular(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var r IntegratedSurfaceReceipt
	if err := StrictJSON(read(receipt), &r); err != nil {
		t.Fatal(err)
	}
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	c.HistoricalContextReader = readHistoricalLanguageContext
	ref := i18n.GlossaryArchiveReference{Path: "locales/zh-CN/candidates/concurrency-11.article", SHA256: oldSHA}
	var owner SurfaceAsset
	for _, a := range r.Scope.Carried {
		if a.ID == "tu:concurrency/11" {
			owner = a
		}
	}
	if len(owner.CandidateArtifacts) != 1 {
		t.Fatal("expected one carried artifact", owner.ID)
	}
	a := owner.CandidateArtifacts[0]
	if u := a.Unit; a.SnapshotID != "qc-010" || u.Index != 103 || u.UnitID != "concurrency/11" ||
		u.CandidatePath != candidate || u.CandidateSHA256 != oldSHA || u.ValidationPath != validation || u.ValidationSHA256 != validationSHA {
		t.Fatal("unexpected frozen Tour artifact", a)
	}
	authRef := i18n.GlossaryArchiveReference{
		Path: checkpoint, SHA256: "e3b6d3075a2420b373230bccf86e697df24845e9265f160f15385f1c89b94884",
	}
	current := read(ref.Path)
	frozen, err := readHistoricalSurfaceTourCandidate(root, c, r.Scope, ref)
	if err != nil || !bytes.Equal(frozen, read(candidate)) || digest(frozen) != oldSHA || !bytes.Equal(current, read(ref.Path)) {
		t.Fatal("receipt005 did not read the exact archived Tour candidate", err)
	}
	for _, tc := range []struct {
		name, want string
		change     func(*i18n.QualityCheckSnapshotUnit)
	}{
		{"unit-id", "source identity mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.UnitID = "concurrency/10" }},
		{"unit-index", "Unit/A mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.Index-- }},
		{"source-path", "source identity mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.SourcePath += ".wrong" }},
		{"source-sha", "source identity mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.SourceSHA256 = currentSHA }},
		{"candidate-path", "Unit/A mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.CandidatePath = ref.Path }},
		{"candidate-sha", "Unit/A mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.CandidateSHA256 = currentSHA }},
		{"validation-path", "Unit/A mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.ValidationPath += ".wrong" }},
		{"validation-sha", "Unit/A mismatch", func(u *i18n.QualityCheckSnapshotUnit) { u.ValidationSHA256 = currentSHA }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := a
			tc.change(&bad.Unit)
			if _, err := i18n.ReadHistoricalTourCandidate(root, c, locale, authRef, ref, bad); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal("invalid artifact hit the wrong gate or was accepted", err)
			}
		})
	}
	t.Run("current-sha-is-not-in-checkpoint", func(t *testing.T) {
		bad, swapped := a, ref
		bad.Unit.CandidateSHA256, swapped.SHA256 = currentSHA, currentSHA
		if _, err := i18n.ReadHistoricalTourCandidate(root, c, locale, authRef, swapped, bad); err == nil || !strings.Contains(err.Error(), "no exact candidate binding") {
			t.Fatal("current candidate passed as historical evidence", err)
		}
	})
	t.Run("checkpoint-must-belong-to-owner", func(t *testing.T) {
		scope := r.Scope
		scope.Carried = append([]SurfaceAsset(nil), scope.Carried...)
		for i, a := range scope.Carried {
			if a.ID == owner.ID {
				scope.Carried[i].Evidence = []Reference{Reference(ref)}
			}
		}
		if _, err := readHistoricalSurfaceTourCandidate(root, c, scope, ref); err == nil || !strings.Contains(err.Error(), "lacks an exact carried artifact and checkpoint") {
			t.Fatal("borrowed a checkpoint from another asset", err)
		}
	})
	t.Run("missing-authorization-or-finalization", func(t *testing.T) {
		sparse := t.TempDir()
		if _, err := i18n.ReadHistoricalTourCandidate(sparse, c, locale, authRef, ref, a); err == nil || !strings.Contains(err.Error(), checkpoint) {
			t.Fatal("accepted missing checkpoint", err)
		}
		authBytes := read(checkpoint)
		writeFixture(t, sparse, checkpoint, authBytes)
		var auth i18n.CurrentTranslationAuthorization
		if err := StrictJSON(authBytes, &auth); err != nil {
			t.Fatal(err)
		}
		const finalization = "data/quality-check-snapshots/zh-CN/qc-010/finalization.json"
		for _, member := range auth.Historical.References {
			if member.Path == finalization {
				break
			}
			writeFixture(t, sparse, member.Path, read(member.Path))
		}
		if _, err := i18n.ReadHistoricalTourCandidate(sparse, c, locale, authRef, ref, a); err == nil || !strings.Contains(err.Error(), finalization) {
			t.Fatal("accepted missing finalization or failed on another reference", err)
		}
	})
}

const surface009HistoricalCheckpoint = "data/translation-authorizations/zh-CN/a03a8d8174fbafd8a01589a162af42f4c3adbb816f4131f2f2e0abbbe16d8ca2/site-v2-shell-qc-004/3e525d19caf38b758445a4af65b4b41a99800329fc932ae9f765635631e2c653.json"

// Only immutable encodings in a disposable repository: no lifecycle commands
// or real authority publication are needed to exercise historical addressing.
func historicalReattestationFixture(t *testing.T) (string, i18n.GlossaryArchiveReference, Reference, *ShellRepresentationReattestation) {
	t.Helper()
	root := t.TempDir()
	old := ShellRepresentationInput{Reference: Reference{shellRepresentationParserPaths[0], digest([]byte("original parser"))}, Mode: 0644}
	base := ShellRepresentationSuccessor{
		Schema: ShellRepresentationSchema,
		Basis:  ShellRepresentationBasis{LocaleScope: "all-locales", Package: Package{ID: "synthetic-shell"}, Source: Reference{"synthetic-source.md", digest([]byte("raw source"))}},
		New:    ShellRepresentation{Parser: "synthetic-parser", Identity: digest([]byte("frozen representation"))},
		Inputs: []ShellRepresentationInput{old},
	}
	base.Identity = identity(base)
	baseRef := shellRepresentationReceipt(&base)
	baseBytes, _ := Encode(base)
	writeFixture(t, root, baseRef.Path, baseBytes)
	basePointer, _ := Encode(baseRef)
	makeNode := func(version string, previous *Reference) *ShellRepresentationReattestation {
		next := old
		next.Reference.SHA256 = digest([]byte(version))
		r := &ShellRepresentationReattestation{
			Schema:      ShellRepresentationReattestationSchema,
			BasePointer: Reference{ShellRepresentationCurrent, digest(basePointer)},
			BaseReceipt: baseRef, BaseIdentity: base.Identity, Basis: base.Basis,
			Representation: base.New, Released: base.Released, OldInputs: base.Inputs,
			CurrentInputs: []ShellRepresentationInput{next},
			Changes:       []ShellRepresentationDependencyChange{{Old: old, Current: next}}, Previous: previous,
		}
		r.Identity = identity(*r)
		b, _ := Encode(r)
		writeFixture(t, root, shellReattestationReceipt(r).Path, b)
		return r
	}
	prior := makeNode("first parser update", nil)
	priorRef := shellReattestationReceipt(prior)
	priorPointer, _ := Encode(priorRef)
	next := makeNode("second parser update", &priorRef)
	head := shellReattestationReceipt(next)
	b, _ := Encode(head)
	path := shellReattestationPath(base.Identity)
	writeFixture(t, root, path, b)
	return root, i18n.GlossaryArchiveReference{Path: path, SHA256: digest(priorPointer)}, priorRef, next
}

func TestHistoricalShellReattestationContext(t *testing.T) {
	root, ref, old, current := historicalReattestationFixture(t)
	paths := []string{ref.Path, old.Path, shellReattestationReceipt(current).Path, current.BaseReceipt.Path}
	before := map[string][]byte{}
	for _, p := range paths {
		var err error
		before[p], err = readRegular(root, p)
		if err != nil {
			t.Fatal(err)
		}
	}
	b, err := readHistoricalLanguageContext(root, "zh-CN", ref)
	want, _ := Encode(old)
	if err != nil || !bytes.Equal(b, want) || digest(b) != ref.SHA256 || bytes.Equal(b, before[ref.Path]) {
		t.Fatal("did not prove exact old pointer bytes through immutable previous lineage", err)
	}
	for p, original := range before {
		after, err := readRegular(root, p)
		if err != nil || !bytes.Equal(after, original) {
			t.Fatal("historical proof mutated filesystem evidence", p, err)
		}
	}
}

func TestHistoricalShellReattestationContextFailClosed(t *testing.T) {
	for _, name := range []string{"missing-head", "malformed-head", "noncanonical-head", "missing-base", "missing-ancestor", "corrupt-ancestor", "wrong-base", "wrong-package", "wrong-representation", "wrong-base-pointer", "invalid-delta", "disconnected-ancestor", "wrong-frozen-sha", "unrelated-path", "pending"} {
		t.Run(name, func(t *testing.T) {
			root, ref, prior, head := historicalReattestationFixture(t)
			reseal := false
			switch name {
			case "missing-head":
				if err := os.Remove(pathJoin(root, ref.Path)); err != nil {
					t.Fatal(err)
				}
			case "malformed-head":
				writeFixture(t, root, ref.Path, []byte("{invalid"))
			case "noncanonical-head":
				b, _ := readRegular(root, ref.Path)
				writeFixture(t, root, ref.Path, append(b, '\n'))
			case "missing-base", "missing-ancestor":
				path := prior.Path
				if name == "missing-base" {
					path = head.BaseReceipt.Path
				}
				if err := os.Remove(pathJoin(root, path)); err != nil {
					t.Fatal(err)
				}
			case "corrupt-ancestor":
				writeFixture(t, root, prior.Path, []byte("changed historical receipt"))
			case "wrong-base":
				head.BaseIdentity = digest([]byte("different base"))
				reseal = true
			case "wrong-package":
				head.Basis.Package.ID = "unrelated-package"
				reseal = true
			case "wrong-representation":
				head.Representation.Identity = digest([]byte("different topology"))
				reseal = true
			case "wrong-base-pointer":
				head.BasePointer.SHA256 = digest([]byte("different base pointer"))
				reseal = true
			case "invalid-delta":
				head.Changes = nil
				reseal = true
			case "disconnected-ancestor":
				head.Previous = nil // Old receipt still exists, but is an orphan.
				reseal = true
			case "wrong-frozen-sha":
				ref.SHA256 = digest([]byte("unproven historical pointer"))
			case "unrelated-path":
				ref.Path = "data/synthetic-unrelated/current.json"
			case "pending":
				writeFixture(t, root, ShellRepresentationReattestationPending, []byte("pending publication"))
			}
			if reseal {
				head.Identity = ""
				head.Identity = identity(*head)
				b, _ := Encode(head)
				writeFixture(t, root, shellReattestationReceipt(head).Path, b)
				p, _ := Encode(shellReattestationReceipt(head))
				writeFixture(t, root, ref.Path, p)
			}
			if _, err := readHistoricalLanguageContext(root, "zh-CN", ref); err == nil {
				t.Fatal("unproven historical context accepted")
			}
		})
	}
}

func TestSurface009HistoricalRepresentationEvidenceReadonly(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE009_READONLY") != "1" {
		t.Skip("explicit Surface009 readonly historical provenance proof")
	}
	root := repositoryRoot(t)
	var a i18n.CurrentTranslationAuthorization
	b, err := readRegular(root, surface009HistoricalCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(b, &a); err != nil {
		t.Fatal(err)
	}
	path := shellReattestationPath("1c80e2c83c4225b1bea8834a92e77e5340f01cab1166fa67b4046cb07f2c096d")
	var bound i18n.GlossaryArchiveReference
	for _, ref := range a.Historical.References {
		if ref.Path == path {
			bound = ref
		}
	}
	if bound.SHA256 != "387cb88adfafaa5585ec04e670eab64eb078fe157947c029f0741b7cd4a548bd" {
		t.Fatal("unexpected historical checkpoint binding", bound)
	}
	frozen, err := readHistoricalLanguageContext(root, "zh-CN", bound)
	if err != nil || digest(frozen) != bound.SHA256 {
		t.Fatal("exact checkpoint context could not be proved", err)
	}
	var old Reference
	if err := StrictJSON(frozen, &old); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range a.Historical.References {
		found = found || (ref.Path == old.Path && ref.SHA256 == old.SHA256)
	}
	if !found {
		t.Fatal("resolved old receipt not sealed in checkpoint", old)
	}
	current, err := readRegular(root, path)
	if err != nil || bytes.Equal(current, frozen) {
		t.Fatal("current successor was substituted for historical context", err)
	}
	t.Logf("CHECKPOINT_BINDING=%s HISTORICAL_RECEIPT=%s CURRENT_POINTER_SHA=%s", bound.SHA256, old.Path, digest(current))
}

// A successful historical proof cannot make an old machine-authority epoch
// current. Keep this diagnosis separate from the full selection proof, which
// must continue to FAIL until the canonical current gate actually passes.
func TestSurface009CurrentAuthorizationReadonlyDiagnosis(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE009_READONLY") != "1" {
		t.Skip("explicit Surface009 readonly checkpoint diagnosis")
	}
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	var sealed i18n.CurrentTranslationAuthorization
	b, err := readRegular(root, surface009HistoricalCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(b, &sealed); err != nil {
		t.Fatal(err)
	}
	c, err := newClosureValidation(root).packageCatalog(sealed.Package)
	if err != nil {
		t.Fatal(err)
	}
	current, err := i18n.AssessCurrentTranslation(root, c, sealed.Locale, sealed.Historical.Finalization.SnapshotID)
	if err != nil {
		t.Fatal("current assessment after exact historical integrity proof", err)
	}
	var oldMap, currentMap map[string]any
	if err := json.Unmarshal(b, &oldMap); err != nil {
		t.Fatal(err)
	}
	now, _ := Encode(current)
	if err := json.Unmarshal(now, &currentMap); err != nil {
		t.Fatal(err)
	}
	for _, diff := range exactScopeDifferences(oldMap, currentMap, "authorization") {
		t.Logf("CURRENT_AUTHORIZATION_DIFF=%s OLD=%v CURRENT=%v", diff.Field, diff.Old, diff.Current)
	}
	t.Logf("CURRENT_ASSESSMENT compatible=%d affected=%d stale=%d unknown=%d", current.Compatible, current.Affected, current.Stale, current.Unknown)
	if _, err := i18n.CheckCurrentTranslationAuthorization(root, c, surface009HistoricalCheckpoint); err != nil {
		t.Logf("CURRENT_AUTHORIZATION_GATE_REJECTED=%v; no new checkpoint published", err)
	}
}
