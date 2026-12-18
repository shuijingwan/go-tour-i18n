package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestPageSEOCLISelectorsAndClosureGuards(t *testing.T) {
	selectors, args, err := pageSEOSelectors([]string{"--package", "learn-docs-v1", "--locale", "zh-CN", "--closure", "body.json", "--base", "base.json", "--page-id", "one", "--page-id", "two"})
	if err != nil || selectors["closure"] != "body.json" || selectors["base"] != "base.json" || !reflect.DeepEqual(args, []string{"--locale", "zh-CN", "--page-id", "one", "--page-id", "two"}) {
		t.Fatal(selectors, args, err)
	}
	selectors, args, err = pageSEOSelectors([]string{"--package", "learn-docs-v1", "--locale", "zh-CN", "--closure", "body.json", "--base", "base.json", "--bundle", "tmp/revise.zip"}, true)
	if err != nil || selectors["locale"] != "zh-CN" || selectors["closure"] != "body.json" || selectors["base"] != "base.json" || !reflect.DeepEqual(args, []string{"--bundle", "tmp/revise.zip"}) {
		t.Fatal("maintenance checker selector propagation", selectors, args, err)
	}
	for _, args := range [][]string{
		{"--package", "learn-docs-v1", "--package", "tour-v1"},
		{"--closure"},
		{"--schema-version", "1"},
	} {
		if _, _, err := pageSEOSelectors(args); err == nil {
			t.Fatal("invalid Page SEO flags accepted", args)
		}
	}
	root := t.TempDir()
	if err := pageSEOCommand(root, []string{"source", "inputs", "--package", "learn-docs-v1", "--locale", "zh-CN"}); err == nil || !strings.Contains(err.Error(), "shared across locales") {
		t.Fatal("locale supplied for shared canonical authority", err)
	}
	if err := pageSEOCommand(root, []string{"assemble", "--package", "learn-docs-v1", "--locale", "zh-CN"}); err == nil || !strings.Contains(err.Error(), "--closure") {
		t.Fatal("accepted body closure must be explicit", err)
	}
	if err := siteContentCommand(root, []string{"package-closure", "--locale", "zh-CN", "--package", "learn-docs-v1", "--input", "body.json", "--page-seo", "seo.json", "--generation", "other.json"}); err == nil || !strings.Contains(err.Error(), "forbids --page-finalization/--generation") {
		t.Fatal("SEO-only closure accepted body mutation inputs", err)
	}
	if err := siteContentCommand(root, []string{"package-closure", "--locale", "zh-CN", "--package", "learn-docs-v1", "--input", "body.json", "--page-seo", ""}); err == nil || !strings.Contains(err.Error(), "nonempty metadata input path") {
		t.Fatal("empty SEO input silently selected regular closure mode", err)
	}
}
