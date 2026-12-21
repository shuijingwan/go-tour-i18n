package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"github.com/shuijingwan/go-tour-i18n/internal/sitecontent"
	"github.com/shuijingwan/go-tour-i18n/internal/sourcestorage"
)

// Exercise dispatch, flags, stdout and publication against an independent
// synthetic adopted source epoch. All writes are confined to this TempDir.
func TestAdoptedCorpusCLIConsumedReplacement(t *testing.T) {
	root := t.TempDir()
	sha := contentidentity.SHA256Hex
	identity := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return sha(b)
	}
	write := func(name string, b []byte) sitecontent.Reference {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0644); err != nil {
			t.Fatal(err)
		}
		return sitecontent.Reference{Path: name, SHA256: sha(b)}
	}
	save := func(name string, v any) sitecontent.Reference {
		t.Helper()
		b, err := sitecontent.Encode(v)
		if err != nil {
			t.Fatal(err)
		}
		return write(name, b)
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := sitecontent.ReadArtifact(root, name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	history := func(b []byte) sitecontent.Reference {
		ref := sourcestorage.HistoryReference(b)
		return write(ref.Path, b)
	}
	encode := func(v any) []byte {
		t.Helper()
		b, err := sitecontent.Encode(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	const corpusPath = i18n.GlossaryCorpusPath
	frozen := write("_content/fixture.md", []byte("Fixture source.\n"))
	var snapshot bytes.Buffer
	z := zip.NewWriter(&snapshot)
	h := &zip.FileHeader{Name: frozen.Path, Method: zip.Deflate}
	h.SetMode(0644)
	entry, err := z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(read(frozen.Path)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	history(snapshot.Bytes())
	g := sitecontent.Global{
		Schema: sitecontent.GlobalSchema, PublicName: sitecontent.PublicName,
		UpstreamRepository: "https://github.com/golang/website.git", UpstreamCommit: sitecontent.UpstreamCommit,
		SnapshotSHA256: sha(snapshot.Bytes()),
		Versions:       []sitecontent.Version{{ID: "site-v1", Packages: []string{"tour-v1"}}, {ID: "site-v2", Packages: []string{"tour-v1", "site-v2-shell", "learn-docs-v1"}}},
	}
	pkg := sitecontent.Package{ID: "site-v2-shell", ParserContract: sitecontent.UnitContract, Routes: []string{"/", "/translation/"}, Surfaces: []string{"homepage", "translation"}, Dependencies: []sitecontent.Dependency{}}
	corpus := i18n.GlossarySourceCorpus{Schema: i18n.GlossaryCorpusSchemaV2}
	for i, name := range []string{"data/site-shell/home.html", "data/site-shell/translation.html"} {
		text := []string{"Home fixture.", "Translation fixture."}[i]
		ref := write(name, []byte("<main><p>"+text+"</p></main>\n"))
		g.Sources = append(g.Sources, sitecontent.Source{Path: name, Kind: "page", Origin: "repository", Package: pkg.ID, Surface: pkg.Surfaces[i], Route: pkg.Routes[i], SHA256: ref.SHA256, Dependencies: []sitecontent.Dependency{}})
		g.Surfaces = append(g.Surfaces, sitecontent.Surface{ID: pkg.Surfaces[i], Package: pkg.ID, Parser: sitecontent.UnitContract})
		c := i18n.LanguageContributor{ID: "source:" + name, Parser: sitecontent.UnitContract, Package: pkg.ID, Path: name, Route: pkg.Routes[i], Structured: true, Purpose: i18n.ContributorPurposeActiveContent, Contexts: []i18n.LanguageContext{{ID: "fixture", Text: text, Protected: []string{}}}}
		c.SourceSHA = i18n.ContributorIdentity(c)
		corpus.Contributors = append(corpus.Contributors, c)
		corpus.Sources = append(corpus.Sources, i18n.GlossaryArchiveReference(ref))
	}
	pkg.SourceIdentity = identity(struct {
		Sources   []sitecontent.Source
		Contracts []sitecontent.Dependency
	}{g.Sources, pkg.Dependencies})
	pkg.Identity = identity(pkg)
	for _, p := range []sitecontent.Package{{ID: "tour-v1"}, pkg, {ID: "learn-docs-v1", ParserContract: sitecontent.UnitContract}} {
		p.Identity = ""
		p.Identity = identity(p)
		g.Packages = append(g.Packages, p)
	}
	g.Identity = identity(g)
	legacyScope := save(sitecontent.GlobalPath, g)
	manifest := sourcestorage.FrozenSourceManifest{
		Schema: sourcestorage.ManifestSchema, Repository: g.UpstreamRepository, Commit: g.UpstreamCommit,
		Legacy: sourcestorage.LegacySourceSubset{Path: sitecontent.SnapshotPath, SHA256: g.SnapshotSHA256, Encoding: "go-zip-deflate-0644-v1", Paths: []string{frozen.Path}},
		Files:  []sourcestorage.FrozenSourceFile{{Path: frozen.Path, UpstreamPath: frozen.Path, GitMode: "100644", LocalMode: 0644, Classification: "upstream-exact", Role: "website-source", Size: int64(len(read(frozen.Path))), SHA256: frozen.SHA256, UpstreamSHA256: frozen.SHA256, UpstreamBlob: strings.Repeat("1", 40), Provenance: "synthetic fixture"}},
	}
	sourcestorage.SealManifest(&manifest)
	legacyManifest := history(encode(manifest))
	registry := write(sitecontent.PageRegistryPath, []byte("[]\n"))
	g.UpstreamCommit = strings.Repeat("2", 40)
	g.Identity = ""
	g.Identity = identity(g)
	scope := history(encode(g))
	manifest.Commit = g.UpstreamCommit
	manifest.Adoption = &sourcestorage.AdoptedProjection{LegacyManifest: legacyManifest, LegacyScope: legacyScope, PredecessorManifest: legacyManifest, Scope: scope, PageRegistry: registry}
	sourcestorage.SealManifest(&manifest)
	save(sitecontent.SourceManifestPath, manifest)
	corpus.Sources = append(corpus.Sources, i18n.GlossaryArchiveReference(scope), i18n.GlossaryArchiveReference(frozen))
	sort.Slice(corpus.Sources, func(i, j int) bool { return corpus.Sources[i].Path < corpus.Sources[j].Path })
	corpus.Identity = i18n.CorpusIdentity(corpus)
	save(corpusPath, corpus)
	if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
		t.Fatal("independent adopted baseline", err)
	}

	// Direct CLI stdout is captured in a file since a complete plan may
	// exceed the operating system's pipe buffer.
	run := func(prior string, apply bool) *sitecontent.CorpusSuccessor {
		t.Helper()
		f, err := os.CreateTemp(t.TempDir(), "stdout-*")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		original := os.Stdout
		defer func() { os.Stdout = original }()
		os.Stdout = f
		args := []string{"adopted-corpus", "--prior-sha256", prior}
		if apply {
			args = append(args, "--apply")
		}
		if err := siteContentCommand(root, args); err != nil {
			t.Fatal(err)
		}
		os.Stdout = original
		b, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		var plan sitecontent.CorpusSuccessor
		if err := contentidentity.StrictJSON(b, &plan); err != nil {
			t.Fatal(err)
		}
		if !plan.Changed || plan.Schema != sitecontent.CorpusSuccessorSchema || plan.State != "pending" || plan.Predecessor != (sitecontent.Reference{Path: corpusPath, SHA256: prior}) || plan.ResultSHA != sha(encode(plan.Result)) {
			t.Fatal("unexpected corpus CLI plan")
		}
		return &plan
	}
	publish := func() sitecontent.Reference {
		t.Helper()
		prior := sha(read(corpusPath))
		plan := run(prior, false)
		if sha(read(corpusPath)) != prior {
			t.Fatal("readonly changed corpus")
		}
		if _, err := os.Stat(filepath.Join(root, sitecontent.CorpusSuccessorPath(plan))); !os.IsNotExist(err) {
			t.Fatal("readonly published receipt", err)
		}
		got := run(prior, true)
		if !reflect.DeepEqual(plan, got) || sha(read(corpusPath)) != plan.ResultSHA || sha(read("data/glossary-corpus-history/"+prior+".json")) != prior {
			t.Fatal("apply differed from preflight")
		}
		if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
			t.Fatal("installed corpus", err)
		}
		ref, err := sitecontent.ReferenceFile(root, sitecontent.CorpusSuccessorPath(plan))
		if err != nil {
			t.Fatal(err)
		}
		return ref
	}

	appendSource := func(s sitecontent.Source, marker string) sitecontent.Reference {
		t.Helper()
		b := read(s.Path)
		at := bytes.Index(b, []byte("</main>"))
		next := append(append(bytes.Clone(b[:at]), []byte("<p>"+marker+"</p>")...), b[at:]...)
		body := write("data/body-"+sha(next)+".html", next)
		proposal := sitecontent.StructuredSourceProposal{Schema: sitecontent.StructuredSourceSuccessorSchema, Package: pkg.ID, Previous: sitecontent.Reference{Path: s.Path, SHA256: s.SHA256}, Body: body, InsertAt: at}
		ref := save("data/proposal-"+body.SHA256+".json", proposal)
		a, err := sitecontent.BuildStructuredSourceSuccessor(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sitecontent.AdoptStructuredSourceSuccessor(root, ref, a.BaseIdentity); err != nil {
			t.Fatal(err)
		}
		receipt, err := sitecontent.ReferenceFile(root, sitecontent.StructuredSourceSuccessorPath(a))
		if err != nil {
			t.Fatal(err)
		}
		return receipt
	}
	parent := appendSource(g.Sources[0], "First consumed source.")
	consumption := publish()
	peer := appendSource(g.Sources[1], "Independent consumed source.")
	peerConsumption := publish()

	// Freeze the already enrolled structured heads in the adopted upstream
	// scope, like the merged source epoch. Later repository replacements only
	// update their current pointers and the downstream corpus.
	for i, ref := range []sitecontent.Reference{parent, peer} {
		a, err := sitecontent.CheckStructuredSourceSuccessor(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		g.Sources[i].Body = &a.Body
		g.Sources[i].SHA256 = a.Body.SHA256
		g.StructuredSuccessors = append(g.StructuredSuccessors, ref)
	}
	g.Packages[1].SourceIdentity = identity(struct {
		Sources   []sitecontent.Source
		Contracts []sitecontent.Dependency
	}{g.Sources, pkg.Dependencies})
	g.Packages[1].Identity = ""
	g.Packages[1].Identity = identity(g.Packages[1])
	g.Identity = ""
	g.Identity = identity(g)
	frozenScope := history(encode(g))
	basisBytes := read(corpusPath)
	write("data/glossary-corpus-history/"+sha(basisBytes)+".json", basisBytes)
	var basis i18n.GlossarySourceCorpus
	if err := contentidentity.StrictJSON(basisBytes, &basis); err != nil {
		t.Fatal(err)
	}
	for i, r := range basis.Sources {
		if r.Path == scope.Path {
			basis.Sources[i] = i18n.GlossaryArchiveReference(frozenScope)
		}
	}
	sort.Slice(basis.Sources, func(i, j int) bool { return basis.Sources[i].Path < basis.Sources[j].Path })
	save(corpusPath, basis)
	manifest.Adoption.PredecessorManifest = history(read(sitecontent.SourceManifestPath))
	manifest.Adoption.Scope = frozenScope
	sourcestorage.SealManifest(&manifest)
	save(sitecontent.SourceManifestPath, manifest)
	if err := sitecontent.CheckUnifiedCorpus(root); err != nil {
		t.Fatal("frozen adopted basis", err)
	}

	replace := func(parent, consumed sitecontent.Reference, heads []sitecontent.Reference, marker string) *sitecontent.StructuredReplacementPlan {
		t.Helper()
		old, err := sitecontent.CheckStructuredSourceSuccessor(root, parent)
		if err != nil {
			t.Fatal(err)
		}
		b := read(old.Body.Path)
		at := bytes.Index(b, []byte("</main>"))
		next := append(append(bytes.Clone(b[:at]), []byte("<p>"+marker+"</p>")...), b[at:]...)
		body := write("data/body-"+sha(next)+".html", next)
		pointer, err := sitecontent.ReferenceFile(root, sitecontent.StructuredSourceSuccessorRoot+"current/"+sha([]byte(old.Previous.Path))+".json")
		if err != nil {
			t.Fatal(err)
		}
		sort.Slice(heads, func(i, j int) bool { return heads[i].Path < heads[j].Path })
		proposal := sitecontent.StructuredSourceReplacementProposal{Schema: sitecontent.StructuredSourceReplacementSchema, Package: pkg.ID, Predecessor: parent, PredecessorIdentity: old.Identity, PriorPointer: pointer, Consumption: consumed, PredecessorHeads: heads, Body: body, Replaced: []sitecontent.SourceSlotReplacement{}}
		ref := save("data/replacement-"+body.SHA256+".json", proposal)
		plan, err := sitecontent.InspectConsumedStructuredSourceReplacement(root, ref)
		if err != nil {
			t.Fatal(err)
		}
		basisSHA := sha(read(corpusPath))
		if plan.Authority.Replacement.CorpusSHA != basisSHA {
			t.Fatal("wrong replacement basis")
		}
		applied, err := sitecontent.ApplyConsumedStructuredSourceReplacement(root, ref, old.Identity, pointer.SHA256, basisSHA)
		if err != nil || applied.Receipt != plan.Receipt || applied.Mutation != "known" {
			t.Fatal("replacement apply", err)
		}
		g, err := sitecontent.LoadCurrent(root)
		if err != nil {
			t.Fatal("current source graph", err)
		}
		found := false
		for _, r := range g.StructuredSuccessors {
			found = found || r == applied.Receipt
		}
		if !found {
			t.Fatal("current source graph still uses frozen head")
		}
		docs, raw, err := sitecontent.CurrentPackageDocuments(root, g, pkg.ID)
		if err != nil {
			t.Fatal("current structured Document", err)
		}
		found = false
		for _, d := range docs {
			if d.Path == applied.Authority.Current.Path {
				found = reflect.DeepEqual(d, applied.Authority.Current) && sha(raw[d.Path]) == applied.Authority.Body.SHA256
			}
		}
		if !found {
			t.Fatal("current structured Document still uses frozen source")
		}
		return applied
	}

	first := replace(parent, consumption, []sitecontent.Reference{parent, peer}, "First replacement.")
	prior := sha(read(corpusPath))
	plan := run(prior, false)
	if len(plan.Additions) != 1 || len(plan.Retirements) != 1 || plan.Additions[0].Path != g.Sources[0].Path || plan.UnchangedCount != 1 {
		t.Fatal("affected contributor exact set")
	}
	if plan.PredecessorIdentity != first.Authority.Replacement.CorpusIdentity {
		t.Fatal("basis identity")
	}
	foundReceipt, foundPointer := false, false
	for _, ref := range plan.Result.Sources {
		foundReceipt = foundReceipt || sitecontent.Reference(ref) == first.Receipt
		foundPointer = foundPointer || (ref.Path == first.Authority.Replacement.PriorPointer.Path && ref.SHA256 == first.ResultPointerSHA)
	}
	if !foundReceipt || !foundPointer {
		t.Fatal("replacement result reference binding")
	}
	if err := sitecontent.CheckUnifiedCorpus(root); err == nil {
		t.Fatal("transitional corpus passed current check")
	}
	if repeated := run(prior, false); !reflect.DeepEqual(plan, repeated) {
		t.Fatal("readonly plan differed")
	}

	// Fail closed on stale CAS, unauthorized pointers and all unrelated
	// dependencies, including a changed independent contributor source.
	for _, args := range [][]string{{"adopted-corpus"}, {"adopted-corpus", "--apply"}, {"adopted-corpus", "--prior-sha256", "invalid"}, {"adopted-corpus", "--prior-sha256", strings.Repeat("0", 64), "--apply"}, {"adopted-corpus", "--prior-sha256", prior, "--locale", "zh-CN"}, {"adopted-corpus", "--prior-sha256", prior, "extra"}} {
		if err := siteContentCommand(root, args); err == nil {
			t.Fatal("accepted invalid CLI", args)
		}
	}
	for label, name := range map[string]string{"pointer": first.Authority.Replacement.PriorPointer.Path, "receipt": first.Receipt.Path, "unrelated-contributor": g.Sources[1].Body.Path, "basis": corpusPath, "frozen-scope": frozenScope.Path} {
		t.Run(label, func(t *testing.T) {
			before := read(name)
			defer write(name, before)
			write(name, append(bytes.Clone(before), ' '))
			if err := siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", prior}); err == nil {
				t.Fatal("accepted drift")
			}
		})
	}
	t.Run("valid foreign pointer", func(t *testing.T) {
		name := first.Authority.Replacement.PriorPointer.Path
		before := read(name)
		defer write(name, before)
		save(name, peer)
		if err := siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", prior}); err == nil {
			t.Fatal("accepted valid receipt at another source pointer")
		}
	})
	t.Run("self-identified wrong basis", func(t *testing.T) {
		before := read(corpusPath)
		defer write(corpusPath, before)
		var wrong i18n.GlossarySourceCorpus
		if err := contentidentity.StrictJSON(before, &wrong); err != nil {
			t.Fatal(err)
		}
		wrong.Contributors[1].Contexts[0].Text += " Forged unrelated text."
		wrong.Contributors[1].SourceSHA = i18n.ContributorIdentity(wrong.Contributors[1])
		wrong.Identity = i18n.CorpusIdentity(wrong)
		forged := save(corpusPath, wrong)
		if err := siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", forged.SHA256}); err == nil {
			t.Fatal("accepted wrong self-identified basis")
		}
	})
	for _, name := range []string{"data/.glossary-corpus.lock", "data/.corpus-successor-pending", sitecontent.StructuredSourceReplacementPending} {
		write(name, []byte("interrupted"))
		err := siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", prior})
		if err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
			t.Fatal("pending publication accepted", name, err)
		}
		err = siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", prior, "--apply"})
		if err == nil || !strings.Contains(err.Error(), "mutation=unknown") {
			t.Fatal("pending apply accepted", name, err)
		}
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	if sha(read(corpusPath)) != prior {
		t.Fatal("rejected command changed corpus")
	}
	firstConsumption := publish()
	for _, name := range []string{firstConsumption.Path, "data/glossary-corpus-history/" + prior + ".json"} {
		before := read(name)
		write(name, append(bytes.Clone(before), ' '))
		err := sitecontent.CheckUnifiedCorpus(root)
		write(name, before)
		if err == nil {
			t.Fatal("installed adopted corpus accepted immutable evidence drift", name)
		}
	}
	if err := siteContentCommand(root, []string{"adopted-corpus", "--prior-sha256", prior, "--apply"}); err == nil {
		t.Fatal("old CAS replay accepted")
	}
	nextPeer := replace(peer, peerConsumption, []sitecontent.Reference{first.Receipt, peer}, "Independent replacement.")
	publish()
	replace(first.Receipt, firstConsumption, []sitecontent.Reference{first.Receipt, nextPeer.Receipt}, "Consecutive replacement.")
	publish()
	if !bytes.Equal(read(frozenScope.Path), encode(g)) {
		t.Fatal("frozen adopted scope was rewritten")
	}
}
