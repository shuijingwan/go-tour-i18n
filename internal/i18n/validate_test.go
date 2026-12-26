package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const syntheticSource = `* Source title

Source paragraph with [[https://example.test/path][source link]] and ` + "`inline()`" + `.

  fmt.Println(1)

.play basics/packages.go

.image /tour/static/img/tree.png
`

func syntheticCatalog() *Catalog {
	return &Catalog{Pages: []Page{{ID: "synthetic/1", Article: "basics.article", Source: []byte(syntheticSource), SourceSHA256: sum([]byte(syntheticSource))}}}
}

func TestPresentSectionTitleRequiresASCIISpace(t *testing.T) {
	root := repoRoot(t)
	if _, err := parsePresentPage(root, "basics.article", []byte("* 图片\n\n正文。\n")); err != nil {
		t.Fatalf("valid Section title rejected: %v", err)
	}
	if _, err := parsePresentPage(root, "basics.article", []byte("*图片\n\n正文。\n")); err == nil || !strings.Contains(err.Error(), "unexpected line: *图片") {
		t.Fatalf("invalid Section title error = %v, want unexpected line", err)
	}
}

func TestCandidateAllowedChanges(t *testing.T) {
	root := repoRoot(t)
	c := syntheticCatalog()
	candidates := []string{
		syntheticSource,
		strings.Replace(strings.Replace(syntheticSource, "Source title", "测试标题", 1), "Source paragraph", "普通说明文字", 1),
		strings.Replace(syntheticSource, "Source paragraph", "New paragraph.\n\nAnother ordinary paragraph", 1),
		strings.Replace(syntheticSource, "source link", "链接显示文字", 1),
	}
	for i, candidate := range candidates {
		if i == 1 || i == 3 {
			candidate = strings.Replace(candidate, "`inline()`.\n", "`inline()`。\n", 1)
		}
		if err := ValidateCandidate(root, c, "synthetic/1", []byte(candidate)); err != nil {
			t.Fatalf("candidate %d: %v", i, err)
		}
	}
}

func TestValidateCandidateForLocaleRejectsInvalidLocale(t *testing.T) {
	err := ValidateCandidateForLocale(repoRoot(t), syntheticCatalog(), "synthetic/1", "../ja-JP", []byte(syntheticSource))
	if err == nil || !strings.Contains(err.Error(), "invalid locale") {
		t.Fatalf("error = %v, want invalid locale", err)
	}
}

func TestCandidateProtectedChangesFail(t *testing.T) {
	root := repoRoot(t)
	c := syntheticCatalog()
	tests := map[string]string{
		"missing-play":          strings.Replace(syntheticSource, ".play basics/packages.go\n", "", 1),
		"changed-play":          strings.Replace(syntheticSource, "basics/packages.go", "basics/imports.go", 1),
		"extra-play":            syntheticSource + "\n.play basics/imports.go\n",
		"missing-image":         strings.Replace(syntheticSource, ".image /tour/static/img/tree.png\n", "", 1),
		"changed-image":         strings.Replace(syntheticSource, "tree.png", "gopher.png", 1),
		"changed-url":           strings.Replace(syntheticSource, "https://example.test/path", "https://example.test/other", 1),
		"changed-inline-code":   strings.Replace(syntheticSource, "`inline()`", "`other()`", 1),
		"changed-code-block":    strings.Replace(syntheticSource, "  fmt.Println(1)", "  fmt.Println(2)", 1),
		"extra-section":         syntheticSource + "\n* Extra section\n\nText.\n",
		"broken-present":        strings.Replace(syntheticSource, ".play basics/packages.go", ".play", 1),
		"empty":                 "",
		"unsupported-directive": syntheticSource + "\n.video example.mp4\n",
	}
	for name, candidate := range tests {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, c, "synthetic/1", []byte(candidate)); err == nil {
				t.Fatal("invalid candidate accepted")
			}
		})
	}
	if err := ValidateCandidate(root, c, "missing/1", []byte(syntheticSource)); err == nil {
		t.Fatal("unknown page_id accepted")
	}
}

