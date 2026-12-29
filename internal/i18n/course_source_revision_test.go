package i18n

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

func failedCourseFixture(t *testing.T, count int) (string, *Catalog, []byte) {
	t.Helper()
	root, cat, _ := writeCourseMetadataRefreshFixture(t, count)
	writeSnapshotSource(t, root, sourcestorage.ManifestPath, readTourFixtureBytes(t, "../..", sourcestorage.ManifestPath))
	writeCourseSourceDescriptionAsset(t, root, cat, nil)
	writeCourseSourceDescriptionReview(t, root, cat, "registered")
	base := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	installCourseSectionUpdate(t, root, cat, base, 0, "2026-10-01T00:00:00Z")
	return root, cat, base
}

func installCourseSectionUpdate(t *testing.T, root string, cat *Catalog, base []byte, index int, at string) {
	t.Helper()
	page := &cat.Pages[index]
	writeSnapshotSource(t, root, sourcestorage.HistoryReference(page.Source).Path, page.Source)
	page.Source = append(page.Source, []byte("\nSynthetic upstream addition.\n")...)
	page.SourceSHA256 = sum(page.Source)
	u, _, err := PrepareCourseSourceUpdate(root, cat, base)
	if err != nil || len(u.Pages) != 1 || u.Pages[0].PageID != page.ID {
		t.Fatal("unexpected upstream selection", err)
	}
	data, err := u.Assemble(CourseSourceDescriptionAssemblyOptions{
		Provider: "codex", Model: FormalCodexExtraHighModel, GeneratedAt: at,
		Descriptions: mustJSON(courseDescriptionsFile{Pages: []courseDescriptionEntry{{PageID: page.ID, Description: u.base.Pages[index].Description}}}),
	})
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, data)
}

func failedCourseOptions(t *testing.T, root string, cat *Catalog, id, at string, selected ...int) CourseSourceRevisionOptions {
	t.Helper()
	inputs, err := currentCourseSourceDescriptionReviewInputs(root, cat)
	if err != nil {
		t.Fatal(err)
	}
	// No prose findings. Authorization must come only from the explicit set.
	b := validCourseSourceDescriptionReviewEvidence(t, id, "reviewer", "failed", cat, inputs)
	writeSnapshotSource(t, root, courseReviewFile(cat, id+".md"), b)
	o := CourseSourceRevisionOptions{
		CourseSourceDescriptionAssemblyOptions: CourseSourceDescriptionAssemblyOptions{Provider: "codex", Model: FormalCodexExtraHighModel, GeneratedAt: at},
		PriorSHA256:                            inputs.ArtifactSHA256, CatalogSourceSHA256: inputs.CatalogSourceSHA256,
		ReviewID: id, Reviewer: "reviewer", EvidenceSHA256: sum(b),
	}
	var rows courseDescriptionsFile
	for _, i := range selected {
		pageID := cat.Pages[i].ID
		o.PageIDs = append(o.PageIDs, pageID)
		rows.Pages = append(rows.Pages, courseDescriptionEntry{PageID: pageID, Description: fmt.Sprintf("Synthetic replacement for the complete lesson %s during %s.", pageID, id)})
	}
	o.Descriptions = mustJSON(rows)
	o.DescriptionsSHA256 = sum(o.Descriptions)
	return o
}

