package sitecontent

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

func surfaceLexicalFixture(t *testing.T, path string, source []byte) (PageAdapter, string, i18n.SurfaceTransportProjection) {
	t.Helper()
	doc, err := ParseWorkflowDocument(Source{Path: path, Kind: "page", Route: "/doc/fixture", SHA256: digest(source)}, source, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := PageAdapter{*doc, source}
	raw, _, err := a.ProtectedInput(nil)
	if err != nil {
		t.Fatal(err)
	}
	discovery, _, err := a.SurfaceTransportProjection(a, []byte(raw), nil)
	if err != nil {
		t.Fatal(err)
	}
	return a, raw, discovery
}

func TestSurfaceTeachingOccurrenceTransport(t *testing.T) {
	const path = "_content/doc/tutorial/database-access.md"
	source, err := readRegular(repositoryRoot(t), path)
	if err != nil {
		t.Fatal(err)
	}
	a, raw, discovery := surfaceLexicalFixture(t, path, source)
	var bodies, nouns []string
	for _, r := range discovery.Available {
		switch {
		case r.Kind == "teaching-comment" && strings.HasPrefix(r.Preview, "albumsByArtist queries for albums"):
			bodies = append(bodies, r.ID)
		case r.Kind == "natural-language-atom" && r.Preview == "albums":
			nouns = append(nouns, r.ID)
		case r.Kind == "natural-language-atom" && r.Preview == "name":
			t.Fatal("true parameter reference was offered as ordinary prose")
		}
	}
	if len(bodies) != 2 || len(nouns) != 2 || nouns[0] == nouns[1] {
		t.Fatal("expected two distinct repeated source-owned occurrences", bodies, nouns)
	}
	projection, _, err := a.SurfaceTransportProjection(a, []byte(raw), []string{bodies[0], nouns[0]})
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := a.ReadSurfaceTransportProjection(projection.Codec)
	if err != nil {
		t.Fatal(err)
	}
	codec := decoder.(*surfacePageTransport)
	if got, err := codec.Restore(projection.Template); err != nil || !bytes.Equal(got, source) {
		t.Fatal("teaching baseline changed", err)
	}
	var name, noun, prose surfaceTransportPart
	for _, atom := range codec.Comments[0].Body.Protected {
		if atom.Raw != "name" {
			continue
		}
		for _, p := range codec.Parts {
			if p.Comment == 1 && p.Value == atom.Token && p.End == "" {
				name = p
			}
		}
	}
	for _, p := range codec.Parts {
		if p.Region == nouns[0] {
			noun = p
		}
		if p.Region == bodies[0] {
			prose = p
		}
	}
	if name.Token == "" || noun.Token == "" || prose.Token == "" {
		t.Fatal("protected parameter or editable occurrence missing")
	}
	edit := strings.Replace(projection.Template, noun.Token+noun.Value+noun.End, noun.Token+"唱片"+noun.End, 1)
	got, err := codec.Restore(edit)
	want := bytes.Replace(source, []byte("queries for albums that have"), []byte("queries for 唱片 that have"), 1)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("other occurrence, code or prose changed", err)
	}
	for _, bad := range []string{
		strings.Replace(edit, name.Token, "", 1),
		strings.Replace(edit, name.Token, "另一个变量", 1),
		strings.Replace(edit, prose.Token, prose.Token+"name ", 1),
		strings.Replace(edit, noun.Token, noun.Token+"/*注入*/", 1),
		edit + "outside",
	} {
		if _, err := codec.Restore(bad); err == nil {
			t.Fatal("identifier/site boundary escape accepted")
		}
	}
	if _, _, err := a.SurfaceTransportProjection(a, []byte(raw), []string{"forged-region"}); err == nil {
		t.Fatal("forged region accepted")
	}
	if current, _, _ := a.ProtectedInput(nil); current != raw || a.Document.Units[0].ID != codec.UnitID {
		t.Fatal("formal representation changed")
	}
}