func TestLinkLabelProgramPayloadValidation(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\n[[/pkg/][Use `pkg.Type` or `pkg.Other`]].\n\nOutside `first` and `second`.\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/link-program", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	valid := "* 根\n\n[[/pkg/][使用 `pkg.Other` 或 `pkg.Type`]]。\n\n外部使用 `second` 和 `first`。\n"
	if err := ValidateCandidate(root, catalog, "synthetic/link-program", []byte(valid)); err != nil {
		t.Fatalf("valid translated link label rejected: %v", err)
	}
	for name, candidate := range map[string]string{
		"payload modified":           strings.Replace(valid, "`pkg.Type`", "`other.Type`", 1),
		"program removed":            strings.Replace(valid, "`pkg.Type`", "pkg.Type", 1),
		"program moved outside link": "* 根\n\n[[/pkg/][使用说明]]。\n\n`pkg.Type`、 `pkg.Other`、 `second` 和 `first`。\n",
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, catalog, "synthetic/link-program", []byte(candidate)); err == nil {
				t.Fatalf("invalid link program payload accepted:\n%s", candidate)
			}
		})
	}

	plainSource := "* Root\n\n[[/doc/][Go Documentation]].\n"
	plainCatalog := &Catalog{Pages: []Page{{ID: "synthetic/plain-link", Article: "basics.article", Source: []byte(plainSource), SourceSHA256: sum([]byte(plainSource))}}}
	if err := ValidateCandidate(root, plainCatalog, "synthetic/plain-link", []byte("* 根\n\n[[/doc/][Go 文档]]。\n")); err != nil {
		t.Fatalf("ordinary translated link rejected: %v", err)
	}
}

func TestCompleteLinkStructuresMayReorderButCannotRebind(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\n[[/pkg/fmt/#Stringer][`Stringer`]] is defined by [[/pkg/fmt/][`fmt`]].\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/link-reorder", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	valid := "* 根\n\n[[/pkg/fmt/#Stringer][`Stringer`]] 由 [[/pkg/fmt/][`fmt`]] 包定义。\n"
	reordered := "* 根\n\n由 [[/pkg/fmt/][`fmt`]] 包定义的 [[/pkg/fmt/#Stringer][`Stringer`]]。\n"
	for name, candidate := range map[string]string{"source order": valid, "complete links reordered": reordered} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, catalog, "synthetic/link-reorder", []byte(candidate)); err != nil {
				t.Fatalf("valid candidate rejected: %v\n%s", err, candidate)
			}
		})
	}
	for name, candidate := range map[string]string{
		"target changed":  strings.Replace(reordered, "/pkg/fmt/", "/pkg/fmt/changed", 1),
		"target rebound":  "* 根\n\n由 [[/pkg/fmt/][`Stringer`]] 包定义的 [[/pkg/fmt/#Stringer][`fmt`]]。\n",
		"link missing":    "* 根\n\n由 [[/pkg/fmt/][`fmt`]] 包定义。\n",
		"link duplicated": reordered + "\n[[/pkg/fmt/][`fmt`]]\n",
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, catalog, "synthetic/link-reorder", []byte(candidate)); err == nil {
				t.Fatalf("invalid link structure accepted:\n%s", candidate)
			}
		})
	}
}

