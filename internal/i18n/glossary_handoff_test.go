package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGlossaryHandoffReassessEndpoint(t *testing.T) {
	root, c, old := compatibilityFixture(t)
	const l = "zh-CN"
	check := func(prior, next string) *GlossaryHandoff {
		t.Helper()
		h, e := InspectGlossaryHandoff(root, l, prior, c)
		if e != nil || h.Next != next || h.Inventory["tu"] != 3 {
			t.Fatal(h, e)
		}
		return h
	}
	check(old, "no_edge")
	current := compatibilityChange(t, root, compatibilityFixtureGlossary+"preferred:\n  Transaction: 更新\n", "handoff")
	check(old, "assess")
	if _, err := os.Stat(filepath.Join(root, "data/glossary-compatibility", l)); !os.IsNotExist(err) {
		t.Fatal("readonly wrote evidence")
	}
	edge, name, e := AssessGlossaryCompatibility(root, l, old, c)
	if e != nil {
		t.Fatal(e)
	}
	if h := check(current, "consume"); h.Old != old || h.Evidence != name || len(h.Affected) == 0 || len(h.Affected) != len(edge.Affected) {
		t.Fatal(h)
	}
	for _, p := range []string{"internal/tour/ui/zh-CN.json", "locales/zh-CN/article-metadata.json", "locales/zh-CN/course-metadata.json", canonicalCandidatePath(l, "lesson/1")} {
		b, e := readCompatibilityFile(root, p)
		if e != nil {
			t.Fatal(e)
		}
		writeSnapshotSource(t, root, p, append(b, ' '))
		if h := check(current, "assess"); h.Old != old {
			t.Fatal("lost prior", p)
		}
		if _, _, e := AssessGlossaryCompatibility(root, l, old, c); e != nil {
			t.Fatal(p, e)
		}
		check(old, "consume")
	}
	if _, e := InspectGlossaryHandoff(root, l, sum([]byte("absent")), c); e == nil {
		t.Fatal("missing old glossary")
	}
	missing, _ := glossaryArchivePath(l, old)
	writeSnapshotSource(t, root, missing, []byte("corrupt"))
	if _, e := InspectGlossaryHandoff(root, l, current, c); e == nil {
		t.Fatal("missing original endpoint accepted on same-SHA handoff")
	}
	writeSnapshotSource(t, root, missing, []byte(compatibilityFixtureGlossary))
	second := compatibilityChange(t, root, compatibilityFixtureGlossary+"# another approved successor\n", "handoff-two")
	check(current, "assess")
	edge, _, e = AssessGlossaryCompatibility(root, l, current, c)
	if e != nil || len(edge.Lineage) != 1 {
		t.Fatal("second successor lost predecessor", e)
	}
	if h := check(second, "consume"); h.Old != current {
		t.Fatal(h)
	}
	if _, e := InspectGlossaryHandoff(root, l, old, c); e == nil {
		t.Fatal("skipped immediate predecessor")
	}
	writeSnapshotSource(t, root, name, []byte("tampered"))
	if _, e := InspectGlossaryHandoff(root, l, current, c); e == nil {
		t.Fatal("corrupt history")
	}
}
