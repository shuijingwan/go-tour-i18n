package sitecontent

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Copy the accepted artifacts; every mutation below stays in this test's
// isolated repository. No generation, reviewer, activation apply or re-sealing.
func activationAuthorizationFixture(t *testing.T) string {
	t.Helper()
	// The two-closure transaction predates the next source, corpus and
	// coverage successor. Its PASS also pins the reviewed runtime. Test
	// today's readers on one intact epoch, without editing the evidence.
	const version = "f786d33c7ceeeb829f6036c92d4481f7b52347fa"
	root := t.TempDir()
	writeActivationArchive(t, root, version, append(canonicalLocaleFixturePaths(), "AGENTS.md")...)
	for _, ref := range []Reference{
		{currentActivationSurface, "5cdb60717b1b404f2f8c9f8c441f332b5af30f83c9c992277369935ff30751bb"},
		{LocalePath("zh-CN"), "e1117804d488d9f6ffa4d801ea968278682e83874939c964db8f5aa3f588fe5b"},
		{i18n.GlossaryCorpusPath, "63a1c8694f4677607f8f54bbefef33309dfa5c4d64e4cf1ed4858a36ad3a7b2f"},
	} {
		if _, err := readRegularReference(root, ref); err != nil {
			t.Fatal("activation fixture epoch", ref.Path, err)
		}
	}
	return root
}

func canonicalLocaleFixturePaths() []string {
	return []string{
		"_content", "internal", "cmd", "scripts", "docs", "content.go", "go.mod", "go.sum", "UPSTREAM_MANIFEST.tsv",
		"production/identity.json", "locales/zh-CN", GlobalPath, PageRegistryPath, SourceManifestPath,
		"data/site-source-contracts", "data/site-source-history", "data/source-storage-compatibility",
		"data/site-shell", "data/content-package-adoptions", "data/content-package-memberships", "data/structured-source-successors",
		"data/tour-pages.tsv", "data/tour-conditional-pages.tsv", "data/tour-examples.tsv",
		i18n.GlossaryCorpusPath, "data/glossary-corpus-history", "data/unified-glossary-corpus-successors",
		"data/translation-authorizations", "data/generation-archives/zh-CN", "data/site-workflow/zh-CN", "data/locale-language/zh-CN",
		"data/quality-check-reopens/zh-CN", "data/translation-unit-replacements/zh-CN", "data/translation-unit-reconciliations/zh-CN",
		"data/representation-reconciliation-reviews/zh-CN", "data/quality-check-snapshots/zh-CN", "data/retranslation-runs/zh-CN",
		"data/glossary-history/zh-CN", "data/glossary-compatibility/zh-CN",
		"data/unified-glossary-reviews/zh-CN", "data/unified-glossary-reviews/zh-CN-bundles",
		"data/locale-surface-reviews/zh-CN", "data/course-seo", "data/page-seo/learn-docs-v1", "data/surface-config-history",
		"data/glossary-review-legacy-coverage.json", "data/terminology-discovery-sources.json", "data/terminology-discovery-sources.zip",
		"data/promotion-recoveries/zh-CN", "data/consumed-fresh-surface-authorities/zh-CN", "data/surface-revision-transports/zh-CN",
		"data/generation-provenance-authorities/zh-CN", "data/historical-construction-bytes",
		"data/quality-check-review-evidence/zh-CN", "data/retranslation-terminations/zh-CN",
		"data/preview-tu-failures/zh-CN", "data/translation-runs/zh-CN",
		// The historical Page authorization binds this checked-in transport and its scope.
		"zh-CN-integrated-surface-reviewer-9ecc0537191d9964.zip", "zh-CN-integrated-surface-scope-9ecc0537191d9964.json",
	}
}

