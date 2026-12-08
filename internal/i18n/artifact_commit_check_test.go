package i18n

import (
	"bytes"
	"testing"
)

func TestArtifactCommitGitDiagnostics(t *testing.T) {
	good := []byte("data/candidates/unit.article:2: space before tab in indent.\n+    \tcode\n")
	w, err := artifactGitWarnings(good)
	if err != nil || !bytes.Equal(w["data/candidates/unit.article"][2], []byte("    \tcode")) {
		t.Fatal(w, err)
	}
	for _, bad := range []string{
		"data/candidates/unit.article:2: trailing whitespace.\n+code \n",
		"data/candidates/unit.article:2: space before tab in indent, trailing whitespace.\n+    \tcode \n",
		"data/candidates/unit.article:2: space before tab in indent.\n",
		"data/candidates/unit.article:2: leftover conflict marker\n+<<<<<<<\n",
		string(good) + string(good),
	} {
		if _, err := artifactGitWarnings([]byte(bad)); err == nil {
			t.Fatal("unexpected diagnostic accepted", bad)
		}
	}
}
