package sitecontent

import (
	"bytes"
	"fmt"
)

// SourceOwnedTrailingWhitespace proves unchanged source separators immediately
// before protected HTML formatting line breaks using the existing slot inverse.
// Translation can change the prose length, so physical line numbers alone
// are never evidence of ownership.
func (a ShellPageAdapter) SourceOwnedTrailingWhitespace(candidate []byte) (map[int]bool, error) {
	values, err := shellTargetValues(a.Source, a.Raw, candidate)
	if err != nil {
		return nil, err
	}
	proved := map[int]bool{}
	sourcePos, targetPos := 0, 0
	for i, slot := range a.Source.Slots {
		u := slot.Unit
		gap := a.Raw[sourcePos:u.Start]
		if !bytes.HasPrefix(candidate[targetPos:], gap) {
			return nil, fmt.Errorf("source-owned whitespace gap mismatch")
		}
		targetPos += len(gap)
		encoded, err := shellEncodedTarget(slot, a.Raw, values[i])
		if err != nil || !bytes.HasPrefix(candidate[targetPos:], []byte(encoded)) {
			return nil, fmt.Errorf("source-owned whitespace slot inverse mismatch: %v", err)
		}
		if slot.Role == "inline-prose" && slot.Encoding == "html-text" {
			source, srcTokens, err := expandPageBoundaryTokens(u, []byte(u.Source))
			if err != nil {
				return nil, err
			}
			target, dstTokens, err := expandPageBoundaryTokens(u, []byte(values[i]))
			if err != nil {
				return nil, err
			}
			if bytes.Equal(source, a.Raw[u.Start:u.End]) && bytes.Equal(target, []byte(encoded)) && sameFormattingTokenOrder(srcTokens, dstTokens) {
				for j, e := range srcTokens {
					p := e.piece.token
					if p.Role != "atom" || p.Binding != nil || p.Pair != "" || !bridgeFormattingWhitespace(p.Raw) {
						continue
					}
					srcEnd, dstEnd := e.restoredAt, dstTokens[j].restoredAt
					srcText := bytes.TrimRight(source[:srcEnd], " \t\r")
					dstText := bytes.TrimRight(target[:dstEnd], " \t\r")
					if len(srcText) == 0 || len(dstText) == 0 || len(srcText) == srcEnd || !bytes.Equal(source[len(srcText):srcEnd], target[len(dstText):dstEnd]) {
						continue
					}
					line := bytes.Count(candidate[:targetPos+dstEnd], []byte{'\n'}) + 1
					proved[line] = true
				}
			}
		}
		targetPos += len(encoded)
		sourcePos = u.End
	}
	if !bytes.Equal(candidate[targetPos:], a.Raw[sourcePos:]) {
		return nil, fmt.Errorf("source-owned whitespace final gap mismatch")
	}
	return proved, nil
}

func sameFormattingTokenOrder(source, target []pageBoundaryExpansion) bool {
	if len(source) != len(target) {
		return false
	}
	for i, e := range source {
		if e.piece.token.Token != target[i].piece.token.Token {
			return false
		}
	}
	return true
}
