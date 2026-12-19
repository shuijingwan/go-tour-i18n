package sitecontent

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// The sealed codec already names every source boundary/atom. Compose its
// passed response back into an ordinary source-owned response, retaining the
// revised opaque values in their bound atoms or scaffold intervals.
func (a PageAdapter) BridgeSurfaceRevision(decoder i18n.TranslationUnitAdapter, raw, reviewed []byte) (i18n.TranslationUnitAdapter, []byte, []byte, error) {
	p, ok := decoder.(*surfacePageTransport)
	if !ok || p.Ordinary || len(a.Document.Units) != 1 || p.UnitID != a.Document.Units[0].ID || p.CanonicalSourceSHA256 != a.Document.SourceSHA || p.Origin.Document.Path != a.Document.Path || len(p.Origin.Document.Units) != 1 || len(p.Origin.Document.Slots) != len(a.Document.Slots) || digest(p.Origin.Source) != p.Origin.Document.SourceSHA {
		return nil, nil, nil, fmt.Errorf("Surface bridge ordinary source mapping mismatch")
	}
	got, err := p.Restore(string(raw))
	if err != nil || !bytes.Equal(bridgeEOF(got), bridgeEOF(reviewed)) {
		return nil, nil, nil, fmt.Errorf("Surface bridge old response mismatch: %v", err)
	}
	origin, ordinary, err := p.ordinaryResponse(string(raw))
	if err != nil {
		return nil, nil, nil, err
	}
	template := bridgeEOF([]byte(ordinary))
	ordinaryDecoder, err := p.composedOrdinaryDecoder(a, origin, ordinary)
	if err != nil {
		return nil, nil, nil, err
	}
	got, err = ordinaryDecoder.Restore(string(template))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("Surface bridge ordinary restore failed: %w", err)
	}
	if !bytes.Equal(bridgeEOF(got), bridgeEOF(reviewed)) {
		return nil, nil, nil, fmt.Errorf("Surface bridge ordinary restore differs from reviewed candidate")
	}
	oldOrigin, oldOrdinary, err := p.ordinaryResponse(p.Template)
	if err != nil {
		return nil, nil, nil, err
	}
	oldDecoder, err := p.composedOrdinaryDecoder(a, oldOrigin, oldOrdinary)
	if err != nil {
		return nil, nil, nil, err
	}
	old, err := oldDecoder.Restore(oldOrdinary)
	baseline, baselineErr := p.Restore(p.Template)
	if err != nil || baselineErr != nil || !bytes.Equal(bridgeEOF(old), bridgeEOF(baseline)) {
		return nil, nil, nil, fmt.Errorf("Surface bridge ordinary ancestor mismatch")
	}
	return ordinaryDecoder, template, bridgeEOF([]byte(oldOrdinary)), nil
}

// A prior approved interval has no proved child correspondence. Carry its
// complete opaque parent through the same existing ordinary composition.
func (p *surfacePageTransport) composedOrdinaryDecoder(a, origin PageAdapter, raw string) (i18n.TranslationUnitAdapter, error) {
	decoder, err := a.surfaceOrdinaryDecoderWithRoles(origin, p.WhitespaceTeaching, p.QCTeachingProof, p.CurrentQC || p.CurrentSourceRoles)
	if err != nil || p.CurrentParent == nil {
		return decoder, err
	}
	_, tokens, err := decoder.ProtectedInput(nil)
	if err != nil {
		return nil, err
	}
	parent := p.CurrentParent
	return &approvedOrdinaryBridge{old: origin, ordinary: decoder, text: raw, tokens: append(tokens, parent.Token), parentToken: parent.Token, parent: parent.Value, left: parent.Left, right: parent.Right}, nil
}

// Recover the original syntax bindings for native teaching slots. The codec
// stores updated opaque atom values in its existing Page mapping, and WS1
// still declares only its original, source-proved article releases.
func (a PageAdapter) surfaceOrdinaryDecoder(origin PageAdapter, teaching map[int]bool, qcTeachingProof bool) (i18n.TranslationUnitAdapter, error) {
	return a.surfaceOrdinaryDecoderWithRoles(origin, teaching, qcTeachingProof, false)
}

