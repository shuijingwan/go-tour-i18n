package sitecontent

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func currentFixtureCorpusSHA(t *testing.T, root string) string {
	t.Helper()
	b, err := readRegular(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	return digest(b)
}

func consumedReplacementFixture(t *testing.T) (string, Reference, Reference, Reference, Reference) {
	t.Helper()
	t.Cleanup(contentidentity.BeginMemoization()) // same pure-computation scope as the canonical CLI
	root, baseline, generation, _ := structuredLifecycleFixture(t, "site-v2-shell")
	name := "data/site-shell/home.html" // shared mechanism, not the real integration route
	before, err := readRegular(root, name)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.LastIndex(before, []byte("</main>"))
	if at < 0 {
		t.Fatal("main required")
	}
	body := append(bytes.Clone(before[:at]), []byte("<p>Synthetic consumed addition.</p>\n")...)
	body = append(body, before[at:]...)
	writeFixture(t, root, "data/append-body.html", body)
	p := StructuredSourceProposal{Schema: StructuredSourceSuccessorSchema, Package: "site-v2-shell", Previous: Reference{name, digest(before)}, Body: Reference{"data/append-body.html", digest(body)}, InsertAt: at}
	b, _ := Encode(p)
	writeFixture(t, root, "data/append-proposal.json", b)
	ref, _ := ReferenceFile(root, "data/append-proposal.json")
	a, err := BuildStructuredSourceSuccessor(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptStructuredSourceSuccessor(root, ref, a.BaseIdentity); err != nil {
		t.Fatal(err)
	}
	parent, _ := ReferenceFile(root, StructuredSourceSuccessorPath(a))
	oldCorpus, _ := readRegular(root, i18n.GlossaryCorpusPath)
	corpus, err := AdoptCorpusProjection(root, digest(oldCorpus), true)
	if err != nil {
		t.Fatal(err)
	}
	consumption, _ := ReferenceFile(root, CorpusSuccessorPath(corpus))
	return root, parent, consumption, baseline, generation
}

func replacementProposalFixture(t *testing.T, root string, parent, consumption Reference) (Reference, StructuredSourceReplacementProposal) {
	t.Helper()
	a, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	old, err := readRegularReference(root, a.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Current.Units) < 3 {
		t.Fatal("fixture requires three slots")
	}
	// Source-owned synthetic replacement: replace first slot, remove another,
	// retain other source slots, add a distinct slot. No localized target input.
	remove := a.Current.Units[2]
	first := a.Current.Units[0]
	body := append(bytes.Clone(old[:remove.Start]), old[remove.End:]...)
	body = append(append(bytes.Clone(body[:first.Start]), []byte("Synthetic replacement heading.")...), body[first.End:]...)
	at := bytes.LastIndex(body, []byte("</main>"))
	body = append(append(bytes.Clone(body[:at]), []byte("<p>Synthetic newly added replacement slot.</p>\n")...), body[at:]...)
	writeFixture(t, root, "data/replacement-body.html", body)
	s := documentSource(a.Current)
	s.SHA256 = digest(body)
	d, err := ParseDocument(s, body)
	if err != nil {
		t.Fatal(err)
	}
	pointer, _ := ReferenceFile(root, structuredSourceCurrent(a.Previous.Path))
	p := StructuredSourceReplacementProposal{Schema: StructuredSourceReplacementSchema, Package: a.Package, Predecessor: parent, PredecessorIdentity: a.Identity, PriorPointer: pointer, Consumption: consumption, PredecessorHeads: []Reference{parent}, Body: Reference{"data/replacement-body.html", digest(body)}, Replaced: []SourceSlotReplacement{{Old: first.ID, New: d.Units[0].ID}}}
	b, _ := Encode(p)
	writeFixture(t, root, "data/replacement-proposal.json", b)
	ref, _ := ReferenceFile(root, "data/replacement-proposal.json")
	return ref, p
}

func TestConsumedStructuredReplacementAuthority(t *testing.T) {
	root, parent, consumption, baseline, generation := consumedReplacementFixture(t)
	proposal, p := replacementProposalFixture(t, root, parent, consumption)
	old, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	protected := map[string][]byte{}
	var completion Locale
	localeBytes, err := readRegular(root, LocalePath("zh-CN"))
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(localeBytes, &completion); err != nil {
		t.Fatal(err)
	}
	protected[LocalePath("zh-CN")] = localeBytes
	for _, c := range completion.Packages {
		for _, r := range c.Evidence {
			raw, err := readRegularReference(root, r)
			if err != nil {
				t.Fatal(err)
			}
			protected[r.Path] = raw
			if c.Package == "site-v2-shell" && strings.Contains(r.Path, "surface/") {
				var s IntegratedSurfaceReceipt
				if err := StrictJSON(raw, &s); err != nil {
					t.Fatal(err)
				}
				raw, err = readRegularReference(root, s.Evidence)
				if err != nil {
					t.Fatal(err)
				}
				protected[s.Evidence.Path] = raw
			}
		}
	}
	for _, name := range []string{parent.Path, consumption.Path, baseline.Path, generation.Path, old.Body.Path, old.Previous.Path, i18n.GlossaryCorpusPath} {
		b, err := readRegular(root, name)
		if err != nil {
			t.Fatal(err)
		}
		protected[name] = b
	}
	plan, err := InspectConsumedStructuredSourceReplacement(root, proposal)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Mutation != "none" || plan.Applied || plan.AlreadyCurrent || plan.Authority.Replacement == nil {
		t.Fatal("readonly plan", plan)
	}
	a := plan.Authority
	if len(a.CarryIDs) == 0 || len(a.AddedIDs) == 0 || len(a.Replacement.Removed) == 0 || len(a.Replacement.Replaced) != 1 {
		t.Fatal("four-way source partition", a)
	}
	if _, err := os.Stat(pathJoin(root, plan.Receipt.Path)); !os.IsNotExist(err) {
		t.Fatal("preflight wrote receipt")
	}
	if _, err := AdoptStructuredSourceSuccessor(root, proposal, a.BaseIdentity); err == nil {
		t.Fatal("replacement masqueraded as append")
	}
	if _, err := CorrectUnconsumedStructuredSource(root, proposal, a.BaseIdentity, p.PriorPointer.SHA256); err == nil {
		t.Fatal("replacement masqueraded as unconsumed correction")
	}
	if _, err := ApplyConsumedStructuredSourceReplacement(root, proposal, p.PredecessorIdentity, digest([]byte("wrong")), plan.Authority.Replacement.CorpusSHA); err == nil {
		t.Fatal("wrong CAS accepted")
	}
	got, err := ApplyConsumedStructuredSourceReplacement(root, proposal, p.PredecessorIdentity, p.PriorPointer.SHA256, plan.Authority.Replacement.CorpusSHA)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Applied || got.Mutation != "known" {
		t.Fatal(got)
	}
	for name, b := range protected {
		now, err := readRegular(root, name)
		if err != nil || !bytes.Equal(b, now) {
			t.Fatal("historical source/corpus/language bytes changed", name, err)
		}
	}
	if _, err := CheckStructuredSourceSuccessor(root, parent); err != nil {
		t.Fatal("historical source unreadable", err)
	}
	if _, err := ReadHistoricalAdoptedCorpusSuccessor(root, consumption); err != nil {
		t.Fatal("historical corpus unreadable", err)
	}
	v := newClosureValidation(root)
	if _, _, _, err := v.historicalStructuredGeneration(root, generation); err != nil {
		t.Fatal("historical Generation", err)
	}
	b, err := v.historicalStructuredClosure(root, baseline, map[string]bool{})
	if err != nil {
		t.Fatal("historical closure", err)
	}
	if err := v.verify(); err != nil {
		t.Fatal(err)
	}
	delta, err := sourceDeltaFromBaseline(root, "zh-CN", *a, b)
	if err != nil {
		t.Fatal("accepted ancestry proof", err)
	}
	if len(delta.Pending) == 0 {
		t.Fatal("source replacement invented language PASS")
	}
	g, err := LoadCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	docs, raw, err := CurrentPackageDocuments(root, g, p.Package)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, d := range docs {
		if d.Path == a.Previous.Path {
			found = reflect.DeepEqual(d, a.Current) && digest(raw[d.Path]) == p.Body.SHA256
		}
	}
	if !found {
		t.Fatal("current semantic projection not switched")
	}
	if err := CheckUnifiedCorpus(root); err == nil {
		t.Fatal("old corpus treated as current after replacement")
	}
	next, err := BuildAdoptedCorpusSuccessor(root)
	if err != nil || !next.Changed {
		t.Fatal("shared corpus successor unavailable", err)
	}
	for _, c := range next.Result.Contributors {
		if c.Path == a.Previous.Path {
			for _, context := range c.Contexts {
				if !strings.HasPrefix(context.ID, a.Identity+"/") {
					t.Fatal("replacement semantic projection lacks authority identity")
				}
			}
		}
	}
	// No corpus apply, language output or closure is created by source apply.
	if _, err := PlanStructuredAssets(root, "zh-CN"); err == nil {
		t.Fatal("source authority bypassed current language eligibility")
	}
	// Future shared corpus publication is exercised only in this TempDir.
	// It must become CURRENT without relabeling the old full Review.
	corpusBytes, err := readRegular(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptCorpusProjection(root, digest(corpusBytes), true); err != nil {
		t.Fatal("shared replacement corpus publication", err)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal("replacement corpus current-check", err)
	}
	if _, err := i18n.RequireUnifiedGlossaryReview(root, "zh-CN"); err == nil {
		t.Fatal("old Review promoted to new corpus")
	}
	if _, err := ReadHistoricalAdoptedCorpusSuccessor(root, consumption); err != nil {
		t.Fatal("old corpus after successor publication", err)
	}
	replay, err := ApplyConsumedStructuredSourceReplacement(root, proposal, p.PredecessorIdentity, p.PriorPointer.SHA256, plan.Authority.Replacement.CorpusSHA)
	if err != nil || !replay.AlreadyCurrent || replay.Mutation != "none" {
		t.Fatal("exact replay", err, replay)
	}
}

func TestConsumedStructuredReplacementRejectsDrift(t *testing.T) {
	root, parent, consumption, _, _ := consumedReplacementFixture(t)
	ref, p := replacementProposalFixture(t, root, parent, consumption)
	a, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{parent.Path, a.Body.Path, a.Previous.Path, consumption.Path} {
		before, err := readRegular(root, name)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, append(bytes.Clone(before), ' '))
		if _, err := InspectConsumedStructuredSourceReplacement(root, ref); err == nil {
			t.Fatal("historical dependency tamper accepted", name)
		}
		writeFixture(t, root, name, before)
	}
	for label, change := range map[string]func(*StructuredSourceReplacementProposal){
		"predecessor-identity": func(p *StructuredSourceReplacementProposal) { p.PredecessorIdentity = digest([]byte("wrong")) },
		"body-SHA":             func(p *StructuredSourceReplacementProposal) { p.Body.SHA256 = digest([]byte("wrong")) },
		"source-authority-SHA": func(p *StructuredSourceReplacementProposal) { p.Predecessor.SHA256 = digest([]byte("wrong")) },
		"pointer-SHA":          func(p *StructuredSourceReplacementProposal) { p.PriorPointer.SHA256 = digest([]byte("wrong")) },
		"wrong-package":        func(p *StructuredSourceReplacementProposal) { p.Package = "learn-docs-v1" },
		"wrong-slot": func(p *StructuredSourceReplacementProposal) {
			p.Replaced = []SourceSlotReplacement{{Old: "missing", New: "missing"}}
		},
		"unconsumed":    func(p *StructuredSourceReplacementProposal) { p.Consumption = Reference{parent.Path, parent.SHA256} },
		"append-schema": func(p *StructuredSourceReplacementProposal) { p.Schema = StructuredSourceSuccessorSchema },
	} {
		t.Run(label, func(t *testing.T) {
			bad := p
			change(&bad)
			b, _ := Encode(bad)
			name := "data/bad-" + label + ".json"
			writeFixture(t, root, name, b)
			r, _ := ReferenceFile(root, name)
			if _, err := InspectConsumedStructuredSourceReplacement(root, r); err == nil {
				t.Fatal("mismatch accepted")
			}
		})
	}
	before, _ := readRegular(root, p.PriorPointer.Path)
	body, _ := readRegular(root, p.Body.Path)
	_, err = applyConsumedStructuredSourceReplacement(root, ref, p.PredecessorIdentity, p.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root), func() { writeFixture(t, root, p.Body.Path, append(bytes.Clone(body), ' ')) })
	if err == nil {
		t.Fatal("concurrent mutation accepted")
	}
	after, _ := readRegular(root, p.PriorPointer.Path)
	if !bytes.Equal(before, after) {
		t.Fatal("failed concurrent apply changed pointer")
	}
	writeFixture(t, root, p.Body.Path, body)
	plan, err := InspectConsumedStructuredSourceReplacement(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pathJoin(root, plan.Receipt.Path)); err != nil {
		t.Fatal("orphan receipt proof absent", err)
	}
	if _, err := ApplyConsumedStructuredSourceReplacement(root, ref, p.PredecessorIdentity, p.PriorPointer.SHA256, plan.Authority.Replacement.CorpusSHA); err != nil {
		t.Fatal("same exact orphan replay", err)
	}
	receiptBytes, err := readRegular(root, plan.Receipt.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(pathJoin(root, plan.Receipt.Path)); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectConsumedStructuredSourceReplacement(root, ref); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
		t.Fatal("result pointer without receipt accepted", err)
	}
	writeFixture(t, root, plan.Receipt.Path, receiptBytes)
	writeFixture(t, root, StructuredSourceReplacementPending, []byte("interrupted\n"))
	if _, err := InspectConsumedStructuredSourceReplacement(root, ref); err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
		t.Fatal("partial publication accepted", err)
	}
	if _, err := LoadCurrent(root); err == nil {
		t.Fatal("pending publication loaded")
	}
}

