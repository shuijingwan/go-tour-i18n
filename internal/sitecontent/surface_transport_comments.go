package sitecontent

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// These constructions identify ordinary occurrences inside teaching prose.
// Matching a Go identifier's spelling alone never releases its binding.
var surfaceTeachingNouns = regexp.MustCompile(`\b(?:` +
	`(?:error with a |with a greeting )(message)\.|` +
	`quer(?:y|ies) for (albums) that have the specified artist name\.|` +
	`inventory is (enough) for the order\.|` +
	`record (album)(?: data)?\.|` +
	`adds an (album) from JSON received in the request body\.|` +
	`Add the new (album) to the slice\.|` +
	`locates the (album) whose ID value matches the id|` +
	`returns that (album) as a response\.|` +
	`an (album) whose ID value matches the parameter\.|` +
	`list of all (albums) as JSON\.` +
	`)$`)

func surfaceTeachingOccurrence(body string, start, end int) bool {
	for _, match := range surfaceTeachingNouns.FindAllStringSubmatchIndex(body, -1) {
		for i := 2; i < len(match); i += 2 {
			if match[i] == start && match[i+1] == end {
				return true
			}
		}
	}
	return false
}

func surfaceCommandPrompt(slot Unit, atom int) bool {
	p := slot.Protected[atom]
	if p.Role != "atom" || p.Binding != nil || p.Raw != "Prompt" || !strings.Contains(slot.Locator, "#html/li:") {
		return false
	}
	// The existing prose parser owns this window label. A command in code,
	// attributes, links, or an adjacent atom cannot supply the phrase.
	before, after, ok := strings.Cut(slot.Source, p.Token)
	return ok && strings.HasSuffix(before, "In the Command ") && strings.HasPrefix(after, " window that appears,")
}

type surfaceCommentCoordinate struct {
	Block    string `json:"block"`
	Position int    `json:"position"`
}

func commentCoordinate(b i18n.CommentRevisionBody) surfaceCommentCoordinate {
	return surfaceCommentCoordinate{b.Coordinate, b.Position}
}

type surfaceCommentPatch struct {
	Coordinate surfaceCommentCoordinate `json:"coordinate"`
	Original   string                   `json:"original"`
	Body       Unit                     `json:"body"`
	Released   map[string]int           `json:"released,omitempty"`
}

type surfaceCommentDraft struct {
	patch  surfaceCommentPatch
	region i18n.SurfaceTransportRegion
	atoms  []i18n.SurfaceTransportRegion
}

func (a PageAdapter) surfaceCommentDrafts(origin PageAdapter, raw, candidate []byte) ([]surfaceCommentDraft, error) {
	return a.surfaceCommentDraftsWithQC(origin, raw, candidate, false)
}

func (a PageAdapter) surfaceCommentDraftsWithQC(origin PageAdapter, raw, candidate []byte, qcTeaching bool) ([]surfaceCommentDraft, error) {
	return a.surfaceCommentDraftsWithRoles(origin, raw, candidate, qcTeaching, false)
}

