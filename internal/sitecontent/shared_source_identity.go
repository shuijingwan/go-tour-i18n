package sitecontent

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"

	yaml "github.com/shuijingwan/go-tour-i18n/internal/sitecontent/shellyaml"
	"golang.org/x/net/html"
)

// These two English source occurrences assert connective semantics, not a
// target-language replacement. No other entity/name/heading is inferred.
func sharedTranslationConnectiveSlot(raw []byte, slot ShellLanguageSlot) bool {
	if bytes.Contains(raw, []byte("{{")) || bytes.Contains(raw, []byte("}}")) {
		return false // this rule admits static source HTML only
	}
	want := map[string]string{
		"h1": "Go Learning &amp; Documentation Translations",
		"h2": "Support &amp; operating costs",
	}
	z := html.NewTokenizer(bytes.NewReader(raw))
	pos := 0
	stack := []string{}
	hidden := 0
	for {
		typ := z.Next()
		a := pos
		pos += len(z.Raw())
		if typ == html.ErrorToken {
			return false
		}
		if typ == html.TextToken && hidden == 0 && len(stack) != 0 {
			start, end := trimShellSpan(raw, a, pos)
			if slot.Unit.Start == start && slot.Unit.End == end && want[stack[len(stack)-1]] == string(raw[start:end]) && want[stack[len(stack)-1]] != "" {
				return slot.Encoding == "html-text" && slot.Context == "html/"+stack[len(stack)-1]
			}
		}
		if typ == html.StartTagToken {
			t := z.Token()
			if strings.Contains(" pre code script style textarea var kbd samp tt svg math ", " "+t.Data+" ") {
				hidden++
			}
			for _, a := range t.Attr {
				if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" || a.Key == "style" || a.Key == "class" {
					return false // unsupported visibility authority; never guess CSS
				}
			}
			if !strings.Contains(" area base br col embed hr img input link meta param source track wbr ", " "+t.Data+" ") {
				stack = append(stack, t.Data)
			}
		} else if typ == html.EndTagToken {
			t := z.Token()
			if len(stack) == 0 || stack[len(stack)-1] != t.Data {
				return false
			}
			stack = stack[:len(stack)-1]
			if strings.Contains(" pre code script style textarea var kbd samp tt svg math ", " "+t.Data+" ") {
				hidden--
			}
		}
	}
}

func sharedTranslationConnectiveDelta(old ShellLanguageSource, raw []byte, ids []string) (*ShellLanguageSource, []SharedRepresentationRelease, error) {
	if old.Page == nil || !sharedOwnerEnvelopeValid(old, raw) || len(ids) == 0 {
		return nil, nil, fmt.Errorf("exact translation structured envelope and slots required")
	}
	wanted := map[string]bool{}
	for i, id := range ids {
		if !validSHA(id) || wanted[id] || i > 0 && ids[i-1] >= id {
			return nil, nil, fmt.Errorf("ordered unique connective slot IDs required")
		}
		wanted[id] = true
	}
	slots := append([]ShellLanguageSlot{}, old.Slots...)
	released := []SharedRepresentationRelease{}
	for i, slot := range slots {
		if !wanted[slot.Unit.ID] {
			continue
		}
		delete(wanted, slot.Unit.ID)
		if !sharedTranslationConnectiveSlot(raw, slot) {
			return nil, nil, fmt.Errorf("no exact source-owned visible heading connective")
		}
		locked := []ProtectedToken{}
		count := 0
		for _, p := range slot.Unit.Protected {
			if p.Raw == "&amp;" && p.Role == "atom" && p.Pair == "" && p.Binding == nil && strings.Count(slot.Unit.Source, p.Token) == 1 {
				slots[i].Unit.Source = strings.Replace(slots[i].Unit.Source, p.Token, p.Raw, 1)
				released = append(released, SharedRepresentationRelease{slot.Unit.ID, p})
				count++
			} else {
				locked = append(locked, p)
			}
		}
		if count != 1 {
			return nil, nil, fmt.Errorf("missing/ambiguous/already editable connective binding")
		}
		slots[i].Unit.Protected = locked
	}
	if len(wanted) != 0 {
		return nil, nil, fmt.Errorf("unknown connective slot")
	}
	next, err := finishSharedTranslation(old, raw, slots)
	if err != nil {
		return nil, nil, err
	}
	for i, slot := range old.Slots {
		selected := false
		for _, id := range ids {
			selected = selected || id == slot.Unit.ID
		}
		if !selected && !reflect.DeepEqual(slot, next.Slots[i]) {
			return nil, nil, fmt.Errorf("connective release changed an unselected slot")
		}
	}
	values := map[string]string{}
	for _, s := range next.Slots {
		values[s.Unit.ID] = s.Unit.Source
	}
	round, err := reconstructShellSlots(*next, raw, values)
	if err != nil || !bytes.Equal(round, raw) {
		return nil, nil, fmt.Errorf("connective source round-trip: %v", err)
	}
	return next, released, nil
}

