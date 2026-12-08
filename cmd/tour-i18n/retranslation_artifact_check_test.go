package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRetranslationArtifactCheckCLIContract(t *testing.T) {
	base := []string{"--locale", "zh-CN", "--batch-id", "chatgpt-zh-CN-093"}
	pkg, args, err := parseTranslationContentPackageArgs(append([]string{"retranslation", "artifact-check", "--content-package", "learn-docs-v1"}, base...))
	if err != nil || pkg != "learn-docs-v1" || !readonlyGenerationCatalog(args) {
		t.Fatal(pkg, args, err)
	}
	for _, tc := range []struct {
		pkg  string
		args []string
		want string
	}{
		{"", base, "requires explicit"},
		{pkg, base[:2], "requires explicit"},
		{pkg, append(append([]string{}, base...), "--unit-id", "one"), "flag provided but not defined"},
		{pkg, append(append([]string{}, base...), "--record"), "flag provided but not defined"},
		{pkg, append(append([]string{}, base...), "--batch-id", "other"), "duplicate"},
		{pkg, append(append([]string{}, base...), "unexpected"), "no positional"},
		{pkg, base, "catalog is required"},
	} {
		var out bytes.Buffer
		if err := retranslationArtifactCheckCommand(t.TempDir(), nil, tc.pkg, tc.args, &out); err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
			t.Fatal(err, out.String(), tc.want)
		}
	}
}