func (a PageAdapter) surfaceCommentDraftsWithRoles(origin PageAdapter, raw, candidate []byte, qcTeaching, currentRoles bool) ([]surfaceCommentDraft, error) {
	source, err := a.CommentRevisionBodies(a.Source)
	if err != nil || len(source) == 0 {
		return nil, nil // no proved comment coordinates; ordinary Surface is unchanged
	}
	target, err := a.CommentRevisionBodies(candidate)
	if err != nil {
		return nil, nil
	}
	byCoordinate := map[surfaceCommentCoordinate]i18n.CommentRevisionBody{}
	for _, b := range target {
		key := commentCoordinate(b)
		if _, exists := byCoordinate[key]; exists {
			return nil, fmt.Errorf("duplicate Surface target teaching comment coordinate")
		}
		byCoordinate[key] = b
	}
	// A historical response may use an already authenticated private scaffold
	// containing opaque translated comments. Its bytes are not canonical
	// language authority. Bind source-selected coordinates in that scaffold
	// without using its translated prose to select teaching comments.
	var scaffold map[surfaceCommentCoordinate]i18n.CommentRevisionBody
	if !bytes.Equal(a.Source, origin.Source) {
		if a.Document.Path != origin.Document.Path || digest(origin.Source) != origin.Document.SourceSHA {
			return nil, fmt.Errorf("Surface comment scaffold identity mismatch")
		}
		bodies, err := a.CommentRevisionBodies(origin.Source)
		if err != nil {
			return nil, err
		}
		scaffold = map[surfaceCommentCoordinate]i18n.CommentRevisionBody{}
		for _, body := range bodies {
			key := commentCoordinate(body)
			if _, ok := scaffold[key]; ok {
				return nil, fmt.Errorf("duplicate Surface scaffold comment coordinate")
			}
			scaffold[key] = body
		}
	}
	var out []surfaceCommentDraft
	for _, b := range source {
		key := commentCoordinate(b)
		targetBody, ok := byCoordinate[key]
		if !ok {
			continue
		}
		mapped := b
		if scaffold != nil {
			var exists bool
			mapped, exists = scaffold[key]
			if !exists {
				continue
			}
		}
		var sourceBody, targetUnit Unit
		var native bool
		if scaffold == nil || bytes.Equal(a.Source[b.Start:b.End], origin.Source[mapped.Start:mapped.End]) {
			var slot surfaceCommentSlot
			slot, native, err = surfaceFormalComment(origin, raw, mapped)
			if err != nil {
				return nil, err
			}
			if native {
				sourceBody, targetUnit = slot.body, slot.body
				targetUnit.Source = slot.response
				// A composed native atom may hold a revised opaque value. Its
				// region identity and lexical proof still come from the source.
				physical, err := restoreBlock(slot.body, slot.body.Source)
				if err != nil {
					return nil, err
				}
				if original := slotAtComment(a, b); original >= 0 && physical != string(a.Source[b.Start:b.End]) {
					sourceBody = a.Document.Slots[original]
				}
			}
		}
		if scaffold != nil && !native {
			// Only the exact source-selected comment inside an opaque
			// scaffold interval may use the coordinate-bound body editor.
			opaque := true
			for _, slot := range origin.Document.Slots {
				if mapped.Start < slot.End && mapped.End > slot.Start {
					opaque = false
					break
				}
			}
			if !opaque {
				continue
			}
		}
		if !native {
			sourceBody = b.Adapter.(revisionCommentBody).unit
			targetUnit = targetBody.Adapter.(revisionCommentBody).unit
		}
		original := string(candidate[targetBody.Start:targetBody.End])
		if targetUnit, err = surfaceCommentPayloadMapping(targetUnit, original, native); err != nil {
			return nil, fmt.Errorf("Surface teaching comment does not restore exact original payload at %s/%d: %w", b.Coordinate, b.Position, err)
		}
		pieces, err := protectionPieces(sourceBody)
		if err != nil {
			return nil, err
		}
		originalSource := string(a.Source[b.Start:b.End])
		if restored, err := restoreBlock(sourceBody, sourceBody.Source); err != nil || restored != originalSource {
			return nil, fmt.Errorf("Surface teaching comment does not restore exact source payload")
		}
		prefix := fmt.Sprintf("%s#teaching-body/%s/%d@%d", a.Document.Path, key.Block, key.Position, b.Start)
		region := func(kind, coordinate, source, target string) i18n.SurfaceTransportRegion {
			return i18n.SurfaceTransportRegion{ID: digest([]byte(a.Document.Units[0].ID + "/" + kind + "/" + coordinate)), Kind: kind, SourceCoordinate: coordinate, Preview: source, RestoredPreview: target}
		}
		draft := surfaceCommentDraft{
			patch:  surfaceCommentPatch{Coordinate: key, Original: original, Body: targetUnit},
			region: region("teaching-comment", prefix, originalSource, original),
			atoms:  make([]i18n.SurfaceTransportRegion, len(targetUnit.Protected)),
		}
		for _, p := range pieces {
			if p.token == nil || p.token.Role != "atom" || p.token.Binding != nil || !surfaceTeachingOccurrence(originalSource, p.start, p.end) {
				continue
			}
			for i, atom := range targetUnit.Protected {
				if (native && atom.Token == p.token.Token) || (!native && atom.Raw == p.token.Raw && uniqueSurfaceAtom(sourceBody, atom.Raw) && uniqueSurfaceAtom(targetUnit, atom.Raw)) {
					draft.atoms[i] = region("natural-language-atom", fmt.Sprintf("%s/atom@%d:%d", prefix, b.Start+p.start, b.Start+p.end), p.token.Raw, atom.Raw)
				}
			}
		}
		if qcTeaching || currentRoles {
			// Native atoms use the passed raw's exact token correspondence.
			// For an opaque comment, expose only a whole source-selected body
			// with no surviving technical atoms, already present verbatim in
			// the authenticated scaffold. Do not search target prose or infer
			// a target binding from word spelling.
			safeAtoms, sourceAtoms := 0, 0
			for _, piece := range pieces {
				if piece.token == nil {
					continue
				}
				sourceAtoms++
				atom := *piece.token
				if atom.Role != "atom" || atom.Pair != "" || atom.Binding != nil || !(qcTeachingNounOccurrence(originalSource, piece.start, piece.end) || currentRoles && currentTeachingNominalRole(originalSource, piece.start, piece.end)) {
					continue
				}
				safeAtoms++
				if native || currentRoles {
					for j, t := range targetUnit.Protected {
						bound := native && t.Token == atom.Token || !native && t.Raw == atom.Raw && uniqueSurfaceAtom(sourceBody, atom.Raw) && uniqueSurfaceAtom(targetUnit, atom.Raw)
						if bound && t.Role == atom.Role && t.Pair == "" && t.Binding == nil {
							draft.atoms[j] = region("qc-teaching-noun", fmt.Sprintf("%s/qc-noun@%d:%d", prefix, b.Start+piece.start, b.Start+piece.end), atom.Raw, t.Raw)
						}
					}
				}
			}
			if native && safeAtoms > 0 {
				matched := 0
				for _, atom := range draft.atoms {
					if atom.Kind == "qc-teaching-noun" {
						matched++
					}
				}
				if matched != safeAtoms {
					return nil, fmt.Errorf("QC teaching native source correspondence missing")
				}
				draft.region = region("qc-teaching-body", prefix, originalSource, original)
				out = append(out, draft)
				continue
			}
			if !native && sourceAtoms > 0 && safeAtoms == sourceAtoms && len(targetUnit.Protected) == 0 &&
				mapped.Start >= 0 && mapped.End <= len(origin.Source) &&
				string(origin.Source[mapped.Start:mapped.End]) == original {
				// Exact parser-selected opaque body, already in the private
				// scaffold. No target atom mapping is required or fabricated.
				// All source atoms have independent nominal-role proof.
				draft.region = region("qc-teaching-body", prefix, originalSource, original)
				draft.patch.Body = Unit{Source: original}
				draft.atoms = nil
				out = append(out, draft)
				continue
			}
		}
		// A markup-enclosed source body without native token correspondence has
		// a proved mapping only if all source atoms have unambiguous bindings.
		if !native {
			matched := len(sourceBody.Protected) > 0 || currentRoles && len(targetUnit.Protected) == 0
			for _, piece := range pieces {
				if piece.token == nil {
					continue
				}
				atom := *piece.token
				// A positively proved ordinary source occurrence may already
				// be ordinary target prose, rather than a protected atom.
				// No technical or ambiguous source binding gets this exception.
				if atom.Role == "atom" && atom.Binding == nil && (surfaceTeachingOccurrence(originalSource, piece.start, piece.end) || currentRoles && currentTeachingNominalRole(originalSource, piece.start, piece.end)) && !uniqueSurfaceAtom(targetUnit, atom.Raw) {
					count := 0
					for _, q := range targetUnit.Protected {
						if q.Raw == atom.Raw {
							count++
						}
					}
					if count == 0 {
						continue
					}
				}
				matched = matched && uniqueSurfaceAtom(sourceBody, atom.Raw) && uniqueSurfaceAtom(targetUnit, atom.Raw)
			}
			if !matched {
				continue
			}
		}
		out = append(out, draft)
	}
	return out, nil
}