func TestSurfaceTransactionAndWindowOccurrences(t *testing.T) {
	for _, test := range []struct{ path, needle, whole, replacement, result string }{
		{"_content/doc/database/execute-transactions.md", "enough", "inventory is enough for the order.", "充足", "inventory is 充足 for the order."},
		{"_content/doc/install.html", "Command Prompt", "In the Command Prompt window that appears", "命令提示符", "In the 命令提示符 window that appears"},
	} {
		t.Run(test.path, func(t *testing.T) {
			source, err := readRegular(repositoryRoot(t), test.path)
			if err != nil {
				t.Fatal(err)
			}
			a, raw, d := surfaceLexicalFixture(t, test.path, source)
			id := ""
			for _, r := range d.Available {
				if r.Kind == "natural-language-atom" && r.Preview == test.needle {
					if id != "" {
						t.Fatal("unrelated occurrence exposed")
					}
					id = r.ID
				}
			}
			if id == "" {
				t.Fatal("proved source occurrence missing")
			}
			projected, decoder, err := a.SurfaceTransportProjection(a, []byte(raw), []string{id})
			if err != nil {
				t.Fatal(err)
			}
			codec := decoder.(*surfacePageTransport)
			if got, err := codec.Restore(projected.Template); err != nil || !bytes.Equal(got, source) {
				t.Fatal("baseline is not byte-exact", err)
			}
			for _, part := range codec.Parts {
				if part.Region != id {
					continue
				}
				edit := strings.Replace(projected.Template, part.Token+part.Value+part.End, part.Token+test.replacement+part.End, 1)
				got, err := codec.Restore(edit)
				want := bytes.Replace(source, []byte(test.whole), []byte(test.result), 1)
				if err != nil || !bytes.Equal(got, want) {
					t.Fatal("coordinate edit changed sibling content, code or links", err)
				}
				return
			}
			t.Fatal("region is missing from executable template")
		})
	}
}

func TestSurfaceSameSpellingWithinOneTeachingComment(t *testing.T) {
	const path = "_content/doc/tutorial/web-service-gin.md"
	source, err := readRegular(repositoryRoot(t), path)
	if err != nil {
		t.Fatal(err)
	}
	a, raw, d := surfaceLexicalFixture(t, path, source)
	for _, r := range d.Available {
		if r.Kind != "natural-language-atom" || r.Preview != "album" {
			continue
		}
		p, adapter, err := a.SurfaceTransportProjection(a, []byte(raw), []string{r.ID})
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range adapter.(*surfacePageTransport).Parts {
			if part.Region != r.ID {
				continue
			}
			got, err := adapter.Restore(strings.Replace(p.Template, part.Token+"album"+part.End, part.Token+"唱片"+part.End, 1))
			want := bytes.Replace(source, []byte("album represents data about a record album."), []byte("album represents data about a record 唱片."), 1)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("same-spelling type occurrence or another comment changed", err)
			}
			return
		}
		t.Fatal("proved occurrence absent from template")
	}
	t.Fatal("ordinary album occurrence absent from discovery")
}

func TestSurfaceMarkupEnclosedTeachingComment(t *testing.T) {
	for _, path := range []string{"_content/doc/tutorial/add-a-test.html", "_content/doc/tutorial/random-greeting.html"} {
		t.Run(path, func(t *testing.T) {
			source, err := readRegular(repositoryRoot(t), path)
			if err != nil {
				t.Fatal(err)
			}
			a, raw, d := surfaceLexicalFixture(t, path, source)
			id := ""
			for _, r := range d.Available {
				if r.Kind == "natural-language-atom" && r.Preview == "message" {
					if id != "" {
						t.Fatal("other message occurrence released")
					}
					id = r.ID
				}
			}
			if id == "" {
				t.Fatal("opaque Page block did not expose its source-proved lexical occurrence")
			}
			p, decoder, err := a.SurfaceTransportProjection(a, []byte(raw), []string{id})
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range decoder.(*surfacePageTransport).Parts {
				if part.Region != id {
					continue
				}
				seen, err := decoder.Restore(strings.Replace(p.Template, part.Token+"message"+part.End, part.Token+"消息"+part.End, 1))
				want := bytes.Replace(source, []byte("error with a message."), []byte("error with a 消息."), 1)
				if err != nil || !bytes.Equal(seen, want) {
					t.Fatal("code or other occurrence changed", err)
				}
				return
			}
			t.Fatal("lexical occurrence absent from template")
		})
	}
}

