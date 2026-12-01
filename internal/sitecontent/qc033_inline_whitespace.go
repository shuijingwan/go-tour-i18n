package sitecontent

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"golang.org/x/net/html"
)

// These are physical source byte intervals for the seven instances in the
// sealed QC033 finding. The shared caller binds that finding and its lineage.
var qc033InlineWhitespace = [...]struct {
	start, end int
	token      string
	anchor     bool
}{
	{583, 586, "⟦P13⟧", true},
	{2932, 2941, "⟦P67⟧", true},
	{4022, 4031, "⟦P89⟧", true},
	{4101, 4110, "⟦P92⟧", false},
	{5191, 5200, "⟦P116⟧", true},
	{6876, 6883, "⟦P153⟧", true},
	{7889, 7892, "⟦P170⟧", true},
}

// The response retains the entire inherited protected token stream. Each
// selected token is followed by a deletable copy of its original whitespace,
// whose presence controls whether that token's restored bytes are retained.
type qc033InlineWhitespaceResponse struct {
	base      *whitespaceOrdinaryBridge
	template  string
	rawParts  []string
	pageParts []string
	edits     []qc033WhitespaceEdit
}

type qc033WhitespaceEdit struct {
	control, kept, joined string
}

func (p *whitespaceOrdinaryBridge) ProjectQC033InlineWhitespace(raw, reviewed []byte) (i18n.TranslationUnitAdapter, []byte, error) {
	if digest(p.page.Source) != "b4794678dc335ab850ceb21bc7b3a9896a401717d906a5242758803b444d45bd" {
		return nil, nil, fmt.Errorf("QC033 inline whitespace source identity changed")
	}
	sourcePieces, err := protectionPieces(p.sourceUnit)
	if err != nil {
		return nil, nil, err
	}
	restored, err := p.Restore(string(raw))
	if err != nil || !bytes.Equal(restored, reviewed) {
		return nil, nil, fmt.Errorf("QC033 inherited response does not restore the reviewed candidate: %v", err)
	}
	expanded, tokens, err := expandPageBoundaryTokens(p.page.Document.Units[0], raw)
	if err != nil || !bytes.Equal(expanded, reviewed) {
		return nil, nil, fmt.Errorf("QC033 inherited token expansion does not match the reviewed candidate: %v", err)
	}
	byToken := map[string]pageBoundaryExpansion{}
	for _, token := range tokens {
		byToken[token.piece.token.Token] = token
	}
	bySource := map[[2]int]protectedPiece{}
	for _, piece := range sourcePieces {
		if piece.token != nil {
			bySource[[2]int{piece.start, piece.end}] = piece
		}
	}
	out := &qc033InlineWhitespaceResponse{base: p}
	var template strings.Builder
	rawPos, pagePos := 0, 0
	for _, scope := range qc033InlineWhitespace {
		piece := bySource[[2]int{scope.start, scope.end}]
		token, found := byToken[scope.token]
		if piece.token == nil || piece.token.Token != scope.token || !found || !qc033FormattingAtom(p.page.Document, piece) {
			return nil, nil, fmt.Errorf("QC033 inline whitespace has no exact source token: %s", scope.token)
		}
		space := piece.token.Raw
		rawEnd, pageEnd := token.rawAt+len(scope.token), token.restoredAt+len(space)
		leading, joined := 0, ""
		// P69 is the same visible gap as P67. The selected response moved
		// its original in-anchor wrap to the start of the anchor text.
		if scope.token == "⟦P67⟧" {
			continuation := bySource[[2]int{3008, 3021}]
			next, ok := byToken["⟦P69⟧"]
			anchorText := qc033AnchorTextStart(reviewed, pageEnd)
			if continuation.token == nil || continuation.token.Token != "⟦P69⟧" ||
				!qc033FormattingAtom(p.page.Document, continuation) ||
				!qc033InlineText(p.page.Source, 3008, 3021, false, 0, unicode.IsLetter) ||
				!ok || next.piece.token.Raw != continuation.token.Raw || anchorText < pageEnd || next.restoredAt != anchorText {
				return nil, nil, fmt.Errorf("QC033 inline whitespace anchor prefix proof mismatch")
			}
			leading = len(continuation.token.Raw)
			joined = string(reviewed[pageEnd:anchorText])
		}
		if token.piece.token.Raw != space || rawEnd <= rawPos || token.restoredAt < pagePos ||
			!qc033InlineText(p.page.Source, scope.start, scope.end, scope.anchor, 0, unicode.IsLetter) ||
			!qc033InlineText(reviewed, token.restoredAt, pageEnd, scope.anchor, leading, isHan) {
			return nil, nil, fmt.Errorf("QC033 inline whitespace proof mismatch: %s", scope.token)
		}
		pageEnd += len(joined) + leading
		out.rawParts = append(out.rawParts, string(raw[rawPos:rawEnd]))
		out.pageParts = append(out.pageParts, string(reviewed[pagePos:token.restoredAt]))
		out.edits = append(out.edits, qc033WhitespaceEdit{control: space, kept: string(reviewed[token.restoredAt:pageEnd]), joined: joined})
		template.Write(raw[rawPos:rawEnd])
		template.WriteString(space)
		rawPos, pagePos = rawEnd, pageEnd
	}
	out.rawParts = append(out.rawParts, string(raw[rawPos:]))
	out.pageParts = append(out.pageParts, string(reviewed[pagePos:]))
	template.Write(raw[rawPos:])
	for i, edit := range out.edits {
		if strings.HasPrefix(out.rawParts[i+1], edit.control) {
			return nil, nil, fmt.Errorf("QC033 inline whitespace overlaps an opaque response interval")
		}
	}
	out.template = template.String()
	got, err := out.Restore(out.template)
	if err != nil || !bytes.Equal(got, reviewed) {
		return nil, nil, fmt.Errorf("QC033 inline whitespace projected inverse differs: %v", err)
	}
	return out, []byte(out.template), nil
}

