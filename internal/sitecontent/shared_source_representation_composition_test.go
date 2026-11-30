package sitecontent

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestSharedSourceRepresentationComposition(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	// The accepted closure deliberately predates the source successor. A consumed
	// source-delta Generation alone must not advance that accepted baseline.
	root, closure, _, _ := sharedRepresentationFixture(t)
	oldRaw := mustSharedFixtureBytes(t, root, sharedTranslationPath)
	at := bytes.LastIndex(oldRaw, []byte("</main>"))
	body := append(bytes.Clone(oldRaw[:at]), []byte("<section><h2>Support &amp; operating costs</h2></section>\n")...)
	body = append(body, oldRaw[at:]...)
	bodyRef := Reference{"data/composed-source.html", digest(body)}
	writeFixture(t, root, bodyRef.Path, body)
	proposal := StructuredSourceProposal{Schema: StructuredSourceSuccessorSchema, Package: "site-v2-shell", Previous: Reference{sharedTranslationPath, digest(oldRaw)}, Body: bodyRef, InsertAt: at}
	proposalRef := landSharedReattestationFixture(t, root, "tmp/composed-source.json", proposal)
	source, err := BuildStructuredSourceSuccessor(root, proposalRef)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = AdoptStructuredSourceSuccessor(root, proposalRef, source.BaseIdentity); err != nil {
		t.Fatal(err)
	}
	sourceRef, err := ReferenceFile(root, StructuredSourceSuccessorPath(source))
	if err != nil {
		t.Fatal(err)
	}
	corpus := mustSharedFixtureBytes(t, root, i18n.GlossaryCorpusPath)
	if _, err = AdoptCorpusProjection(root, digest(corpus), true); err != nil {
		t.Fatal(err)
	}
	review, _, err := i18n.ExportUnifiedGlossaryBundle(root, sharedFixtureLocale, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = i18n.RecordUnifiedGlossaryReview(root, review, "composition-source-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	consume := func() Reference {
		t.Helper()
		zip, m, err := ExportStructuredAssets(root, sharedFixtureLocale)
		if err != nil {
			t.Fatal(err)
		}
		output := StructuredOutput{Schema: StructuredSchema, BundleSHA: m.Identity, Outputs: []StructuredTarget{}}
		for _, path := range m.Plan.Expected {
			for _, a := range m.Plan.Assets {
				if a.TargetPath != path {
					continue
				}
				if a.Document == nil {
					t.Fatal("unexpected non-document output")
				}
				target := StructuredTarget{Path: path, Slots: []Target{}}
				carried := map[string]bool{}
				for _, v := range a.CarriedSlots {
					carried[v.ID] = true
				}
				for _, u := range a.Document.Units {
					if !carried[u.ID] {
						target.Slots = append(target.Slots, Target{ID: u.ID, Text: u.Source})
					}
				}
				output.Outputs = append(output.Outputs, target)
			}
		}
		encoded, _ := Encode(output)
		_, path, err := ImportStructuredAssets(root, zip, encoded, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-11-22T00:00:00Z"})
		if err != nil {
			t.Fatal(err)
		}
		ref, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}
	generation := consume()
	old, err := sharedOwnerSource(source.Current, body)
	if err != nil {
		t.Fatal(err)
	}
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: source.Package, AssetID: "source:" + sharedTranslationPath, Path: sharedTranslationPath, SourceSHA: digest(body), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedProseConnectiveRule, Slots: connectiveIDs(old)}
	request := landSharedReattestationFixture(t, root, "tmp/composition-request.json", q)
	plan, err := PlanSharedStructuredRepresentation(root, request)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ref := range plan.Authority.SourceAuthority {
		if ref == sourceRef {
			found = true
		}
	}
	if !found {
		t.Fatal("shared receipt omitted exact source authority")
	}
	input := landSharedReattestationFixture(t, root, "tmp/composition-plan.json", plan)
	if _, err := ApplySharedStructuredRepresentation(root, input, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	p, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal("same-asset composition", err)
	}
	var asset StructuredAsset
	for _, a := range p.Assets {
		if a.ID == q.AssetID {
			asset = a
		}
	}
	x := asset.Assessment
	if x == nil || x.Classification != "affected" || x.Reason != "explicit shared structured representation successor requires fresh language generation" || x.RepresentationSuccessor == nil || *x.RepresentationSuccessor != plan.Receipt || x.SourceSuccessor != nil || asset.State != "generation-required" || len(asset.CarriedSlots) != 0 || !reflect.DeepEqual(p.Expected, []string{asset.TargetPath}) {
		t.Fatal("single complete fresh representation obligation", asset, p.Expected)
	}
	if bytes.Equal(body, oldRaw) || reflect.DeepEqual(source.Current, *asset.Document) {
		t.Fatal("fixture did not reproduce source plus representation evolution")
	}
	baseline, err := newClosureValidation(root).historicalStructuredClosure(root, closure, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	var baselineDoc Document
	for _, g := range baseline.Generations {
		for _, a := range g.Plan.Assets {
			if a.ID == q.AssetID {
				baselineDoc = *a.Document
			}
		}
	}
	if err := sharedSourceRepresentationComposition(root, plan.Authority, baselineDoc, oldRaw, true, successorValidation(root, nil)); err != nil {
		t.Fatal(err)
	}
	// Reject incomplete/foreign proofs even independently of the outer receipt's
	// identity check. The helper never infers authority from body/path similarity.
	for _, name := range []string{"missing-source", "duplicate-source", "wrong-package", "wrong-path", "wrong-body", "wrong-source-basis", "unrelated-baseline"} {
		t.Run(name, func(t *testing.T) {
			r := plan.Authority
			r.SourceAuthority = append([]Reference{}, r.SourceAuthority...)
			d := baselineDoc
			switch name {
			case "missing-source":
				for i, ref := range r.SourceAuthority {
					if ref == sourceRef {
						r.SourceAuthority = append(r.SourceAuthority[:i], r.SourceAuthority[i+1:]...)
						break
					}
				}
			case "duplicate-source":
				r.SourceAuthority = append(r.SourceAuthority, sourceRef)
			case "wrong-package":
				r.Request.Package = "learn-docs-v1"
			case "wrong-path":
				r.Request.Path = "_content/index.md"
			case "wrong-body":
				r.Request.SourceSHA = strings.Repeat("0", 64)
			case "wrong-source-basis":
				r.Old.Page = new(Document)
				*r.Old.Page = *plan.Authority.Old.Page
				r.Old.Page.Route = "/foreign/"
			case "unrelated-baseline":
				d.Route = "/unrelated/"
			}
			if err := sharedSourceRepresentationComposition(root, r, d, oldRaw, true, successorValidation(root, nil)); err == nil {
				t.Fatal("invalid composition accepted")
			}
		})
	}
	sourceHead := structuredSourceCurrent(sharedTranslationPath)
	sharedHead := sharedRepresentationHead(q.Package, q.AssetID)
	for _, name := range []string{"body-tamper", "missing-source-selector", "wrong-source-selector", "source-receipt-tamper", "shared-head-not-current", "shared-stale"} {
		t.Run(name, func(t *testing.T) {
			path := bodyRef.Path
			replacement := append(bytes.Clone(body), ' ')
			switch name {
			case "missing-source-selector":
				path = sourceHead
				replacement = nil
			case "wrong-source-selector":
				path = sourceHead
				replacement = []byte(`{"path":"data/foreign.json","sha256":"` + strings.Repeat("0", 64) + `"}`)
			case "source-receipt-tamper":
				path = sourceRef.Path
				replacement = []byte("{}\n")
			case "shared-head-not-current":
				path = sharedHead
				replacement = []byte(`{"path":"data/foreign.json","sha256":"` + strings.Repeat("0", 64) + `"}`)
			case "shared-stale":
				path = "internal/sitecontent/shared_source_identity.go"
				replacement = append(mustSharedFixtureBytes(t, root, path), []byte("\n// drift\n")...)
			}
			saved := mustSharedFixtureBytes(t, root, path)
			defer writeFixture(t, root, path, saved)
			if replacement == nil {
				if err := os.Remove(pathJoin(root, path)); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFixture(t, root, path, replacement)
			}
			if _, err := PlanStructuredAssets(root, sharedFixtureLocale); err == nil {
				t.Fatal("current composition drift accepted")
			}
		})
	}
	// Frozen validation must consume the new archived source, with the original
	// accepted baseline and a single RepresentationSuccessor, not a fake carry.
	fresh := consume()
	if _, _, _, err := newClosureValidation(root).historicalStructuredGeneration(root, fresh); err != nil {
		t.Fatal("historical composed assessment", err)
	}
	// Historical event validation must not depend on today's mutable selectors.
	t.Run("historical-selectors-independent", func(t *testing.T) {
		for _, path := range []string{sourceHead, sharedHead} {
			saved := mustSharedFixtureBytes(t, root, path)
			defer writeFixture(t, root, path, saved)
			if err := os.Remove(pathJoin(root, path)); err != nil {
				t.Fatal(err)
			}
		}
		var previous StructuredAsset
		for _, g := range baseline.Generations {
			for _, a := range g.Plan.Assets {
				if a.ID == q.AssetID {
					previous = a
				}
			}
		}
		matched, err := newClosureValidation(root).sharedRepresentationAssessment(root, asset, previous, oldRaw, body, false)
		if err != nil || !matched {
			t.Fatal("historical exact composition unexpectedly uses current selectors", err)
		}
		if matched, err := newClosureValidation(root).sharedRepresentationAssessment(root, asset, previous, oldRaw, body, true); err == nil && matched {
			t.Fatal("missing current selectors accepted")
		}
		if matched, err := newClosureValidation(root).sharedRepresentationAssessment(root, asset, previous, oldRaw, append(bytes.Clone(body), ' '), false); err == nil && matched {
			t.Fatal("wrong frozen current source accepted")
		}
	})
	// Mutually exclusive assessment fields remain a hard invariant.
	r, _, fs, err := readStructuredGeneration(root, fresh)
	if err != nil {
		t.Fatal(err)
	}
	for i := range r.Plan.Assets {
		a := &r.Plan.Assets[i]
		if a.ID == q.AssetID {
			a.Assessment.SourceSuccessor = &sourceRef
			a.Assessment.Identity = ""
			a.Assessment.Identity = identity(*a.Assessment)
		}
	}
	if err := newClosureValidation(root).verifyFrozenStructuredDelta(root, r, fs); err == nil {
		t.Fatal("dual authority assessment accepted")
	}
}
