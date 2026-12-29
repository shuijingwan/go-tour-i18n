package sitecontent

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"reflect"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
)

// Admit only ordinary Pages whose protected source template proves a v1
// deletion. Actual output must independently pass the same proof after Restore.
func (a PageAdapter) HasPageBoundarySpace() bool {
	if !bytes.Contains(a.Source, []byte(" \n")) || len(a.Document.Units) != 1 {
		return false
	}
	_, offsets, err := a.normalizePageBoundaryCandidate([]byte(a.Document.Units[0].Source), a.Source)
	return err == nil && len(offsets) > 0
}

// NormalizePageBoundaryCandidate implements the v1 candidate byte contract.
// It accepts only exact expansions of the unchanged ordinary Page tokens.
func (a PageAdapter) NormalizePageBoundaryCandidate(raw, restored []byte) ([]byte, error) {
	candidate, _, err := a.normalizePageBoundaryCandidate(raw, restored)
	return candidate, err
}

// The source offsets are the exact locked spaces removed by the v1 policy.
func (a PageAdapter) normalizePageBoundaryCandidate(raw, restored []byte) ([]byte, []int, error) {
	if a.Document.UnitScope != PageContract || len(a.Document.Units) != 1 || digest(a.Source) != a.Document.SourceSHA {
		return restored, nil, nil
	}
	format := path.Ext(a.Document.Path)
	if format != ".html" && format != ".md" {
		return restored, nil, nil
	}
	expanded, tokens, err := expandPageBoundaryTokens(a.Document.Units[0], raw)
	if err != nil {
		return nil, nil, err
	}
	if !bytes.Equal(expanded, restored) {
		return restored, nil, nil
	}
	var remove []pageBoundaryExpansion
	for _, e := range tokens {
		if a.proseBoundarySpace(e.piece, format) {
			remove = append(remove, e)
		}
	}
	if len(remove) == 0 {
		return restored, nil, nil
	}
	canonical, err := ParseWorkflowDocument(documentSource(a.Document), a.Source, a.Document.StableIndex)
	if err != nil || !reflect.DeepEqual(canonical.Units, a.Document.Units) || !reflect.DeepEqual(canonical.Slots, a.Document.Slots) {
		return restored, nil, nil
	}
	var normalized bytes.Buffer
	var sourceOffsets []int
	cursor := 0
	for _, e := range remove {
		i := e.restoredAt
		// The target must also end in non-whitespace. Never mask spaces
		// supplied by Generation or turn a Markdown hard break into prose.
		if i == 0 || strings.ContainsRune(" \t\r\n", rune(restored[i-1])) {
			continue
		}
		if format == ".html" && !ordinaryParagraphTail(restored, i) {
			continue
		}
		normalized.Write(restored[cursor:i])
		cursor = i + 1
		sourceOffsets = append(sourceOffsets, e.piece.start)
	}
	if cursor == 0 {
		return restored, nil, nil
	}
	normalized.Write(restored[cursor:])
	out := normalized.Bytes()
	if err := validatePageStructure(a.Document, a.Source, out); err != nil {
		return restored, nil, nil
	}
	if format == ".md" {
		before, err := renderBoundaryMarkdown(restored)
		if err != nil {
			return restored, nil, nil
		}
		after, err := renderBoundaryMarkdown(out)
		if err != nil || !bytes.Equal(before, after) {
			return restored, nil, nil
		}
	}
	return out, sourceOffsets, nil
}

type pageBoundaryExpansion struct {
	piece             protectedPiece
	rawAt, restoredAt int
}

func expandPageBoundaryTokens(unit Unit, raw []byte) ([]byte, []pageBoundaryExpansion, error) {
	pieces, err := protectionPieces(unit)
	if err != nil {
		return nil, nil, err
	}
	var tokens []pageBoundaryExpansion
	for _, p := range pieces {
		if p.token == nil {
			continue
		}
		at := bytes.Index(raw, []byte(p.token.Token))
		if at < 0 || bytes.Count(raw, []byte(p.token.Token)) != 1 {
			return nil, nil, nil
		}
		tokens = append(tokens, pageBoundaryExpansion{piece: p, rawAt: at})
	}
	sort.Slice(tokens, func(i, j int) bool { return tokens[i].rawAt < tokens[j].rawAt })
	var expanded bytes.Buffer
	cursor := 0
	raw = bytes.TrimSuffix(raw, []byte("\n"))
	for i := range tokens {
		e := &tokens[i]
		end := e.rawAt + len(e.piece.token.Token)
		if e.rawAt < cursor || end > len(raw) {
			return nil, nil, nil
		}
		expanded.Write(raw[cursor:e.rawAt])
		e.restoredAt = expanded.Len()
		expanded.WriteString(e.piece.token.Raw)
		cursor = end
	}
	expanded.Write(raw[cursor:])
	return expanded.Bytes(), tokens, nil
}

// ProveEditablePageBoundaryWhitespace checks continuation admission only.
// The scratch edit removes exact raw-owned suffixes and is never published.
func (a PageAdapter) ProveEditablePageBoundaryWhitespace(raw, restored, normalized []byte) error {
	return a.proveEditablePageWhitespace(raw, restored, normalized, true, a.Restore)
}

// An imported ordinary decoder can prove editable suffixes directly from its
// own token expansion, including when it owns a private source scaffold.
func (a PageAdapter) ProveEditableStructuralWhitespace(raw, restored []byte) error {
	return a.proveEditablePageWhitespace(raw, restored, restored, false, a.Restore)
}