func TestMethods17Attempt3HistoricalResponseValidatesAfterLinkReorder(t *testing.T) {
	sourceRoot := repoRoot(t)
	catalog, err := BuildCatalog(sourceRoot)
	if err != nil {
		t.Fatal(err)
	}
	page, err := catalog.Page("methods/17")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, path := range []string{"locales/zh-CN/locale.json", "locales/zh-CN/glossary.yaml", filepath.ToSlash(filepath.Join("_content", "tour", page.Article))} {
		copyQualityBundleTestFile(t, filepath.Join(sourceRoot, filepath.FromSlash(path)), filepath.Join(root, filepath.FromSlash(path)))
	}
	// Present loads only this Page's referenced .play files during validation.
	for _, example := range catalog.Examples {
		for _, id := range example.ReferencedBy {
			if id == page.ID {
				copyQualityBundleTestFile(t, filepath.Join(sourceRoot, filepath.FromSlash(example.SourcePath)), filepath.Join(root, filepath.FromSlash(example.SourcePath)))
				break
			}
		}
	}
	responseRelative := filepath.Join("data", "translation-runs", "zh-CN", "methods", "17", "sources", page.SourceSHA256, "attempt-003", "response.json")
	copyQualityBundleTestFile(t, filepath.Join(sourceRoot, responseRelative), filepath.Join(root, responseRelative))
	writeTestLanguageAuditAuthority(t, root, "zh-CN", testLanguageAuditAuthority("zh-CN", "Han", map[string]string{".": "。"}))
	responsePath := filepath.Join(root, responseRelative)
	responseBytes, err := os.ReadFile(responsePath)
	if err != nil {
		t.Fatal(err)
	}
	var response TranslationCallResult
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		t.Fatal(err)
	}
	glossary, err := LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	protected := protectTranslation(page.Source, page.SourceSHA256, glossary)
	candidate, failures := protected.restore(response.Content)
	if len(failures) != 0 {
		t.Fatalf("restore failures: %v", failures)
	}
	if err := ValidateCandidateForLocale(root, catalog, "methods/17", "zh-CN", []byte(candidate)); err != nil {
		t.Fatalf("historical response rejected: %v\n%s", err, candidate)
	}
}

func TestCandidateRejectsAppengineInSourceOrCandidate(t *testing.T) {
	root := repoRoot(t)
	badSource := syntheticSource + "#appengine: a remote server.\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/1", Article: "basics.article", Source: []byte(badSource), SourceSHA256: sum([]byte(badSource))}}}
	if err := ValidateCandidate(root, catalog, "synthetic/1", []byte(syntheticSource)); err == nil || !strings.Contains(err.Error(), "standalone source contains #appengine") {
		t.Fatalf("bad standalone source error = %v", err)
	}
	if err := ValidateCandidate(root, syntheticCatalog(), "synthetic/1", []byte(syntheticSource+"#appengine: translated remote branch\n")); err == nil || !strings.Contains(err.Error(), "standalone candidate contains #appengine") {
		t.Fatalf("bad standalone candidate error = %v", err)
	}
}

func TestWelcomeCandidateMandatoryGlossary(t *testing.T) {
	repository := repoRoot(t)
	catalog, err := BuildCatalog(repository)
	if err != nil {
		t.Fatal(err)
	}
	// This rule set predates the change from mandatory to preferred labels.
	// Use its exact archived bytes for the positive and negative cases.
	const sha = "0f8c5619ed8288ae9df2a380b2b98d34df1e05d36e846517de36f0b75f218e96"
	glossary, err := readArchivedGlossary(repository, "zh-CN", sha)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeSnapshotSource(t, root, "locales/zh-CN/glossary.yaml", glossary)
	writeSnapshotSource(t, root, "locales/zh-CN/locale.json", readTourFixtureBytes(t, repository, "locales/zh-CN/locale.json"))
	writeSnapshotSource(t, root, "_content/tour/welcome/hello.go", readTourFixtureBytes(t, repository, "_content/tour/welcome/hello.go"))
	page, err := catalog.Page("welcome/1")
	if err != nil {
		t.Fatal(err)
	}
	valid := string(page.Source)
	for old, replacement := range map[string]string{
		"[A Tour of Go]": "[Go 语言之旅]",
		`["previous"]`:   `["上一页"]`,
		`["next"]`:       `["下一页"]`,
		"[Run]":          "[运行]",
		"[Format]":       "[格式化]",
		"slides":         "页面",
	} {
		valid = strings.ReplaceAll(valid, old, replacement)
	}
	valid = strings.ReplaceAll(valid, ".\n", "。\n")
	if err := ValidateCandidate(root, catalog, "welcome/1", []byte(valid)); err != nil {
		t.Fatalf("valid mandatory glossary candidate: %v", err)
	}
	tests := map[string]string{
		"tour label": strings.Replace(valid, "[Go 语言之旅]", "[A Tour of Go]", 1),
		"previous":   strings.Replace(valid, `["上一页"]`, `["previous"]`, 1),
		"next":       strings.Replace(valid, `["下一页"]`, `["next"]`, 1),
		"run":        strings.Replace(valid, "[运行]", "[Run]", 1),
		"format":     strings.Replace(valid, "[格式化]", "[Format]", 1),
		"slides":     strings.Replace(valid, "页面", "幻灯片", 1),
	}
	for name, candidate := range tests {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, catalog, "welcome/1", []byte(candidate)); err == nil {
				t.Fatal("glossary violation accepted")
			}
		})
	}
}