// The native response slot can include literal edge whitespace outside the
// source-selected comment payload. Keep those bytes in the opaque ordinary
// response; only the exact extracted payload participates in the editor.
// Never remove a token or normalize the restored candidate.
func surfaceCommentPayloadMapping(u Unit, original string, native bool) (Unit, error) {
	restored, err := restoreBlock(u, u.Source)
	if err != nil {
		return Unit{}, err
	}
	if restored == original {
		return u, nil
	}
	if native && strings.Trim(restored, " \t\r\n") == original {
		u.Source = strings.Trim(u.Source, " \t\r\n")
		got, err := restoreBlock(u, u.Source)
		if err == nil && got == original {
			return u, nil
		}
	}
	return Unit{}, fmt.Errorf("native=%t restored=%q expected=%q", native, restored, original)
}

func uniqueSurfaceAtom(u Unit, value string) bool {
	count := 0
	for _, p := range u.Protected {
		if p.Role == "atom" && p.Binding == nil && p.Raw == value {
			count++
		}
	}
	return count == 1
}

// Translate the original full-Page tokens to their exact local source slot
// tokens. This uses the already proved ordinary raw, never a target search.
type surfaceCommentSlot struct {
	index    int
	body     Unit
	response string
}

func slotAtComment(a PageAdapter, b i18n.CommentRevisionBody) int {
	for i, u := range a.Document.Slots {
		if u.Start == b.Start && u.End == b.End && strings.Contains(u.Locator, "#teaching-comment:") {
			return i
		}
	}
	return -1
}

