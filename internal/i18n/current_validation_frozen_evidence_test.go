package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCurrentValidationReopenConsumesFrozenEvidence(t *testing.T) {
	root, c, o, _ := currentValidationFixture(t)
	raw, err := readCurrentValidationEvidence(root, o.Evidence)
	if err != nil {
		t.Fatal(err)
	}
	// The explicit import source is outside the synthetic repository and can
	// disappear before any downstream consumer sees the recorded receipt.
	o.Evidence.Path = filepath.Join(t.TempDir(), "assessment.json")
	if err := os.WriteFile(o.Evidence.Path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	r, _, err := RecordQualityCheckSurfaceReopen(root, c, QualityCheckSurfaceReopenOptions{AuthoritySource: CurrentValidationAuthority, Locale: o.Locale, ReopenID: o.ReopenID, PreviousSnapshotID: o.PreviousSnapshotID, CurrentValidation: &o})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(o.Evidence.Path); err != nil {
		t.Fatal(err)
	}
	if err := verifyCurrentValidationReopen(root, c, r, true); err != nil {
		t.Fatal("recorded current authority depends on deleted import source", err)
	}
	if _, err := CheckQualityCheckSurfaceReopen(root, c, o.Locale, o.ReopenID); err != nil {
		t.Fatal("recorded receipt consumer rejected frozen evidence", err)
	}
	// Creating new authority still requires an explicit regular evidence file.
	fresh := o
	fresh.ReopenID = "another-current-validation-reopen"
	if _, _, err := InspectCurrentValidationReopen(root, c, fresh); err == nil || !strings.Contains(err.Error(), "regular re-attestation evidence required") {
		t.Fatal("inspection accepted missing import source", err)
	}
	for _, mode := range []string{"frozen-json", "evidence-sha", "evidence-path", "identity", "package", "strict-json", "snapshot", "finding"} {
		t.Run(mode, func(t *testing.T) {
			var bad QualityCheckSurfaceReopen
			if err := json.Unmarshal(currentValidationReopenBytes(r), &bad); err != nil {
				t.Fatal(err)
			}
			a := bad.CurrentValidation
			switch mode {
			case "frozen-json":
				a.EvidenceJSON += " "
			case "evidence-sha":
				a.Evidence.SHA256 = sum([]byte("wrong evidence"))
			case "evidence-path":
				a.Evidence.Path = ""
			case "identity":
				a.AssessmentIdentity = sum([]byte("wrong assessment"))
			case "package":
				a.Package = "another-package"
			case "strict-json":
				a.EvidenceJSON = strings.TrimSuffix(strings.TrimSpace(a.EvidenceJSON), "}") + ",\"unknown_field\":true}"
				a.Evidence.SHA256 = sum([]byte(a.EvidenceJSON))
			case "snapshot":
				bad.PreviousSnapshotID = "another-snapshot"
			case "finding":
				a.Findings[0].Reason = "different finding"
				bad.Units[0].Finding = currentValidationFinding(a.Findings[0])
			}
			// Do not let the outer receipt hash mask the specific inner checks.
			a.Identity = currentValidationReopenIdentity(&bad)
			if err := verifyCurrentValidationReopen(root, c, &bad, true); err == nil {
				t.Fatal("changed frozen authority accepted", mode)
			}
		})
	}
	t.Run("current-finding-drift", func(t *testing.T) {
		binding := c.Adapted[0]
		changed := binding
		a := binding.Adapter.(validationReopenAdapter)
		a.enabled = false
		changed.Adapter = a
		c.Adapted[0], c.TranslationPackages[0].Units[0] = changed, changed
		defer func() { c.Adapted[0], c.TranslationPackages[0].Units[0] = binding, binding }()
		if err := verifyCurrentValidationReopen(root, c, r, true); err == nil || !strings.Contains(err.Error(), "current re-attestation changed") {
			t.Fatal("changed current validator finding accepted or wrong failure", err)
		}
	})
}
