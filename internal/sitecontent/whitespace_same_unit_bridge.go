package sitecontent

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Private response mapping. Formal source/input/Unit and the WS1 codec never
// change. Proved formatting payloads become fixed repaired values; source-proved
// teaching prose is released only through the ordinary source-coordinate rebase.
type whitespaceOrdinaryBridge struct {
	page          PageAdapter
	sourceUnit    Unit
	teaching      map[int]bool
	originalAtoms map[int]map[string]string
	// Surface persists WS1 teaching keys in canonical coordinates, even when
	// opaque patches shift the private slots used to restore a response.
	canonicalTeaching map[int]bool
	qcTeachingProof   bool
	currentRoles      bool
}

// Only expose the source-owned mapping to the existing Surface region builder;
// this does not expose the WS1 codec or authorize any editable region.
func (p *whitespaceOrdinaryBridge) surfaceTransportPageOrigin() PageAdapter { return p.page }

func (p *whitespaceOrdinaryBridge) ProtectedInput(g *i18n.Glossary) (string, []string, error) {
	return p.page.ProtectedInput(g)
}
func (p *whitespaceOrdinaryBridge) Restore(raw string) ([]byte, error) {
	check := func(s Unit, value string, source []byte) error {
		if originals := p.originalAtoms[s.Start]; len(originals) > 0 {
			// Check ordinary edits against the original, source-bound syntax.
			// The already checked Surface payload remains an opaque atom.
			s.Protected = append([]ProtectedToken(nil), s.Protected...)
			for i, token := range s.Protected {
				if original, ok := originals[token.Token]; ok {
					s.Protected[i].Raw = original
				}
			}
		}
		if !p.teaching[s.Start] {
			return validatePageSlotSyntax(s, value, source)
		}
		// Reuse the body protector's syntax/technical-token checks, not its
		// current-validation transport authority. Only proven source articles
		// differ from the canonical teaching slot's spelling-based identity set.
		body := revisionCommentBody{unit: s, original: string(source[s.Start:s.End])}
		_, err := body.Restore(value)
		return err
	}
	return reconstructWorkflow(p.page.Document, p.page.Source, map[string]string{p.page.Document.Units[0].ID: strings.TrimSuffix(raw, "\n")}, check)
}

func (p *whitespaceOrdinaryBridge) ProveEditableStructuralWhitespace(raw, restored []byte) error {
	return p.page.proveEditablePageWhitespace(raw, restored, restored, false, p.Restore)
}

func (p *whitespaceOrdinaryBridge) InspectStructuralWhitespace(raw []byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	return p.page.inspectStructuralWhitespace(raw, p.sourceUnit, p.Restore)
}

func (*whitespaceOrdinaryBridge) UnrestrictedRevisionTransport() bool { return true }
func (*whitespaceOrdinaryBridge) Validate([]byte, *i18n.Glossary) error {
	return fmt.Errorf("bridge response is not a formal validator")
}

func (a PageAdapter) BridgeWhitespaceRevision(origin, reviewed []byte, repairs []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	proved, _, err := a.InspectStructuralWhitespace(origin)
	if err != nil || !reflect.DeepEqual(proved, repairs) || len(repairs) == 0 {
		return nil, nil, fmt.Errorf("WS1 bridge source coordinate proof mismatch: %v", err)
	}
	released, teaching, err := a.whitespaceBridgeTeachingArticles()
	if err != nil {
		return nil, nil, err
	}
	if len(released) > 0 {
		a, origin, err = a.bridgeReleaseSourceAtoms(released, origin)
		if err != nil {
			return nil, nil, err
		}
	}
	bridge := &whitespaceOrdinaryBridge{page: a, sourceUnit: a.Document.Units[0], teaching: teaching}
	return bridge.composeWhitespaceDeletion(origin, reviewed, repairs)
}

