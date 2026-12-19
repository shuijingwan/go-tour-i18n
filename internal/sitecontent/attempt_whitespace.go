package sitecontent

import (
	"bytes"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"golang.org/x/net/html"
)

// InspectStructuralWhitespace traces exact source-token expansions. It does
// not protect target prose, infer translations or change any representation.
func (a PageAdapter) InspectStructuralWhitespace(raw []byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	d, err := ParseWorkflowDocument(documentSource(a.Document), a.Source, a.Document.StableIndex)
	if err != nil || !reflect.DeepEqual(d.Units, a.Document.Units) || !reflect.DeepEqual(d.Slots, a.Document.Slots) {
		return nil, "", fmt.Errorf("protected whitespace requires exact canonical source mapping")
	}
	return a.inspectStructuralWhitespace(raw, a.Document.Units[0], a.Restore)
}

// The caller has reconstructed an exact, sealed source-owned ordinary decoder.
// Recover its physical source trace even when composition changed opaque atom
// values, but only if the parser proves every slot coordinate and token identity.
func (a PageAdapter) InspectSealedStructuralWhitespace(raw []byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	source, err := a.sealedStructuralWhitespaceSourceUnit()
	if err != nil {
		return nil, "", err
	}
	return a.inspectStructuralWhitespace(raw, source, a.Restore, true)
}

// Derive physical source coordinates independently of already composed opaque
// token values. A current editor and a legacy sealed editor need the same
// parser-owned trace; neither can infer coordinates from translated bytes.
func (a PageAdapter) sealedStructuralWhitespaceSourceUnit() (Unit, error) {
	d, err := ParseWorkflowDocument(documentSource(a.Document), a.Source, a.Document.StableIndex)
	if err != nil || d.SourceSHA != a.Document.SourceSHA || len(d.Units) != 1 || len(a.Document.Units) != 1 || len(d.Slots) != len(a.Document.Slots) {
		return Unit{}, fmt.Errorf("sealed whitespace source mapping mismatch")
	}
	for i, s := range d.Slots {
		p := a.Document.Slots[i]
		if s.Start != p.Start || s.End != p.End || s.Locator != p.Locator {
			return Unit{}, fmt.Errorf("sealed whitespace source coordinate mismatch")
		}
	}
	tokens, bound := d.Units[0].Protected, a.Document.Units[0].Protected
	if len(tokens) != len(bound) {
		return Unit{}, fmt.Errorf("sealed whitespace source token count mismatch")
	}
	for i, token := range tokens {
		p := bound[i]
		token.Raw, p.Raw = "", ""
		if !reflect.DeepEqual(token, p) {
			return Unit{}, fmt.Errorf("sealed whitespace source token metadata mismatch")
		}
	}
	return d.Units[0], nil
}

