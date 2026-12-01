package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func TestQC034FrozenPageMembershipEvent(t *testing.T) {
	if os.Getenv("GO_TOUR_QC034_EVENT_WORLD_PROBE") != "1" {
		t.Skip("requires the local QC034 frozen representation input")
	}
	defer contentidentity.BeginMemoization()()
	root := repositoryRoot(t)
	c, err := i18n.BuildCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	const frozenPath = "docs/protected-representation-evidence/learn-docs-qc034-historical-representations.json"
	frozenRef := i18n.GlossaryArchiveReference{Path: frozenPath, SHA256: "4c6cffb4e01a4f8922be95a3974e908a164a29b7f6d4a346f383f80d8204584d"}
	v := newClosureValidation(root)
	v.metrics = map[string]int{}
	v.attachReplacementReuse(c)
	if _, err := c.ReplacementResolver(root, c, frozenRef); err != nil {
		t.Fatal(err)
	}
	qc034, err := c.ReplacementResolver(root, c, frozenRef)
	if err != nil {
		t.Fatal(err)
	}
	if v.metrics["replacement-resolution-reuse:"+frozenPath] != 1 {
		t.Fatal("expected the cached QC034 projection to retain its event resolver")
	}
	var receipt i18n.RepresentationReconciliation
	if err := json.Unmarshal(mustReadFixture(t, root, "data/translation-unit-reconciliations/zh-CN/learn-docs-qc014-machine-successors/receipt.json"), &receipt); err != nil {
		t.Fatal(err)
	}
	frozen := qc034.HistoricalCatalog
	qc014, err := frozen.ReplacementResolver(root, frozen, receipt.Options.HistoricalDocuments)
	if err != nil || qc014.EventCatalog == nil || len(qc014.EventCatalog.TranslationScope) != 49 || len(qc014.Units) != 49 || len(frozen.TranslationScope) != 51 {
		t.Fatal("missing complete frozen QC014 event", err)
	}
	if len(receipt.Units) != 42 {
		t.Fatal("unexpected QC014 machine set")
	}
	check := func(p i18n.TranslationUnitReplacement) {
		t.Helper()
		if qc014.Units[p.OldUnitID] != p || qc014.EventCatalog.TranslationScope[p.StableIndex-1] != p.CurrentUnitID {
			t.Fatalf("event mapping changed at Index %d", p.StableIndex)
		}
	}
	for _, u := range receipt.Units {
		check(u.Replacement)
	}
	for i, name := range []string{"learn-docs-qc014-representation-successor", "learn-docs-qc014-vuln-database-representation-revision"} {
		var reopen i18n.QualityCheckSurfaceReopen
		if err := json.Unmarshal(mustReadFixture(t, root, "data/quality-check-reopens/zh-CN/"+name+".json"), &reopen); err != nil {
			t.Fatal(err)
		}
		if len(reopen.Units) != 1 || reopen.Units[0].Replacement == nil || reopen.Units[0].Index != []int{40, 47}[i] {
			t.Fatal("unexpected single-Unit revision authority", name)
		}
		check(*reopen.Units[0].Replacement)
	}
	const predecessor = "3111096562c8eefbefc8af2f1b2fd5d56583aa990de823606b5d228d5ce4d428"
	initial := qc014.Units[predecessor]
	if initial.CurrentUnitID != frozen.TranslationScope[25] || qc034.Units[initial.CurrentUnitID].CurrentUnitID != c.TranslationScope[25] || initial.CurrentUnitID == c.TranslationScope[25] {
		t.Fatal("Index 26 historical representation leaked across events", initial)
	}
	var mergedReceipt i18n.RepresentationReconciliation
	if err := json.Unmarshal(mustReadFixture(t, root, "data/translation-unit-reconciliations/zh-CN/docs-entry-qc028-copypaste-successors/receipt.json"), &mergedReceipt); err != nil {
		t.Fatal(err)
	}
	merged, err := frozen.ReplacementResolver(root, frozen, mergedReceipt.Options.HistoricalDocuments)
	if err != nil || merged.EventCatalog == nil || !reflect.DeepEqual(merged.EventCatalog.TranslationScope, frozen.TranslationScope) {
		t.Fatal("same-authority event lost its frozen merged representation", err)
	}
	for _, u := range mergedReceipt.Units {
		if merged.Units[u.Replacement.OldUnitID] != u.Replacement {
			t.Fatalf("merged event mapping changed at Index %d", u.Replacement.StableIndex)
		}
	}
	earlier := merged.HistoricalCatalog
	nested, err := earlier.ReplacementResolver(root, earlier, receipt.Options.HistoricalDocuments)
	if err != nil || nested.EventCatalog == nil || nested.Units[predecessor] != initial || !reflect.DeepEqual(nested.EventCatalog.TranslationScope, qc014.EventCatalog.TranslationScope) {
		t.Fatal("QC028 history lost the QC014 event-time scope", err)
	}
	badRef := receipt.Options.HistoricalDocuments
	badRef.SHA256 = digest(nil)
	if _, err := frozen.ReplacementResolver(root, frozen, badRef); err == nil {
		t.Fatal("tampered historical input SHA accepted")
	}
}