// A previously composed ordinary mapping retains its original source trace,
// teaching checks and opaque payloads. Prove the new deletion against that
// exact mapping, rather than rebuilding it from the canonical English Page.
func (p *whitespaceOrdinaryBridge) BridgeWhitespaceRevision(origin, reviewed []byte, repairs []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	proved, _, err := p.InspectStructuralWhitespace(origin)
	if err != nil || !reflect.DeepEqual(proved, repairs) || len(repairs) == 0 {
		return nil, nil, fmt.Errorf("WS1 composed bridge source coordinate proof mismatch: %v", err)
	}
	return p.composeWhitespaceDeletion(origin, reviewed, repairs)
}

func (p *whitespaceOrdinaryBridge) composeWhitespaceDeletion(origin, reviewed []byte, repairs []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	a := p.page
	// Trace the original ordinary response by exact unique token identities.
	// Every deletion is a frozen candidate coordinate; target words and token
	// occurrence guesses play no role in either the template or opaque values.
	deleted := map[int]bool{}
	for _, r := range repairs {
		for i := r.Start; i < r.End; i++ {
			deleted[i] = true
		}
	}
	tokens := append([]ProtectedToken(nil), a.Document.Units[0].Protected...)
	sort.Slice(tokens, func(i, j int) bool {
		return bytes.Index(origin, []byte(tokens[i].Token)) < bytes.Index(origin, []byte(tokens[j].Token))
	})
	var template bytes.Buffer
	values := map[string]string{}
	var boundaryPatches []bridgeSourcePatch
	pos, expanded, count := 0, 0, 0
	filter := func(b []byte) []byte {
		var out bytes.Buffer
		for _, value := range b {
			if deleted[expanded] {
				count++
			} else {
				out.WriteByte(value)
			}
			expanded++
		}
		return out.Bytes()
	}
	for _, token := range tokens {
		at := bytes.Index(origin, []byte(token.Token))
		if at < pos || bytes.Count(origin, []byte(token.Token)) != 1 {
			return nil, nil, fmt.Errorf("WS1 bridge ordinary token identity/order mismatch")
		}
		template.Write(filter(origin[pos:at]))
		value := string(filter([]byte(token.Raw)))
		if value != token.Raw {
			if token.Role == "boundary" && token.Binding == nil && strings.HasPrefix(token.Raw, " \n\n") && value == token.Raw[1:] {
				proved := false
				for _, repair := range repairs {
					for _, source := range repair.Origins {
						if source.Token == token.Token && source.RawSHA256 == digest([]byte(token.Raw)) && source.TokenStart == 0 && source.TokenEnd == 1 && source.SourceStart >= 0 && source.SourceStart < len(a.Source) && a.Source[source.SourceStart] == ' ' {
							boundaryPatches = append(boundaryPatches, bridgeSourcePatch{start: source.SourceStart, end: source.SourceStart + 1})
							proved = true
						}
					}
				}
				if !proved {
					return nil, nil, fmt.Errorf("WS1 bridge paragraph boundary source proof missing")
				}
			} else {
				if token.Role != "atom" || token.Binding != nil || !bridgeFormattingWhitespace(token.Raw) || !strings.HasPrefix(value, "\n") {
					return nil, nil, fmt.Errorf("WS1 bridge cannot change technical/structural payload")
				}
				values[token.Token] = value
			}
		}
		template.WriteString(token.Token)
		pos = at + len(token.Token)
	}
	template.Write(filter(origin[pos:]))
	if count != len(deleted) || len(values)+len(boundaryPatches) == 0 {
		return nil, nil, fmt.Errorf("WS1 bridge incomplete protected deletion trace")
	}
	d := a.Document
	d.Units = append([]Unit(nil), d.Units...)
	d.Units[0].Protected = append([]ProtectedToken(nil), d.Units[0].Protected...)
	for i := range d.Units[0].Protected {
		if value, ok := values[d.Units[0].Protected[i].Token]; ok {
			d.Units[0].Protected[i].Raw = value
		}
	}
	d.Slots = append([]Unit(nil), d.Slots...)
	// FormalPage's source-owned boundary order binds each global token to its
	// exact local slot token. Preserve every role/pair/binding and token spelling.
	at := 0
	for i := range d.Slots {
		if at >= len(d.Units[0].Protected) || d.Units[0].Protected[at].Role != "boundary" {
			return nil, nil, fmt.Errorf("WS1 bridge slot boundary mismatch")
		}
		at++
		d.Slots[i].Protected = append([]ProtectedToken(nil), d.Slots[i].Protected...)
		for j := range d.Slots[i].Protected {
			if at >= len(d.Units[0].Protected) || a.Document.Units[0].Protected[at].Raw != d.Slots[i].Protected[j].Raw {
				return nil, nil, fmt.Errorf("WS1 bridge slot atom binding mismatch")
			}
			d.Slots[i].Protected[j].Raw = d.Units[0].Protected[at].Raw
			at++
		}
	}
	decoder := *p
	decoder.page = PageAdapter{d, a.Source}
	baseline := bridgeEOF(template.Bytes())
	if len(boundaryPatches) > 0 {
		next, raw, err := decoder.page.composeBridgePage(baseline, boundaryPatches, nil)
		if err != nil {
			return nil, nil, err
		}
		teaching := map[int]bool{}
		atoms := map[int]map[string]string{}
		for i, s := range decoder.page.Document.Slots {
			shifted := next.Document.Slots[i].Start
			if decoder.teaching[s.Start] {
				teaching[shifted] = true
			}
			if binding := decoder.originalAtoms[s.Start]; binding != nil {
				atoms[shifted] = binding
			}
		}
		decoder.page, decoder.teaching, decoder.originalAtoms = next, teaching, atoms
		decoder.sourceUnit = next.Document.Units[0]
		baseline = raw
	}
	got, err := decoder.Restore(string(baseline))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		return nil, nil, fmt.Errorf("WS1 bridge ordinary inverse mismatch: %v", err)
	}
	return &decoder, baseline, nil
}