func qc033FormattingAtom(d Document, piece protectedPiece) bool {
	p := piece.token
	if p.Role != "atom" || p.Binding != nil || len(p.Raw) < 2 || !bridgeFormattingWhitespace(p.Raw) {
		return false
	}
	owner, unique := bridgeFormattingOwner(d, piece)
	if !unique {
		return false
	}
	for i, slot := range d.Slots {
		if slot.Start == owner.Start && slot.End == owner.End {
			return p.Pair == fmt.Sprintf("slot%d/", i)
		}
	}
	return false
}

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }

// htmlSpans excludes attributes, code and preformatted text. The only tag
// transition allowed at these coordinates is directly into one anchor's text.
func qc033InlineText(doc []byte, start, end int, anchor bool, leading int, letter func(rune) bool) bool {
	if start < 0 || end <= start || end > len(doc) {
		return false
	}
	var before, after bool
	next := end
	if anchor {
		next = qc033AnchorTextStart(doc, end)
		if next < 0 {
			return false
		}
	}
	err := htmlSpans(doc, 0, "html", func(a, z int, context string) {
		if context != "html" {
			return
		}
		if a < start && ((anchor && end == z) || (!anchor && end < z)) {
			r, _ := utf8.DecodeLastRune(doc[a:start])
			before = letter(r)
			if !anchor {
				r, _ := utf8.DecodeRune(doc[end:z])
				after = letter(r)
			}
		}
		if anchor && a == next && a+leading < z {
			r, _ := utf8.DecodeRune(doc[a+leading : z])
			after = letter(r)
		}
	})
	return err == nil && before && after
}

func qc033AnchorTextStart(doc []byte, end int) int {
	if end < 0 || end >= len(doc) {
		return -1
	}
	z := html.NewTokenizer(bytes.NewReader(doc[end:]))
	if z.Next() != html.StartTagToken {
		return -1
	}
	size := len(z.Raw())
	tag, _ := z.TagName()
	if string(tag) != "a" {
		return -1
	}
	return end + size
}

func (p *qc033InlineWhitespaceResponse) ProtectedInput(g *i18n.Glossary) (string, []string, error) {
	_, tokens, err := p.base.ProtectedInput(g)
	return p.template, tokens, err
}

func (p *qc033InlineWhitespaceResponse) Validate(candidate []byte, g *i18n.Glossary) error {
	return p.base.Validate(candidate, g)
}

func (*qc033InlineWhitespaceResponse) UnrestrictedRevisionTransport() bool { return false }

func (p *qc033InlineWhitespaceResponse) Restore(raw string) ([]byte, error) {
	var out strings.Builder
	for i, part := range p.rawParts {
		var ok bool
		raw, ok = strings.CutPrefix(raw, part)
		if !ok {
			return nil, fmt.Errorf("QC033 inline whitespace response changed protected bytes")
		}
		out.WriteString(p.pageParts[i])
		if i < len(p.edits) {
			edit := p.edits[i]
			if strings.HasPrefix(raw, edit.control) {
				raw = raw[len(edit.control):]
				out.WriteString(edit.kept)
			} else {
				out.WriteString(edit.joined)
			}
		}
	}
	if raw != "" {
		return nil, fmt.Errorf("QC033 inline whitespace response has unexpected bytes")
	}
	return []byte(out.String()), nil
}
