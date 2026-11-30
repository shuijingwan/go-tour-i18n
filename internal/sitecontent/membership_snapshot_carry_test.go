package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Preserve the actual Page codec and frozen provenance readers while simulating
// an active validator which now rejects only the old prose of one exact Unit.
type membershipCarryValidationAdapter struct{ PageAdapter }

func (a membershipCarryValidationAdapter) Validate(b []byte, g *i18n.Glossary) error {
	if err := a.PageAdapter.Validate(b, g); err != nil {
		return err
	}
	if bytes.Contains(b, []byte("Read this message.")) {
		return fmt.Errorf("synthetic current validation finding in old prose")
	}
	return nil
}

func TestSnapshotMembershipPerUnitCarry(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	f, options, historical, batch := membershipRevisionSnapshotFixture(t)
	root, c := f.root, f.current
	installValidator := func(id string) func() {
		t.Helper()
		savedAdapted := append([]i18n.AdaptedTranslationUnit(nil), c.Adapted...)
		savedCurrent := append([]i18n.TranslationPackageDescriptor(nil), c.TranslationPackages...)
		savedHistory := append([]i18n.TranslationPackageDescriptor(nil), c.HistoricalTranslationPackages...)
		wrap := func(units []i18n.AdaptedTranslationUnit) []i18n.AdaptedTranslationUnit {
			out := append([]i18n.AdaptedTranslationUnit(nil), units...)
			for i := range out {
				if out[i].Unit.ID == id {
					out[i].Adapter = membershipCarryValidationAdapter{out[i].Adapter.(PageAdapter)}
				}
			}
			return out
		}
		c.Adapted = wrap(c.Adapted)
		for i := range c.TranslationPackages {
			c.TranslationPackages[i].Units = wrap(c.TranslationPackages[i].Units)
		}
		for i := range c.HistoricalTranslationPackages {
			c.HistoricalTranslationPackages[i].Units = wrap(c.HistoricalTranslationPackages[i].Units)
		}
		return func() {
			c.Adapted = savedAdapted
			c.TranslationPackages = savedCurrent
			c.HistoricalTranslationPackages = savedHistory
		}
	}
	restore := installValidator(f.ids[0])
	defer restore()
	h, err := i18n.HistoricalTranslationPackageCatalog(c, f.membership.Predecessors[0].Package, f.membership.Predecessors[0].Authority)
	if err != nil {
		t.Fatal(err)
	}
	a, err := i18n.AssessCurrentTranslation(root, h, "zh-CN", f.finals[0].SnapshotID)
	if err != nil || a.Affected != 1 || a.Compatible != 48 || a.Units[0].Validation != "failed" {
		t.Fatalf("fresh predecessor assessment: %+v %v", a, err)
	}
	if _, err := i18n.RequireCurrentTranslationAuthorization(root, h, "zh-CN", f.finals[0].SnapshotID); err == nil {
		t.Fatal("whole Ready authorization unexpectedly weakened")
	}
	s, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, options)
	if err != nil {
		t.Fatal("authorized replacement must not require old candidate Ready", err)
	}
	if s.CurrentReattestation != nil || s.UnitCount != 51 {
		t.Fatal("successor acquired predecessor authorization", s)
	}
	for i, u := range s.Units {
		if i < 5 && u.SelectedBatchID != batch {
			t.Fatal("authorized successor not selected", i)
		}
		if i >= 5 {
			p, j := 0, i
			if i >= 49 {
				p, j = 1, i-49
			}
			if u.CandidateSHA256 != f.finals[p].Units[j].Snapshot.CandidateSHA256 {
				t.Fatal("carry identity changed", i)
			}
		}
	}
	t.Run("unchanged-current-validation-fails", func(t *testing.T) {
		undo := installValidator(f.ids[8])
		defer undo()
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, options); err == nil || !strings.Contains(err.Error(), "carry ineligible") {
			t.Fatalf("unchanged affected old candidate accepted: %v", err)
		}
	})
	t.Run("affected-without-successor", func(t *testing.T) {
		path := filepath.Join(root, "data/retranslation-runs/zh-CN", batch)
		hidden := filepath.Join(filepath.Dir(path), ".withheld-successor")
		if err := os.Rename(path, hidden); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := os.Rename(hidden, path); err != nil {
				t.Fatal(err)
			}
		}()
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, options); err == nil {
			t.Fatal("affected old candidate admitted without its authorized successor")
		}
	})
	t.Run("wrong-current-scope", func(t *testing.T) {
		local := *c
		local.TranslationScope = append([]string(nil), c.TranslationScope[:50]...)
		if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, &local, options); err == nil {
			t.Fatal("incomplete current membership accepted")
		}
	})
	for _, mode := range []string{"wrong-previous-snapshot", "unauthorized-successor", "successor-validation-failed"} {
		t.Run(mode, func(t *testing.T) {
			path := "data/retranslation-runs/zh-CN/" + batch + "/manifest.json"
			if mode == "successor-validation-failed" {
				path = "data/retranslation-runs/zh-CN/" + batch + "/result.json"
			}
			b := mustReadFixture(t, root, path)
			defer writeFixture(t, root, path, b)
			if mode == "successor-validation-failed" {
				var r i18n.RetranslationProcessResult
				if err := json.Unmarshal(b, &r); err != nil {
					t.Fatal(err)
				}
				r.Units[0].Status = "validation_failed"
				r.ValidationPassed--
				r.ValidationFailed++
				b, _ = json.Marshal(r)
			} else {
				var m i18n.RetranslationBatchManifest
				if err := json.Unmarshal(b, &m); err != nil {
					t.Fatal(err)
				}
				for i := range m.Units {
					if mode == "wrong-previous-snapshot" {
						m.Units[i].PreviousSnapshotID = f.finals[1].SnapshotID
					} else {
						m.Units[i].RevisionAuthorizationID = "missing-authority"
					}
				}
				b, _ = json.Marshal(m)
			}
			writeFixture(t, root, path, b)
			if _, err := i18n.PrepareQualityCheckCandidateSnapshot(root, c, options); err == nil {
				t.Fatal("invalid successor accepted", mode)
			}
		})
	}
	for path, b := range historical {
		if !bytes.Equal(mustReadFixture(t, root, path), b) {
			t.Fatal("historical Snapshot mutated", path)
		}
	}
	// Exercise commit-time reassessment as well as the readonly planner.
	if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, options); err != nil {
		t.Fatal("fresh per-Unit commit checks", err)
	}
}