func TestSurfaceExactProseLeavesSiblingOpaque(t *testing.T) {
	source := []byte("# Example\n\nChange this [label](/keep).\n\nKeep this sentence.\n")
	a, raw, d := surfaceLexicalFixture(t, "_content/doc/exact.md", source)
	for _, r := range d.Available {
		if r.Kind != "exact-prose" || !strings.HasPrefix(r.Preview, "Change this") {
			continue
		}
		p, decoder, err := a.SurfaceTransportProjection(a, []byte(raw), []string{r.ID})
		if err != nil || p.Kind == "ordinary" || strings.Contains(p.Template, "Keep this sentence") || strings.Contains(p.Template, "/keep") {
			t.Fatal("exact prose leaked sibling prose or link destination", err)
		}
		got, err := decoder.Restore(strings.Replace(p.Template, "label", "标签", 1))
		if err != nil || !bytes.Equal(got, bytes.Replace(source, []byte("[label]"), []byte("[标签]"), 1)) {
			t.Fatal("prose edit changed another binding", err)
		}
		return
	}
	t.Fatal("exact source prose coordinate missing")
}

func TestSurfaceCommentPayloadEdgeMapping(t *testing.T) {
	u := Unit{Source: "  Keep ⟦P0⟧. \t", Protected: []ProtectedToken{{Token: "⟦P0⟧", Raw: "name", Role: "atom"}}}
	got, err := surfaceCommentPayloadMapping(u, "Keep name.", true)
	if err != nil || got.Source != "Keep ⟦P0⟧." || len(got.Protected) != 1 || got.Protected[0].Raw != "name" {
		t.Fatal("exact literal edge mapping", got, err)
	}
	for _, x := range []struct {
		unit   Unit
		want   string
		native bool
	}{
		{u, "Keep name.", false},
		{u, "Change name.", true},
		{Unit{Source: "⟦P0⟧Keep name.", Protected: []ProtectedToken{{Token: "⟦P0⟧", Raw: " ", Role: "atom"}}}, "Keep name.", true},
	} {
		if _, err := surfaceCommentPayloadMapping(x.unit, x.want, x.native); err == nil {
			t.Fatal("unproved payload mapping accepted", x)
		}
	}
}

func TestSurfaceCommentSuccessorPreservesNativeEdges(t *testing.T) {
	source := []byte("# Test\n\n```go\npackage p\n// album represents data about a record album.\ntype album struct{}\n```\n")
	a, raw, d := surfaceLexicalFixture(t, "_content/doc/comment-edges.md", source)
	for i, token := range a.Document.Units[0].Protected {
		if token.Raw == "album" {
			left := a.Document.Units[0].Protected[i-1].Token
			raw = strings.Replace(raw, left, left+" \t", 1)
			break
		}
	}
	var region string
	for _, r := range d.Available {
		if r.Kind == "natural-language-atom" && r.Preview == "album" {
			region = r.ID
		}
	}
	p, adapter, err := a.SurfaceTransportProjection(a, []byte(raw), []string{region})
	if err != nil {
		t.Fatal(err)
	}
	revised := p.Template
	for _, part := range adapter.(*surfacePageTransport).Parts {
		if part.Region == region {
			revised = strings.Replace(revised, part.Token+part.Value+part.End, part.Token+"disque"+part.End, 1)
		}
	}
	want := bytes.Replace(source, []byte("// album represents data about a record album."), []byte("//  \talbum represents data about a record disque."), 1)
	candidate, err := adapter.Restore(revised)
	if err != nil || !bytes.Equal(candidate, want) {
		t.Fatal("native comment edge bytes changed", err)
	}
	decoder, template, _, err := a.BridgeSurfaceRevision(adapter, []byte(revised), candidate)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decoder.Restore(string(template)); err != nil || !bytes.Equal(got, want) {
		t.Fatal("successor lost the native comment edge bytes", err)
	}
}