const SharedProtectedSentencePunctuationRule = "go-learning/source-protected-sentence-final-period/v1"

// This is an exact canonical-source assertion, not a lexical name registry.
// Existing entries belong to this versioned rule and must not be retargeted.
// The whole file is bound by sharedRepresentationParserPaths.
type sharedSentenceIdentity struct {
	Path, SourceSHA, SlotID string
	Binding                 ProtectedToken
	Identity, Period, Quote string
}

func sharedSentenceIdentityAt(old ShellLanguageSource, raw []byte, slot ShellLanguageSlot) (*sharedSentenceIdentity, error) {
	a := sharedSentenceIdentity{
		Path: "_content/testimonials.yaml", SourceSHA: "ac356b5080759a9d26aec839339263ad05fed58131a4ba9eeea174af6066e13a",
		SlotID:   "ef75a6c3d66de82bbef6afdaebabdc627ab319c055c097ab0d48f157d8ebebdd",
		Binding:  ProtectedToken{Token: "⟦P10⟧", Raw: "Kubernetes.”", Role: "atom"},
		Identity: "Kubernetes", Period: ".", Quote: "”",
	}
	if old.Path != a.Path || old.SourceSHA != a.SourceSHA || digest(raw) != a.SourceSHA || slot.Unit.ID != a.SlotID || slot.Role != "structured/quote" || slot.Encoding != "yaml-literal" {
		return nil, fmt.Errorf("no exact source-bound sentence identity annotation")
	}
	// Resolve coordinates from the exact canonical source, not token occurrence
	// guesses. ID alone does not bind Start/End or all protected metadata.
	base, err := ExtractShellLanguageSource(a.Path, raw)
	if err != nil {
		return nil, err
	}
	matched := false
	for _, original := range base.Slots {
		if original.Unit.ID == a.SlotID && reflect.DeepEqual(original, slot) {
			matched = true
		}
	}
	if !matched || a.Binding.Raw != a.Identity+a.Period+a.Quote || !strings.HasSuffix(slot.Unit.Source, a.Binding.Token) || strings.Count(slot.Unit.Source, a.Binding.Token) != 1 {
		return nil, fmt.Errorf("source-bound sentence identity coordinate/topology changed")
	}
	bindings := 0
	for _, binding := range slot.Unit.Protected {
		if binding.Token == a.Binding.Token {
			if !reflect.DeepEqual(binding, a.Binding) {
				return nil, fmt.Errorf("source-bound sentence protected binding changed")
			}
			bindings++
		}
	}
	if bindings != 1 {
		return nil, fmt.Errorf("source-bound sentence protected binding missing/duplicate")
	}
	return &a, nil
}

func sharedProtectedSentenceDelta(old ShellLanguageSource, raw []byte, ids []string) (*ShellLanguageSource, []SharedRepresentationRelease, error) {
	if old.Page != nil || len(ids) != 1 || !validSHA(ids[0]) {
		return nil, nil, fmt.Errorf("one exact annotated sentence slot required")
	}
	e := shellExtractor{source: old, raw: raw, occurrences: map[string]int{}}
	e.source.Slots = []ShellLanguageSlot{}
	released := []SharedRepresentationRelease{}
	for _, slot := range old.Slots {
		if slot.Unit.ID != ids[0] {
			e.source.Slots = append(e.source.Slots, slot)
			continue
		}
		a, err := sharedSentenceIdentityAt(old, raw, slot)
		if err != nil {
			return nil, nil, err
		}
		used := map[string]bool{}
		locked := append([]ProtectedToken(nil), slot.Unit.Protected...)
		for i, p := range locked {
			used[p.Token] = true
			if p.Token == a.Binding.Token {
				locked[i].Raw = a.Identity
			}
		}
		quote := ""
		for i := 0; quote == ""; i++ {
			candidate := fmt.Sprintf("⟦P%d⟧", i)
			if !used[candidate] {
				quote = candidate
			}
		}
		// Existing suffix semantics enforce exact membership and the closing
		// quote at the end. The technical identity remains an opaque atom.
		locked = append(locked, ProtectedToken{Token: quote, Raw: a.Quote, Role: "suffix"})
		text := strings.TrimSuffix(slot.Unit.Source, a.Binding.Token) + a.Binding.Token + a.Period + quote
		if err := e.protectedSlot(slot.Unit.Start, slot.Unit.End, text, locked, slot.Role, slot.Context, slot.Encoding); err != nil {
			return nil, nil, err
		}
		released = append(released, SharedRepresentationRelease{SlotID: slot.Unit.ID, Token: a.Binding})
	}
	if len(released) != 1 {
		return nil, nil, fmt.Errorf("unknown/already split annotated sentence slot")
	}
	next, err := e.finish()
	if err != nil {
		return nil, nil, err
	}
	values := map[string]string{}
	for _, slot := range next.Slots {
		values[slot.Unit.ID] = slot.Unit.Source
	}
	round, err := reconstructShellSlots(*next, raw, values)
	if err != nil || !bytes.Equal(round, raw) {
		return nil, nil, fmt.Errorf("source-bound sentence source round-trip: %v", err)
	}
	return next, released, nil
}