func (a PageAdapter) proveEditablePageWhitespace(raw, restored, normalized []byte, normalize bool, restore func(string) ([]byte, error)) error {
	if a.Document.UnitScope != PageContract || len(a.Document.Units) != 1 {
		return fmt.Errorf("editable whitespace requires an exact Page mapping")
	}
	expanded, tokens, err := expandPageBoundaryTokens(a.Document.Units[0], raw)
	if err != nil {
		return err
	}
	before, want := bytes.Split(restored, []byte{'\n'}), bytes.Split(normalized, []byte{'\n'})
	if !bytes.Equal(expanded, restored) || len(before) != len(want) {
		return fmt.Errorf("editable whitespace expansion does not match candidate")
	}
	var scratch bytes.Buffer
	cursor, offset := 0, 0
	for i, line := range want {
		body := bytes.TrimRight(line, " \t\r")
		if len(body) != len(line) {
			if !bytes.Equal(before[i], line) {
				return fmt.Errorf("unproved editable whitespace at candidate line %d", i+1)
			}
			start, end := offset+len(body), offset+len(line)
			rawAt, restoredAt := 0, 0
			for _, e := range tokens {
				if e.restoredAt >= end {
					break
				}
				tokenEnd := e.restoredAt + len(e.piece.token.Raw)
				if tokenEnd > start {
					return fmt.Errorf("protected trailing whitespace at candidate line %d", i+1)
				}
				rawAt, restoredAt = e.rawAt+len(e.piece.token.Token), tokenEnd
			}
			start, end = rawAt+start-restoredAt, rawAt+end-restoredAt
			if start < cursor || end > len(raw) || !bytes.Equal(raw[start:end], line[len(body):]) {
				return fmt.Errorf("unproved editable raw interval at candidate line %d", i+1)
			}
			scratch.Write(raw[cursor:start])
			cursor, want[i] = end, body
		}
		offset += len(before[i]) + 1
	}
	scratch.Write(raw[cursor:])
	if !normalize && cursor == 0 {
		return fmt.Errorf("no editable trailing whitespace in restored candidate")
	}
	inverse, err := restore(scratch.String())
	if err != nil {
		return fmt.Errorf("editable whitespace repair violates Page Restore: %w", err)
	}
	if normalize {
		inverse, err = a.NormalizePageBoundaryCandidate(scratch.Bytes(), inverse)
		if err != nil {
			return err
		}
	}
	if !bytes.Equal(inverse, bytes.Join(want, []byte{'\n'})) {
		return fmt.Errorf("editable whitespace repair does not reproduce the expected candidate")
	}
	return nil
}

func (a PageAdapter) proseBoundarySpace(p protectedPiece, format string) bool {
	if p.token.Role != "boundary" || p.token.Binding != nil || p.token.Pair != "" || p.start == 0 ||
		p.end > len(a.Source) || p.end < p.start || !bytes.Equal(a.Source[p.start:p.end], []byte(p.token.Raw)) ||
		strings.ContainsRune(" \t\r\n", rune(a.Source[p.start-1])) {
		return false
	}
	want := "markdown/Paragraph:"
	if format == ".html" {
		want = "html/p:"
	}
	owners := 0
	for _, slot := range a.Document.Slots {
		if slot.End == p.start {
			_, locator, _ := strings.Cut(slot.Locator, "#")
			if !strings.HasPrefix(locator, want) {
				return false
			}
			owners++
		}
	}
	if owners != 1 {
		return false
	}
	if format == ".html" {
		return strings.HasPrefix(p.token.Raw, " \n</p>") && ordinaryParagraphTail(a.Source, p.start)
	}
	return strings.HasPrefix(p.token.Raw, " \n\n")
}

// Match a text token directly inside an unstyled, top-level bare <p>. For
// normal HTML flow the trailing space immediately before its LF and closing
// tag collapses. Require this shape independently on both source and target.
func ordinaryParagraphTail(b []byte, space int) bool {
	z := html.NewTokenizer(bytes.NewReader(b))
	body, err := parseMetadata(b, func(int, int, string) {})
	if err != nil {
		return false
	}
	position, paragraphStart := 0, -1
	inParagraph, matched := false, false
	for {
		typ := z.Next()
		start := position
		raw := z.Raw()
		position += len(raw)
		switch typ {
		case html.ErrorToken:
			return z.Err() == io.EOF && matched
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == "style" || t.Data == "link" || t.Data == "script" {
				return false
			}
			for _, attr := range t.Attr {
				if attr.Key == "style" || attr.Key == "xml:space" {
					return false
				}
			}
			if bytes.Equal(raw, []byte("<p>")) && start >= body && len(bytes.TrimSpace(b[body:start])) == 0 {
				inParagraph, paragraphStart = true, position
			}
		case html.EndTagToken:
			if z.Token().Data == "p" {
				inParagraph = false
			}
		case html.TextToken:
			if inParagraph && start == paragraphStart && space >= start && space == position-2 &&
				bytes.HasSuffix(raw, []byte(" \n")) && bytes.HasPrefix(b[position:], []byte("</p>")) {
				matched = true
			}
		}
	}
}

// Match the frozen web Markdown renderer in internal/site/render.go.
func renderBoundaryMarkdown(b []byte) ([]byte, error) {
	body, _, templated, err := PageRenderInput(b)
	if err != nil || templated {
		return nil, fmt.Errorf("unproved Markdown boundary rendering: %v", err)
	}
	md := goldmark.New(goldmark.WithParserOptions(parser.WithHeadingAttribute(), parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
		goldmark.WithExtensions(extension.Typographer, extension.Linkify, extension.DefinitionList, extension.Table))
	var out bytes.Buffer
	err = md.Convert(body, &out)
	return out.Bytes(), err
}