func TestNativeCourseSourceFailedReviewSequence(t *testing.T) {
	root, cat, registered := failedCourseFixture(t, 103)
	var failed []CourseSourceRevisionOptions
	for round, scope := range [][]int{{1, 2, 3, 4, 5, 6}, {1, 7}} {
		id := fmt.Sprintf("failed-%d", round)
		o := failedCourseOptions(t, root, cat, id, fmt.Sprintf("2026-10-0%dT00:00:00.123Z", round+2), scope...)
		failed = append(failed, o)
		if _, _, err := BuildCourseSourceDescriptionReviewGate(root, id, o.Reviewer, cat); err == nil {
			t.Fatal("failed decision became a passed gate")
		}
		u, _, err := PrepareCourseSourceUpdate(root, cat, registered)
		if err != nil {
			t.Fatal(err)
		}
		old := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
		if _, _, err := PrepareCourseSourceUpdate(root, cat, old); err == nil {
			t.Fatal("failed file accepted as a trusted predecessor")
		}
		before, err := LoadCourseSourceDescriptions(root, cat)
		if err != nil {
			t.Fatal(err)
		}
		o.PageIDs[0], o.PageIDs[1] = o.PageIDs[1], o.PageIDs[0]
		raw, err := u.Revise(root, o)
		if err != nil {
			t.Fatal(err)
		}
		writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, raw)
		after, err := LoadCourseSourceDescriptions(root, cat)
		if err != nil {
			t.Fatal(err)
		}
		replacements, _ := parseCourseDescriptions(o.Descriptions)
		for i, p := range before.Pages {
			if text, ok := replacements[p.PageID]; ok {
				p.Description = text
				p.Generation = CourseMetadataGeneration{Provider: o.Provider, Model: o.Model, PromptVersion: CourseSourceDescriptionsPromptVersion, GeneratedAt: o.GeneratedAt}
			}
			if p != after.Pages[i] {
				t.Fatal("unexpected change", p.PageID)
			}
		}
		if _, err := u.Revise(root, o); err == nil {
			t.Fatal("replay accepted")
		}
		if _, _, err := ProjectCourseContributors(root, cat, registered, raw); err == nil {
			t.Fatal("unreviewed revision reached enrollment")
		}
		t.Logf("round %d: total=103 revised=%d preserved=%d", round+1, len(scope), 103-len(scope))
	}
	for _, o := range failed {
		if sum(readTourFixtureBytes(t, root, courseReviewFile(cat, o.ReviewID+".md"))) != o.EvidenceSHA256 {
			t.Fatal("failed evidence changed")
		}
	}
	writeCourseSourceDescriptionReview(t, root, cat, "full-success")
	current := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	a, b, err := ProjectCourseContributors(root, cat, registered, current)
	if err != nil || len(a) != 103 || len(b) != 103 {
		t.Fatal("reviewed mixed asset rejected", err)
	}
	for i := range a {
		if (a[i].SourceSHA != b[i].SourceSHA) != (i >= 1 && i <= 7) {
			t.Fatal("wrong projection", i)
		}
	}
	installCourseSectionUpdate(t, root, cat, current, 8, "2026-10-04T00:00:00Z")
	writeCourseSourceDescriptionReview(t, root, cat, "next-success")
	next := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	a, b, err = ProjectCourseContributors(root, cat, current, next)
	if err != nil || !bytes.Equal(mustJSON(a), mustJSON(b)) || bytes.Equal(current, next) {
		t.Fatal("mechanical successor changed terminology", err)
	}
}