const SharedQuoteSoftWrapRule = "go-learning/source-literal-quote-soft-wrap/v1"

// A plain-text quotation is rendered as ordinary HTML text. Its YAML literal
// scalar's internal physical wrapping is formatting rather than a markup or
// machine identity. Prove the decoded source and each release coordinate; do
// not classify markup, blank paragraphs, quoted attributes or code by spelling.
func sharedQuoteSoftWrapDelta(old ShellLanguageSource, raw []byte, ids []string) (*ShellLanguageSource, []SharedRepresentationRelease, error) {
	if old.Role != "testimonials" || old.Page != nil || old.SourceSHA != digest(raw) || len(ids) == 0 {
		return nil, nil, fmt.Errorf("exact testimonial source and slots required")
	}
	wanted := map[string]bool{}
	for i, id := range ids {
		if !validSHA(id) || wanted[id] || (i > 0 && ids[i-1] >= id) {
			return nil, nil, fmt.Errorf("ordered unique quote slot IDs required")
		}
		wanted[id] = true
	}
	e := shellExtractor{source: old, raw: raw, occurrences: map[string]int{}}
	e.source.Slots = []ShellLanguageSlot{}
	released := []SharedRepresentationRelease{}
	for _, slot := range old.Slots {
		u := slot.Unit
		text, locked := u.Source, u.Protected
		if wanted[u.ID] {
			delete(wanted, u.ID)
			if slot.Role != "structured/quote" || slot.Encoding != "yaml-literal" || u.Start < 0 || u.End > len(raw) || u.Start >= u.End {
				return nil, nil, fmt.Errorf("literal quote coordinate required")
			}
			plain, err := restoreBlock(u, u.Source)
			if err != nil {
				return nil, nil, err
			}
			n, err := shellYAMLNode([]byte("value: " + string(raw[u.Start:u.End]) + "\n"))
			if err != nil || n.Kind != yaml.MappingNode || len(n.Content) != 2 || n.Content[1].Kind != yaml.ScalarNode || n.Content[1].Tag != "!!str" || n.Content[1].Style != yaml.LiteralStyle || n.Content[1].Value != plain {
				return nil, nil, fmt.Errorf("literal quote source inverse mismatch: %v", err)
			}
			z := html.NewTokenizer(strings.NewReader(plain))
			if z.Next() != html.TextToken || string(z.Raw()) != plain || z.Next() != html.ErrorToken || strings.Contains(plain, "{{") {
				return nil, nil, fmt.Errorf("only plain HTML quote text may release layout wrapping")
			}
			pieces, err := protectionPieces(u)
			if err != nil {
				return nil, nil, err
			}
			locked = []ProtectedToken{}
			count := len(released)
			for _, piece := range pieces {
				p := piece.token
				if p == nil {
					continue
				}
				if p.Role == "atom" && p.Pair == "" && p.Binding == nil && bridgeFormattingWhitespace(p.Raw) && piece.start > 0 && piece.end < len(plain) && plain[piece.start:piece.end] == p.Raw && !strings.ContainsRune(" \t\r\n", rune(plain[piece.start-1])) && !strings.ContainsRune(" \t\r\n", rune(plain[piece.end])) && hasLanguage(plain[:piece.start]) && hasLanguage(plain[piece.end:]) {
					text = strings.Replace(text, p.Token, p.Raw, 1)
					released = append(released, SharedRepresentationRelease{u.ID, *p})
				} else {
					locked = append(locked, *p)
				}
			}
			if len(released) == count {
				return nil, nil, fmt.Errorf("selected quote has no source-proven soft wrapping")
			}
		}
		if err := e.protectedSlot(u.Start, u.End, text, locked, slot.Role, slot.Context, slot.Encoding); err != nil {
			return nil, nil, err
		}
	}
	if len(wanted) != 0 {
		return nil, nil, fmt.Errorf("unknown quote slot")
	}
	next, err := e.finish()
	if err != nil {
		return nil, nil, err
	}
	if len(next.Slots) != len(old.Slots) {
		return nil, nil, fmt.Errorf("quote release changed slot inventory")
	}
	for i, slot := range old.Slots {
		if !slices.Contains(ids, slot.Unit.ID) && !reflect.DeepEqual(slot, next.Slots[i]) {
			return nil, nil, fmt.Errorf("quote release changed an unselected slot")
		}
	}
	values := map[string]string{}
	for _, slot := range next.Slots {
		values[slot.Unit.ID] = slot.Unit.Source
	}
	got, err := reconstructShellSlots(*next, raw, values)
	if err != nil || !bytes.Equal(got, raw) {
		return nil, nil, fmt.Errorf("quote soft-wrap source round-trip: %v", err)
	}
	return next, released, nil
}