func surfaceFormalComment(a PageAdapter, raw []byte, b i18n.CommentRevisionBody) (surfaceCommentSlot, bool, error) {
	if i := slotAtComment(a, b); i >= 0 {
		u := a.Document.Slots[i]
		slot := -1
		for j, p := range a.Document.Units[0].Protected {
			if p.Role != "boundary" {
				continue
			}
			slot++
			if slot != i {
				continue
			}
			formal := a.Document.Units[0].Protected
			nextIndex := j + 1 + len(u.Protected)
			if nextIndex >= len(formal) {
				return surfaceCommentSlot{}, false, fmt.Errorf("Surface teaching comment missing closing slot boundary")
			}
			atoms, next := formal[j+1:nextIndex], formal[nextIndex]
			start, end := bytes.Index(raw, []byte(p.Token))+len(p.Token), bytes.Index(raw, []byte(next.Token))
			if next.Role != "boundary" || start > end {
				return surfaceCommentSlot{}, false, fmt.Errorf("Surface teaching comment slot boundary mismatch")
			}
			pairs := []string{}
			for k, atom := range atoms {
				if atom.Raw != u.Protected[k].Raw {
					return surfaceCommentSlot{}, false, fmt.Errorf("Surface teaching comment atom lost source binding")
				}
				pairs = append(pairs, atom.Token, u.Protected[k].Token)
			}
			return surfaceCommentSlot{i, u, strings.NewReplacer(pairs...).Replace(string(raw[start:end]))}, true, nil
		}
		return surfaceCommentSlot{}, false, fmt.Errorf("Surface teaching comment slot unavailable")
	}
	return surfaceCommentSlot{}, false, nil
}

