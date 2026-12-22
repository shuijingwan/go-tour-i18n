package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
)

func TestGenerationWorkflowReadonlyCatalogBoundary(t *testing.T) {
	snapshot := []string{"quality-check", "snapshot", "--locale", "zh-CN", "--snapshot-id", "fixture", "--content-package", "learn-docs-v1"}
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"generation-bundle", "current-check"}, true},
		{[]string{"generation-bundle", "import", "--input-dir", "staging"}, true},
		{[]string{"generation-bundle", "import", "--result", "result.zip"}, true},
		{[]string{"generation-bundle", "retry-handoff", "--target", "ordinary:unit"}, true},
		{[]string{"retranslation", "process"}, true},
		{[]string{"retranslation", "retry", "--unit-id", "fixture"}, true},
		{[]string{"quality-check", "reviewer-bundle", "--content-package", "learn-docs-v1"}, true},
		{[]string{"quality-check", "reviewer-bundle-check", "--bundle", "reviewer.zip"}, true},
		{[]string{"generation-bundle", "export"}, false},
		{[]string{"quality-check", "snapshot"}, false},
		{append(snapshot, "--preflight"), true},
		{snapshot, false},
		{append(snapshot, "--preflight=false"), false},
		{append(snapshot, "--preflight=invalid"), false},
		{append(snapshot, "--preflight", "--unknown"), false},
		{[]string{"quality-check", "snapshot", "--locale", "zh-CN", "--snapshot-id", "--preflight"}, false},
		{[]string{"quality-check", "preflight"}, false},
		{[]string{"quality-check", "scope"}, false},
		{[]string{"quality-check", "record"}, false},
		{[]string{"quality-check", "finalize"}, false},
		{[]string{"quality-check", "representation-reconcile"}, false},
		{[]string{"retranslation", "promote"}, false},
		{[]string{"site-content", "activation-apply"}, false},
		{nil, false},
	} {
		if got := readonlyGenerationCatalog(tc.args); got != tc.want {
			t.Fatalf("%v: got %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestDirectTourSurfaceReplacementUsesNativeCatalog(t *testing.T) {
	root := t.TempDir()
	repository, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(root, "_content/tour"), os.DirFS(filepath.Join(repository, "_content/tour"))); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv"} {
		courseContextWrite(t, root, path, courseContextRead(t, repository, path))
	}
	// This unrelated registered-package authority must not be loaded by
	// either direct Tour transport command. The native input gate still fails.
	courseContextWrite(t, root, sitecontent.PackageMembershipPath, []byte("invalid package membership"))
	native, err := loadNativeCommandCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := sitecontent.AttachRegisteredTranslationPackagesReadonly(root, &i18n.Catalog{}); err == nil {
		t.Fatal("fixture did not block registered package attachment")
	}
	output := filepath.Join(root, "bundle.zip")
	args := []string{"--locale", "zh-CN", "--task", "surface-replacement", "--review-id", "20261222-fixture", "--output", output}
	expected := exportLocaleGenerationBundleCommand(root, native, args)
	if expected == nil {
		t.Fatal("incomplete Tour authority unexpectedly passed")
	}
	if err := exportLocaleGenerationBundleCommand(root, nil, args); err == nil || err.Error() != expected.Error() {
		t.Fatalf("direct export changed native authority boundary: got %v, want %v", err, expected)
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		t.Fatal("failed export published output")
	}
	manifest, err := json.Marshal(i18n.LocaleGenerationBundleManifest{SchemaVersion: i18n.LocaleGenerationBundleSchemaVersion, Kind: "go-tour-i18n/locale-generation-bundle", TaskKind: "surface-replacement", Locale: "zh-CN", ReviewID: "20261222-fixture"})
	if err != nil {
		t.Fatal(err)
	}
	transport, err := i18n.WriteDeterministicTransportBundle(manifest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, transport, 0600); err != nil {
		t.Fatal(err)
	}
	if err := checkLocaleGenerationBundleCommand(root, nil, []string{"--bundle", output}); err == nil || err.Error() != expected.Error() {
		t.Fatalf("direct check changed native authority boundary: got %v, want %v", err, expected)
	}
	t.Run("stage-record-a", func(t *testing.T) {
		t.Chdir(root)
		stdout, err := os.CreateTemp(t.TempDir(), "stage-stdout")
		if err != nil {
			t.Fatal(err)
		}
		defer stdout.Close()
		original := os.Stdout
		os.Stdout = stdout
		err = run([]string{"stage", "tour-surface-record-a", "--locale", "zh-CN", "--apply",
			"--review-id", "20261222-fixture", "--reviewer", "independent-fixture",
			"--evidence-sha256", strings.Repeat("0", 64), "--reviewer-bundle", output,
			"--bundle-sha256", hashCommandBytes(transport)})
		os.Stdout = original
		if err == nil || !strings.Contains(err.Error(), "Surface Reviewer Bundle stale:") {
			t.Fatalf("record did not reach its native current Bundle gate: %v", err)
		}
		raw, err := os.ReadFile(stdout.Name())
		if err != nil {
			t.Fatal(err)
		}
		var result lifecycleStageResult
		if err := json.Unmarshal(raw, &result); err != nil || result.Result != "FAILED" || result.Mutation != "none" || result.FailedStep == "catalog_or_arguments" {
			t.Fatal("record authority boundary or mutation status changed", err, result)
		}
		gate, err := i18n.LocaleSurfaceReviewAGatePath(root, "zh-CN", "20261222-fixture")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(gate); !os.IsNotExist(err) {
			t.Fatal("invalid Bundle published a Surface A receipt")
		}
	})
}
