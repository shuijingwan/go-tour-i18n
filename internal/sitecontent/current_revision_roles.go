package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Ordinary nominal roles in parser-selected teaching prose. The groups name
// grammatical objects and modifiers, not a list of replaceable Go identifiers.
// A standalone reference, a call, an expression, or a quoted identifier does
// not acquire language authority just because its spelling is a common word.
var currentTeachingNominalRoles = []*regexp.Regexp{
	regexp.MustCompile(`\bwith (?:a|an) ([a-z]+)(?:[,.;]|$)`),
	regexp.MustCompile(`\b(?:takes|accepts|receives) ([a-z]+) [a-z]+ as\b`),
	regexp.MustCompile(`\b(?:associate|compare|combine) ([a-z]+) with ([a-z]+)(?:[.,;]|$)`),
	regexp.MustCompile(`\bfor each ([a-z]+)(?:[.,;]|$)`),
	regexp.MustCompile(`\b[sS]lice of (?:[a-z]+ )?([a-z]+)(?:[,.;]|$)`),
	regexp.MustCompile(`\bone of the [a-z]+ ([a-z]+) selected\b`),
	regexp.MustCompile(`\bthe ([a-z]+) entry prefix\b`),
	regexp.MustCompile(`\bRequest [a-z]+ ([a-z]+) for the ([a-z]+)\.`),
	regexp.MustCompile(`\bdata from returned ([a-z]+)\.`),
}

func currentTeachingNominalRole(body string, start, end int) bool {
	if start < 0 || start >= end || end > len(body) {
		return false
	}
	word := body[start:end]
	if len(word) < 2 || token.Lookup(word).IsKeyword() || types.Universe.Lookup(word) != nil ||
		strings.ContainsAny(word, "_`") {
		return false
	}
	// Unambiguous source occurrence. A second reference of the same spelling
	// in the same body would require a finer coordinate proof.
	count := 0
	for _, p := range teachingASCIIIdentifier.FindAllStringIndex(body, -1) {
		if body[p[0]:p[1]] == word {
			count++
		}
	}
	if count != 1 {
		return false
	}
	for _, rule := range currentTeachingNominalRoles {
		for _, match := range rule.FindAllStringSubmatchIndex(body, -1) {
			for i := 2; i < len(match); i += 2 {
				if match[i] == start && match[i+1] == end {
					return true
				}
			}
		}
	}
	return qcTeachingNounOccurrence(body, start, end)
}

