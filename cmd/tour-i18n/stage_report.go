package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func checkStageReport(root, path string, fs *flag.FlagSet) error {
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsAbs(path) || filepath.Clean(path) != path || filepath.IsLocal(rel) || filepath.Ext(path) != ".json" {
		return fmt.Errorf("--report requires a new absolute .json path outside the repository")
	}
	for _, key := range []string{"output", "reviewer-output", "next-reviewer-output", "revision-output", "course-output"} {
		if f := fs.Lookup(key); f != nil && f.Value.String() != "" {
			if p, err := filepath.Abs(f.Value.String()); err != nil || p == path {
				return fmt.Errorf("--report conflicts with --%s", key)
			}
		}
	}
	return stageNewOutput(path)
}

// Preserve the exact stage result for strict consumers. The smaller terminal
// view is never an input to another stage or to Git checkpoint review.
func publishStageReport(path string, r *lifecycleStageResult) ([]byte, error) {
	full, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	facts := maps.Clone(r.Facts)
	if ws, ok := facts["reviewer_working_set"].(map[string]any); ok {
		working := maps.Clone(ws)
		working["unit_ids"] = r.workingSet
		facts["reviewer_working_set"] = working
	} else if len(r.workingSet) > 0 {
		facts["unit_ids"] = r.workingSet
	}
	if m, ok := facts["manifest"].(i18n.GlossaryReviewerBundleManifest); ok {
		delete(facts, "manifest")
		facts["input_identity_sha256"] = m.InputIdentitySHA256
		facts["glossary_sha256"] = m.GlossarySHA256
	}
	if scope, ok := facts["scope"].(map[string]any); ok {
		if pending, ok := scope["pending"].([]i18n.QualityCheckScopeUnit); ok {
			counts := maps.Clone(scope)
			delete(counts, "pending")
			facts["scope"] = counts
			// The exact working set is already listed in reviewer_working_set.
			// Keep every remaining decision, including earlier non-A findings.
			var todo []string
			revisions := map[string][]string{}
			for _, u := range pending {
				if u.RequiredAction == i18n.QualityCheckActionRevisionRequired {
					key := string(u.UnitKind) + "/" + u.Rating
					revisions[key] = append(revisions[key], u.UnitID)
				} else {
					todo = append(todo, u.UnitID)
				}
			}
			if len(revisions) > 0 {
				facts["revision_required"] = revisions
			}
			if len(todo) > 0 && facts["reviewer_working_set"] == nil {
				facts["review_pending"] = todo
			}
		}
	}
	if x, ok := facts["export"].(*i18n.RetranslationExportResult); ok && !x.AllExported {
		delete(facts, "export")
	}
	if p, ok := facts["process"].(*i18n.RetranslationProcessResult); ok {
		facts["process"] = map[string]int{"unit_count": p.UnitCount, "restore_passed": p.RestorePassed, "validation_passed": p.ValidationPassed}
	}
	if m, ok := facts["import"].(*i18n.GenerationImportResult); ok {
		facts["import"] = map[string]string{"provider": m.Provider, "model": m.Model, "input_identity_sha256": m.InputIdentitySHA256}
	}
	artifacts := []stageArtifact{}
	for _, a := range r.Artifacts {
		if strings.HasPrefix(a.Path, "data/retranslation-runs/") && (strings.Contains(a.Path, "/raw-responses/") || strings.Contains(a.Path, "/retries/")) {
			continue
		}
		artifacts = append(artifacts, a)
	}
	fields := map[string]any{"stage": r.Stage, "locale": r.Locale, "content_package": r.Package, "result": r.Result, "stop": r.Stop, "mutation": r.Mutation, "completed": r.Completed, "artifacts": artifacts, "report": path}
	maps.Copy(fields, facts)
	lines := []string{}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		b, err := json.Marshal(fields[key])
		if err != nil {
			return nil, err
		}
		lines = append(lines, fmt.Sprintf("  %q: %s", key, b))
	}
	if _, err := writeNewLocalOutput(path, append(full, '\n'), 0600); err != nil {
		return nil, err
	}
	return []byte("{\n" + strings.Join(lines, ",\n") + "\n}\n"), nil
}
