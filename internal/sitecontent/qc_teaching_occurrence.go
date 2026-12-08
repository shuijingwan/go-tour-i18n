package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Only explicit nominal constructions in parser-selected teaching bodies.
// A code identifier's spelling alone is never positive evidence. Keep the
// historical Surface grammar separate: adding these rules must not change
// the meaning of a previously sealed codec.
var qcTeachingNounConstructions = []*regexp.Regexp{
	regexp.MustCompile(`^Create (?:a|an) ([a-z]+) using (?:a|an|the) [a-z]+(?: [a-z]+)*\.$`),
	regexp.MustCompile(`^the [A-Z][A-Za-z0-9]* function to get (?:a|an) ([a-z]+) for each [a-z]+\.$`),
	regexp.MustCompile(`^In the map, associate the retrieved ([a-z]+) with$`),
	regexp.MustCompile(`^Request (?:a|an) [a-z]+ ([a-z]+)\.$`),
	regexp.MustCompile(`^If no error was returned, print the returned ([a-z]+)$`),
}

func qcTeachingNounOccurrence(body string, start, end int) bool {
	if start < 0 || end > len(body) || start >= end {
		return false
	}
	word := body[start:end]
	if len(word) < 2 || token.Lookup(word).IsKeyword() || types.Universe.Lookup(word) != nil || classifyProseToken(word, body[:start], body[end:]) != naturalLanguage {
		return false
	}
	count := 0
	for _, p := range teachingASCIIIdentifier.FindAllStringIndex(body, -1) {
		if body[p[0]:p[1]] == word {
			count++
		}
	}
	if count != 1 || strings.ContainsAny(word, "_`") {
		return false
	}
	for _, rule := range qcTeachingNounConstructions {
		m := rule.FindStringSubmatchIndex(body)
		if len(m) == 4 && m[2] == start && m[3] == end {
			return true
		}
	}
	return false
}

// BridgeQCTeachingProjection is only a representation factory. The shared
// bridge publisher must prove the passed ordinary ancestor, current source,
// exact QC finding and explicit selected region IDs before it grants use.
// Discovery is readonly; selection never comes from target word matching.
func (a PageAdapter) BridgeQCTeachingProjection(origin i18n.TranslationUnitAdapter, raw, reviewed []byte, regions []string) (i18n.SurfaceTransportProjection, i18n.TranslationUnitAdapter, error) {
	old, err := origin.Restore(string(raw))
	if err != nil || !bytes.Equal(bridgeEOF(old), bridgeEOF(reviewed)) {
		return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("QC teaching ancestor mismatch: %v", err)
	}
	disc, _, err := a.surfaceTransportProjectionWithQC(origin, raw, nil, true)
	if err != nil {
		return i18n.SurfaceTransportProjection{}, nil, err
	}
	available := map[string]i18n.SurfaceTransportRegion{}
	for _, r := range disc.Available {
		if r.Kind == "qc-teaching-body" || r.Kind == "qc-teaching-noun" {
			available[r.ID] = r
		}
	}
	if len(regions) == 0 {
		return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("explicit QC teaching region selection required")
	}
	selected := map[string]bool{}
	bodies := map[string]bool{}
	for _, id := range regions {
		r, ok := available[id]
		if !ok || selected[id] {
			return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("unknown/duplicate QC teaching region")
		}
		selected[id] = true
		if r.Kind == "qc-teaching-body" {
			bodies[r.SourceCoordinate] = true
		}
	}
	for id, r := range available {
		if r.Kind != "qc-teaching-noun" {
			continue
		}
		body, _, ok := strings.Cut(r.SourceCoordinate, "/qc-noun@")
		if !ok || selected[id] != bodies[body] {
			return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("QC teaching body and source noun selection must be exact")
		}
	}
	if len(bodies) == 0 {
		return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("QC teaching body selection required")
	}
	projection, decoder, err := a.surfaceTransportProjectionWithQC(origin, raw, regions, true)
	if err != nil {
		return i18n.SurfaceTransportProjection{}, nil, err
	}
	got, err := decoder.Restore(projection.Template)
	if err != nil || !bytes.Equal(bridgeEOF(got), bridgeEOF(reviewed)) {
		return i18n.SurfaceTransportProjection{}, nil, fmt.Errorf("QC teaching exact inverse failed: %v", err)
	}
	return projection, decoder, nil
}

// Only the canonical decoder's serialized mapping, not an assertion of
// unrestricted editability. A current explicit QC bridge binds this digest.
func (p *surfacePageTransport) QCTeachingProjectionIdentity() (string, error) {
	if !p.QCTeachingProof || p.Ordinary {
		return "", fmt.Errorf("not a bounded QC teaching mapping")
	}
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return digest(b), nil
}
