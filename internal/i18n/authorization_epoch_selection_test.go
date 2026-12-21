package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

// A campaign reads the exact accepted language proof for the latest selected
// candidates. Earlier Snapshot histories do not add current assessments.
func TestCampaignProgressSuccessiveAcceptedSelections(t *testing.T) {
	root, c, ids, snapshot := checkpointFixture(t)
	defer contentidentity.BeginMemoization()()
	unsealed, err := BuildTranslationUnitProgress(root, c, "zh-CN", true)
	if err != nil || unsealed.Authorization == nil || unsealed.Passed != len(ids) || unsealed.Canonical || !strings.HasSuffix(unsealed.AuthorizationEvidence.Path, "/finalization.json") {
		t.Fatal("accepted unsealed original A not available for planning", err)
	}
	first, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	pairs := 0
	failure := ""
	install := func() {
		for i := range c.Adapted {
			old := c.Adapted[i].Adapter
			if wrapped, ok := old.(epochSelectionAdapter); ok {
				old = wrapped.futureCardAdapter
			}
			adapter := epochSelectionAdapter{old.(futureCardAdapter), &pairs, &failure, nil}
			c.Adapted[i].Adapter = adapter
			c.TranslationPackages[0].Units[i].Adapter = adapter
		}
	}
	copyBundleAuthority(t, root, qualityCheckReviewerAuthorityPaths)
	install()
	for i := 0; i < 3; i++ {
		if i > 0 {
			previous := snapshot
			snapshot = fmt.Sprintf("checkpoint-campaign-%d", i)
			if _, _, err := CreateQualityCheckCandidateSnapshot(root, c, QualityCheckSnapshotOptions{Locale: "zh-CN", SnapshotID: snapshot, PreviousSnapshotID: previous, FullRereview: true}); err != nil {
				t.Fatal(err)
			}
			bundle, _, err := ExportQualityCheckReviewerBundle(root, c, QualityCheckReviewerBundleOptions{Locale: "zh-CN", SnapshotID: snapshot, FullRereview: true})
			if err != nil {
				t.Fatal(err)
			}
			o := QualityCheckRecordJudgmentsOptions{Locale: "zh-CN", SnapshotID: snapshot, FullRereview: true, ReviewerSession: "engineering-fixture", ReviewerBundle: bundle}
			for _, id := range ids {
				o.Judgments = append(o.Judgments, QualityCheckJudgment{UnitID: id, Rating: "A"})
			}
			if _, err := RecordQualityCheckJudgments(root, c, o); err != nil {
				t.Fatal(err)
			}
			if _, _, err := FinalizeQualityCheck(root, c, QualityCheckFinalizeOptions{Locale: "zh-CN", SnapshotID: snapshot}); err != nil {
				t.Fatal(err)
			}
			if _, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot, true); err != nil {
				t.Fatal(err)
			}
		}
		pairs = 0
		p, err := BuildTranslationUnitProgress(root, c, "zh-CN", true)
		if err != nil || p.Passed != len(ids) || p.Authorization == nil || p.Authorization.Historical.Finalization.SnapshotID != snapshot || p.Canonical != (i > 0) || pairs != len(ids) {
			t.Fatalf("epoch %d: progress=%+v pairs=%d err=%v", i, p, pairs, err)
		}
		t.Logf("current Snapshot=%s history epochs=%d current language assessments=%d", snapshot, i+1, pairs)
		if i == 0 {
			installCheckpointTargets(t, root, c, first)
			if _, _, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot, true); err != nil {
				t.Fatal(err)
			}
		}
		pairs = 0
		f, _, err := RequireCurrentCanonicalQualityCheck(root, "zh-CN", c)
		if err != nil || f.SnapshotID != snapshot || pairs != len(ids) {
			t.Fatalf("canonical current scope reused unrelated assessment: %d %v", pairs, err)
		}
		t.Logf("current canonical assessments=%d", pairs)
	}
	// Re-identifying a receipt with an illegal installation inventory must
	// not turn that evidence into a pending or unrelated historical epoch.
	checked, err := FindCurrentTranslationAuthorization(root, c, "zh-CN", snapshot)
	if err != nil || len(checked.Canonical) != len(ids) {
		t.Fatal("canonical fixture", err)
	}
	forged := *checked
	forged.Canonical = append([]GlossaryArchiveReference(nil), checked.Canonical...)
	forged.Canonical[0].Path = "locales/zh-CN/candidates/foreign.article"
	forgedPath, _ := publishEnrichmentEpoch(t, root, forged)
	if _, err := BuildTranslationUnitProgress(root, c, "zh-CN", true); err == nil {
		t.Fatal("illegal canonical inventory accepted by plan")
	}
	if _, _, err := RequireCurrentCanonicalQualityCheck(root, "zh-CN", c); err == nil {
		t.Fatal("illegal canonical inventory accepted by delivery")
	}
	if err := os.Remove(filepath.Join(root, forgedPath)); err != nil {
		t.Fatal(err)
	}
	// This glossary invalidates exactly one selected, previously accepted Unit.
	checkpointGlossary(t, root, "preferred:\n  apple: 苹果\n", "campaign-affected-review")
	p, err := BuildTranslationUnitProgress(root, c, "zh-CN", true)
	if err != nil || p.Passed != 2 || p.Stale != 1 || p.Authorization.Affected != 1 || p.Canonical {
		t.Fatalf("affected work: %+v %v", p, err)
	}
	if _, _, err := RequireCurrentCanonicalQualityCheck(root, "zh-CN", c); err == nil {
		t.Fatal("affected language authorized canonical delivery")
	}
	// Receipt integrity is still checked on discovery, even for a skipped epoch.
	path := CurrentTranslationAuthorizationPath(first)
	b := mustReadAuthorizationFixture(t, root, path)
	writeSnapshotSource(t, root, path, append(b, []byte("invalid")...))
	if _, err := BuildTranslationUnitProgress(root, c, "zh-CN", true); err == nil {
		t.Fatal("invalid receipt inventory accepted")
	}
}