// All publications here use the existing source/corpus entry points in an
// isolated source fixture. Each new proposal keeps its exact immutable bytes.
func appendFixtureSource(t *testing.T, root, name, marker string) Reference {
	t.Helper()
	old, err := readRegular(root, name)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.LastIndex(old, []byte("</main>"))
	if at < 0 {
		t.Fatal("fixture main missing")
	}
	body := append(append(bytes.Clone(old[:at]), []byte("<p>"+marker+"</p>\n")...), old[at:]...)
	bodyRef := Reference{"data/fixture-body-" + digest(body) + ".html", digest(body)}
	writeFixture(t, root, bodyRef.Path, body)
	p := StructuredSourceProposal{Schema: StructuredSourceSuccessorSchema, Package: "site-v2-shell", Previous: Reference{name, digest(old)}, Body: bodyRef, InsertAt: at}
	raw, _ := Encode(p)
	ref := Reference{"data/fixture-proposal-" + digest(raw) + ".json", digest(raw)}
	writeFixture(t, root, ref.Path, raw)
	a, err := BuildStructuredSourceSuccessor(root, ref)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptStructuredSourceSuccessor(root, ref, a.BaseIdentity); err != nil {
		t.Fatal(err)
	}
	authority, err := ReferenceFile(root, StructuredSourceSuccessorPath(a))
	if err != nil {
		t.Fatal(err)
	}
	return authority
}

