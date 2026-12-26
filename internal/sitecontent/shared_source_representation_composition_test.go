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
				// Installed Go implementation bytes are provenance. Changing
				// the contract still requires explicit re-attestation.
				path = "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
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

// A registered owner already has a consumed representation head, then a
// source replacement changes its raw bytes. The next representation operation
// must use the new canonical basis and CAS the historical head, without
// treating the old representation or its target as current language approval.
func TestSharedTranslationConnectiveAfterSourceReplacement(t *testing.T) {
	defer contentidentity.BeginMemoization()()
	root, baselineRef, generation, page := sharedRepresentationFixtureWithHomepage(t, false, true)
	g, err := loadSourceCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.StructuredSuccessors) != 1 {
		t.Fatal("expected one adopted source")
	}
	parentRef := g.StructuredSuccessors[0]
	parent, err := CheckStructuredSourceSuccessor(root, parentRef)
	if err != nil {
		t.Fatal(err)
	}
	body, err := readRegularReference(root, parent.Body)
	if err != nil {
		t.Fatal(err)
	}
	requestFor := func(s Document, raw []byte, gen Reference, name string) *SharedRepresentationPlan {
		t.Helper()
		var old *ShellLanguageSource
		var err error
		if hasSharedDocumentAuthority(s) {
			old, err = frozenSharedStructuredSource(s, raw)
		} else {
			old, err = sharedOwnerSource(s, raw)
		}
		if err != nil {
			t.Fatal(err)
		}
		q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: parent.Package, AssetID: "source:" + sharedTranslationPath, Path: sharedTranslationPath, SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: gen, Rule: SharedProseConnectiveRule, Slots: connectiveIDs(old)}
		if gen == generation {
			// Release just one title. It has no accepted translation yet.
			// The other connective still needs a new representation later.
			q.Slots = []string{s.Units[0].ID}
		}
		ref := landSharedReattestationFixture(t, root, name, q)
		p, err := PlanSharedStructuredRepresentation(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	publish := func(p *SharedRepresentationPlan, name string) Reference {
		t.Helper()
		ref := landSharedReattestationFixture(t, root, name, p)
		if _, err := ApplySharedStructuredRepresentation(root, ref, p.PriorIdentity, p.PriorPointerSHA); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	first := requestFor(parent.Current, body, generation, "tmp/first-connective-request.json")
	publish(first, "tmp/first-connective-plan.json")
	oldHead := mustSharedFixtureBytes(t, root, first.CurrentPath)
	oldReceipt := mustSharedFixtureBytes(t, root, first.Receipt.Path)
	consumption := sharedFixtureConsumption(t, root)
	proposal, input := appendReplacementFixture(t, root, parentRef, consumption, "A new independent disclosure sentence.")
	if _, err := ApplyConsumedStructuredSourceReplacement(root, proposal, input.PredecessorIdentity, input.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root)); err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptCorpusProjection(root, currentFixtureCorpusSHA(t, root), true); err != nil {
		t.Fatal(err)
	}
	review, _, err := i18n.ExportUnifiedGlossaryBundle(root, sharedFixtureLocale, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, review, "connective-source-review", "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	z, m, err := ExportStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	var asset StructuredAsset
	for _, a := range m.Plan.Assets {
		if a.ID == "source:"+sharedTranslationPath {
			asset = a
		}
	}
	if asset.Document == nil || !reflect.DeepEqual(m.Plan.Expected, []string{asset.TargetPath}) {
		t.Fatal("unexpected source replacement scope", m.Plan.Expected)
	}
	carried := map[string]bool{}
	for _, s := range asset.CarriedSlots {
		carried[s.ID] = true
	}
	target := StructuredTarget{Path: asset.TargetPath, Slots: []Target{}}
	for _, u := range asset.Document.Units {
		if !carried[u.ID] {
			target.Slots = append(target.Slots, Target{u.ID, u.Source})
		}
	}
	o, _ := Encode(StructuredOutput{Schema: StructuredSchema, BundleSHA: m.Identity, Outputs: []StructuredTarget{target}})
	_, path, err := ImportStructuredAssets(root, z, o, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-11-22T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	gen, err := ReferenceFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	_, closurePath, err := FinalizePackageClosure(root, sharedFixtureLocale, parent.Package, page, []Reference{gen})
	if err != nil {
		t.Fatal(err)
	}
	closure, err := ReferenceFile(root, closurePath)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := BuildIntegratedSurfaceScope(root, sharedFixtureLocale, []Reference{closure})
	if err != nil {
		t.Fatal(err)
	}
	md := []byte("# Independent connective finding\n\nCorrect the natural language connecting the heading words.\n")
	writeFixture(t, root, "data/connective-finding.md", md)
	failed := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "connective-failed", Reviewer: "synthetic-independent-reviewer", Decision: "failed", Findings: []string{"heading connective"}, ExactFindings: []SurfaceFinding{{ID: sharedTranslationPath, Class: "structured-surface-language", Finding: "heading connective"}}, Evidence: Reference{"data/connective-finding.md", digest(md)}}
	b, _ := Encode(failed)
	_, findingPath, err := RecordIntegratedSurface(root, b)
	if err != nil {
		t.Fatal(err)
	}
	finding, err := ReferenceFile(root, findingPath)
	if err != nil {
		t.Fatal(err)
	}
	newRaw, err := readRegularReference(root, input.Body)
	if err != nil {
		t.Fatal(err)
	}
	second := requestFor(*asset.Document, newRaw, gen, "tmp/second-connective-request.json")
	if !hasSharedDocumentAuthority(*asset.Document) || carried[asset.Document.Units[0].ID] {
		t.Fatal("unaccepted representation granted language carry")
	}
	if second.Authority.Previous == nil || *second.Authority.Previous != first.Receipt || second.PriorPointerSHA != digest(oldHead) || !reflect.DeepEqual(withSharedDocumentAuthority(shellDocument(second.Authority.Old), first.Receipt), *asset.Document) {
		t.Fatal("wrong cross-epoch basis or CAS")
	}
	secondRef := publish(second, "tmp/second-connective-plan.json")
	if checked, err := InspectSharedStructuredRepresentation(root, secondRef); err != nil || !checked.AlreadyCurrent {
		t.Fatal("installed cross-epoch receipt", err)
	}
	if !bytes.Equal(oldReceipt, mustSharedFixtureBytes(t, root, first.Receipt.Path)) {
		t.Fatal("historical representation rewritten")
	}
	for _, path := range []string{first.Receipt.Path, parent.Body.Path} {
		original := mustSharedFixtureBytes(t, root, path)
		writeFixture(t, root, path, append(bytes.Clone(original), ' '))
		_, err := readSharedRepresentationReceipt(root, second.Receipt, newRaw, successorValidation(root, nil), map[Reference]bool{})
		writeFixture(t, root, path, original)
		if err == nil {
			t.Fatal("tampered historical epoch accepted", path)
		}
	}
	if _, err := BuildIntegratedSurfaceScope(root, sharedFixtureLocale, []Reference{closure}); err == nil {
		t.Fatal("old closure became current")
	}
	revisionBundle, revision, err := ExportStructuredAssetsRevision(root, sharedFixtureLocale, finding)
	if err != nil || !reflect.DeepEqual(revision.Plan.Expected, []string{asset.TargetPath}) {
		t.Fatal("exact finding revision", err)
	}
	if _, err := readRegularReference(root, finding); err != nil {
		t.Fatal("failed finding rewritten", err)
	}
	// The reviewed single-output source delta is fully superseded. Only the
	// new revision belongs to the successor's current delta set.
	previousValues := map[string]string{}
	for _, slot := range append(asset.CarriedSlots, target.Slots...) {
		previousValues[slot.ID] = slot.Text
	}
	replacement := StructuredTarget{Path: asset.TargetPath, Slots: []Target{}}
	for _, a := range revision.Plan.Assets {
		if a.TargetPath != asset.TargetPath {
			continue
		}
		for _, u := range a.Document.Units {
			value, ok := previousValues[u.ID]
			if !ok {
				value = strings.ReplaceAll(u.Source, " &amp; ", " and ")
			}
			replacement.Slots = append(replacement.Slots, Target{u.ID, value})
		}
	}
	output, _ := Encode(StructuredOutput{Schema: StructuredSchema, BundleSHA: revision.Identity, Outputs: []StructuredTarget{replacement}})
	_, revisionPath, err := ImportStructuredAssets(root, revisionBundle, output, Provenance{Provider: "codex", Model: "gpt-5.6-sol-high", Session: "synthetic-generation", GeneratedAt: "2026-11-22T01:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	revisionRef, err := ReferenceFile(root, revisionPath)
	if err != nil {
		t.Fatal(err)
	}
	revisionGeneration, generated, err := CheckStructuredGeneration(root, revisionRef)
	if err != nil {
		t.Fatal(err)
	}
	if !structuredSupersedes(root, revisionGeneration, gen, sharedTranslationPath) ||
		structuredSupersedes(root, revisionGeneration, generation, sharedTranslationPath) ||
		structuredSupersedes(root, revisionGeneration, Reference{gen.Path, digest(nil)}, sharedTranslationPath) ||
		structuredSupersedes(root, revisionGeneration, gen, "_content/menus.yaml") {
		t.Fatal("incorrect reviewed owner, predecessor or finding path")
	}
	got, closurePath, err := FinalizePackageClosure(root, sharedFixtureLocale, parent.Package, page, []Reference{revisionRef})
	if err != nil {
		t.Fatal(err)
	}
	if got.StructuredBaseline == nil || *got.StructuredBaseline != baselineRef || !reflect.DeepEqual(got.Structured, []Reference{revisionRef}) {
		t.Fatal("incorrect successor provenance", got)
	}
	successor, _ := ReferenceFile(root, closurePath)
	_, files, err := CheckPackageClosure(root, successor)
	if err != nil || !bytes.Equal(files[sharedTranslationPath], generated[asset.TargetPath]) {
		t.Fatal("current successor materialization", err)
	}
	var reviewedClosure PackageClosure
	if err := readReference(root, closure, &reviewedClosure); err != nil {
		t.Fatal(err)
	}
	for _, prior := range reviewedClosure.Files {
		if prior.Path != sharedTranslationPath && digest(files[prior.Path]) != prior.SHA256 {
			t.Fatal("unrelated target changed", prior.Path)
		}
	}
	history, err := historicalStructuredClosure(root, successor, map[string]bool{})
	if err != nil || history.Owners[sharedTranslationPath] != revisionRef || !reflect.DeepEqual(history.Files, files) {
		t.Fatal("historical successor materialization", err)
	}
	if _, err := BuildIntegratedSurfaceScope(root, sharedFixtureLocale, []Reference{successor}); err != nil {
		t.Fatal("downstream Surface scope", err)
	}
	if _, _, err := BuildPackageClosure(root, sharedFixtureLocale, parent.Package, page, []Reference{gen, revisionRef}); err == nil {
		t.Fatal("redundant fully replaced delta accepted")
	}
	if wrong, err := newClosureValidation(root).reviewedStructuredDelta(root, sharedFixtureLocale, parent.Package, closure, []Reference{revisionRef}, false); err != nil || wrong != nil {
		t.Fatal("wrong frozen predecessor selected", err)
	}
	for _, name := range []string{gen.Path, finding.Path, second.CurrentPath} {
		t.Run("tamper/"+name, func(t *testing.T) {
			original := mustSharedFixtureBytes(t, root, name)
			changed := append(bytes.Clone(original), ' ')
			if name == second.CurrentPath {
				changed = oldHead
			}
			writeFixture(t, root, name, changed)
			defer writeFixture(t, root, name, original)
			if _, _, err := CheckPackageClosure(root, successor); err == nil {
				t.Fatal("tampered predecessor/finding or stale current pointer accepted")
			}
		})
	}

	acceptSharedFixtureClosure(t, root, successor, got, "accepted-connective")
	testSharedSourceCarry(t, root, page, generated[asset.TargetPath], second.Receipt)
}

func sharedFixtureConsumption(t *testing.T, root string) Reference {
	t.Helper()
	entries, err := os.ReadDir(pathJoin(root, CorpusSuccessorRoot))
	if err != nil {
		t.Fatal(err)
	}
	var consumption Reference
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ref, err := ReferenceFile(root, CorpusSuccessorRoot+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		c, err := ReadHistoricalAdoptedCorpusSuccessor(root, ref)
		if err == nil && c.ResultSHA == currentFixtureCorpusSHA(t, root) {
			consumption = ref
		}
	}
	if consumption.Path == "" {
		t.Fatal("missing consumed corpus fixture")
	}
	return consumption
}

// Two independent source publications consume successive accepted targets.
// These English transport fixtures are isolated in the existing synthetic root.
func testSharedSourceCarry(t *testing.T, root string, page *Reference, previous []byte, release Reference) {
	t.Helper()
	if !bytes.Contains(previous, []byte("Support and operating costs")) {
		t.Fatal("fixture did not localize the released connective")
	}
	for _, name := range []string{"first", "second"} {
		g := mustGlobal(t, root)
		parent := g.StructuredSuccessors[0]
		consumption := sharedFixtureConsumption(t, root)
		text := "New " + name + " independent sentence."
		proposal, q := appendReplacementFixture(t, root, parent, consumption, text)
		installed, err := ApplyConsumedStructuredSourceReplacement(root, proposal, q.PredecessorIdentity, q.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root))
		if err != nil {
			t.Fatal(name, err)
		}
		publishFixtureCorpus(t, root)
		delta, err := PlanStructuredSourceSuccessor(root, sharedFixtureLocale, installed.Receipt)
		if err != nil || !reflect.DeepEqual(delta.Pending, installed.Authority.AddedIDs) || len(delta.Pending) != 1 || len(delta.Carry) != len(installed.Authority.Old.Units) {
			t.Fatal(name, "source delta", err)
		}
		if _, _, err := ExportStructuredAssets(root, sharedFixtureLocale); err == nil {
			t.Fatal("stale Review accepted")
		}
		review, _, err := i18n.ExportUnifiedGlossaryBundle(root, sharedFixtureLocale, "reviewer")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := i18n.RecordUnifiedGlossaryReview(root, review, "synthetic-"+name, "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
			t.Fatal(err)
		}
		z, manifest, err := ExportStructuredAssets(root, sharedFixtureLocale)
		if err != nil {
			t.Fatal(name, "export", err)
		}
		if _, err := CheckStructuredAssetsBundle(root, z); err != nil {
			t.Fatal(name, "current", err)
		}
		var asset StructuredAsset
		for _, a := range manifest.Plan.Assets {
			if a.ID == "source:"+sharedTranslationPath {
				asset = a
			}
		}
		if asset.Document == nil || !reflect.DeepEqual(manifest.Plan.Expected, []string{asset.TargetPath}) || !reflect.DeepEqual(delta.Carry, asset.CarriedSlots) || asset.Assessment.SourceSuccessor == nil || *asset.Assessment.SourceSuccessor != installed.Receipt {
			t.Fatal(name, "inexact projected source scope")
		}
		if ref, err := sharedDocumentAuthority(*asset.Document); err != nil || ref == nil || *ref != release {
			t.Fatal("wrong release authority", err)
		}
		target := StructuredTarget{Path: asset.TargetPath, Slots: []Target{{ID: delta.Pending[0], Text: text}}}
		output, _ := Encode(StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: []StructuredTarget{target}})
		_, path, err := ImportStructuredAssets(root, z, output, Provenance{Provider: "codex", Model: i18n.FormalCodexExtraHighModel, Session: "synthetic-generation", GeneratedAt: "2026-11-23T00:00:00Z"})
		if err != nil {
			t.Fatal(name, "import", err)
		}
		gen, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		closure, cp, err := FinalizePackageClosure(root, sharedFixtureLocale, q.Package, page, []Reference{gen})
		if err != nil {
			t.Fatal(name, "closure", err)
		}
		cr, err := ReferenceFile(root, cp)
		if err != nil {
			t.Fatal(err)
		}
		_, files, err := CheckPackageClosure(root, cr)
		want := bytes.Replace(previous, []byte("</main>"), []byte("<p>"+text+"</p>\n</main>"), 1)
		if err != nil || !bytes.Equal(files[sharedTranslationPath], want) {
			t.Fatal(name, "full restore", err)
		}
		baseline, err := historicalStructuredClosure(root, cr, map[string]bool{})
		if err != nil || !bytes.Equal(baseline.Files[sharedTranslationPath], want) {
			t.Fatal(name, "historical restore", err)
		}
		incomplete := baseline.Generations[gen.Path].Output.Outputs[0]
		incomplete.Slots = nil
		if _, err := structuredSlotValues(asset, incomplete); err == nil {
			t.Fatal("missing accepted target passed")
		}
		acceptSharedFixtureClosure(t, root, cr, closure, "accepted-"+name)
		previous = want
		t.Log(name, "successor carry", len(delta.Carry), "pending", len(delta.Pending))
	}
}

func TestSharedSourceProjectionBoundaries(t *testing.T) {
	raw := []byte("<main><h1>Go Learning &amp; Documentation Translations</h1><h2>Support &amp; operating costs</h2></main>")
	old := translationConnectiveFixture(t, raw)
	next, _, err := sharedRepresentationRuleDelta(*old, raw, connectiveIDs(old), SharedProseConnectiveRule)
	if err != nil {
		t.Fatal(err)
	}
	r := SharedRepresentationSuccessor{Request: SharedRepresentationRequest{Path: old.Path, AssetID: "source:" + old.Path, Rule: SharedProseConnectiveRule, SourceSHA: digest(raw)}, Old: *old, New: *next}
	r.Identity = identity(r)
	for _, change := range []string{"Go Language and Documentation", "Go Learning &amp; Documentation Changes", "Go Learning <code>&amp;</code> Documentation Translations"} {
		body := bytes.Replace(raw, []byte("Go Learning &amp; Documentation Translations"), []byte(change), 1)
		current := translationConnectiveFixture(t, body)
		doc, err := projectSharedReleases(*current.Page, body, *old.Page, r)
		if err != nil || !sameSourceSlot(doc.Units[len(doc.Units)-1], next.Slots[1].Unit) || !reflect.DeepEqual(doc.Units[:len(doc.Units)-1], current.Page.Units[:len(current.Page.Units)-1]) {
			t.Fatal("changed heading inherited or sibling lost", change, err)
		}
	}
	hidden := bytes.Replace(raw, []byte("<h1>"), []byte("<h1 hidden>"), 1)
	hiddenSource := translationConnectiveFixture(t, hidden)
	if _, err := projectSharedReleases(*hiddenSource.Page, hidden, *old.Page, r); err == nil {
		t.Fatal("hidden heading accepted")
	}
	r.Request.AssetID = "source:wrong"
	if _, err := projectSharedReleases(*old.Page, raw, *old.Page, r); err == nil {
		t.Fatal("wrong owner accepted")
	}
}
