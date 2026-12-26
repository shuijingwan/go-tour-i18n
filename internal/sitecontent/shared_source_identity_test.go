package sitecontent

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const annotatedSentenceSlot = "ef75a6c3d66de82bbef6afdaebabdc627ab319c055c097ab0d48f157d8ebebdd"

func TestSharedSourceBoundSentenceIdentity(t *testing.T) {
	raw := mustSharedFixtureBytes(t, repositoryRoot(t), "_content/testimonials.yaml")
	old, err := ExtractShellLanguageSource("_content/testimonials.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	next, released, err := sharedRepresentationRuleDelta(*old, raw, []string{annotatedSentenceSlot}, SharedProtectedSentencePunctuationRule)
	if err != nil || len(released) != 1 || released[0].Token.Raw != "Kubernetes.”" || len(next.Slots) != len(old.Slots) {
		t.Fatal("exact annotated topology", released, err)
	}
	r := SharedRepresentationSuccessor{Request: SharedRepresentationRequest{Rule: SharedProtectedSentencePunctuationRule, Slots: []string{annotatedSentenceSlot}}, Old: *old, New: *next, Released: released}
	if err := checkSharedSentencePunctuation(r, raw); err != nil {
		t.Fatal("frozen split proof", err)
	}
	ref := Reference{SharedRepresentationRoot + "receipts/" + strings.Repeat("a", 64) + ".json", strings.Repeat("b", 64)}
	doc := withSharedDocumentAuthority(shellDocument(*next), ref)
	values := map[string]string{}
	selected := -1
	for i, s := range next.Slots {
		values[s.Unit.ID] = s.Unit.Source
		if s.Unit.ID != old.Slots[i].Unit.ID {
			if old.Slots[i].Unit.ID != annotatedSentenceSlot || selected >= 0 {
				t.Fatal("unrelated slot changed")
			}
			selected = i
		} else if !reflect.DeepEqual(s, old.Slots[i]) {
			t.Fatal("unselected protected metadata changed")
		}
	}
	if selected < 0 {
		t.Fatal("annotation did not change topology")
	}
	if out, err := reconstructFrozenStructuredRepresentation(doc, raw, values); err != nil || !bytes.Equal(out, raw) {
		t.Fatal("source-values byte-exact roundtrip", err)
	}
	s := next.Slots[selected]
	quote := s.Unit.Protected[len(s.Unit.Protected)-1]
	if quote.Raw != "”" || quote.Role != "suffix" {
		t.Fatal("closing quote is not a protected suffix", quote)
	}
	identityProtected := false
	for _, p := range s.Unit.Protected {
		identityProtected = identityProtected || p.Token == "⟦P10⟧" && p.Role == "atom" && p.Raw == "Kubernetes"
	}
	if !identityProtected {
		t.Fatal("technical identity released")
	}
	value := strings.TrimSuffix(s.Unit.Source, "⟦P10⟧."+quote.Token) + "例如 ⟦P10⟧。" + quote.Token
	values[s.Unit.ID] = value
	out, err := reconstructFrozenStructuredRepresentation(doc, raw, values)
	if err != nil || !bytes.Contains(out, []byte("Kubernetes。”")) {
		t.Fatal("locale punctuation cannot be expressed", err)
	}
	root := formalAuditFixture(t)
	audit, err := scanFormalLanguageDocument(root, "zh-CN", doc, raw, out)
	if err != nil || auditClassCount(audit, "sentence-punctuation", "deterministic-defect") != 0 {
		t.Fatal("current sentence-punctuation gate", audit, err)
	}
	for name, bad := range map[string]string{
		"identity":           strings.ReplaceAll(value, "⟦P10⟧", "OtherIdentity"),
		"quote-missing":      strings.ReplaceAll(value, quote.Token, ""),
		"quote-moved":        quote.Token + strings.TrimSuffix(value, quote.Token),
		"quote-not-terminal": value + "later prose",
	} {
		t.Run(name, func(t *testing.T) {
			values[s.Unit.ID] = bad
			if _, err := reconstructFrozenStructuredRepresentation(doc, raw, values); err == nil {
				t.Fatal("protected identity/quote mutation accepted")
			}
		})
	}
	for _, name := range []string{"path", "raw-sha", "slot", "coordinate", "binding", "pair", "duplicate-selection", "already-split"} {
		t.Run(name, func(t *testing.T) {
			b, _ := Encode(old)
			var changed ShellLanguageSource
			if err := StrictJSON(b, &changed); err != nil {
				t.Fatal(err)
			}
			ids := []string{annotatedSentenceSlot}
			switch name {
			case "path":
				changed.Path = "_content/resources.yaml"
			case "raw-sha":
				changed.SourceSHA = strings.Repeat("0", 64)
			case "slot":
				ids[0] = old.Slots[0].Unit.ID
			case "coordinate":
				changed.Slots[selected].Unit.Start++
			case "binding":
				changed.Slots[selected].Unit.Protected[10].Raw = "OtherIdentity.”"
			case "pair":
				changed.Slots[selected].Unit.Protected[10].Pair = "foreign"
			case "duplicate-selection":
				ids = append(ids, ids[0])
			case "already-split":
				changed = *next
				ids[0] = s.Unit.ID
			}
			if _, _, err := sharedRepresentationRuleDelta(changed, raw, ids, SharedProtectedSentencePunctuationRule); err == nil {
				t.Fatal("unbound annotation accepted", name)
			}
		})
	}
	for _, atom := range []string{"Approx.”", "Corp.”", "Kubernetes. later”", "Kubernetes...”", "v1.2.”", "example.org.”", "/some/path.”", "net/http.”", "Kubernetes.", "Kubernetes.’"} {
		t.Run(atom, func(t *testing.T) {
			changedRaw := bytes.Replace(raw, []byte("Kubernetes.”"), []byte(atom), 1)
			changed, err := ExtractShellLanguageSource(old.Path, changedRaw)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := sharedRepresentationRuleDelta(*changed, changedRaw, []string{annotatedSentenceSlot}, SharedProtectedSentencePunctuationRule); err == nil {
				t.Fatal("unannotated source shape inferred from spelling")
			}
		})
	}
}

func TestSharedSourceBoundSentenceLifecycle(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, _, generation, _ := sharedRepresentationFixture(t)
	const path = "_content/testimonials.yaml"
	raw := mustSharedFixtureBytes(t, root, path)
	old, err := ExtractShellLanguageSource(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	q := SharedRepresentationRequest{Schema: SharedRepresentationSchema + "/request", Package: "site-v2-shell", AssetID: "source:" + path, Path: path, SourceSHA: digest(raw), PreviousIdentity: identity(*old), Generation: generation, Rule: SharedProtectedSentencePunctuationRule, Slots: []string{annotatedSentenceSlot}}
	land := func(path string, v any) Reference {
		t.Helper()
		b, _ := Encode(v)
		writeFixture(t, root, path, b)
		ref, err := ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}
	before, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanSharedStructuredRepresentation(root, land("tmp/request.json", q))
	if err != nil {
		t.Fatal("known source-bound rule", err)
	}
	input := land("tmp/plan.json", plan)
	if result, err := InspectSharedStructuredRepresentation(root, input); err != nil || result.Applied || result.Mutation != "none" {
		t.Fatal(result, err)
	}
	prospective, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil || !reflect.DeepEqual(before, prospective) {
		t.Fatal("prospective annotation changed current scope", err)
	}
	if _, err := ApplySharedStructuredRepresentation(root, input, "wrong", plan.PriorPointerSHA); err == nil {
		t.Fatal("CAS weakened")
	}
	// A prospective plan must still bind the exact interpreter bytes.
	const annotation = "internal/sitecontent/shared_source_identity.go"
	b := mustSharedFixtureBytes(t, root, annotation)
	writeFixture(t, root, annotation, append(bytes.Clone(b), '\n'))
	if _, err := InspectSharedStructuredRepresentation(root, input); err == nil {
		t.Fatal("unpublished plan accepted annotation dependency drift")
	}
	writeFixture(t, root, annotation, b)
	if _, err := ApplySharedStructuredRepresentation(root, input, plan.PriorIdentity, plan.PriorPointerSHA); err != nil {
		t.Fatal(err)
	}
	after, err := PlanStructuredAssets(root, sharedFixtureLocale)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range after.Assets {
		if a.ID == q.AssetID {
			if a.State != "generation-required" || a.Assessment == nil || a.Assessment.Classification != "affected" || a.Assessment.RepresentationSuccessor == nil {
				t.Fatal("exact asset not affected", a)
			}
		} else {
			prior := before.Assets[i]
			if prior.Assessment == nil && prior.State == "generation-required" && a.State == "context-only" {
				a.State = prior.State
			}
			if !reflect.DeepEqual(prior, a) {
				t.Fatal("unrelated asset changed", a.ID)
			}
		}
	}
	if !reflect.DeepEqual(after.Expected, []string{"locales/" + sharedFixtureLocale + "/structured/" + path}) {
		t.Fatal("non-exact affected scope", after.Expected)
	}
	// Installed authority rechecks topology and source ownership. Go-only
	// changes are provenance after reconstruction, unlike contract changes.
	bound := false
	for _, p := range plan.Authority.Inputs {
		bound = bound || p.Reference.Path == "internal/sitecontent/shared_source_identity.go"
	}
	if !bound {
		t.Fatal("source assertion is not hash-bound")
	}
	writeFixture(t, root, annotation, append(bytes.Clone(b), '\n'))
	if result, err := InspectSharedStructuredRepresentation(root, input); err != nil || !result.AlreadyCurrent {
		t.Fatal("installed source binding failed after Go-only change", err)
	}
	const contract = "docs/SHARED_STRUCTURED_REPRESENTATION_SUCCESSOR.md"
	writeFixture(t, root, contract, append(mustSharedFixtureBytes(t, root, contract), '\n'))
	if _, err := InspectSharedStructuredRepresentation(root, input); err == nil {
		t.Fatal("unreviewed contract drift accepted")
	}
}