// Synthetic responses exercise the same source-owned decoder with distinct
// target scripts. These are engineering fixtures, not formal translations.
func TestSurfaceCommentSuccessorScripts(t *testing.T) {
	for _, tc := range []struct{ locale, word string }{{"fr-FR", "information"}, {"ja-JP", "メッセージ"}} {
		for _, fixture := range []struct{ path, old, before, after string }{
			{"_content/doc/tutorial/add-a-test.html", "message", "error with a message.", "error with a " + tc.word + "."},
			{"_content/doc/tutorial/web-service-gin.md", "album", "album represents data about a record album.", "album represents data about a record " + tc.word + "."},
		} {
			path := fixture.path
			t.Run(tc.locale+"/"+path, func(t *testing.T) {
				source := mustReadFixture(t, repositoryRoot(t), path)
				a, raw, d := surfaceLexicalFixture(t, path, source)
				var id string
				for _, r := range d.Available {
					if r.Kind == "natural-language-atom" && r.Preview == fixture.old && strings.HasPrefix(r.SourceCoordinate, path+"#teaching-body/") {
						id = r.ID
						break
					}
				}
				if id == "" {
					t.Fatal("missing source region")
				}
				p, _, err := a.SurfaceTransportProjection(a, []byte(raw), []string{id})
				if err != nil {
					t.Fatal(err)
				}
				adapter, err := a.ReadSurfaceTransportProjection(p.Codec)
				if err != nil {
					t.Fatal(err)
				}
				revised := p.Template
				for _, part := range adapter.(*surfacePageTransport).Parts {
					if part.Region == id {
						revised = strings.Replace(revised, part.Token+part.Value+part.End, part.Token+tc.word+part.End, 1)
					}
				}
				candidate, err := adapter.Restore(revised)
				want := bytes.Replace(source, []byte(fixture.before), []byte(fixture.after), 1)
				if err != nil || !bytes.Equal(candidate, want) {
					t.Fatal("edit", err)
				}
				t.Log("EDIT=PASS")
				t.Run("ordinary-successor", func(t *testing.T) {
					dec, template, _, err := a.BridgeSurfaceRevision(adapter, []byte(revised), candidate)
					if err != nil {
						t.Fatal(err)
					}
					got, err := dec.Restore(string(template))
					if err != nil || !bytes.Equal(got, candidate) || bytes.Contains(template, []byte(tc.word)) {
						t.Fatal("successor inverse", err)
					}
					edited := bytes.Replace(template, []byte("⟦P0⟧"), []byte("⟦changed⟧"), 1)
					if _, err := dec.Restore(string(edited)); err == nil {
						t.Fatal("ordinary successor accepted modified protected identity")
					}
				})
				t.Run("surface-successor", func(t *testing.T) {
					q, _, err := a.SurfaceTransportProjection(adapter, []byte(revised), nil)
					if err != nil {
						t.Fatal(err)
					}
					if len(q.Available) == 0 || len(q.Editable) != 0 || q.Template != "" || len(q.Codec) != 0 {
						t.Fatal("new discovery authority")
					}
					var unrelated string
					for _, r := range q.Available {
						if r.Kind == "exact-prose" {
							unrelated = r.ID
							break
						}
					}
					next, _, err := a.SurfaceTransportProjection(adapter, []byte(revised), []string{unrelated})
					if err != nil || !reflect.DeepEqual(next.Editable, []string{unrelated}) || strings.Contains(next.Template, tc.word) {
						t.Fatal("new projection inherited the old scope", err)
					}
					loaded, err := a.ReadSurfaceTransportProjection(next.Codec)
					if err != nil {
						t.Fatal(err)
					}
					got, err := loaded.Restore(next.Template)
					if err != nil || !bytes.Equal(got, candidate) {
						t.Fatal("later Surface baseline changed", err)
					}
				})
			})
		}
	}
}

