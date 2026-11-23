package i18n

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestComposedRepresentationImpactExactSet(t *testing.T) {
	root, c, _, plan, _, _ := authorizationMachineFixture(t)
	resolver := c.ReplacementResolver
	c.ReplacementResolver = func(root string, c *Catalog, ref GlossaryArchiveReference) (*TranslationUnitReplacementResolution, error) {
		r, err := resolver(root, c, ref)
		if err == nil {
			r.ExactImpact = true
		}
		return r, err
	}
	o := plan.Receipt.Options
	if _, err := prepareMachineReconciliation(root, c, o); err != nil {
		t.Fatal("valid exact impact", err)
	}
	b, err := readSnapshotReferencedFile(root, o.Impact.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old-id", "current-id", "source-path", "source-sha", "missing", "extra", "not-required"} {
		t.Run(name, func(t *testing.T) {
			var impact representationImpact
			if err := json.Unmarshal(b, &impact); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "old-id":
				impact.Units[0].OldUnitID = strings.Repeat("0", 64)
			case "current-id":
				impact.Units[0].CurrentUnitID = strings.Repeat("0", 64)
			case "source-path":
				impact.Units[0].SourcePath += ".other"
			case "source-sha":
				impact.Units[0].SourceSHA256 = strings.Repeat("0", 64)
			case "missing":
				impact.Units = impact.Units[1:]
			case "extra":
				u := impact.Units[0]
				u.CurrentUnitID = strings.Repeat("0", 64)
				impact.Units = append(impact.Units, u)
			case "not-required":
				impact.Units[0].Labels["representation_reconciliation_required"] = false
			}
			bad := mustJSON(impact)
			writeSnapshotSource(t, root, "engineering/bad-impact.json", bad)
			options := o
			options.Impact = GlossaryArchiveReference{Path: "engineering/bad-impact.json", SHA256: sum(bad)}
			if _, err := prepareMachineReconciliation(root, c, options); err == nil || !strings.Contains(err.Error(), "formal impact") {
				t.Fatal("nonexact composed impact accepted", err)
			}
		})
	}
}
