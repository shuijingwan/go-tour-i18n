package sitecontent

import (
	"bytes"
	"os"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Exercise the Page history consumer called by the second Closure on the
// actual post-Learn/Docs activation checkpoint, without publishing anything.
func TestSurface005SequentialActivationConsumedContext(t *testing.T) {
	if os.Getenv("GO_TOUR_SURFACE005_CONSUMED_CONTEXT") != "1" {
		t.Skip("requires the committed first Surface 005 activation checkpoint")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	const locale = "zh-CN"
	const currentSHA = "01176ad8f090501884901f02d760720785787e26edc13528ed26cce3ebe62b26"
	frozen := i18n.GlossaryArchiveReference{Path: LocalePath(locale), SHA256: "30282d4ed57072dcf87ecba8fab2b9e59ce1bc36feb77ccaed1996756b7e8f6e"}
	current, err := readRegular(root, frozen.Path)
	if err != nil || digest(current) != currentSHA {
		t.Fatal("expected exact first activation bytes", err)
	}

	v := newClosureValidation(root)
	page := Reference{"data/quality-check-snapshots/zh-CN/learn-docs-v1-qc-038/finalization.json", "a053a00d9b7577ee2fc37c61196918b438aef53bb1b3ac802ace1a82a1eb30d2"}
	var final i18n.QualityCheckFinalization
	if err := v.readReference(root, page, &final); err != nil {
		t.Fatal(err)
	}
	catalog, err := v.packageCatalog("learn-docs-v1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.preparePageHistory(catalog, final); err != nil {
		t.Fatal("second Closure consumed predecessor Snapshot", err)
	}
	if v.pageHistoryOwner == nil || v.deps[frozen.Path] != currentSHA || v.historicalContexts[historicalTranslationContextKey{locale, frozen}].read == nil {
		t.Fatal("history and live coverage observations must both be retained")
	}
	if err := v.verify(); err != nil {
		t.Fatal("recheck historical proof and live coverage", err)
	}
	if err := v.bind(Reference(frozen)); err == nil {
		t.Fatal("frozen SHA accepted by strict current reader")
	}

	g, err := reviewedActivationGlobal(root)
	if err != nil {
		t.Fatal(err)
	}
	var state Locale
	if err := StrictJSON(current, &state); err != nil {
		t.Fatal(err)
	}
	for i := range state.Packages {
		if state.Packages[i].Package == "learn-docs-v1" {
			state.Packages[i].Evidence[1].SHA256 = digest([]byte("unproven receipt"))
			state.Packages[i].EvidenceIdentity = identity(state.Packages[i].Evidence)
		}
	}
	withoutLineage, err := Encode(state)
	if err != nil {
		t.Fatal(err)
	}
	wrong := frozen
	wrong.SHA256 = digest([]byte("wrong historical SHA"))
	for _, tc := range []struct {
		name     string
		ref      i18n.GlossaryArchiveReference
		coverage []byte
	}{
		{"illegal-coverage-bytes", frozen, append(bytes.Clone(current), '\n')},
		{"wrong-historical-sha", wrong, current},
		{"no-valid-lineage", frozen, withoutLineage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := v.bindHistoricalContext(historicalTranslationContext{locale, func() ([]byte, error) {
				return readReviewedActivationAncestor(root, locale, tc.ref, g, tc.coverage, map[string]bool{})
			}, tc.ref}); err == nil {
				t.Fatal("historical consumer accepted unproven bytes")
			}
		})
	}
	after, err := readRegular(root, frozen.Path)
	if err != nil || !bytes.Equal(current, after) {
		t.Fatal("readonly test changed coverage", err)
	}
}
