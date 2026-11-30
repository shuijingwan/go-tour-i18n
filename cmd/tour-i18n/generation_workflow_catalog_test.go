package main

import "testing"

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