// Visit the same gaps and atoms used by the sealed comment codec, in response
// order. Each visit corresponds to exactly one stored comment part.
func walkSurfaceCommentParts(body Unit, visit func(string, int)) {
	remaining := body.Source
	for remaining != "" {
		next, start := -1, len(remaining)
		for i, atom := range body.Protected {
			if j := strings.Index(remaining, atom.Token); j >= 0 && j < start {
				start, next = j, i
			}
		}
		visit(remaining[:start], -1)
		if next < 0 {
			break
		}
		atom := body.Protected[next]
		visit(atom.Token, next)
		remaining = remaining[start+len(atom.Token):]
	}
}

func (draft surfaceCommentDraft) appendParts(p *surfacePageTransport, wanted map[string]bool, add func(surfaceTransportPart)) error {
	selected := wanted[draft.region.ID]
	patch := draft.patch
	patch.Body.Protected = nil
	var baseline strings.Builder
	addPart := func(value, region string) {
		baseline.WriteString(value)
		add(surfaceTransportPart{Value: value, Region: region, Comment: len(p.Comments) + 1, Slot: -1, Atom: -1, FormalAtom: -1})
	}
	for _, atom := range draft.atoms {
		selected = selected || wanted[atom.ID]
	}
	if !selected {
		return nil
	}
	walkSurfaceCommentParts(draft.patch.Body, func(value string, index int) {
		if index < 0 {
			prose := ""
			if wanted[draft.region.ID] {
				prose = draft.region.ID
			}
			addPart(value, prose)
			return
		}
		atom := draft.patch.Body.Protected[index]
		if region := draft.atoms[index].ID; wanted[region] {
			addPart(atom.Raw, region)
			if patch.Released == nil {
				patch.Released = map[string]int{}
			}
			patch.Released[atom.Raw]++
		} else {
			addPart(atom.Token, "")
			patch.Body.Protected = append(patch.Body.Protected, atom)
		}
	})
	patch.Body.Source = baseline.String()
	body := revisionCommentBody{unit: patch.Body, original: patch.Original}
	if text, err := body.restore(patch.Body.Source, patch.Released); err != nil || string(text) != patch.Original {
		return fmt.Errorf("Surface teaching comment baseline is not exact: %v", err)
	}
	p.Comments = append(p.Comments, patch)
	return nil
}

func (p *surfacePageTransport) restoreComments(candidate []byte, values [][]string) ([]byte, error) {
	owner := p.Origin
	if p.canonicalCommentSource != nil {
		owner = *p.canonicalCommentSource
	}
	bodies, err := owner.CommentRevisionBodies(candidate)
	if err != nil {
		return nil, err
	}
	positions := make(map[surfaceCommentCoordinate]int, len(p.Comments))
	for i, patch := range p.Comments {
		if _, found := positions[patch.Coordinate]; found {
			return nil, fmt.Errorf("duplicate Surface comment patch")
		}
		positions[patch.Coordinate] = i
	}
	var out bytes.Buffer
	pos := 0
	for _, b := range bodies {
		key := commentCoordinate(b)
		i, wanted := positions[key]
		if !wanted {
			continue
		}
		delete(positions, key)
		patch := p.Comments[i]
		if b.Start < pos || b.Start >= b.End || b.End > len(candidate) || string(candidate[b.Start:b.End]) != patch.Original {
			return nil, fmt.Errorf("Surface teaching comment original payload drift")
		}
		body := revisionCommentBody{unit: patch.Body, original: patch.Original}
		edited, err := body.restore(strings.Join(values[i], ""), patch.Released)
		if err != nil {
			return nil, fmt.Errorf("Surface teaching comment %s/%d: %w", key.Block, key.Position, err)
		}
		out.Write(candidate[pos:b.Start])
		out.Write(edited)
		pos = b.End
	}
	if len(positions) > 0 {
		return nil, fmt.Errorf("Surface teaching comment coordinate disappeared")
	}
	out.Write(candidate[pos:])
	return out.Bytes(), nil
}