func publishFixtureCorpus(t *testing.T, root string) Reference {
	t.Helper()
	p, err := AdoptCorpusProjection(root, currentFixtureCorpusSHA(t, root), true)
	if err != nil {
		t.Fatal("adopted-corpus publication", err)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal("current corpus", err)
	}
	ref, err := ReferenceFile(root, CorpusSuccessorPath(p))
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

func appendReplacementFixture(t *testing.T, root string, parent, consumption Reference, marker string) (Reference, StructuredSourceReplacementProposal) {
	t.Helper()
	a, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	old, err := readRegularReference(root, a.Body)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.LastIndex(old, []byte("</main>"))
	if at < 0 {
		t.Fatal("fixture main missing")
	}
	body := append(append(bytes.Clone(old[:at]), []byte("<p>"+marker+"</p>\n")...), old[at:]...)
	bodyRef := Reference{"data/fixture-body-" + digest(body) + ".html", digest(body)}
	writeFixture(t, root, bodyRef.Path, body)
	pointer, err := ReferenceFile(root, structuredSourceCurrent(a.Previous.Path))
	if err != nil {
		t.Fatal(err)
	}
	g, err := loadSourceCurrent(root)
	if err != nil {
		t.Fatal(err)
	}
	heads := []Reference{}
	for _, r := range g.StructuredSuccessors {
		head, err := CheckStructuredSourceSuccessor(root, r)
		if err != nil {
			t.Fatal(err)
		}
		if head.Package == a.Package {
			heads = append(heads, r)
		}
	}
	sort.Slice(heads, func(i, j int) bool { return heads[i].Path < heads[j].Path })
	p := StructuredSourceReplacementProposal{Schema: StructuredSourceReplacementSchema, Package: a.Package, Predecessor: parent, PredecessorIdentity: a.Identity, PriorPointer: pointer, Consumption: consumption, PredecessorHeads: heads, Body: bodyRef, Replaced: []SourceSlotReplacement{}}
	raw, _ := Encode(p)
	ref := Reference{"data/fixture-replacement-" + digest(raw) + ".json", digest(raw)}
	writeFixture(t, root, ref.Path, raw)
	return ref, p
}

func TestConsumedReplacementEvolvedCorpusSuccessors(t *testing.T) {
	t.Cleanup(contentidentity.BeginMemoization())
	root := siteFixture(t, "current-authorization-fresh-fixture")
	seedSiteLanguagePolicyFixture(t, root, "zh-CN", "Latin")
	parent := appendFixtureSource(t, root, "data/site-shell/home.html", "Initial consumed fixture source.")
	consumption := publishFixtureCorpus(t, root)
	consumed, err := ReadHistoricalAdoptedCorpusSuccessor(root, consumption)
	if err != nil {
		t.Fatal(err)
	}
	peer := appendFixtureSource(t, root, "data/site-shell/translation.html", "Independent contributor adoption.")
	peerConsumption := publishFixtureCorpus(t, root)
	ref, input := appendReplacementFixture(t, root, parent, consumption, "First successor after independent adoption.")
	basisSHA := currentFixtureCorpusSHA(t, root)
	if basisSHA == consumed.ResultSHA {
		t.Fatal("fixture did not advance the corpus")
	}
	plan, err := InspectConsumedStructuredSourceReplacement(root, ref)
	if err != nil || plan.Authority.Replacement.CorpusSHA != basisSHA || plan.Authority.Replacement.Consumption != consumption || len(plan.Authority.AddedIDs) != 1 || len(plan.Authority.CarryIDs) != len(plan.Authority.Old.Units) {
		t.Fatal("evolved-corpus preflight", err)
	}
	if _, err := ApplyConsumedStructuredSourceReplacement(root, ref, input.PredecessorIdentity, input.PriorPointer.SHA256, consumed.ResultSHA); err == nil || !strings.Contains(err.Error(), "CAS") {
		t.Fatal("stale historical corpus CAS accepted", err)
	}
	if _, err := os.Stat(pathJoin(root, plan.Receipt.Path)); !os.IsNotExist(err) {
		t.Fatal("stale CAS wrote receipt", err)
	}
	if _, err := readRegularReference(root, input.PriorPointer); err != nil {
		t.Fatal("stale CAS changed pointer", err)
	}
	// The historical corpus result and its receipt are independently immutable.
	for _, name := range []string{consumption.Path, "data/glossary-corpus-history/" + consumed.ResultSHA + ".json", i18n.GlossaryCorpusPath, input.PriorPointer.Path} {
		before, err := readRegular(root, name)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, append(bytes.Clone(before), ' '))
		_, err = InspectConsumedStructuredSourceReplacement(root, ref)
		writeFixture(t, root, name, before)
		if err == nil {
			t.Fatal("changed evidence accepted", name)
		}
	}
	// A proposal that omits another current structured head must fail even
	// when its predecessor and historical consumption references are exact.
	omitted := input
	omitted.PredecessorHeads = []Reference{parent}
	raw, _ := Encode(omitted)
	badRef := Reference{"data/fixture-omitted-peer.json", digest(raw)}
	writeFixture(t, root, badRef.Path, raw)
	if _, err := InspectConsumedStructuredSourceReplacement(root, badRef); err == nil || !strings.Contains(err.Error(), "authority set changed") {
		t.Fatal("omitted peer accepted", err)
	}
	basis, err := readProjectionCorpus(root, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	old, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	for i := range basis.Contributors {
		c := &basis.Contributors[i]
		if c.ID == "source:"+old.Previous.Path {
			c.Contexts[0].Text += " changed"
			c.SourceSHA = i18n.ContributorIdentity(*c)
		}
	}
	basis.Identity = i18n.CorpusIdentity(*basis)
	if err := checkReplacementCorpusBasis(input, old, &consumed.Result, basis); err == nil {
		t.Fatal("changed exact contributor accepted")
	}
	// Use a valid self-identified but noncanonical current corpus, then
	// restore the fixture's original bytes before exercising publication.
	before, _ := readRegular(root, i18n.GlossaryCorpusPath)
	raw, _ = Encode(basis)
	writeFixture(t, root, i18n.GlossaryCorpusPath, raw)
	_, err = InspectConsumedStructuredSourceReplacement(root, ref)
	writeFixture(t, root, i18n.GlossaryCorpusPath, before)
	if err == nil {
		t.Fatal("forged current contributor accepted")
	}
	first, err := ApplyConsumedStructuredSourceReplacement(root, ref, input.PredecessorIdentity, input.PriorPointer.SHA256, basisSHA)
	if err != nil || !first.Applied || first.Receipt != plan.Receipt {
		t.Fatal("first replacement", err)
	}
	firstConsumption := publishFixtureCorpus(t, root)
	firstBundle, firstMetrics := verifySuccessorGenerationFixture(t, root, "synthetic-first-source-review", first.Receipt)
	// Evolve the peer again using its earlier consumption receipt, then use
	// the first replacement's consumption proof against the new current basis.
	peerRef, peerInput := appendReplacementFixture(t, root, peer, peerConsumption, "Independent contributor successor.")
	if _, err := ApplyConsumedStructuredSourceReplacement(root, peerRef, peerInput.PredecessorIdentity, peerInput.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root)); err != nil {
		t.Fatal("peer replacement", err)
	}
	publishFixtureCorpus(t, root)
	secondRef, secondInput := appendReplacementFixture(t, root, first.Receipt, firstConsumption, "Second consecutive successor.")
	secondSHA := currentFixtureCorpusSHA(t, root)
	second, err := ApplyConsumedStructuredSourceReplacement(root, secondRef, secondInput.PredecessorIdentity, secondInput.PriorPointer.SHA256, secondSHA)
	if err != nil || !second.Applied || second.Authority.Replacement.CorpusSHA != secondSHA {
		t.Fatal("second replacement", err)
	}
	publishFixtureCorpus(t, root)
	secondBundle, secondMetrics := verifySuccessorGenerationFixture(t, root, "synthetic-second-source-review", second.Receipt)
	verifyIndependentReviewHistoryGrowth(t, root, secondBundle, firstMetrics, secondMetrics)
	if _, err := CheckStructuredAssetsBundle(root, firstBundle); err == nil {
		t.Fatal("old unconsumed transport accepted after second source successor")
	}
	for _, proof := range []Reference{consumption, peerConsumption, firstConsumption} {
		if _, err := ReadHistoricalAdoptedCorpusSuccessor(root, proof); err != nil {
			t.Fatal("historical consumption after successive replacements", err)
		}
	}
	for _, proof := range []Reference{parent, peer, first.Receipt, second.Receipt} {
		if _, err := CheckStructuredSourceSuccessor(root, proof); err != nil {
			t.Fatal("historical source after successive replacements", err)
		}
	}
	replay, err := ApplyConsumedStructuredSourceReplacement(root, secondRef, secondInput.PredecessorIdentity, secondInput.PriorPointer.SHA256, secondSHA)
	if err != nil || !replay.AlreadyCurrent || replay.Mutation != "none" || replay.Receipt != second.Receipt {
		t.Fatal("replay after corpus publication", err)
	}
	t.Logf("successive replacement bases: historical=%s first=%s second=%s", consumed.ResultSHA, basisSHA, secondSHA)
}