func TestCandidateRejectsForbiddenTourTranslations(t *testing.T) {
	root := repoRoot(t)
	catalog := syntheticCatalog()
	for name, phrase := range map[string]string{
		"literal tour":      "本之旅",
		"unnatural welcome": "欢迎使用 Go 编程语言之旅",
	} {
		t.Run(name, func(t *testing.T) {
			candidate := strings.Replace(syntheticSource, "Source paragraph", phrase, 1)
			if err := ValidateCandidate(root, catalog, "synthetic/1", []byte(candidate)); err == nil || !strings.Contains(err.Error(), "forbidden locale translation") {
				t.Fatalf("forbidden candidate error = %v", err)
			}
		})
	}
	natural := strings.Replace(syntheticSource, "Source paragraph", "本教程介绍相关内容", 1)
	natural = strings.Replace(natural, "`inline()`.\n", "`inline()`。\n", 1)
	if err := ValidateCandidate(root, catalog, "synthetic/1", []byte(natural)); err != nil {
		t.Fatalf("natural 本教程 candidate rejected: %v", err)
	}
}

func TestForbiddenGlossaryOnlyChecksVisibleNaturalLanguage(t *testing.T) {
	root := t.TempDir()
	writeSnapshotSource(t, root, "locales/nl-NL/glossary.yaml", readTourFixtureBytes(t, repoRoot(t), "locales/nl-NL/glossary.yaml"))
	ensureTestCurrentLocaleAuthority(t, root, "nl-NL", testLanguageAuditAuthority("nl-NL", "Latin", nil))
	source := "* Root\n\n[[https://en.wikipedia.org/wiki/Newton%27s_method][Newton's method]].\n\n`dia`\n\n  value := 1 // 1\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/nl-forbidden", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}

	t.Run("link target containing dia passes", func(t *testing.T) {
		candidate := "* Wortel\n\n[[https://en.wikipedia.org/wiki/Newton%27s_method][methode van Newton]].\n\n`dia`\n\n  value := 1 // 1\n"
		if err := ValidateCandidateForLocale(root, catalog, "synthetic/nl-forbidden", "nl-NL", []byte(candidate)); err != nil {
			t.Fatalf("candidate with protected URL substring rejected: %v", err)
		}
	})

	for name, phrase := range map[string]string{
		"dia":   "Dit is een dia.",
		"dia's": "Dit zijn dia's.",
	} {
		t.Run("visible "+name+" fails", func(t *testing.T) {
			candidate := "* Wortel\n\n[[https://en.wikipedia.org/wiki/Newton%27s_method][methode van Newton]].\n\n" + phrase + "\n\n`dia`\n\n  value := 1 // 1\n"
			err := ValidateCandidateForLocale(root, catalog, "synthetic/nl-forbidden", "nl-NL", []byte(candidate))
			if err == nil || !strings.Contains(err.Error(), "forbidden locale translation") {
				t.Fatalf("visible forbidden term accepted: %v", err)
			}
		})
	}
}