// Reinsert already decoded comment parts through their original source slot
// tokens. Comments with no native slot stay inside opaque scaffold gaps.
func (p *surfacePageTransport) composeComments(origin PageAdapter, ordinary string, values [][]string) (PageAdapter, string, error) {
	owner := p.Origin
	if p.canonicalCommentSource != nil {
		owner = *p.canonicalCommentSource
	}
	bodies, err := owner.CommentRevisionBodies(origin.Source)
	if err != nil {
		return PageAdapter{}, "", err
	}
	coordinates := map[surfaceCommentCoordinate]i18n.CommentRevisionBody{}
	for _, b := range bodies {
		key := commentCoordinate(b)
		if _, found := coordinates[key]; found {
			return PageAdapter{}, "", fmt.Errorf("duplicate Surface ordinary teaching coordinate")
		}
		coordinates[key] = b
	}
	parts := make([][]surfaceTransportPart, len(p.Comments))
	for _, part := range p.Parts {
		if part.Comment > 0 {
			parts[part.Comment-1] = append(parts[part.Comment-1], part)
		}
	}
	editable := map[int]string{}
	var patches []bridgeSourcePatch
	for i, patch := range p.Comments {
		b, ok := coordinates[patch.Coordinate]
		if !ok {
			return PageAdapter{}, "", fmt.Errorf("Surface ordinary teaching coordinate missing")
		}
		body := revisionCommentBody{unit: patch.Body, original: patch.Original}
		response := strings.Join(values[i], "")
		if response == patch.Body.Source {
			continue
		}
		edited, err := body.restore(response, patch.Released)
		if err != nil {
			return PageAdapter{}, "", err
		}
		slot, native, err := surfaceFormalComment(origin, []byte(ordinary), b)
		if err != nil {
			return PageAdapter{}, "", err
		}
		if !native {
			patches = append(patches, bridgeSourcePatch{b.Start, b.End, edited})
			continue
		}
		value, err := slot.composeResponse(patch, parts[i], values[i])
		if err != nil {
			return PageAdapter{}, "", err
		}
		editable[slot.index] = value
	}
	if len(patches)+len(editable) == 0 {
		return origin, ordinary, nil
	}
	next, raw, err := origin.composeBridgePage([]byte(ordinary), patches, editable)
	return next, string(raw), err
}

func (slot surfaceCommentSlot) composeResponse(patch surfaceCommentPatch, parts []surfaceTransportPart, values []string) (string, error) {
	mapped := slot.body
	mapped.Source = slot.response
	mapped, err := surfaceCommentPayloadMapping(mapped, patch.Original, true)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	trimmed := strings.TrimLeft(slot.response, " \t\r\n")
	if mapped.Source != slot.response {
		out.WriteString(slot.response[:len(slot.response)-len(trimmed)])
	}
	retained := map[string]bool{}
	for _, atom := range patch.Body.Protected {
		retained[atom.Token] = true
	}
	at, mismatch := 0, false
	walkSurfaceCommentParts(mapped, func(baseline string, index int) {
		if at >= len(parts) || mismatch {
			mismatch = true
			return
		}
		value := values[at]
		if index >= 0 {
			atom := &mapped.Protected[index]
			if retained[atom.Token] {
				mismatch = value != atom.Token
			} else {
				baseline = atom.Raw
				mismatch = patch.Released[atom.Raw] == 0
				atom.Raw = value
			}
			value = atom.Token
		}
		mismatch = mismatch || parts[at].Value != baseline
		out.WriteString(value)
		at++
	})
	if mismatch || at != len(parts) {
		return "", fmt.Errorf("Surface ordinary teaching part correspondence mismatch")
	}
	if mapped.Source != slot.response {
		out.WriteString(trimmed[len(mapped.Source):])
	}
	return out.String(), nil
}