// CurrentRevisionProjection composes the existing source-owned Page mapping
// and its ordinary protected response. The full ordinary response remains
// editable with its original token rules; source-selected teaching bodies
// additionally have their own exact payload boundaries. This is transport
// material for an independently authorized QC revision, not language authority.
func (a PageAdapter) CurrentRevisionProjection(origin i18n.TranslationUnitAdapter, raw, reviewed []byte) (i18n.SurfaceTransportProjection, i18n.TranslationUnitAdapter, error) {
	var zero i18n.SurfaceTransportProjection
	got, err := origin.Restore(string(raw))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		return zero, nil, fmt.Errorf("current revision baseline mismatch: %v", err)
	}
	if selected, ok := origin.(interface {
		currentOrdinaryRevisionBaseline([]byte, []byte) (i18n.TranslationUnitAdapter, []byte, error)
	}); ok {
		origin, raw, err = selected.currentOrdinaryRevisionBaseline(raw, reviewed)
		if err != nil {
			return zero, nil, err
		}
	}
	if previous, ok := origin.(*surfacePageTransport); ok {
		if previous.CurrentQC {
			p := *previous
			p.Template = strings.TrimSuffix(string(raw), "\n")
			codec, err := json.Marshal(&p)
			return i18n.SurfaceTransportProjection{Kind: "ordinary-current", Template: p.Template, Codec: codec}, &p, err
		}
		if previous.Ordinary {
			origin = previous.Origin
		} else {
			origin, raw, _, err = a.BridgeSurfaceRevision(previous, raw, reviewed)
			if err != nil {
				return zero, nil, err
			}
		}
	}
	var page PageAdapter
	var parent *currentRevisionParent
	ordinaryOwner := origin
	if approved, ok := origin.(*approvedOrdinaryBridge); ok {
		page = approved.old
		if approved.ordinary != nil {
			ordinaryOwner = approved.ordinary
		}
		parent = &currentRevisionParent{Token: approved.parentToken, Value: approved.parent, Left: approved.left, Right: approved.right}
	} else if provider, ok := origin.(interface{ surfaceTransportPageOrigin() PageAdapter }); ok {
		page = provider.surfaceTransportPageOrigin()
	} else {
		return zero, nil, fmt.Errorf("current revision source mapping unavailable: %T", origin)
	}
	p := &surfacePageTransport{Schema: "go-learning/surface-page-codec/v1", UnitID: a.Document.Units[0].ID, CanonicalSourceSHA256: a.Document.SourceSHA, Origin: page, CurrentQC: true, CurrentParent: parent}
	if ws, ok := ordinaryOwner.(*whitespaceOrdinaryBridge); ok {
		p.WhitespaceTeaching = ws.canonicalTeaching
		if p.WhitespaceTeaching == nil {
			p.WhitespaceTeaching = ws.teaching
		}
	}
	// Keep source formatting atoms intact. The existing WS1 owner proves
	// any required deletion from a failed current response, then the next
	// ordinary projection consumes the repaired mapping.
	if err = p.bindOrdinaryBridge(a); err != nil {
		return zero, nil, err
	}
	commentRaw := raw
	if parent != nil {
		commentRaw = []byte(strings.Replace(string(raw), parent.Token, parent.Value, 1))
	}
	drafts, err := a.surfaceCommentDraftsWithRoles(page, commentRaw, reviewed, false, true)
	if err != nil {
		return zero, nil, err
	}
	var template strings.Builder
	template.WriteString(strings.TrimSuffix(string(raw), "\n"))
	next := 0
	token := func() string {
		v := fmt.Sprintf("⟪GTI18N_%s_%06d⟫", digest(append([]byte(p.UnitID), raw...))[:8], next)
		next++
		return v
	}
	add := func(part surfaceTransportPart) {
		part.Token = token()
		template.WriteString(part.Token)
		if part.Region != "" {
			part.End = token()
			template.WriteString(part.Value)
			template.WriteString(part.End)
		}
		p.Parts = append(p.Parts, part)
	}
	var regions []i18n.SurfaceTransportRegion
	var editable []string
	opaque := map[surfaceCommentCoordinate]bool{}
	if len(drafts) != 0 {
		bodies, err := a.CommentRevisionBodies(page.Source)
		if err != nil {
			return zero, nil, err
		}
		for _, body := range bodies {
			opaque[commentCoordinate(body)] = slotAtComment(page, body) < 0
		}
	}
	for _, draft := range drafts {
		// Native teaching prose is already editable in the ordinary response.
		// Add a separate body editor only for a source-owned lexical release,
		// or for a source-selected body that was historically opaque.
		wanted := map[string]bool{}
		for _, atom := range draft.atoms {
			if atom.ID != "" {
				wanted[atom.ID] = true
				regions = append(regions, atom)
				editable = append(editable, atom.ID)
			}
		}
		if len(wanted) == 0 && !opaque[draft.patch.Coordinate] {
			continue
		}
		wanted[draft.region.ID] = true
		regions = append(regions, draft.region)
		editable = append(editable, draft.region.ID)
		if err := draft.appendParts(p, wanted, add); err != nil {
			return zero, nil, err
		}
	}
	p.canonicalCommentSource = &a
	p.Template = template.String()
	got, err = p.Restore(p.Template)
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		return zero, nil, fmt.Errorf("current revision projection changed candidate: %v", err)
	}
	codec, err := json.Marshal(p)
	if err != nil {
		return zero, nil, err
	}
	return i18n.SurfaceTransportProjection{Kind: "ordinary-current", Available: regions, Editable: editable, Template: p.Template, Codec: codec}, p, nil
}

