package sitecontent

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestSharedQuoteSoftWrapRule(t *testing.T) {
	raw := []byte("- name: Example\n  title: Engineer\n  company: Example\n  quote: |-\n    A normal quote for\n     ordinary CLI users and\n      more readers.\n- name: Another\n  title: Author\n  company: Example\n  quote: |-\n    Unaffected.\n")
	old, err := ExtractShellLanguageSource("_content/testimonials.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	var slot ShellLanguageSlot
	for _, s := range old.Slots {
		if s.Role == "structured/quote" && strings.Contains(s.Unit.Source, "A normal quote") {
			slot = s
			break
		}
	}
	next, rel, err := sharedRepresentationRuleDelta(*old, raw, []string{slot.Unit.ID}, SharedQuoteSoftWrapRule)
	if err != nil || len(rel) != 2 {
		t.Fatal(rel, err)
	}
	sealed := SharedRepresentationSuccessor{Request: SharedRepresentationRequest{Rule: SharedQuoteSoftWrapRule, Slots: []string{slot.Unit.ID}}, Old: *old, New: *next, Released: rel}
	if err := checkSharedSentencePunctuation(sealed, raw); err != nil {
		t.Fatal("exact historical delta rejected", err)
	}
	sealed.Released = rel[:1]
	if checkSharedSentencePunctuation(sealed, raw) == nil {
		t.Fatal("truncated frozen release accepted")
	}
	for i, s := range old.Slots {
		if s.Unit.ID != slot.Unit.ID && !reflect.DeepEqual(s, next.Slots[i]) {
			t.Fatal("unselected source slot changed")
		}
	}
	values := map[string]string{}
	for _, s := range next.Slots {
		values[s.Unit.ID] = s.Unit.Source
	}
	actual, err := reconstructShellSlots(*next, raw, values)
	if err != nil || !bytes.Equal(actual, raw) {
		t.Fatal("source inverse", err)
	}
	for _, s := range next.Slots {
		if s.Role == "structured/quote" && strings.Contains(s.Unit.Source, "A normal quote") {
			values[s.Unit.ID] = strings.Join(strings.Fields(s.Unit.Source), " ")
			actual, err := reconstructShellSlots(*next, raw, values)
			if err != nil || !bytes.Contains(actual, []byte("quote: |-\n    A normal quote for ordinary CLI users and more readers.")) {
				t.Fatal("existing quote codec did not accept soft wrap change", err)
			}
			for _, p := range s.Unit.Protected {
				bad := strings.Replace(values[s.Unit.ID], p.Token, "", 1)
				if bad == values[s.Unit.ID] {
					t.Fatal("missing machine test token")
				}
				values[s.Unit.ID] = bad
				if _, err := reconstructShellSlots(*next, raw, values); err == nil {
					t.Fatal("protected binding deletion accepted")
				}
				break
			}
		}
	}
	if _, _, err := sharedRepresentationRuleDelta(*old, raw, []string{old.Slots[0].Unit.ID}, SharedQuoteSoftWrapRule); err == nil {
		t.Fatal("non-quote owner accepted")
	}
	if _, _, err := sharedRepresentationRuleDelta(*old, raw, []string{slot.Unit.ID, slot.Unit.ID}, SharedQuoteSoftWrapRule); err == nil {
		t.Fatal("duplicate request accepted")
	}
	markup := bytes.Replace(raw, []byte("A normal quote for"), []byte("<strong>A normal quote</strong> for"), 1)
	marked, err := ExtractShellLanguageSource("_content/testimonials.yaml", markup)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range marked.Slots {
		if s.Role == "structured/quote" && strings.Contains(s.Unit.Source, "A normal quote") {
			if _, _, err := sharedRepresentationRuleDelta(*marked, markup, []string{s.Unit.ID}, SharedQuoteSoftWrapRule); err == nil {
				t.Fatal("markup quote accepted")
			}
		}
	}
}