func TestNativeCourseSourceRevisionRefusals(t *testing.T) {
	root, cat, registered := failedCourseFixture(t, 5)
	u, _, err := PrepareCourseSourceUpdate(root, cat, registered)
	if err != nil {
		t.Fatal(err)
	}
	o := failedCourseOptions(t, root, cat, "failed-review", "2026-10-03T00:00:00Z", 1, 2)
	pending := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	md := courseReviewFile(cat, o.ReviewID+".md")
	evidence := readTourFixtureBytes(t, root, md)
	reject := func(bad CourseSourceRevisionOptions) {
		t.Helper()
		if _, err := u.Revise(root, bad); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
	for name, change := range map[string]func(*CourseSourceRevisionOptions){
		"wrong reviewer":  func(x *CourseSourceRevisionOptions) { x.Reviewer = "other" },
		"review path":     func(x *CourseSourceRevisionOptions) { x.ReviewID = "../failed-review" },
		"candidate sha":   func(x *CourseSourceRevisionOptions) { x.DescriptionsSHA256 = sum(nil) },
		"failed sha":      func(x *CourseSourceRevisionOptions) { x.PriorSHA256 = sum(nil) },
		"registered":      func(x *CourseSourceRevisionOptions) { x.PriorSHA256 = u.PriorSHA256 },
		"catalog":         func(x *CourseSourceRevisionOptions) { x.CatalogSourceSHA256 = sum(nil) },
		"review sha":      func(x *CourseSourceRevisionOptions) { x.EvidenceSHA256 = sum(nil) },
		"model":           func(x *CourseSourceRevisionOptions) { x.Model = "not-a-model" },
		"provider":        func(x *CourseSourceRevisionOptions) { x.Provider = "chatgpt" },
		"zone":            func(x *CourseSourceRevisionOptions) { x.GeneratedAt = "2026-11-01T00:00:00+08:00" },
		"old invocation":  func(x *CourseSourceRevisionOptions) { x.GeneratedAt = "2026-10-01T00:00:00Z" },
		"empty":           func(x *CourseSourceRevisionOptions) { x.PageIDs = nil },
		"duplicate scope": func(x *CourseSourceRevisionOptions) { x.PageIDs = []string{x.PageIDs[0], x.PageIDs[0]} },
		"wrong scope":     func(x *CourseSourceRevisionOptions) { x.PageIDs = []string{x.PageIDs[0], cat.Pages[3].ID} },
	} {
		t.Run(name, func(t *testing.T) {
			bad := o
			change(&bad)
			if _, err := u.Revise(root, bad); err == nil {
				t.Fatal("accepted")
			}
		})
	}
	var rows courseDescriptionsFile
	if err := decodeCourseJSON(o.Descriptions, &rows); err != nil {
		t.Fatal(err)
	}
	one, two := rows.Pages[0], rows.Pages[1]
	for _, subset := range [][]courseDescriptionEntry{
		{one}, {one, two, {PageID: cat.Pages[3].ID, Description: one.Description}}, {one, one},
		{one, {PageID: two.PageID, Description: u.base.Pages[2].Description}},
		{one, {PageID: two.PageID, Description: u.base.Pages[3].Description}},
		{one, {PageID: two.PageID, Description: "too short"}},
	} {
		bad := o
		bad.Descriptions = mustJSON(courseDescriptionsFile{Pages: subset})
		bad.DescriptionsSHA256 = sum(bad.Descriptions)
		reject(bad)
	}
	bad := o
	bad.PageIDs = []string{"unknown", two.PageID}
	bad.Descriptions = bytes.ReplaceAll(o.Descriptions, []byte(one.PageID), []byte("unknown"))
	bad.DescriptionsSHA256 = sum(bad.Descriptions)
	reject(bad)
	for _, corruption := range [][]byte{
		append(bytes.Clone(evidence), evidence...),
		bytes.ReplaceAll(evidence, []byte("failed-review"), []byte("different-review")),
		bytes.ReplaceAll(evidence, []byte(`"failed"`), []byte(`"passed"`)),
		bytes.ReplaceAll(evidence, []byte(o.CatalogSourceSHA256), []byte(sum(nil))),
		bytes.ReplaceAll(evidence, []byte(o.PriorSHA256), []byte(sum(nil))),
		bytes.ReplaceAll(evidence, []byte(`"page_count": 5`), []byte(`"page_count": 4`)),
	} {
		writeSnapshotSource(t, root, md, corruption)
		bad := o
		bad.EvidenceSHA256 = sum(corruption)
		reject(bad)
	}
	writeSnapshotSource(t, root, md, append(bytes.Clone(evidence), ' '))
	reject(o)
	writeSnapshotSource(t, root, md, evidence)
	writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, append(bytes.Clone(pending), ' '))
	reject(o)
	writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, pending)
	gate := courseReviewFile(cat, o.ReviewID+".gate.json")
	writeSnapshotSource(t, root, gate, []byte("{}"))
	reject(o)
	if err := os.Remove(filepath.Join(root, gate)); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Revise(root, o); err != nil {
		t.Fatal(err)
	}
	writeCourseSourceDescriptionReview(t, root, cat, "conflicting-pass")
	reject(o)
}

