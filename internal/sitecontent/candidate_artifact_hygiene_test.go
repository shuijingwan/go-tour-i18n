package sitecontent

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestShellSourceOwnedTrailingWhitespace(t *testing.T) {
	source := []byte("---\ntitle: Learning Go\nsummary: Learn to use Go.\ntemplate: true\n---\n" +
		`<div><a href="/learn/">Read the guide ` + "\n  " + `<i class="material-icons">arrow_forward</i></a></div>` + "\n" +
		`<div><a href="/doc/">Read the docs` + "\n  " + `<i class="material-icons">arrow_forward</i></a></div>` + "\n" +
		`<p>Another guide</p>` + "\n")
	s, err := ExtractShellPageRepresentation("_content/index.md", source)
	if err != nil {
		t.Fatal(err)
	}
	a := ShellPageAdapter{*s, source}
	input, tokens, err := a.ProtectedInput(nil)
	if err != nil || len(tokens) == 0 {
		t.Fatal("fixture lacks protected input", err)
	}
	raw := strings.Replace(input, "Read the guide", "阅读指南", 1)
	if raw == input {
		t.Fatal("fixture lacks editable prose")
	}
	candidate, err := a.Restore(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(candidate, bytes.Replace(source, []byte("Read the guide"), []byte("阅读指南"), 1)) {
		t.Fatal("restore changed source-owned formatting")
	}
	line := bytes.Count(candidate[:bytes.Index(candidate, []byte(" \n"))], []byte{'\n'}) + 1
	proved, err := a.SourceOwnedTrailingWhitespace(candidate)
	if err != nil || !reflect.DeepEqual(proved, map[int]bool{line: true}) {
		t.Fatal("exact source separator was not proved", proved, err)
	}
	for name, bad := range map[string][]byte{
		"extra-space":      bytes.Replace(candidate, []byte("阅读指南 \n"), []byte("阅读指南  \n"), 1),
		"changed-space":    bytes.Replace(candidate, []byte("阅读指南 \n"), []byte("阅读指南\t\n"), 1),
		"protected-markup": bytes.Replace(candidate, []byte("/learn/"), []byte("/tour/"), 1),
	} {
		t.Run(name, func(t *testing.T) {
			actual, err := a.SourceOwnedTrailingWhitespace(bad)
			if err == nil && actual[line] {
				t.Fatal("unproved whitespace or protected drift was accepted")
			}
		})
	}
	// An unrelated additional suffix cannot acquire ownership from the
	// valid separator elsewhere in the same Page.
	bad := bytes.Replace(candidate, []byte("</div>\n"), []byte("</div> \n"), 1)
	if actual, err := a.SourceOwnedTrailingWhitespace(bad); err == nil && actual[line+1] {
		t.Fatal("unrelated whitespace acquired a source proof")
	}
	bad = bytes.Replace(candidate, []byte("Read the docs\n"), []byte("Read the docs \n"), 1)
	otherLine := bytes.Count(bad[:bytes.Index(bad, []byte("Read the docs"))], []byte{'\n'}) + 1
	if actual, err := a.SourceOwnedTrailingWhitespace(bad); err != nil || !actual[line] || actual[otherLine] {
		t.Fatal("a different protected line break acquired the first separator's proof", actual, err)
	}
	if _, err := a.Restore(strings.Replace(raw, tokens[0], "", 1)); err == nil {
		t.Fatal("protected token deletion accepted")
	}
}
