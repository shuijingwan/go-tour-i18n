package sitecontent

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Use the already published source/corpus checkpoint as an independently
// verified baseline. Subsequent source/corpus writes occur in a TempDir only.
// This explicit engineering proof is also useful when the next official
// source epoch is adopted, without creating fictitious language evidence.
func TestAdoptedStructuredSourceConsumerConvergence(t *testing.T) {
	if os.Getenv("GO_TOUR_ADOPTED_SOURCE_CONSUMERS_PROOF") != "1" {
		t.Skip("explicit adopted source consumer proof")
	}
	defer contentidentity.BeginMemoization()()
	real := repositoryRoot(t)
	var first Reference
	var consumed Reference
	var pageRef Reference
	var unaffected map[string]Document
	check := func(root string, want Reference) {
		t.Helper()
		if err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
			g, err := LoadCurrent(root, v)
			if err != nil {
				return err
			}
			if g.ShellRepresentation == nil {
				t.Fatal("canonical Homepage representation missing")
			}
			activation, err := reviewedActivationGlobal(root, v)
			if err != nil || !reflect.DeepEqual(g, activation) {
				t.Fatal("reviewed activation source graph differs from current graph", err)
			}
			if pageRef.Path == "" {
				pageRef = *g.ShellRepresentation
			} else if pageRef != *g.ShellRepresentation {
				t.Fatal("source replacement changed independent Homepage authority")
			}
			c, err := checkedCatalog(root)
			if err != nil {
				return err
			}
			if err := AttachRegisteredTranslationPackages(root, c, v); err != nil {
				return err
			}
			if err := c.UseTranslationPackage("site-v2-shell"); err != nil {
				return err
			}
			if len(c.TranslationScope) != 1 {
				t.Fatal("expected exact Homepage Page inventory")
			}
			a, err := v.check(want, 0)
			if err != nil {
				return err
			}
			docs, raw, err := CurrentPackageDocuments(root, g, a.Package, v)
			if err != nil {
				return err
			}
			found := false
			others := map[string]Document{}
			for _, d := range docs {
				if d.Path == a.Current.Path {
					found = reflect.DeepEqual(d, a.Current) && digest(raw[d.Path]) == a.Body.SHA256
				} else {
					others[d.Path] = d
				}
			}
			if !found {
				t.Fatal("current Structured consumer did not select exact replacement")
			}
			if unaffected == nil {
				unaffected = others
				t.Logf("real current source=%s slots=%d unaffected=%d", want.SHA256, len(a.Current.Units), len(others))
			} else if !reflect.DeepEqual(unaffected, others) {
				t.Fatal("unrelated representation Document changed")
			}
			return nil
		}); err != nil {
			t.Fatal("current Catalog/Structured consumer", err)
		}
	}
	if err := withReadonlyStructuredValidation(real, func(v *structuredSuccessorValidation) error {
		g, err := loadSourceCurrent(real, v)
		if err != nil {
			return err
		}
		for _, ref := range g.StructuredSuccessors {
			a, err := v.check(ref, 0)
			if err != nil {
				return err
			}
			if a.Replacement != nil && a.Package == "site-v2-shell" {
				if first.Path != "" {
					t.Fatal("fixture requires one replacement owner")
				}
				first = ref
			}
		}
		p, err := checkedAppliedCorpusSuccessor(real, v)
		if err != nil {
			return err
		}
		if first.Path == "" || p == nil {
			t.Fatal("published replacement/corpus baseline missing")
		}
		consumed, err = ReferenceFile(real, CorpusSuccessorPath(p))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	check(real, first)

	root := t.TempDir()
	copyFile := func(name string) {
		t.Helper()
		b, err := readRegular(real, name)
		if err != nil {
			t.Fatal(name, err)
		}
		info, err := os.Stat(pathJoin(real, name))
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, b)
		if err := os.Chmod(pathJoin(root, name), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	// Copy the source registry, parser contracts and representation proof
	// inputs. No language generation, QC or release tree is needed.
	for _, name := range []string{"_content", "internal", "cmd", "docs", "data/site-shell", "data/site-source-history", "data/glossary-corpus-history", CorpusSuccessorRoot, StructuredSourceSuccessorRoot, PagePackageAdoptionRoot, "data/content-package-memberships", sourceContractRoot} {
		if err := filepath.WalkDir(pathJoin(real, name), func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(real, path)
			if err != nil {
				return err
			}
			copyFile(filepath.ToSlash(rel))
			return nil
		}); err != nil {
			t.Fatal(name, err)
		}
	}
	for _, name := range []string{"AGENTS.md", "go.mod", "go.sum", "UPSTREAM_MANIFEST.tsv", "production/identity.json", "locales/zh-CN/glossary.yaml", "locales/zh-CN/locale.json"} {
		copyFile(name)
	}
	entries, err := os.ReadDir(pathJoin(real, "data"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Type().IsRegular() {
			copyFile("data/" + e.Name())
		}
	}
	corpus, err := i18n.LoadUnifiedGlossaryCorpus(real)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range corpus.Sources {
		copyFile(ref.Path)
	}
	entries, err = os.ReadDir(pathJoin(real, SharedRepresentationRoot+"receipts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		var r SharedRepresentationSuccessor
		b, err := readRegular(real, SharedRepresentationRoot+"receipts/"+e.Name())
		if err != nil || StrictJSON(b, &r) != nil {
			t.Fatal("shared receipt fixture", err)
		}
		copyFile(r.Request.Generation.Path)
		var gen StructuredGeneration
		if err := readReference(real, r.Request.Generation, &gen); err != nil {
			t.Fatal(err)
		}
		copyFile(gen.Bundle.Path)
	}
	if err := CheckUnifiedCorpus(root); err != nil {
		t.Fatal("independent copied baseline", err)
	}
	check(root, first)
	parent := first
	for _, marker := range []string{"Synthetic current consumer successor one.", "Synthetic current consumer successor two."} {
		ref, proposal := appendReplacementFixture(t, root, parent, consumed, marker)
		result, err := ApplyConsumedStructuredSourceReplacement(root, ref, proposal.PredecessorIdentity, proposal.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root))
		if err != nil {
			t.Fatal(err)
		}
		// Source is published, corpus is still the exact prior. Ordinary
		// current corpus eligibility continues to fail during this interval.
		if err := CheckUnifiedCorpus(root); err == nil {
			t.Fatal("transitional corpus treated as current")
		}
		consumed = publishFixtureCorpus(t, root)
		parent = result.Receipt
		check(root, parent)
		t.Logf("isolated successor=%s current Catalog/Structured PASS", parent.SHA256)
	}
	if _, err := CheckStructuredSourceSuccessor(root, first); err != nil {
		t.Fatal("historical source lost", err)
	}
	if _, err := PlanStructuredSourceSuccessor(root, "zh-CN", first); err == nil || !strings.Contains(err.Error(), "exact current authority") {
		t.Fatal("superseded source qualified for current scope", err)
	}
	head, err := CheckStructuredSourceSuccessor(root, parent)
	if err != nil {
		t.Fatal(err)
	}
	pointer := structuredSourceCurrent(head.Previous.Path)
	original, err := readRegular(root, pointer)
	if err != nil {
		t.Fatal(err)
	}
	rollback, _ := Encode(head.Replacement.Predecessor)
	writeFixture(t, root, pointer, rollback)
	checkCurrent := func() error {
		return withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
			_, err := LoadCurrent(root, v)
			return err
		})
	}
	if err := checkCurrent(); err == nil {
		t.Fatal("canonical pointer rollback accepted")
	}
	writeFixture(t, root, pointer, original)
	for _, name := range []string{pointer, pageRef.Path} {
		before, err := readRegular(root, name)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, append(bytes.Clone(before), ' '))
		_, err = LoadCurrent(root)
		writeFixture(t, root, name, before)
		if err == nil {
			t.Fatal("tampered authority accepted", name)
		}
	}
	for _, d := range unaffected {
		if !hasSharedDocumentAuthority(d) {
			continue
		}
		ref, err := sharedDocumentAuthority(d)
		if err != nil {
			t.Fatal(err)
		}
		before, err := readRegular(root, ref.Path)
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, ref.Path, append(bytes.Clone(before), ' '))
		err = withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
			g, err := LoadCurrent(root, v)
			if err != nil {
				return err
			}
			_, _, err = CurrentPackageDocuments(root, g, "site-v2-shell", v)
			return err
		})
		writeFixture(t, root, ref.Path, before)
		if err == nil || !strings.Contains(err.Error(), "hash") {
			t.Fatal("tampered shared representation accepted", err)
		}
		break
	}
	check(root, parent)
}
