package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Verify the immutable consumption receipt against its exact installed or
// archived result and predecessor. Historical source projection was already
// published; current source eligibility is a separate check.
func ReadHistoricalAdoptedCorpusSuccessor(root string, ref Reference, contexts ...*structuredSuccessorValidation) (*CorpusSuccessor, error) {
	v := successorValidation(root, contexts)
	var p CorpusSuccessor
	if err := v.guard.readReference(root, ref, &p); err != nil {
		return nil, err
	}
	copy := p
	copy.Identity = ""
	canonical, _ := Encode(p)
	raw, err := readRegularReference(root, ref)
	if err != nil || p.Schema != CorpusSuccessorSchema || p.State != "pending" || p.Identity != identity(copy) || ref.Path != CorpusSuccessorPath(&p) || !bytes.Equal(canonical, raw) || len(p.ProjectionAuthorities) == 0 || p.Predecessor.Path != i18n.GlossaryCorpusPath || !validSHA(p.Predecessor.SHA256) {
		return nil, fmt.Errorf("invalid historical adopted corpus")
	}
	oldPath := "data/glossary-corpus-history/" + p.Predecessor.SHA256 + ".json"
	oldBytes, err := v.guard.readRegular(root, oldPath)
	if err != nil {
		return nil, err
	}
	if digest(oldBytes) != p.Predecessor.SHA256 {
		return nil, fmt.Errorf("historical corpus predecessor hash mismatch")
	}
	old, err := decodeProjectionCorpus(oldBytes)
	if err != nil {
		return nil, err
	}
	result, err := readRecordedCorpus(root, p.ResultSHA, v)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, r := range p.ProjectionAuthorities {
		if seen[r.Path] {
			return nil, fmt.Errorf("duplicate historical corpus projection authority")
		}
		seen[r.Path] = true
		if err := v.guard.bind(r); err != nil {
			return nil, err
		}
		b, err := readRegularReference(root, r)
		if err != nil {
			return nil, err
		}
		var h struct {
			Schema string `json:"schema"`
		}
		if err := json.Unmarshal(b, &h); err != nil {
			return nil, err
		}
		switch h.Schema {
		case PagePackageAdoptionSchema, StructuredSourceSuccessorSchema:
		default:
			return nil, fmt.Errorf("unknown historical corpus projection authority")
		}
		if !corpusContainsReference(result, r) {
			return nil, fmt.Errorf("historical corpus projection authority missing from result")
		}
	}
	want, err := describeAdoptedCorpusSuccessor(p.ProjectionAuthorities, old, p.Predecessor.SHA256, result)
	if err != nil || !reflect.DeepEqual(p, *want) {
		return nil, fmt.Errorf("historical corpus projection mismatch: %v", err)
	}
	if err := v.verifyObserved(); err != nil {
		return nil, err
	}
	return &p, nil
}

// Source/corpus publication already archives the exact prior corpus bytes.
// Before that publication its recorded bytes are still at the current path,
// even if its source pointer has moved.
func readRecordedCorpus(root, sha string, v *structuredSuccessorValidation) (*i18n.GlossarySourceCorpus, error) {
	if !validSHA(sha) {
		return nil, fmt.Errorf("invalid recorded corpus SHA")
	}
	name := "data/glossary-corpus-history/" + sha + ".json"
	if _, err := os.Lstat(pathJoin(root, name)); os.IsNotExist(err) {
		name = i18n.GlossaryCorpusPath
	} else if err != nil {
		return nil, err
	}
	b, err := v.guard.readRegular(root, name)
	if err != nil {
		return nil, err
	}
	if digest(b) != sha {
		return nil, fmt.Errorf("recorded corpus hash mismatch: %s", name)
	}
	c, err := decodeProjectionCorpus(b)
	if err != nil {
		return nil, err
	}
	canonical, err := Encode(c)
	if err != nil || !bytes.Equal(canonical, b) {
		return nil, fmt.Errorf("recorded corpus is noncanonical: %s", name)
	}
	return c, nil
}

func corpusContainsReference(c *i18n.GlossarySourceCorpus, r Reference) bool {
	for _, source := range c.Sources {
		if source.Path == r.Path && source.SHA256 == r.SHA256 {
			return true
		}
	}
	return false
}

// Source-governance/historical projection input only. The enclosing projection
// verifies every resulting physical reference, with old pointer bytes recovered
// exclusively from exact immutable source authorities. Language eligibility
// continues to use i18n.LoadUnifiedGlossaryCorpus/RequireUnifiedGlossaryReview.
func readProjectionCorpus(root, name string) (*i18n.GlossarySourceCorpus, error) {
	b, err := readRegular(root, name)
	if err != nil {
		return nil, err
	}
	return decodeProjectionCorpus(b)
}

func decodeProjectionCorpus(b []byte) (*i18n.GlossarySourceCorpus, error) {
	var c i18n.GlossarySourceCorpus
	if err := StrictJSON(b, &c); err != nil {
		return nil, err
	}
	if err := i18n.ValidateGlossaryCorpus(&c); err != nil {
		return nil, err
	}
	last := ""
	for _, r := range c.Sources {
		if r.Path <= last || !validPath(r.Path) || !validSHA(r.SHA256) {
			return nil, fmt.Errorf("invalid corpus source references")
		}
		last = r.Path
	}
	return &c, nil
}