func TestTranslationConsumedReplacementReadonly(t *testing.T) {
	if os.Getenv("GO_TOUR_CONSUMED_REPLACEMENT_PROOF") != "1" {
		t.Skip("explicit readonly real source proof")
	}
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	dir := "/tmp/consumed-structured-source-replacement-20261023"
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	// A copied root carries real immutable bytes; only temporary proposal/body
	// files are added. No real pointer, corpus or language artifact is written.
	copyRoot := t.TempDir()
	for _, name := range []string{"data", "locales", "_content", "internal", "docs", "go.mod", "go.sum", "UPSTREAM_MANIFEST.tsv", "production", "AGENTS.md", "README.md"} {
		base := filepath.Join(root, name)
		if err := filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			writeFixture(t, copyRoot, filepath.ToSlash(rel), b)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	name := "data/site-shell/translation.html"
	pointer, err := ReferenceFile(copyRoot, structuredSourceCurrent(name))
	if err != nil {
		t.Fatal(err)
	}
	var parent Reference
	if err := readReference(copyRoot, pointer, &parent); err != nil {
		t.Fatal(err)
	}
	a, err := CheckStructuredSourceSuccessor(copyRoot, parent)
	if err != nil {
		t.Fatal(err)
	}
	body, err := readRegularReference(copyRoot, a.Body)
	if err != nil {
		t.Fatal(err)
	}
	u := a.Current.Units[0]
	body = append(append(bytes.Clone(body[:u.Start]), []byte("Synthetic replacement preflight fixture.")...), body[u.End:]...)
	writeFixture(t, copyRoot, "data/readonly-replacement-body.html", body)
	s := documentSource(a.Current)
	s.SHA256 = digest(body)
	d, err := ParseDocument(s, body)
	if err != nil {
		t.Fatal(err)
	}
	currentCorpus, err := readRegular(copyRoot, i18n.GlossaryCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(pathJoin(copyRoot, CorpusSuccessorRoot))
	if err != nil {
		t.Fatal(err)
	}
	var consumed Reference
	for _, entry := range entries {
		r, err := ReferenceFile(copyRoot, CorpusSuccessorRoot+entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		var p CorpusSuccessor
		if err := readReference(copyRoot, r, &p); err != nil {
			t.Fatal(err)
		}
		if p.ResultSHA == digest(currentCorpus) {
			if consumed.Path != "" {
				t.Fatal("ambiguous consumption")
			}
			consumed = r
		}
	}
	g, err := loadSourceCurrent(copyRoot)
	if err != nil {
		t.Fatal(err)
	}
	heads := []Reference{}
	for _, r := range g.StructuredSuccessors {
		v, err := CheckStructuredSourceSuccessor(copyRoot, r)
		if err != nil {
			t.Fatal(err)
		}
		if v.Package == a.Package {
			heads = append(heads, r)
		}
	}
	sort.Slice(heads, func(i, j int) bool { return heads[i].Path < heads[j].Path })
	p := StructuredSourceReplacementProposal{Schema: StructuredSourceReplacementSchema, Package: a.Package, Predecessor: parent, PredecessorIdentity: a.Identity, PriorPointer: pointer, Consumption: consumed, PredecessorHeads: heads, Body: Reference{"data/readonly-replacement-body.html", digest(body)}, Replaced: []SourceSlotReplacement{{Old: u.ID, New: d.Units[0].ID}}}
	b, _ := Encode(p)
	writeFixture(t, copyRoot, "data/readonly-replacement-proposal.json", b)
	ref, _ := ReferenceFile(copyRoot, "data/readonly-replacement-proposal.json")
	plan, err := InspectConsumedStructuredSourceReplacement(copyRoot, ref)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Mutation != "none" || plan.Applied {
		t.Fatal("unexpected mutation")
	}
	for file, raw := range map[string][]byte{"replacement-proposal.json": b, "replacement-body.html": body} {
		if err := os.WriteFile(filepath.Join(dir, file), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	b, _ = json.MarshalIndent(plan, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "translation-readonly-preflight.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pathJoin(copyRoot, plan.Receipt.Path)); !os.IsNotExist(err) {
		t.Fatal("preflight published receipt")
	}
}

func verifySuccessorGenerationFixture(t *testing.T, root, id string, successor Reference) ([]byte, currentConsumerMetrics) {
	t.Helper()
	review, _, err := i18n.ExportUnifiedGlossaryBundle(root, "zh-CN", "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := i18n.RecordUnifiedGlossaryReview(root, review, id, "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
		t.Fatal(err)
	}
	cat, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, cat); err != nil {
		t.Fatal("current consumer Catalog", err)
	}
	b, m, metrics, err := measuredCurrentConsumer(root)
	if err != nil {
		t.Fatal("current Generation consumer", err)
	}
	a, err := CheckStructuredSourceSuccessor(root, successor)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, asset := range m.Plan.Assets {
		found = found || asset.Document != nil && reflect.DeepEqual(*asset.Document, a.Current) && asset.State == "generation-required"
	}
	if !found {
		t.Fatal("generation did not consume exact current successor")
	}
	if _, err := CheckStructuredAssetsBundle(root, b); err != nil {
		t.Fatal("current successor Bundle", err)
	}
	return b, metrics
}

// Use the actual Structured exporter under its existing readonly owner, with
// the existing graph counters enabled. No timing threshold or PASS cache.
type currentConsumerMetrics struct {
	Global, Corpus, Review, ReviewArchives         int
	SourceBuilds, SourceMaxRepeats                 int
	SourceProjectionBuilds, HistoricalGlobalBuilds int
}

func measuredCurrentConsumer(root string) ([]byte, *StructuredBundle, currentConsumerMetrics, error) {
	v := newClosureValidation(root)
	var metrics currentConsumerMetrics
	var b []byte
	var m *StructuredBundle
	if err := v.currentInputs("zh-CN"); err != nil {
		return nil, nil, metrics, err
	}
	err := v.withClosureObservation(func() error {
		owner := v.readonlySuccessors
		owner.builds = map[Reference]int{}
		owner.historicalMetrics = map[string]int{}
		var err error
		b, m, err = v.exportStructuredAssets(root, "zh-CN", nil)
		metrics.SourceBuilds = len(owner.builds)
		for _, count := range owner.builds {
			metrics.SourceMaxRepeats = max(metrics.SourceMaxRepeats, count)
		}
		metrics.SourceProjectionBuilds = owner.historicalMetrics["current-source-projection-build"]
		metrics.HistoricalGlobalBuilds = owner.historicalMetrics["BuildGlobal"]
		return err
	})
	metrics.Global, metrics.Corpus, metrics.Review = v.counts["current-global"], v.counts["current-corpus"], v.counts["current-review"]
	for path := range v.deps {
		if strings.HasPrefix(path, "data/unified-glossary-reviews/zh-CN-bundles/") {
			metrics.ReviewArchives++
		}
	}
	return b, m, metrics, err
}

func verifyIndependentReviewHistoryGrowth(t *testing.T, root string, currentBundle []byte, first, second currentConsumerMetrics) {
	t.Helper()
	t.Logf("first successor: %+v; second successor: %+v", first, second)
	if first.Global != 1 || second.Global != 1 || first.Corpus != 1 || second.Corpus != 1 ||
		first.Review != 1 || second.Review != 1 || first.ReviewArchives != 1 || second.ReviewArchives != 1 ||
		first.SourceMaxRepeats != 1 || second.SourceMaxRepeats != 1 {
		t.Fatal("normal source/corpus/Review reconstruction repeated")
	}
	const locale = "zh-CN"
	path := "locales/" + locale + "/glossary.yaml"
	old, err := readRegular(root, path)
	if err != nil {
		t.Fatal(err)
	}
	var historical i18n.UnifiedGlossaryReview
	var historicalRef Reference
	for _, version := range []string{"one", "two"} {
		writeFixture(t, root, path, []byte("locale: zh-CN\nmandatory:\n  synthetic-test-term: Independent history "+version+"\n"))
		b, _, err := i18n.ExportUnifiedGlossaryBundle(root, locale, "reviewer")
		if err != nil {
			t.Fatal(err)
		}
		id := "synthetic-unrelated-review-" + version
		if _, _, err := i18n.RecordUnifiedGlossaryReview(root, b, id, "synthetic-independent-reviewer", "synthetic-generation", "passed", nil); err != nil {
			t.Fatal(err)
		}
		historicalRef, err = ReferenceFile(root, i18n.UnifiedGlossaryReviewPath(locale, id))
		if err != nil || readReference(root, historicalRef, &historical) != nil {
			t.Fatal("historical unrelated Review", err)
		}
	}
	writeFixture(t, root, path, old)
	b, _, after, err := measuredCurrentConsumer(root)
	if err != nil || !bytes.Equal(b, currentBundle) || after != second {
		t.Fatalf("unrelated historical Review growth affected current consumer: before=%+v after=%+v err=%v", second, after, err)
	}
	if _, err := CheckStructuredAssetsBundle(root, currentBundle); err != nil {
		t.Fatal("prior exact transport lost current eligibility", err)
	}
	t.Logf("same current scope after two independent historical Reviews: %+v", after)

	archive := "data/unified-glossary-reviews/" + locale + "-bundles/" + historical.BundleSHA + ".zip"
	original, err := readRegular(root, archive)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, archive, append(bytes.Clone(original), ' '))
	defer writeFixture(t, root, archive, original)
	if _, err := i18n.RequireUnifiedGlossaryReview(root, locale); err != nil {
		t.Fatal("unrelated historical archive became a current dependency", err)
	}
	if err := i18n.CheckHistoricalUnifiedGlossaryReview(root, locale, historical.GlossarySHA, historical.CorpusSHA, i18n.GlossaryArchiveReference(historicalRef)); err == nil {
		t.Fatal("tampered consumed historical Review archive accepted")
	}
}