func TestSurfaceCommentSuccessorFreshLocaleLifecycle(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	done := contentidentity.BeginMemoization()
	defer done()
	const source = "# Sample\n\nRead the details.\n\n```go\npackage p\n// album represents data about a record album.\ntype album struct{}\n```\n"
	for _, tc := range []struct {
		locale, script, title, prose, comment, suffix, word, qc string
	}{
		{"fr-FR", "Latin", "Exemple", "Consultez les détails.", " décrit les données du ", ".", "disque", "Consultez les données détaillées."},
		{"ja-JP", "Han", "実例", "詳細を確認します。", " はレコードの ", " を表します。", "作品", "詳細情報を確認します。"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			root, _, c, _ := replacementPageFixtureSize(t, 1, 1, func(int, []byte) []byte { return []byte(source) })
			metadataPath := "locales/" + tc.locale + "/locale.json"
			writeFixture(t, root, metadataPath, mustReadFixture(t, repositoryRoot(t), metadataPath))
			seedSiteLanguagePolicyFixture(t, root, tc.locale, tc.script)
			writeFixture(t, root, "locales/"+tc.locale+"/glossary.yaml", []byte("locale: "+tc.locale+"\nmandatory:\n  synthetic-test-term: "+tc.word+"\n"))
			glossary, _, err := i18n.ExportUnifiedGlossaryBundle(root, tc.locale, "reviewer")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := i18n.RecordUnifiedGlossaryReview(root, glossary, "synthetic-unified-review", "independent-fixture-reviewer", "synthetic-generation", "passed", nil); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, root, LocalePath(tc.locale), mustEncodeFixture(t, Locale{Schema: LocaleSchema, Locale: tc.locale, Packages: []Completion{}}))
			ids := c.TranslationScope
			unit := c.Adapted[0]
			metadata := mustEncodeFixture(t, c.TranslationPackages[0])
			writeFixture(t, root, "engineering/surface-bridge-package.json", metadata)
			unit.Adapter = surfaceBridgeContextPage{unit.Adapter.(PageAdapter)}
			c.Adapted[0], c.TranslationPackages[0].Units[0] = unit, unit
			export := i18n.RetranslationExportOptions{Locale: tc.locale, Generator: i18n.RetranslationGeneratorChatGPT, UnitIDs: ids, UnitKind: i18n.UnitKindPage}
			e, err := i18n.ExportRetranslationBatch(root, c, export)
			if err != nil {
				t.Fatal(err)
			}
			input, _, err := unit.Adapter.ProtectedInput(nil)
			if err != nil {
				t.Fatal(err)
			}
			initial := strings.NewReplacer("Sample", tc.title, "Read the details.", tc.prose, " represents data about a record ", tc.comment, ".⟦", tc.suffix+"⟦").Replace(input)
			want := []byte("# " + tc.title + "\n\n" + tc.prose + "\n\n```go\npackage p\n// album" + tc.comment + "album" + tc.suffix + "\ntype album struct{}\n```\n")
			process := func(batch string, bundle, raw, expected []byte) {
				t.Helper()
				surfaceImport(t, root, c, bundle, map[string][]byte{unit.Unit.ID: raw})
				r, err := i18n.ProcessRetranslationBatch(root, c, i18n.RetranslationProcessOptions{Locale: tc.locale, BatchID: batch})
				if err != nil || r.ValidationPassed != 1 {
					t.Fatalf("process %s: %+v, %v", batch, r, err)
				}
				got := mustReadFixture(t, root, "data/retranslation-runs/"+tc.locale+"/"+batch+"/"+r.Units[0].CandidatePath)
				if !bytes.Equal(got, expected) {
					t.Fatalf("unexpected candidate for %s\nwant %s\n got %s", batch, expected, got)
				}
			}
			bundle, _, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: tc.locale, BatchID: e.BatchID})
			if err != nil {
				t.Fatal(err)
			}
			process(e.BatchID, bundle, bridgeEOF([]byte(initial)), want)
			f := surfaceFinalize(t, root, c, "surface-initial", "", ids, tc.locale)
			build := surfaceBuilder(t, root, c, &f, tc.locale)
			attachIntegratedSurfaceAuthority(c, build)
			openSurface := func(suffix, finding string, selected *i18n.QualityCheckFinalization) string {
				t.Helper()
				closure := surfaceDescriptorClosure(t, root, c, selected.SnapshotID, tc.locale)
				s := selected.Units[0].Snapshot
				r, _ := surfaceReceipt(t, root, c, build, []Reference{closure}, "surface-failed-"+suffix, "failed", []SurfaceFinding{{ID: s.SourcePath, Finding: finding, Class: i18n.SurfaceTranslationUnitLanguage, Artifacts: []i18n.SurfaceCandidateArtifact{{SnapshotID: selected.SnapshotID, Unit: s}}}}, tc.locale)
				o := i18n.QualityCheckSurfaceReopenOptions{Locale: tc.locale, ReopenID: "surface-reopen-" + suffix, PreviousSnapshotID: selected.SnapshotID, SurfaceReviewID: r.ReviewID, Finding: finding, UnitIDs: ids, IntegratedSurface: true}
				if _, _, err := i18n.RecordQualityCheckSurfaceReopen(root, c, o); err != nil {
					t.Fatal(err)
				}
				opts := export
				opts.PreviousSnapshotID, opts.SurfaceReopenID, opts.AllowReexport = selected.SnapshotID, o.ReopenID, true
				e, err := i18n.ExportRetranslationBatch(root, c, opts)
				if err != nil {
					t.Fatal(err)
				}
				return e.BatchID
			}
			const oldFinding = "Translate the ordinary album occurrence in the teaching comment."
			batch := openSurface("teaching", oldFinding, f)
			d, err := i18n.PrepareSurfaceRevisionTransport(root, c, tc.locale, batch, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			r := d.Authority.Request
			var region string
			for _, a := range d.Authority.Bindings[0].Projection.Available {
				if a.Kind == "natural-language-atom" && a.Preview == "album" {
					region = a.ID
				}
			}
			r.Units = []i18n.SurfaceTransportUnitRequest{{UnitID: unit.Unit.ID, FindingSHA256: digest([]byte(oldFinding)), Regions: []string{region}}}
			p, err := i18n.PrepareSurfaceRevisionTransport(root, c, tc.locale, batch, &r, true)
			if err != nil {
				t.Fatal(err)
			}
			projection := p.Authority.Bindings[0].Projection
			var codec surfacePageTransport
			if err := StrictJSON(projection.Codec, &codec); err != nil {
				t.Fatal(err)
			}
			revised := projection.Template
			for _, part := range codec.Parts {
				if part.Region == region {
					revised = strings.Replace(revised, part.Token+part.Value+part.End, part.Token+tc.word+part.End, 1)
				}
			}
			bundle, _, err = i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: tc.locale, BatchID: batch})
			if err != nil {
				t.Fatal(err)
			}
			want = bytes.Replace(want, []byte(tc.comment+"album"), []byte(tc.comment+tc.word), 1)
			process(batch, bundle, bridgeEOF([]byte(revised)), want)
			const snapshot = "independent-qc"
			const finding = "Clarify the prose outside the teaching comment."
			if _, _, err := i18n.CreateQualityCheckCandidateSnapshot(root, c, i18n.QualityCheckSnapshotOptions{Locale: tc.locale, SnapshotID: snapshot}); err != nil {
				t.Fatal(err)
			}
			if _, err := i18n.RecordQualityCheckResults(root, c, i18n.QualityCheckRecordOptions{Locale: tc.locale, SnapshotID: snapshot, PreviousSnapshotID: f.SnapshotID, ReviewerSession: "independent-later-qc-reviewer", UnitIDs: ids, Rating: "B", Finding: finding}); err != nil {
				t.Fatal(err)
			}
			evidence := []byte("Independent fixture review\n" + unit.Unit.ID + " B: " + finding + "\n")
			writeFixture(t, root, "engineering/review.md", evidence)
			snapshotBytes := mustReadFixture(t, root, "data/quality-check-snapshots/"+tc.locale+"/"+snapshot+"/manifest.json")
			bridge, err := i18n.PrepareSameUnitRepresentationBridge(root, c, i18n.SameUnitBridgeOptions{Locale: tc.locale, ContentPackage: c.TranslationPackages[0].ID, BridgeID: "independent-qc-bridge", PreviousSnapshotID: snapshot, SnapshotSHA256: digest(snapshotBytes), ReviewerEvidence: i18n.GlossaryArchiveReference{Path: "engineering/review.md", SHA256: digest(evidence)}, UnitIDs: ids, Record: true})
			if err != nil || bridge.Receipt.Units[0].Finding != finding {
				t.Fatal("independent QC bridge", err)
			}
			export.PreviousSnapshotID, export.RepresentationBridgeID, export.AllowReexport = snapshot, "independent-qc-bridge", true
			e, err = i18n.ExportRetranslationBatch(root, c, export)
			if err != nil {
				t.Fatal(err)
			}
			bundle, m, err := i18n.ExportTranslationUnitGenerationBundle(root, c, i18n.GenerationBundleOptions{Locale: tc.locale, BatchID: e.BatchID})
			if err != nil {
				t.Fatal(err)
			}
			files, err := i18n.ReadTransportBundle(bundle, 8192, 64<<20)
			if err != nil {
				t.Fatal(err)
			}
			template := files["formal/protected-candidates/"+filepath.Base(m.ExpectedOutputs[0].BundlePath)]
			if bytes.Contains(template, []byte(tc.word)) || !bytes.Contains(template, []byte(tc.prose)) {
				t.Fatal("ordinary QC did not preserve editable prose and opaque comment atom")
			}
			want = bytes.Replace(want, []byte(tc.prose), []byte(tc.qc), 1)
			process(e.BatchID, bundle, bytes.Replace(template, []byte(tc.prose), []byte(tc.qc), 1), want)
			f = surfaceFinalize(t, root, c, "ordinary-successor-a", snapshot, ids, tc.locale)
			export.RepresentationBridgeID = ""
			const laterFinding = "Refine the separate prose paragraph."
			batch = openSurface("prose", laterFinding, f)
			d, err = i18n.PrepareSurfaceRevisionTransport(root, c, tc.locale, batch, nil, false)
			if err != nil {
				t.Fatal("later Surface did not independently discover the ordinary successor", err)
			}
			binding := d.Authority.Bindings[0]
			if len(binding.Projection.Editable) != 0 || binding.FindingSHA256 != digest([]byte(laterFinding)) || binding.Predecessor.CandidateSHA256 != digest(want) {
				t.Fatal("later Surface discovery used the wrong candidate or finding")
			}
			var proseRegion string
			for _, available := range binding.Projection.Available {
				if available.Kind == "exact-prose" && available.RestoredPreview == tc.qc {
					proseRegion = available.ID
				}
			}
			r = d.Authority.Request
			r.Units = []i18n.SurfaceTransportUnitRequest{{UnitID: unit.Unit.ID, FindingSHA256: binding.FindingSHA256, Regions: []string{proseRegion}}}
			next, err := i18n.PrepareSurfaceRevisionTransport(root, c, tc.locale, batch, &r, false)
			if err != nil || next.Recorded || !next.RevisionTransportCapable || !reflect.DeepEqual(next.Authority.Bindings[0].Projection.Editable, []string{proseRegion}) {
				t.Fatal("later Surface projection did not use the new exact scope", err)
			}
		})
	}
}
