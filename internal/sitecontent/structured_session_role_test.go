package sitecontent

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestStructuredGenerationSessionSuccessors(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	const locale = "zh-CN"
	root := siteFixture(t, "current-authorization-fresh-fixture")
	seedSiteLanguagePolicyFixture(t, root, locale, "Latin")
	initialGeneration, original := importStructuredFixture(t, root)
	bundle := mustSharedFixtureBytes(t, root, initialGeneration.Bundle.Path)
	output, err := Encode(initialGeneration.Output)
	if err != nil {
		t.Fatal(err)
	}
	review, err := i18n.RequireUnifiedGlossaryReview(root, locale)
	if err != nil {
		t.Fatal(err)
	}
	reviewBefore := mustSharedFixtureBytes(t, root, review.Path)
	originalBefore := mustSharedFixtureBytes(t, root, original.Path)
	var successor Reference
	for i, session := range []string{"synthetic-successor-one", "synthetic-successor-two"} {
		p := initialGeneration.Provenance
		p.Session = session
		p.Model = i18n.FormalGenerationModel
		if i == 0 {
			p.Provider = "chatgpt"
		} else {
			p.Provider = "codex"
			p.Model = i18n.FormalCodexExtraHighModel
		}
		g, path, err := ImportStructuredAssets(root, bundle, output, p)
		if err != nil || g.Provenance != p {
			t.Fatal("independent successor rejected or relabeled", g, err)
		}
		successor, err = ReferenceFile(root, path)
		if err != nil {
			t.Fatal(err)
		}
		checked, files, err := CheckStructuredGeneration(root, successor)
		if err != nil || checked.Provenance != p || checked.Plan.Review != (Reference{review.Path, review.SHA256}) || len(files) != len(g.Plan.Expected) {
			t.Fatal("successor not current downstream", err)
		}
		if err := i18n.CheckUnifiedLanguageRole(root, locale, session, "reviewer"); err == nil || !strings.Contains(err.Error(), "role/session collision") {
			t.Fatal("actual Structured Generation successor accepted as Reviewer", err)
		}
		if current, err := i18n.RequireUnifiedGlossaryReview(root, locale); err != nil || current != review {
			t.Fatal("session succession changed current glossary authority", current, err)
		}
	}
	if !bytes.Equal(reviewBefore, mustSharedFixtureBytes(t, root, review.Path)) || !bytes.Equal(originalBefore, mustSharedFixtureBytes(t, root, original.Path)) {
		t.Fatal("historical evidence mutated")
	}
	if _, _, err := CheckStructuredGeneration(root, original); err != nil {
		t.Fatal("old Generation lost current eligibility", err)
	}
	_, path, err := FinalizePackageClosure(root, locale, "site-v2-shell", nil, []Reference{successor})
	if err != nil {
		t.Fatal("successor closure consumer", err)
	}
	closure, _ := ReferenceFile(root, path)
	scope, err := BuildIntegratedSurfaceScope(root, locale, []Reference{closure})
	if err != nil {
		t.Fatal(err)
	}
	md := []byte("# Synthetic Surface finding\n\nExact language revision.\n")
	writeFixture(t, root, "data/session-role-surface.md", md)
	result := IntegratedSurfaceReceipt{Schema: IntegratedSurfaceSchema, Scope: *scope, ReviewID: "session-role-finding", Reviewer: "synthetic-successor-two", Decision: "failed", Findings: []string{"exact finding"}, ExactFindings: []SurfaceFinding{{ID: "data/site-shell/home.html", Finding: "exact finding"}}, Evidence: Reference{"data/session-role-surface.md", digest(md)}}
	encoded, _ := Encode(result)
	if _, _, err := RecordIntegratedSurface(root, encoded); err == nil || !strings.Contains(err.Error(), "role/session collision") {
		t.Fatal("same successor accepted as Surface Reviewer", err)
	}
	result.Reviewer = "synthetic-surface-only-reviewer"
	encoded, _ = Encode(result)
	_, findingPath, err := RecordIntegratedSurface(root, encoded)
	if err != nil {
		t.Fatal(err)
	}
	finding, _ := ReferenceFile(root, findingPath)
	revision, manifest, err := ExportStructuredAssetsRevision(root, locale, finding)
	if err != nil || len(manifest.Plan.Expected) != 1 {
		t.Fatal("exact finding not exportable", err)
	}
	var initial StructuredOutput
	if err := StrictJSON(output, &initial); err != nil {
		t.Fatal(err)
	}
	response := StructuredOutput{Schema: StructuredSchema, BundleSHA: manifest.Identity, Outputs: []StructuredTarget{}}
	for _, target := range initial.Outputs {
		if target.Path == manifest.Plan.Expected[0] {
			response.Outputs = append(response.Outputs, target)
		}
	}
	raw, _ := Encode(response)
	negative := func(name, want string, p Provenance, b, o []byte) {
		t.Helper()
		if _, _, err := ImportStructuredAssets(root, b, o, p); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: expected %q rejection, got %v", name, want, err)
		}
	}
	p := Provenance{Provider: "codex", Model: i18n.FormalCodexExtraHighModel, Session: "synthetic-successor-three", GeneratedAt: "2026-10-07T00:00:00Z"}
	for _, session := range []string{"synthetic-independent-reviewer", result.Reviewer} {
		bad := p
		bad.Session = session
		negative("reviewer collision", "role/session collision", bad, revision, raw)
	}
	for name, bad := range map[string]Provenance{
		"provider": {Provider: "invalid", Model: p.Model, Session: p.Session, GeneratedAt: p.GeneratedAt},
		"model":    {Provider: p.Provider, Model: "gpt-6.2-extra-high", Session: p.Session, GeneratedAt: p.GeneratedAt},
		"time":     {Provider: p.Provider, Model: p.Model, Session: p.Session, GeneratedAt: "invalid"},
		"session":  {Provider: p.Provider, Model: p.Model, Session: "", GeneratedAt: p.GeneratedAt},
	} {
		negative(name, "invalid formal Generation provenance", bad, revision, raw)
	}
	negative("unbound output", "structured bundle identity mismatch", p, revision, output)
	invalid := response
	invalid.Outputs = nil
	badOutput, _ := Encode(invalid)
	negative("missing output", "", p, revision, badOutput)
	negative("invalid Bundle", "", p, []byte("invalid"), raw)
	const glossaryPath = "locales/zh-CN/glossary.yaml"
	glossary := mustSharedFixtureBytes(t, root, glossaryPath)
	writeFixture(t, root, glossaryPath, append(bytes.Clone(glossary), []byte("\n# stale fixture\n")...))
	negative("stale glossary", "", p, revision, raw)
	writeFixture(t, root, glossaryPath, glossary)
	before := mustSharedFixtureBytes(t, root, findingPath)
	writeFixture(t, root, findingPath, append(bytes.Clone(before), '\n'))
	negative("changed finding", "", p, revision, raw)
	writeFixture(t, root, findingPath, before)
	archive := root + "/data/locale-language/zh-CN/structured-bundles/" + digest(revision) + ".zip"
	if _, err := os.Stat(archive); !os.IsNotExist(err) {
		t.Fatal("rejected invocation published archive", err)
	}
	if _, _, err := ImportStructuredAssets(root, revision, raw, p); err != nil {
		t.Fatal("third successor could not consume exact finding", err)
	}
}

