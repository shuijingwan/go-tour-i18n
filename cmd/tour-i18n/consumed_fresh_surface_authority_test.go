package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestConsumedFreshSurfaceAuthorityDirectCLI(t *testing.T) {
	const bundle = "f62dbf84ed5575465d3de72737fa3f90a0c290c9d090ad202fd0797f17deb34f"
	args := []string{"--locale", "zh-CN", "--content-package", "learn-docs-v1", "--batch-id", "chatgpt-zh-CN-079", "--initial-bundle-sha256", bundle}
	dispatch := append([]string{"generation-bundle", "reattest-consumed-fresh-surface"}, args...)
	pkg, remaining, err := parseTranslationContentPackageArgs(dispatch)
	if err != nil || pkg != "" || !reflect.DeepEqual(dispatch, remaining) || !readonlyGenerationCatalog(remaining) {
		t.Fatalf("dispatch lost the exact readonly scope: %q %v %v", pkg, remaining, err)
	}
	catalog := &i18n.Catalog{}
	var output bytes.Buffer
	read := func(root string, c *i18n.Catalog, o i18n.ConsumedFreshSurfaceAuthorityOptions) (*i18n.ConsumedFreshSurfaceAuthorityPlan, error) {
		if root != "fixture" || c != catalog || o.Locale != "zh-CN" || o.ContentPackage != "learn-docs-v1" || o.BatchID != "chatgpt-zh-CN-079" || o.InitialBundleSHA256 != bundle || o.Record {
			t.Fatalf("readonly plan got wrong options: %+v", o)
		}
		return &i18n.ConsumedFreshSurfaceAuthorityPlan{Operation: "plan", Mutation: "none", PriorSHA256: "absent", Classification: "A", UnitCount: 11, ArchiveCount: 38, ReviewerOriginCount: 6}, nil
	}
	if err := consumedFreshSurfaceAuthorityCommand("fixture", catalog, args, &output, read); err != nil {
		t.Fatal(err)
	}
	var result i18n.ConsumedFreshSurfaceAuthorityPlan
	if err := json.Unmarshal(output.Bytes(), &result); err != nil || result.Recorded || result.Mutation != "none" || result.ArchiveCount != 38 || result.Operation != "plan" {
		t.Fatalf("plan response: %s (%v)", output.String(), err)
	}
	for _, tail := range [][]string{
		{"--record=false"}, {"--record"}, {"--force"}, {"--unit-id", "x"},
		{"--content-package", "learn-docs-v1"}, {"--locale=zh-CN"},
		{"--dependency-sha256="}, {"--prior-sha256", "absent"},
		{"--record", "--dependency-sha256", bundle, "--prior-sha256", bundle},
	} {
		t.Run(strings.Join(tail, " "), func(t *testing.T) {
			if err := consumedFreshSurfaceAuthorityCommand("fixture", catalog, append(args, tail...), &output, func(string, *i18n.Catalog, i18n.ConsumedFreshSurfaceAuthorityOptions) (*i18n.ConsumedFreshSurfaceAuthorityPlan, error) {
				t.Fatal("unsafe flags reached authority reader")
				return nil, nil
			}); err == nil {
				t.Fatal("unsafe flags accepted")
			}
		})
	}
	output.Reset()
	record := append(args, "--record", "--prior-sha256", "absent", "--dependency-sha256", bundle)
	uncertain := errors.New("mutation=unknown: inspect existing file")
	err = consumedFreshSurfaceAuthorityCommand("fixture", catalog, record, &output, func(_ string, _ *i18n.Catalog, o i18n.ConsumedFreshSurfaceAuthorityOptions) (*i18n.ConsumedFreshSurfaceAuthorityPlan, error) {
		if !o.Record || o.PriorSHA256 != "absent" || o.DependencySHA256 != bundle {
			t.Fatalf("record lost CAS options: %+v", o)
		}
		return nil, uncertain
	})
	if !errors.Is(err, uncertain) || output.Len() != 0 {
		t.Fatalf("unknown publication did not stop: %v, %s", err, &output)
	}
}