func TestCandidateValidationDoesNotWriteStatus(t *testing.T) {
	path := filepath.Join(repoRoot(t), "locales", "zh-CN", "status.tsv")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateCandidate(repoRoot(t), syntheticCatalog(), "synthetic/1", []byte(syntheticSource)); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("candidate validation modified status.tsv")
	}
}

func TestReorderedProtectedTokensRemainStructurallyValid(t *testing.T) {
	root := repoRoot(t)
	catalog, err := BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("methods/20 protected source round trip", func(t *testing.T) {
		page, err := catalog.Page("methods/20")
		if err != nil {
			t.Fatal(err)
		}
		p := protectTranslation(page.Source, page.SourceSHA256, nil)
		candidate, failures := p.restore(p.Text)
		if len(failures) != 0 {
			t.Fatal(failures)
		}
		if err := ValidateCandidate(root, catalog, "methods/20", []byte(candidate)); err != nil {
			t.Fatalf("reordered methods/20 candidate rejected: %v\n%s", err, candidate)
		}
	})

}

func TestSectionStructureProtection(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\n  first block\n\n** Child\n\n  second block\n\n.play basics/packages.go\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/sections", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	tests := map[string]string{
		"preformatted moved to child": "* Root\n\n** Child\n\n  first block\n\n  second block\n\n.play basics/packages.go\n",
		"directive moved to root":     "* Root\n\n.play basics/packages.go\n\n** Child\n\n  second block\n",
	}
	for name, candidate := range tests {
		t.Run(name, func(t *testing.T) {
			if err := ValidateCandidate(root, catalog, "synthetic/sections", []byte(candidate)); err == nil {
				t.Fatalf("invalid section move accepted:\n%s", candidate)
			}
		})
	}
}

func TestTerminalDirectiveCannotMoveEarlier(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\nText.\n\n.play basics/packages.go\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/directive", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	if err := ValidateCandidate(root, catalog, "synthetic/directive", []byte(source)); err != nil {
		t.Fatalf("terminal directive in its original position rejected: %v", err)
	}
	candidate := "* Root\n\n.play basics/packages.go\n\nText.\n"
	if err := ValidateCandidate(root, catalog, "synthetic/directive", []byte(candidate)); err == nil {
		t.Fatalf("moved terminal directive accepted:\n%s", candidate)
	}
}

func TestNonTerminalDirectivePlacement(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\nBefore image.\n\n.image /tour/static/img/tree.png\n\nAfter image.\n\n  value := 1\n\nAfter code.\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/nonterminal-directive", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	tests := []struct {
		name      string
		candidate string
		wantValid bool
	}{
		{
			name:      "image remains between prose regions",
			candidate: "* Root\n\n图片前的译文。\n\n.image /tour/static/img/tree.png\n\n图片后的译文。\n\n另一段译文。\n\n  value := 1\n\n代码后的译文。\n",
			wantValid: true,
		},
		{
			name:      "image moved to section start",
			candidate: "* Root\n\n.image /tour/static/img/tree.png\n\nBefore image.\n\nAfter image.\n\n  value := 1\n\nAfter code.\n",
		},
		{
			name:      "image moved to section end",
			candidate: "* Root\n\nBefore image.\n\nAfter image.\n\n  value := 1\n\nAfter code.\n\n.image /tour/static/img/tree.png\n",
		},
		{
			name:      "image directive changed",
			candidate: strings.Replace(source, "tree.png", "gopher.png", 1),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCandidate(root, catalog, "synthetic/nonterminal-directive", []byte(tt.candidate))
			if tt.wantValid && err != nil {
				t.Fatalf("valid candidate rejected: %v", err)
			}
			if !tt.wantValid && err == nil {
				t.Fatalf("invalid candidate accepted:\n%s", tt.candidate)
			}
		})
	}
}