// Carry an already accepted formatting-only response into the ordinary
// source-owned editor. The historical decoder proves the response; the new
// editor keeps its deleted formatting atoms fixed to their accepted values.
// No historical finding or edit-control permission becomes current authority.
func (p *qc033InlineWhitespaceResponse) currentOrdinaryRevisionBaseline(raw, reviewed []byte) (i18n.TranslationUnitAdapter, []byte, error) {
	if len(p.rawParts) != len(p.edits)+1 || len(p.pageParts) != len(p.rawParts) {
		return nil, nil, fmt.Errorf("accepted formatting response shape mismatch")
	}
	ordinary := []byte(strings.Join(p.rawParts, ""))
	page := p.base.page
	expanded, tokens, err := expandPageBoundaryTokens(page.Document.Units[0], ordinary)
	if err != nil {
		return nil, nil, err
	}
	var prior bytes.Buffer
	var deleted []span
	remaining := string(raw)
	for i, part := range p.rawParts {
		var ok bool
		remaining, ok = strings.CutPrefix(remaining, part)
		if !ok {
			return nil, nil, fmt.Errorf("accepted formatting response changed protected bytes")
		}
		prior.WriteString(p.pageParts[i])
		if i == len(p.edits) {
			break
		}
		edit := p.edits[i]
		if next, kept := strings.CutPrefix(remaining, edit.control); kept {
			remaining = next
		} else {
			// The historical proof identified the kept and joined payloads.
			// Derive the exact deleted prefix/suffix around the unchanged join.
			at := 0
			if edit.joined != "" {
				at = strings.Index(edit.kept, edit.joined)
				if at < 0 || strings.Count(edit.kept, edit.joined) != 1 {
					return nil, nil, fmt.Errorf("accepted formatting join is ambiguous")
				}
			}
			if at > 0 {
				deleted = append(deleted, span{start: prior.Len(), end: prior.Len() + at})
			}
			end := at + len(edit.joined)
			if end < len(edit.kept) {
				deleted = append(deleted, span{start: prior.Len() + end, end: prior.Len() + len(edit.kept)})
			}
		}
		prior.WriteString(edit.kept)
	}
	if remaining != "" || !bytes.Equal(expanded, prior.Bytes()) {
		return nil, nil, fmt.Errorf("accepted formatting ancestor mismatch")
	}
	removed := map[string]bool{}
	for _, interval := range deleted {
		at := interval.start
		for _, e := range tokens {
			if e.restoredAt < at || e.restoredAt >= interval.end {
				continue
			}
			token := e.piece.token
			if e.restoredAt != at || at+len(token.Raw) > interval.end || token.Role != "atom" || token.Binding != nil || !bridgeFormattingWhitespace(token.Raw) {
				return nil, nil, fmt.Errorf("accepted formatting deletion is not a complete source atom")
			}
			removed[token.Token] = true
			at += len(token.Raw)
		}
		if at != interval.end {
			return nil, nil, fmt.Errorf("accepted formatting deletion lacks exact source mapping")
		}
	}
	// Reuse FormalPage to bind the same local and global token set. Only
	// the already proved formatting atom payloads become empty.
	doc := page.Document
	doc.Units = append([]Unit(nil), doc.Slots...)
	want := append([]ProtectedToken(nil), page.Document.Units[0].Protected...)
	at := 0
	for i, slot := range doc.Units {
		if at >= len(want) || want[at].Role != "boundary" {
			return nil, nil, fmt.Errorf("accepted formatting slot boundary mismatch")
		}
		at++
		slot.Protected = append([]ProtectedToken(nil), slot.Protected...)
		for j, token := range slot.Protected {
			if at >= len(want) || want[at].Raw != token.Raw {
				return nil, nil, fmt.Errorf("accepted formatting slot atom mismatch")
			}
			if removed[want[at].Token] {
				slot.Protected[j].Raw, want[at].Raw = "", ""
			}
			at++
		}
		doc.Units[i] = slot
	}
	formal, err := FormalPage(doc, page.Source, page.Document.StableIndex)
	if err != nil || !reflect.DeepEqual(formal.Units[0].Protected, want) || formal.Units[0].Source != page.Document.Units[0].Source {
		return nil, nil, fmt.Errorf("accepted formatting ordinary token mapping mismatch: %v", err)
	}
	decoder := *p.base
	decoder.page = PageAdapter{formal, page.Source}
	got, err := decoder.Restore(string(ordinary))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		return nil, nil, fmt.Errorf("accepted formatting ordinary inverse mismatch: %v", err)
	}
	return &decoder, ordinary, nil
}

func (p *surfacePageTransport) CurrentRevisionTransport() bool { return p.CurrentQC }

// Flatten the existing approved-interval opaque parent into the same current
// source codec. The parent has no proved child correspondence; keep its
// exact boundaries and value. It is never reopened by word matching.
type currentRevisionParent struct {
	Token string `json:"token"`
	Value string `json:"value"`
	Left  string `json:"left"`
	Right string `json:"right"`
}

