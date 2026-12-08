package sitecontent

import (
	"bytes"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestArtifactCommitSourceOwnedIndentation(t *testing.T) {
	const path = "_content/doc/mixed-indent.md"
	src := []byte("# Fixture\n\nA paragraph.\n\n    package p\n    \t// A teaching comment.\n    \tvar value = 1\n    var other = 2\n\nAnother paragraph.\n")
	good := bytes.Replace(src, []byte("A teaching comment."), []byte("教学注释。"), 1)
	good = bytes.Replace(good, []byte("A paragraph."), []byte("另一段。\n\n增加段落。"), 1)
	s, err := PageCommentBlocks(path, src)
	if err != nil {
		t.Fatal(err)
	}
	prove := func(b []byte) (map[int]bool, error) {
		d, err := PageCommentBlocks(path, b)
		if err != nil {
			return nil, err
		}
		return i18n.SourceOwnedArtifactIndentation(src, b, s, d)
	}
	p, err := prove(good)
	if err != nil || len(p) != 2 {
		t.Fatal(p, err)
	}
	for _, tc := range []struct {
		name string
		b    []byte
	}{
		{"changed-prefix", bytes.Replace(good, []byte("    \tvar value"), []byte("     \tvar value"), 1)},
		{"new-prefix", bytes.Replace(good, []byte("    var other"), []byte("    \tvar other"), 1)},
		{"relocated-prefix", bytes.Replace(bytes.Replace(good, []byte("    \tvar value"), []byte("    var value"), 1), []byte("    var other"), []byte("    \tvar other"), 1)},
		{"code-delta", bytes.Replace(good, []byte("var value = 1"), []byte("var value = 3"), 1)},
		{"outside-code", append(bytes.Clone(good), []byte("\n \tother paragraph\n")...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := prove(tc.b); err == nil {
				t.Fatal("unproved mixed indentation accepted")
			}
		})
	}
}
