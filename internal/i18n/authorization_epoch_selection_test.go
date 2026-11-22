package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// Count actual current Unit assessments, independently of immutable epoch and
// filesystem guards. The representation and authority bytes stay unchanged.
type epochSelectionAdapter struct {
	futureCardAdapter
	pairs     *int
	failure   *string
	afterPair func()
}

func (a epochSelectionAdapter) ReattestationAuthority(locale string) (string, error) {
	if *a.failure == "unknown" {
		return "", fmt.Errorf("unknown current adapter")
	}
	return a.futureCardAdapter.ReattestationAuthority(locale)
}
func (a epochSelectionAdapter) Validate(candidate []byte, g *Glossary) error {
	if *a.failure == "affected" {
		return fmt.Errorf("current validator rejects candidate")
	}
	return a.futureCardAdapter.Validate(candidate, g)
}

func (a epochSelectionAdapter) GlossaryVisiblePair(candidate []byte) (string, string, error) {
	(*a.pairs)++
	if a.afterPair != nil {
		a.afterPair()
	}
	return a.futureCardAdapter.GlossaryVisiblePair(candidate)
}

func TestCurrentAuthorizationEpochSelectionSingleAssessment(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, c, _, snapshot := checkpointFixture(t)
	a, path, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		old := *a
		old.Units = append([]CurrentTranslationAssessmentUnit(nil), a.Units...)
		old.Units[0].AuthoritySHA = sum([]byte(fmt.Sprintf("old authority %d", i)))
		publishEnrichmentEpoch(t, root, old)
	}
	pairs := 0
	failure := ""
	install := func(after func()) {
		for i := range c.Adapted {
			adapter := c.Adapted[i].Adapter
			if old, ok := adapter.(epochSelectionAdapter); ok {
				adapter = old.futureCardAdapter
			}
			wrapped := epochSelectionAdapter{adapter.(futureCardAdapter), &pairs, &failure, nil}
			if i == len(c.Adapted)-1 {
				wrapped.afterPair = after
			}
			c.Adapted[i].Adapter = wrapped
			c.TranslationPackages[0].Units[i].Adapter = wrapped
		}
	}
	install(nil)
	want, err := CheckCurrentTranslationAuthorization(root, c, path)
	if err != nil {
		t.Fatal(err)
	}
	pairs = 0
	got, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil || !reflect.DeepEqual(got, want) || !bytes.Equal(mustJSON(got), mustJSON(want)) {
		t.Fatal("selection differs from independent epoch verification", err)
	}
	if pairs != len(a.Units) {
		t.Fatalf("current assessment repeated across 5 epochs: Unit assessments=%d want=%d", pairs, len(a.Units))
	}
	for _, state := range []string{"affected", "unknown"} {
		t.Run(state, func(t *testing.T) {
			failure = state
			defer func() { failure = "" }()
			if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err == nil {
				t.Fatal("non-compatible current state authorized", state)
			}
		})
	}
	// Neither another call nor an outer pure-byte memoization scope may retain
	// current eligibility. Changed physical evidence must be read again.
	for label, p := range map[string]string{"source": a.Units[0].Snapshot.SourcePath, "candidate": a.Units[0].Snapshot.CandidatePath, "history": a.Historical.Finalization.QCResults[0].Path, "review": a.UnifiedReview.Path} {
		t.Run(label, func(t *testing.T) {
			original := mustReadAuthorizationFixture(t, root, p)
			defer writeSnapshotSource(t, root, p, original)
			writeSnapshotSource(t, root, p, []byte("changed evidence\n"))
			if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err == nil {
				t.Fatal("new invocation accepted changed dependency")
			}
		})
	}
	t.Run("symlink", func(t *testing.T) {
		p := a.Units[0].Snapshot.CandidatePath
		original := mustReadAuthorizationFixture(t, root, p)
		defer writeSnapshotSource(t, root, p, original)
		full := filepath.Join(root, p)
		if err := os.Remove(full); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "same-bytes")
		if err := os.WriteFile(target, original, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
		if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err == nil {
			t.Fatal("symlink accepted")
		}
		if err := os.Remove(full); err != nil {
			t.Fatal(err)
		}
	})
	// A non-current epoch's corrupt historical evidence cannot be concealed by
	// the valid epoch, nor can an unknown inventory member be silently skipped.
	t.Run("unknown-member", func(t *testing.T) {
		p := filepath.Join(root, filepath.Dir(path), "unknown.json")
		if err := os.WriteFile(p, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(p)
		if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err == nil {
			t.Fatal("unknown sealed epoch accepted")
		}
	})
	t.Run("changed-before-return", func(t *testing.T) {
		p := a.Units[0].Snapshot.CandidatePath
		original := mustReadAuthorizationFixture(t, root, p)
		defer writeSnapshotSource(t, root, p, original)
		install(func() { writeSnapshotSource(t, root, p, append(bytes.Clone(original), '\n')) })
		defer install(nil)
		if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err == nil {
			t.Fatal("shared assessment concealed mid-invocation evidence drift")
		}
	})
	install(nil)
	pairs = 0
	if _, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot); err != nil {
		t.Fatal("restored exact world", err)
	}
	if pairs != len(a.Units) {
		t.Fatal("assessment reused across invocations", pairs)
	}
}

func TestCurrentAuthorizationEpochAssessmentExitGuards(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	a, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := prepareCurrentTranslationAssessment(root, c, "zh-CN", a.Historical, map[string]*machineSelection{})
	if err != nil {
		t.Fatal(err)
	}
	sealed := map[string]bool{}
	for _, r := range a.Historical.References {
		sealed[r.Path] = true
	}
	extra := 0
	for _, r := range prepared.historical.proof.References {
		if sealed[r.Path] {
			continue
		}
		extra++
		t.Run(filepath.Base(r.Path), func(t *testing.T) {
			original := mustReadAuthorizationFixture(t, root, r.Path)
			defer writeSnapshotSource(t, root, r.Path, original)
			writeSnapshotSource(t, root, r.Path, append(bytes.Clone(original), '\n'))
			if err := prepared.verify(root, c); err == nil {
				t.Fatal("exit guard lost ephemeral invocation dependency", r.Path)
			}
		})
	}
	if extra == 0 {
		t.Fatal("fixture must include consumer-only import/archive refs")
	}
	if err := prepared.verify(root, c); err != nil {
		t.Fatal("restored exact proof", err)
	}
}
