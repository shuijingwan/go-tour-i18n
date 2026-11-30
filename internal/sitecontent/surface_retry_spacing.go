package sitecontent

import (
	"bytes"
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
)

// ProveOrdinaryRetrySpacing makes an in-memory witness with the unchanged
// ordinary Page inverse. Only raw-space insertions are tried; neither this
// witness nor new output coordinates are exposed to Generation.
func (a PageAdapter) ProveOrdinaryRetrySpacing(raw, restored, candidate []byte, defects []languageaudit.Diagnostic) ([]byte, error) {
	if a.Document.UnitScope != PageContract || len(a.Document.Units) != 1 {
		return nil, fmt.Errorf("ordinary spacing proof requires a Page")
	}
	expanded, tokens, err := expandPageBoundaryTokens(a.Document.Units[0], raw)
	if err != nil || !bytes.Equal(expanded, restored) {
		return nil, fmt.Errorf("ordinary spacing proof requires exact Page expansion: %v", err)
	}
	_, view, err := a.LanguageAuditDocuments(candidate)
	if err != nil {
		return nil, err
	}
	pairs := map[[2]rune]bool{}
	for _, d := range defects {
		if d.Class != "script-adjacency" || d.Owner != view.Owner || d.VisibleStart < 0 || d.VisibleEnd != d.VisibleStart+2 {
			return nil, fmt.Errorf("unsupported ordinary retry language defect: %s", d.Class)
		}
		matches := 0
		for _, block := range view.Blocks {
			if block.Locator != d.Locator {
				continue
			}
			// Audit identity normalization splits pieces without changing
			// their text. Opaque pieces contribute a single replacement rune.
			var visible []rune
			for _, piece := range block.Pieces {
				if piece.Kind == languageaudit.Opaque {
					visible = append(visible, '\ufffc')
				} else {
					visible = append(visible, []rune(piece.Text)...)
				}
			}
			if d.VisibleEnd > len(visible) {
				return nil, fmt.Errorf("spacing diagnostic outside visible block")
			}
			pairs[[2]rune{visible[d.VisibleStart], visible[d.VisibleStart+1]}] = true
			matches++
		}
		if matches != 1 {
			return nil, fmt.Errorf("spacing diagnostic has no exact visible block")
		}
	}

	// Track the raw edges of editable text and simple protected word atoms.
	// Link/link-label delimiters have no visible text. Other protected
	// payloads are barriers. Restore must still accept every insertion.
	type edge struct {
		r        rune
		start    int
		end      int
		editable bool
	}
	var prev edge
	var scratch bytes.Buffer
	written, insertions := 0, 0
	join := func(next edge) {
		if pairs[[2]rune{prev.r, next.r}] && (prev.editable || next.editable) {
			at := next.start
			if prev.editable {
				at = prev.end
			}
			scratch.Write(raw[written:at])
			scratch.WriteByte(' ')
			insertions++
			written = at
		}
		prev = next
	}
	literal := func(start, end int) {
		for start < end {
			r, n := utf8.DecodeRune(raw[start:end])
			join(edge{r, start, start + n, true})
			start += n
		}
	}
	at := 0
	for _, e := range tokens {
		literal(at, e.rawAt)
		token := e.piece.token
		at = e.rawAt + len(token.Token)
		switch {
		case (token.Role == "open" || token.Role == "close") && token.Pair != "":
			continue
		case token.Role == "atom" && token.Raw != "" && allSpacingWordRunes(token.Raw):
			first, _ := utf8.DecodeRuneInString(token.Raw)
			last, _ := utf8.DecodeLastRuneInString(token.Raw)
			join(edge{r: first, start: e.rawAt, end: at})
			prev.r = last
		default:
			prev = edge{}
		}
	}
	literal(at, len(raw))
	if insertions == 0 {
		return nil, fmt.Errorf("script adjacency has no proved editable raw spacing")
	}
	if insertions != len(defects) {
		return nil, fmt.Errorf("script adjacency raw spacing is ambiguous")
	}
	scratch.Write(raw[written:])
	repaired, err := a.Restore(scratch.String())
	if err != nil {
		return nil, fmt.Errorf("ordinary spacing edit does not restore: %w", err)
	}
	return a.NormalizePageBoundaryCandidate(scratch.Bytes(), repaired)
}

func allSpacingWordRunes(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