// Reuse the canonical source/evidence copy for read-only locale consumers too.
// This helper only copies bytes into t.TempDir; it never runs activation.
func copiedCanonicalLocaleFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	repository := repositoryRoot(t)
	copyAuthorities := append([]string{}, PackageAuthorities...)
	for _, name := range copyAuthorities {
		b, err := os.ReadFile(filepath.Join(repository, name))
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, b)
	}
	copyPaths := append(canonicalLocaleFixturePaths(), "data/glossary-reviews/zh-CN")
	for _, name := range copyPaths {
		// Legacy stores may be absent; actual readers still require every ref.
		if _, err := os.Lstat(filepath.Join(repository, name)); os.IsNotExist(err) {
			continue
		}
		if err := filepath.WalkDir(filepath.Join(repository, name), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(repository, p)
			if err != nil {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			writeFixture(t, root, filepath.ToSlash(rel), b)
			info, err := d.Info()
			if err != nil {
				return err
			}
			return os.Chmod(filepath.Join(root, rel), info.Mode().Perm())
		}); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestActivationUsesProspectivePackageAuthorization(t *testing.T) {
	root := activationAuthorizationFixture(t)
	r, gate, baseline := currentActivationTransaction(t, root)
	cat, err := checkedCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackages(root, cat); err != nil {
		t.Fatal(err)
	}
	AttachIntegratedSurfaceAuthority(cat)
	const snapshot = "learn-docs-v1-qc-045"
	scoped, registered, err := i18n.SelectFinalizedTranslationPackage(root, cat, r.Scope.Locale, snapshot)
	if err != nil || !registered {
		t.Fatal("package diagnostic", err)
	}
	// With the original full review still current in this exact epoch,
	// the legacy strict reader must also verify the complete finalization.
	learn, err := i18n.VerifyQualityCheckFinalization(root, scoped, r.Scope.Locale, snapshot)
	if err != nil || len(learn.Units) != 51 {
		t.Fatal("original shared Learn/Docs finalization", err)
	}
	a, err := i18n.RequireCurrentTranslationAuthorization(root, scoped, r.Scope.Locale, snapshot)
	if err != nil || !a.Ready() || len(a.Units) != 51 {
		t.Fatal("current authorization must cover all 51 Learn/Docs Pages", err)
	}
	// An older A can still verify against unchanged inputs. The package
	// consumer also requires the latest selected candidates, including the
	// Pages revised for qc-045.
	if _, err := i18n.FinalizedTranslationPackageCandidates(root, scoped, r.Scope.Locale, "learn-docs-v1-qc-043"); err == nil || !strings.Contains(err.Error(), "is no longer current") {
		t.Fatal("superseded candidates must fail package activation selection", err)
	}
	writeFixture(t, root, LocalePath(r.Scope.Locale), baseline)
	sealed := map[string][]byte{}
	for _, p := range []string{gate.Path, r.Evidence.Path, a.Historical.Finalization.SnapshotManifestPath, "data/quality-check-snapshots/zh-CN/" + snapshot + "/finalization.json", i18n.GlossaryCorpusPath} {
		b, err := readRegular(root, p)
		if err != nil {
			t.Fatal(err)
		}
		sealed[p] = b
	}
	for _, ref := range r.Scope.Closures {
		b, err := readRegularReference(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		sealed[ref.Path] = b
	}
	// Preflight must accept the current authorization before either package
	// changes coverage. Only the isolated fixture consumes the returned bytes.
	for _, ref := range r.Scope.Closures {
		prior, err := readRegular(root, LocalePath(r.Scope.Locale))
		if err != nil {
			t.Fatal(err)
		}
		plan, err := ActivationPreflight(root, ref)
		if err != nil {
			t.Fatal("prospective preflight", err)
		}
		after, err := readRegular(root, LocalePath(r.Scope.Locale))
		if err != nil || !bytes.Equal(prior, after) || plan.PriorSHA != digest(prior) || plan.Completion.Evidence[1] != gate {
			t.Fatal("preflight mutation/CAS/Surface mismatch", err)
		}
		writeFixture(t, root, LocalePath(r.Scope.Locale), plan.result)
		if err := proveReviewedActivationTransition(root, gate, r); err != nil {
			t.Fatal("sequential replacement transition", err)
		}
	}
	checked, err := i18n.RequireCurrentTranslationAuthorization(root, scoped, r.Scope.Locale, snapshot)
	if err != nil || checked.Identity != a.Identity {
		t.Fatal("Surface/activation changed TU classification", err)
	}
	for p, b := range sealed {
		after, err := readRegular(root, p)
		if err != nil || !bytes.Equal(b, after) {
			t.Fatal("trusted evidence rewritten", p, err)
		}
	}
	t.Run("runtime-drift", func(t *testing.T) {
		const name = "internal/site/content.go"
		original := mustReadFixture(t, root, name)
		live := mustReadFixture(t, repositoryRoot(t), name)
		if bytes.Equal(live, original) {
			live = append(live, []byte("\n// Engineering fixture change.\n")...)
		}
		writeFixture(t, root, name, live)
		if err := proveReviewedActivationTransition(root, gate, r); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatal("reviewed runtime drift must block current activation", err)
		}
		prior := i18n.GlossaryArchiveReference{Path: LocalePath(r.Scope.Locale), SHA256: digest(baseline)}
		got, err := readHistoricalActivationContext(root, r.Scope.Locale, prior)
		if err != nil || !bytes.Equal(got, baseline) {
			t.Fatal("runtime drift destroyed exact historical coverage", err)
		}
	})
}