func (a PageAdapter) inspectStructuralWhitespace(raw []byte, sourceUnit Unit, restore func(string) ([]byte, error), sealedBoundary ...bool) ([]i18n.StructuralWhitespaceRepair, string, error) {
	restored, err := restore(string(raw))
	if err != nil {
		return nil, "", err
	}
	// Source coordinates precede any deletions already frozen in the decoder.
	pieces, err := protectionPieces(sourceUnit)
	if err != nil {
		return nil, "", err
	}
	byToken := map[string]protectedPiece{}
	for _, p := range pieces {
		if p.token != nil {
			byToken[p.token.Token] = p
		}
	}
	tokens := append([]ProtectedToken(nil), a.Document.Units[0].Protected...)
	sort.Slice(tokens, func(i, j int) bool {
		return strings.Index(string(raw), tokens[i].Token) < strings.Index(string(raw), tokens[j].Token)
	})
	var expanded strings.Builder
	origins := []int{}
	starts := make([]int, len(tokens))
	pos := 0
	for i, token := range tokens {
		at := strings.Index(string(raw), token.Token)
		if at < pos {
			return nil, "", fmt.Errorf("protected whitespace token order/identity mismatch")
		}
		expanded.Write(raw[pos:at])
		for range at - pos {
			origins = append(origins, -1)
		}
		starts[i] = expanded.Len()
		expanded.WriteString(token.Raw)
		for range len(token.Raw) {
			origins = append(origins, i)
		}
		pos = at + len(token.Token)
	}
	expanded.Write(raw[pos:])
	for range len(raw) - pos {
		origins = append(origins, -1)
	}
	candidate := bridgeEOF(restored)
	if !bytes.Equal(bridgeEOF([]byte(expanded.String())), candidate) {
		return nil, "", fmt.Errorf("protected whitespace expansion is not exact original restore")
	}
	// Whitespace-preserving HTML needs a separate semantic proof.
	styled := false
	z := html.NewTokenizer(bytes.NewReader(a.Source))
	for typ := z.Next(); typ != html.ErrorToken; typ = z.Next() {
		if typ == html.StartTagToken || typ == html.SelfClosingTagToken {
			for _, attr := range z.Token().Attr {
				switch attr.Key {
				case "xml:space":
					styled = true
				case "style":
					// Unrelated presentation declarations do not preserve whitespace.
					// Conservatively reject the white-space family and CSS escapes
					// or comments that could obscure a property; do not parse CSS.
					styled = styled || strings.Contains(strings.ToLower(attr.Val), "white-space") ||
						strings.Contains(attr.Val, "\\") || strings.Contains(attr.Val, "/*")
				}
			}
		}
	}
	var repairs []i18n.StructuralWhitespaceRepair
	paragraphBoundary := false
	offset := 0
	for li, line := range bytes.Split(candidate, []byte{'\n'}) {
		end := len(line)
		start := end
		for start > 0 && (line[start-1] == ' ' || line[start-1] == '\t' || line[start-1] == '\r') {
			start--
		}
		if start != end {
			r := i18n.StructuralWhitespaceRepair{Line: li + 1, Start: offset + start, End: offset + end, Whitespace: string(line[start:]), OpaqueLine: start == 0}
			for at := r.Start; at < r.End; {
				if origins[at] < 0 {
					r.OpaqueLine = false
					at++
					continue
				}
				i := origins[at]
				stop := at + 1
				for stop < r.End && origins[stop] == i {
					stop++
				}
				token, p := tokens[i], byToken[tokens[i].Token]
				// A sealed ordinary response may expose the same single Markdown
				// paragraph-tail space already proved by the boundary policy,
				// now on its own whitespace-only line. Keep the LF and every
				// other boundary byte opaque, and prove rendered equality below.
				if len(sealedBoundary) > 0 && sealedBoundary[0] && !styled && path.Ext(a.Document.Path) == ".md" &&
					r.OpaqueLine && r.End-r.Start == 1 && at == r.Start && stop-at == 1 && at == starts[i] && candidate[at] == ' ' &&
					p.token != nil && token.Raw == p.token.Raw && a.proseBoundarySpace(p, ".md") {
					for _, slot := range a.Document.Slots {
						_, locator, _ := strings.Cut(slot.Locator, "#")
						if slot.End == p.start && strings.HasPrefix(locator, "markdown/Paragraph:") {
							r.Origins = append(r.Origins, i18n.StructuralWhitespaceOrigin{Token: token.Token, RawSHA256: digest([]byte(token.Raw)), SourceStart: p.start, SourceEnd: p.end, TokenStart: 0, TokenEnd: 1, Owner: slot.Locator})
						}
					}
					paragraphBoundary = true
					at = stop
					continue
				}
				owner, unique := bridgeFormattingOwner(a.Document, p)
				slotIndex := -1
				for si, slot := range a.Document.Slots {
					if slot.Start == owner.Start && slot.End == owner.End {
						slotIndex = si
					}
				}
				_, locator, _ := strings.Cut(owner.Locator, "#")
				context, _, _ := strings.Cut(locator, ":")
				prose := false
				switch context {
				case "markdown/Paragraph", "markdown/TextBlock", "markdown/list-item", "html/p", "html/li", "html/td", "html/th", "html/h1", "html/h2", "html/h3", "html/h4", "html/h5", "html/h6", "html/text-block":
					prose = true
				}
				// Keep LF opaque. Only the indentation after that LF belongs to
				// this repair; never a hard break, pair, code or boundary payload.
				if !unique || !prose || styled || token.Role != "atom" || token.Binding != nil || token.Pair != fmt.Sprintf("slot%d/", slotIndex) || !bridgeFormattingWhitespace(token.Raw) || at-starts[i] < 1 ||
					p.token == nil || !strings.HasPrefix(p.token.Raw, token.Raw) {
					return nil, "", fmt.Errorf("representation/recovery blocker: trailing whitespace at line %d is not proved prose formatting (%s)", li+1, token.Token)
				}
				r.Origins = append(r.Origins, i18n.StructuralWhitespaceOrigin{Token: token.Token, RawSHA256: digest([]byte(token.Raw)), SourceStart: p.start, SourceEnd: p.end, TokenStart: at - starts[i], TokenEnd: stop - starts[i], Owner: owner.Locator})
				at = stop
			}
			repairs = append(repairs, r)
		}
		offset += len(line) + 1
	}
	if paragraphBoundary {
		var repaired bytes.Buffer
		pos := 0
		for _, r := range repairs {
			repaired.Write(candidate[pos:r.Start])
			pos = r.End
		}
		repaired.Write(candidate[pos:])
		if err := validatePageStructure(a.Document, a.Source, repaired.Bytes()); err != nil {
			return nil, "", err
		}
		before, beforeErr := renderBoundaryMarkdown(candidate)
		after, afterErr := renderBoundaryMarkdown(repaired.Bytes())
		if beforeErr != nil || afterErr != nil || !bytes.Equal(before, after) {
			return nil, "", fmt.Errorf("sealed Markdown paragraph whitespace changes rendering")
		}
	}
	fingerprint := identity(struct {
		Source       string
		Units, Slots []Unit
	}{digest(a.Source), a.Document.Units, a.Document.Slots})
	return repairs, fingerprint, nil
}