// A narrow source grammar proof, within parser-owned teaching bodies only.
// Bare code references ("return a", "variable a"), quoted/code atoms and
// ambiguous same-spelling references remain protected. No target is inspected.
func (a PageAdapter) whitespaceBridgeTeachingArticles() (map[[2]int]bool, map[int]bool, error) {
	released, teaching := map[[2]int]bool{}, map[int]bool{}
	for _, slot := range a.Document.Slots {
		if !strings.Contains(slot.Locator, "#teaching-comment:") {
			continue
		}
		pieces, err := protectionPieces(slot)
		if err != nil {
			return nil, nil, err
		}
		for i, p := range pieces {
			if p.token == nil || p.token.Role != "atom" || p.token.Binding != nil {
				continue
			}
			switch p.token.Raw {
			case "a", "an", "the":
			default:
				continue
			}
			// Determiner following a preposition and followed by a lexical
			// ordinary word. A code-bound next word is not positive proof.
			before := strings.Fields(string(a.Source[slot.Start : slot.Start+p.start]))
			if len(before) == 0 || (before[len(before)-1] != "as" && before[len(before)-1] != "about") || i+1 >= len(pieces) || pieces[i+1].token != nil {
				continue
			}
			after := pieces[i+1].text
			if len(after) == 0 || (after[0] != ' ' && after[0] != '\t') {
				continue
			}
			after = strings.TrimLeft(after, " \t")
			end := 0
			for end < len(after) && after[end] >= 'a' && after[end] <= 'z' {
				end++
			}
			if end == 0 || (end < len(after) && !strings.ContainsRune(" \t.,;:!?", rune(after[end]))) || classifyProseToken(after[:end], "", after[end:]) != naturalLanguage {
				continue
			}
			switch after[:end] {
			case "and", "or", "as", "to", "from", "in", "on", "of", "for", "with", "by", "is", "are", "was", "were", "be", "a", "an", "the":
				continue // A following function word is not an ordinary noun proof.
			}
			unique := true
			for j, q := range pieces {
				if j != i && q.token != nil && q.token.Raw == p.token.Raw {
					unique = false
				}
			}
			if !unique {
				continue
			}
			released[[2]int{slot.Start + p.start, slot.Start + p.end}] = true
			teaching[slot.Start] = true
		}
	}
	return released, teaching, nil
}