func TestNativeRegisteredCourseQualityRevision(t *testing.T) {
	root, cat, _ := writeCourseMetadataRefreshFixture(t, 103)
	writeSnapshotSource(t, root, sourcestorage.ManifestPath, readTourFixtureBytes(t, "../..", sourcestorage.ManifestPath))
	writeCourseSourceDescriptionAsset(t, root, cat, nil)
	writeCourseSourceDescriptionReview(t, root, cat, "original")
	before := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	u, _, err := PrepareCourseSourceUpdate(root, cat, before)
	if err != nil || len(u.Pages) != 0 {
		t.Fatal("not a current predecessor", err)
	}
	u.CorpusSHA256 = sum([]byte("isolated registered corpus"))
	var rows courseDescriptionsFile
	o := CourseSourceRevisionOptions{
		CourseSourceDescriptionAssemblyOptions: CourseSourceDescriptionAssemblyOptions{Provider: "codex", Model: FormalCodexExtraHighModel, GeneratedAt: "2027-01-01T00:00:00Z"},
		PriorSHA256:                            u.PriorSHA256, CatalogSourceSHA256: u.CatalogSourceSHA256, RegisteredReviewSHA256: u.ReviewSHA256, CorpusSHA256: u.CorpusSHA256,
	}
	for _, i := range []int{31, 17, 3, 11, 6} {
		id := cat.Pages[i].ID
		o.PageIDs = append(o.PageIDs, id)
		rows.Pages = append(rows.Pages, courseDescriptionEntry{PageID: id, Description: "Synthetic engineering fixture for the selected lesson " + id + "."})
	}
	o.Descriptions = mustJSON(rows)
	o.DescriptionsSHA256 = sum(o.Descriptions)
	if _, err := u.Assemble(o.CourseSourceDescriptionAssemblyOptions); err == nil {
		t.Fatal("no upstream delta")
	}
	handoff, err := u.QualityInputs(o.PageIDs)
	if err != nil || len(handoff.Pages) != 5 || handoff.Pages[0].Source != string(cat.Pages[3].Source) || handoff.Pages[0].Description != u.base.Pages[3].Description || len(u.Pages) != 0 {
		t.Fatal("wrong quality handoff", err)
	}
	for _, ids := range [][]string{nil, {""}, {"unknown"}, {o.PageIDs[0], o.PageIDs[0]}} {
		if _, err := u.QualityInputs(ids); err == nil {
			t.Fatal("accepted", ids)
		}
	}
	for name, change := range map[string]func(*CourseSourceRevisionOptions){
		"prior":     func(x *CourseSourceRevisionOptions) { x.PriorSHA256 = sum(nil) },
		"review":    func(x *CourseSourceRevisionOptions) { x.RegisteredReviewSHA256 = sum(nil) },
		"corpus":    func(x *CourseSourceRevisionOptions) { x.CorpusSHA256 = sum(nil) },
		"mixed":     func(x *CourseSourceRevisionOptions) { x.ReviewID = "failed" },
		"missing":   func(x *CourseSourceRevisionOptions) { x.PageIDs = x.PageIDs[1:] },
		"duplicate": func(x *CourseSourceRevisionOptions) { x.PageIDs[0] = x.PageIDs[1] },
		"scope":     func(x *CourseSourceRevisionOptions) { x.PageIDs[0] = cat.Pages[1].ID },
		"model":     func(x *CourseSourceRevisionOptions) { x.Model = "fixture-invalid" },
		"time":      func(x *CourseSourceRevisionOptions) { x.GeneratedAt = u.base.Pages[0].Generation.GeneratedAt },
		"text": func(x *CourseSourceRevisionOptions) {
			x.Descriptions = bytes.Replace(x.Descriptions, []byte(rows.Pages[0].Description), []byte(u.base.Pages[31].Description), 1)
			x.DescriptionsSHA256 = sum(x.Descriptions)
		},
	} {
		bad := o
		bad.PageIDs = append([]string{}, o.PageIDs...)
		change(&bad)
		if _, err := u.Revise(root, bad); err == nil {
			t.Fatal("accepted", name)
		}
	}
	raw, err := u.Revise(root, o)
	if err != nil {
		t.Fatal(err)
	}
	asset, err := validateCourseSourceDescriptions(raw, cat)
	if err != nil {
		t.Fatal(err)
	}
	replacements, _ := parseCourseDescriptions(o.Descriptions)
	for i, page := range u.base.Pages {
		if text, ok := replacements[page.PageID]; ok {
			page.Description = text
			page.Generation = CourseMetadataGeneration{Provider: o.Provider, Model: o.Model, PromptVersion: CourseSourceDescriptionsPromptVersion, GeneratedAt: o.GeneratedAt}
		}
		if page != asset.Pages[i] {
			t.Fatal("unexpected change", i)
		}
	}
	writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, raw)
	if _, err := u.Revise(root, o); err == nil {
		t.Fatal("replay")
	}
	if _, err := RequireCurrentCourseSourceDescriptionReview(root, cat); err == nil {
		t.Fatal("old approval reused")
	}
	if _, _, err := ProjectCourseContributors(root, cat, before, raw); err == nil {
		t.Fatal("unreviewed")
	}
	failed := failedCourseOptions(t, root, cat, "first-failed", "2027-01-02T00:00:00Z", 3)
	corrected, err := u.Revise(root, failed)
	if err != nil {
		t.Fatal(err)
	}
	writeSnapshotSource(t, root, courseSourceDescriptionsRelativePath, corrected)
	writeCourseSourceDescriptionReview(t, root, cat, "next-full")
	if _, _, err := ProjectCourseContributors(root, cat, before, corrected); err != nil {
		t.Fatal(err)
	}
	installCourseSectionUpdate(t, root, cat, corrected, 5, "2027-01-03T00:00:00Z")
	writeCourseSourceDescriptionReview(t, root, cat, "source-successor")
	next := readTourFixtureBytes(t, root, courseSourceDescriptionsRelativePath)
	a, b, err := ProjectCourseContributors(root, cat, corrected, next)
	if err != nil || !bytes.Equal(mustJSON(a), mustJSON(b)) || bytes.Equal(corrected, next) {
		t.Fatal("mechanical successor", err)
	}
}