func TestNonTerminalPlayDirectivePlacementIsGeneric(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\nBefore program.\n\n.play basics/packages.go\n\nAfter program.\n\n  value := 1\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/nonterminal-play", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	candidate := "* Root\n\nBefore program.\n\nAfter program.\n\n  value := 1\n\n.play basics/packages.go\n"
	if err := ValidateCandidate(root, catalog, "synthetic/nonterminal-play", []byte(candidate)); err == nil {
		t.Fatalf("moved nonterminal .play accepted:\n%s", candidate)
	}
}

func TestMultipleDirectivesCannotMoveAsAnOrderedGroup(t *testing.T) {
	root := repoRoot(t)
	source := "* Root\n\nBefore first directive.\n\n.play basics/packages.go\n\nBetween directives.\n\n  value := 1\n\n.image /tour/static/img/tree.png\n\nAfter second directive.\n"
	catalog := &Catalog{Pages: []Page{{ID: "synthetic/multiple-directives", Article: "basics.article", Source: []byte(source), SourceSHA256: sum([]byte(source))}}}
	candidate := "* Root\n\n.play basics/packages.go\n\n.image /tour/static/img/tree.png\n\nBefore first directive.\n\nBetween directives.\n\n  value := 1\n\nAfter second directive.\n"
	if err := ValidateCandidate(root, catalog, "synthetic/multiple-directives", []byte(candidate)); err == nil {
		t.Fatalf("ordered directives moved as a group accepted:\n%s", candidate)
	}
}

func TestStructuralPayloadMutationsFail(t *testing.T) {
	root := repoRoot(t)
	tests := []struct {
		name, source, candidate string
	}{
		{
			name:      "legacy program span changed",
			source:    "* Root\n\nUse `package`rand`.\n",
			candidate: "* Root\n\nUse `package`math`.\n",
		},
		{
			name:      "link target outside link",
			source:    "* Root\n\n[[https://one.test][one]]\n",
			candidate: "* Root\n\n[[changed][one]] https://one.test\n",
		},
		{
			name:      "link targets swapped",
			source:    "* Root\n\n[[https://one.test][one]] [[https://two.test][two]]\n",
			candidate: "* Root\n\n[[https://two.test][one]] [[https://one.test][two]]\n",
		},
		{
			name:      "preformatted blocks swapped",
			source:    "* Root\n\n  first block\n\n  second block\n",
			candidate: "* Root\n\n  second block\n\n  first block\n",
		},
		{
			name:      "preformatted block changed",
			source:    "* Root\n\n  first block\n",
			candidate: "* Root\n\n  changed block\n",
		},
		{
			name:      "directive content changed",
			source:    "* Root\n\n.play basics/packages.go\n",
			candidate: "* Root\n\n.play basics/imports.go\n",
		},
		{
			name:      "directive order changed",
			source:    "* Root\n\n.play basics/packages.go\n\n.image /tour/static/img/tree.png\n",
			candidate: "* Root\n\n.image /tour/static/img/tree.png\n\n.play basics/packages.go\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog := &Catalog{Pages: []Page{{ID: "synthetic/mutation", Article: "basics.article", Source: []byte(tt.source), SourceSHA256: sum([]byte(tt.source))}}}
			if err := ValidateCandidate(root, catalog, "synthetic/mutation", []byte(tt.candidate)); err == nil {
				t.Fatalf("invalid structural mutation accepted:\n%s", tt.candidate)
			}
		})
	}
}

func swapProtectedTokens(text, first, second string) string {
	const placeholder = "__PROTECTED_TOKEN_SWAP__"
	text = strings.Replace(text, first, placeholder, 1)
	text = strings.Replace(text, second, first, 1)
	return strings.Replace(text, placeholder, second, 1)
}