func (a PageAdapter) surfaceOrdinaryDecoderWithRoles(origin PageAdapter, teaching map[int]bool, qcTeachingProof, currentRoles bool) (i18n.TranslationUnitAdapter, error) {
	if len(origin.Document.Slots) != len(a.Document.Slots) {
		return nil, fmt.Errorf("Surface ordinary teaching slot shape mismatch")
	}
	var released map[[2]int]bool
	if len(teaching) > 0 {
		var expected map[int]bool
		var err error
		released, expected, err = a.whitespaceBridgeTeachingArticles()
		if err != nil || !reflect.DeepEqual(expected, teaching) {
			return nil, fmt.Errorf("Surface WS1 teaching mapping identity mismatch: %v", err)
		}
	}
	bridge := &whitespaceOrdinaryBridge{page: origin, teaching: map[int]bool{}, originalAtoms: map[int]map[string]string{}, canonicalTeaching: teaching, qcTeachingProof: qcTeachingProof, currentRoles: currentRoles}
	for i, s := range a.Document.Slots {
		actual := origin.Document.Slots[i]
		if !strings.Contains(actual.Locator, "#teaching-comment:") && !teaching[s.Start] {
			continue
		}
		if actual.Start < 0 || actual.End > len(origin.Source) || actual.Start >= actual.End {
			return nil, fmt.Errorf("Surface ordinary teaching slot coordinate mismatch")
		}
		physical := string(origin.Source[actual.Start:actual.End])
		got, err := restoreBlock(actual, actual.Source)
		if err != nil {
			return nil, err
		}
		if got == physical && !teaching[s.Start] {
			continue
		}
		if s.Locator != actual.Locator || string(a.Source[s.Start:s.End]) != physical {
			return nil, fmt.Errorf("Surface ordinary teaching source mismatch")
		}
		pieces, err := protectionPieces(s)
		if err != nil {
			return nil, err
		}
		want := s.Source
		originals := map[string]string{}
		at := 0
		for _, piece := range pieces {
			if piece.token == nil {
				continue
			}
			token := *piece.token
			if teaching[s.Start] && released[[2]int{s.Start + piece.start, s.Start + piece.end}] {
				want = strings.Replace(want, token.Token, token.Raw, 1)
				continue
			}
			if at >= len(actual.Protected) {
				return nil, fmt.Errorf("Surface ordinary teaching atom missing")
			}
			bound := actual.Protected[at]
			at++
			if bound.Raw != token.Raw && token.Role == "atom" && token.Binding == nil && (surfaceTeachingOccurrence(physical, piece.start, piece.end) || (qcTeachingProof && qcTeachingNounOccurrence(physical, piece.start, piece.end)) || (currentRoles && currentTeachingNominalRole(physical, piece.start, piece.end))) {
				originals[token.Token] = token.Raw
				bound.Raw = token.Raw
			}
			if !reflect.DeepEqual(bound, token) {
				return nil, fmt.Errorf("Surface ordinary teaching atom mapping mismatch")
			}
		}
		if actual.Source != want || at != len(actual.Protected) {
			return nil, fmt.Errorf("Surface ordinary teaching token exact-set mismatch")
		}
		if len(originals) > 0 {
			bridge.originalAtoms[actual.Start] = originals
		}
		if teaching[s.Start] {
			bridge.teaching[actual.Start] = true
		}
	}
	if len(bridge.teaching)+len(bridge.originalAtoms) == 0 {
		return origin, nil
	}
	// The whitespace inspector uses pre-deletion atom bytes in its source
	// trace. Keep the private scaffold's physical coordinates and token set.
	trace := origin.Document
	trace.Units = append([]Unit(nil), trace.Slots...)
	for i, slot := range trace.Units {
		slot.Protected = append([]ProtectedToken(nil), slot.Protected...)
		for j, atom := range slot.Protected {
			if original, ok := bridge.originalAtoms[slot.Start][atom.Token]; ok {
				slot.Protected[j].Raw = original
			}
			canonical := a.Document.Slots[i]
			if slot.Locator != canonical.Locator || atom.Role != "atom" || atom.Binding != nil {
				continue
			}
			for _, original := range canonical.Protected {
				if original.Token == atom.Token && original.Role == atom.Role && original.Binding == nil && original.Pair == atom.Pair {
					slot.Protected[j].Raw = original.Raw
					break
				}
			}
		}
		trace.Units[i] = slot
	}
	formal, err := FormalPage(trace, origin.Source, trace.StableIndex)
	if err != nil {
		return nil, err
	}
	bridge.sourceUnit = formal.Units[0]
	return bridge, nil
}