func TestStructuredSuccessorExistingRecoveryReaders(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root := siteFixture(t, "current-authorization-fresh-fixture")
	seedSiteLanguagePolicyFixture(t, root, "zh-CN", "Latin")
	initial, _ := importStructuredFixture(t, root)
	bundle := mustSharedFixtureBytes(t, root, initial.Bundle.Path)
	output, err := Encode(initial.Output)
	if err != nil {
		t.Fatal(err)
	}
	// An execution-only document change does not change the original semantic
	// inputs. Both existing readers must retain the actual successor identity.
	path := "docs/CHATGPT_LANGUAGE_GENERATION.md"
	writeFixture(t, root, path, append(mustSharedFixtureBytes(t, root, path), []byte("\nEngineering fixture execution context.\n")...))
	p := initial.Provenance
	p.Session = "synthetic-recovery-successor"
	p.Model = i18n.FormalGenerationModel
	options := StructuredRecoveryOptions{BundleSHA: digest(bundle), OutputSHA: digest(output), Provenance: p}
	recovered, err := RecoverStructuredAssets(root, bundle, output, options)
	if err != nil || recovered.Applied || recovered.Provenance != p || recovered.OriginalBundle.SHA256 != options.BundleSHA || recovered.OriginalOutput.SHA256 != options.OutputSHA {
		t.Fatal("existing carry-forward reader rejected or relabeled successor", recovered, err)
	}
	request, _, evidence := timestampTestRequest(t, root, bundle, output, p)
	result, err := RecoverStructuredTimestamp(root, request, false)
	if err != nil || result.Applied || result.Mutation != "none" || result.ValidationPassed != len(initial.Plan.Expected) || evidence.Provenance.Session != p.Session {
		t.Fatal("existing timestamp reader rejected successor", result, err)
	}
}