// Compose the already proved normal paragraph-boundary deletion into the
// private current source mapping, instead of inheriting a historical policy.
func (a PageAdapter) BridgePageBoundaryRevision(raw, reviewed []byte) (i18n.TranslationUnitAdapter, []byte, error) {
	restored, err := a.Restore(string(raw))
	if err != nil {
		return nil, nil, err
	}
	normalized, offsets, err := a.normalizePageBoundaryCandidate(raw, restored)
	if err != nil || len(offsets) == 0 || !bytes.Equal(bridgeEOF(normalized), reviewed) {
		return nil, nil, fmt.Errorf("Page boundary source proof mismatch: %v", err)
	}
	patches := make([]bridgeSourcePatch, 0, len(offsets))
	for _, offset := range offsets {
		patches = append(patches, bridgeSourcePatch{start: offset, end: offset + 1})
	}
	next, template, err := a.composeBridgePage(raw, patches, nil)
	if err != nil {
		return nil, nil, err
	}
	got, err := next.Restore(string(template))
	if err != nil || !bytes.Equal(bridgeEOF(got), reviewed) {
		return nil, nil, fmt.Errorf("Page boundary ordinary rebase mismatch: %v", err)
	}
	return next, template, nil
}

// Use the already verified current editor to trace an actual failed response.
// Only the ordinary inverse is composed; the WS1 interface remains
// deletion-only and never edits any model-supplied language payload.
func (p *surfacePageTransport) currentWhitespaceOrigin(raw []byte) (*whitespaceOrdinaryBridge, []byte, error) {
	if !p.CurrentQC || p.CurrentParent != nil || p.canonicalCommentSource == nil {
		return nil, nil, fmt.Errorf("current editor has no ordinary whitespace source proof")
	}
	reviewed, err := p.Restore(string(raw))
	if err != nil {
		return nil, nil, err
	}
	origin, ordinary, err := p.ordinaryResponse(string(raw))
	if err != nil {
		return nil, nil, err
	}
	decoder, err := p.canonicalCommentSource.surfaceOrdinaryDecoderWithRoles(origin, p.WhitespaceTeaching, false, true)
	if err != nil {
		return nil, nil, err
	}
	var bridge *whitespaceOrdinaryBridge
	if ws, ok := decoder.(*whitespaceOrdinaryBridge); ok {
		bridge = ws
		// When the existing private mapping has the same physical token
		// metadata, prefer that source trace over composed atom lengths.
		if physical, err := origin.sealedStructuralWhitespaceSourceUnit(); err == nil {
			bridge.sourceUnit = physical
		}
	} else {
		physical, err := origin.sealedStructuralWhitespaceSourceUnit()
		if err != nil {
			return nil, nil, err
		}
		bridge = &whitespaceOrdinaryBridge{page: origin, sourceUnit: physical, currentRoles: true}
	}
	got, err := bridge.Restore(ordinary)
	if err != nil || !bytes.Equal(bridgeEOF(got), bridgeEOF(reviewed)) {
		return nil, nil, fmt.Errorf("current whitespace ordinary inverse mismatch: %v", err)
	}
	return bridge, bridgeEOF([]byte(ordinary)), nil
}

func (p *surfacePageTransport) ProveEditableStructuralWhitespace(raw, restored []byte) error {
	bridge, ordinary, err := p.currentWhitespaceOrigin(raw)
	if err != nil {
		return err
	}
	return bridge.ProveEditableStructuralWhitespace(ordinary, restored)
}

func (p *surfacePageTransport) InspectStructuralWhitespace(raw []byte) ([]i18n.StructuralWhitespaceRepair, string, error) {
	bridge, ordinary, err := p.currentWhitespaceOrigin(raw)
	if err != nil {
		return nil, "", err
	}
	return bridge.page.inspectStructuralWhitespace(ordinary, bridge.sourceUnit, bridge.Restore, true)
}

func (p *surfacePageTransport) BridgeWhitespaceRevision(raw, reviewed []byte, repairs []i18n.StructuralWhitespaceRepair) (i18n.TranslationUnitAdapter, []byte, error) {
	bridge, ordinary, err := p.currentWhitespaceOrigin(raw)
	if err != nil {
		return nil, nil, err
	}
	proved, _, err := bridge.page.inspectStructuralWhitespace(ordinary, bridge.sourceUnit, bridge.Restore, true)
	if err != nil || !reflect.DeepEqual(proved, repairs) {
		return nil, nil, fmt.Errorf("current WS1 exact source repair mismatch: %v", err)
	}
	return bridge.composeWhitespaceDeletion(ordinary, reviewed, repairs)
}