func TestShellReplacementSuccessorWorld(t *testing.T) {
	root, g, r := shellReattestationFixture(t)
	makeCatalog := func(s ShellLanguageSource, authority string) *i18n.Catalog {
		raw, err := readRegular(root, s.Path)
		if err != nil {
			t.Fatal(err)
		}
		c := &i18n.Catalog{}
		d := i18n.TranslationPackageDescriptor{ID: r.Basis.Package.ID, AuthoritySHA256: authority, Units: []i18n.AdaptedTranslationUnit{{Unit: i18n.TranslationUnit{ID: s.Page.Units[0].ID, Kind: i18n.UnitKindPage, SourcePath: s.Path, SourceSHA256: s.SourceSHA, Source: raw}, Adapter: ShellPageAdapter{s, raw}, StableIndex: s.Page.StableIndex, Route: s.Page.Route}}}
		if err := c.RegisterTranslationPackage(d); err != nil {
			t.Fatal(err)
		}
		if err := c.UseTranslationPackage(d.ID); err != nil {
			t.Fatal(err)
		}
		return c
	}
	baseRef := shellRepresentationReceipt(r)
	// Match the real shape: a source-only package successor occurred after
	// the immutable A→B reconciliation, without changing Homepage bytes.
	priorPackage := r.Basis.Package
	priorPackage.SourceIdentity = digest([]byte("earlier exact source inventory"))
	priorPackage.Identity = ""
	priorPackage.Identity = identity(priorPackage)
	g.HistoricalPackages = append(g.HistoricalPackages, priorPackage)
	g.Identity = ""
	g.Identity = identity(*g)
	event := makeCatalog(r.Old.Source, priorPackage.Identity)
	current := makeCatalog(r.New.Source, representationPackage(r.Basis.Package, baseRef).Identity)
	check := func(c, e *i18n.Catalog) ([]i18n.GlossaryArchiveReference, error) {
		var refs []i18n.GlossaryArchiveReference
		err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
			var err error
			refs, err = shellReplacementSuccessorWorldAt(root, c, e, g, v)
			return err
		})
		return refs, err
	}
	first, err := check(current, event)
	if err != nil || len(first) < 3 {
		t.Fatal("exact B to C bridge", first, err)
	}
	first[0].Path = "caller mutation"
	second, err := check(current, event)
	if err != nil || second[0].Path == "caller mutation" {
		t.Fatal("invocation not isolated", err)
	}
	for _, kind := range []string{"missing successor", "tampered receipt", "discontinuous lineage", "cycle", "source drift", "wrong intermediate", "arbitrary current", "wrong package", "wrong route", "ambiguous terminal"} {
		t.Run(kind, func(t *testing.T) {
			c := cloneReplacementValue(reflect.ValueOf(current)).Interface().(*i18n.Catalog)
			e := cloneReplacementValue(reflect.ValueOf(event)).Interface().(*i18n.Catalog)
			path := ""
			var before []byte
			write := func(p string, b []byte) {
				path = p
				var err error
				before, err = readRegular(root, p)
				if err != nil {
					t.Fatal(err)
				}
				writeFixture(t, root, p, b)
			}
			defer func() {
				if path != "" {
					writeFixture(t, root, path, before)
				}
			}()
			switch kind {
			case "missing successor":
				write(ShellRepresentationCurrent, []byte("null\n"))
			case "tampered receipt":
				b, _ := readRegular(root, baseRef.Path)
				write(baseRef.Path, append(bytes.Clone(b), ' '))
			case "discontinuous lineage":
				bad := *r
				bad.PredecessorIdentity = digest([]byte("wrong predecessor"))
				bad.Identity = ""
				bad.Identity = identity(bad)
				if err := saveImmutable(root, shellRepresentationReceipt(&bad).Path, bad); err != nil {
					t.Fatal(err)
				}
				b, _ := Encode(shellRepresentationReceipt(&bad))
				write(ShellRepresentationCurrent, b)
			case "cycle":
				v := successorValidation(root, nil)
				if _, _, err := reconstructShellRepresentationBase(root, g, baseRef, v, map[Reference]bool{baseRef: true}, 0); err == nil {
					t.Fatal("cycle accepted")
				}
				return
			case "source drift":
				write(r.Basis.Source.Path, []byte("different source"))
			case "wrong intermediate":
				e.TranslationPackages[0].Units[0].Unit.ID = digest([]byte("impostor B"))
			case "arbitrary current":
				c.TranslationPackages[0].Units[0].Unit.ID = digest([]byte("impostor C"))
			case "wrong package":
				e.TranslationPackages[0].AuthoritySHA256 = digest([]byte("wrong authority"))
			case "wrong route":
				e.TranslationPackages[0].Units[0].Route = "/elsewhere"
			case "ambiguous terminal":
				c.TranslationPackages = append(c.TranslationPackages, c.TranslationPackages[0])
			}
			if _, err := check(c, e); err == nil {
				t.Fatal("accepted", kind)
			}
		})
	}
	// Additive dependency currentness is consumed through the existing verifier,
	// not by declaring the immutable stale base receipt current.
	driftShellContract(t, root)
	if _, err := check(current, event); err == nil {
		t.Fatal("unattested drift accepted")
	}
	p, input := reattestationFixturePlan(t, root, g)
	if _, err := applyShellReattestation(root, input, p.PriorPointerSHA, func(*structuredSuccessorValidation) (*Global, error) { return g, nil }, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := check(current, event); err != nil {
		t.Fatal("valid additive currentness rejected", err)
	}
	// The bridge's outer guard must detect changes after it was prepared.
	err = withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		if _, err := shellReplacementSuccessorWorldAt(root, current, event, g, v); err != nil {
			return err
		}
		b, err := readRegular(root, baseRef.Path)
		if err != nil {
			return err
		}
		writeFixture(t, root, baseRef.Path, append(b, ' '))
		return nil
	})
	if err == nil {
		t.Fatal(fmt.Errorf("mid-invocation dependency mutation accepted"))
	}
}
