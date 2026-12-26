package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/shuijingwan/go-tour-i18n/internal/languageaudit"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"strings"
	"testing"
)

func TestQC037CapabilityProbe(t *testing.T) {
	root := repositoryRoot(t)
	var r i18n.QualityCheckSurfaceReopen
	const receiptPath = "data/quality-check-reopens/zh-CN/learn-docs-qc037-ordinary-bridge-001.json"
	if _, err := os.Stat(filepath.Join(root, receiptPath)); os.IsNotExist(err) {
		t.Skip("historical real QC037 fixture unavailable")
	}
	if err := json.Unmarshal(mustReadFixture(t, root, receiptPath), &r); err != nil {
		t.Fatal(err)
	}
	c, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	g, err := i18n.LoadGlossary(root, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Units) != 4 || len(r.SameUnitBridge.Bindings) != 4 {
		t.Fatal("exact fixture scope")
	}
	// The actual newly committed bridge receipt is immutable. The following
	// test exercises admission of its mixed private decoder graph, not a
	// cached authorization verdict or an export of its Batch.
	var successor i18n.QualityCheckSurfaceReopen
	const successorPath = "data/quality-check-reopens/zh-CN/learn-docs-qc037-ordinary-bridge-002.json"
	successorBytes, successorErr := os.ReadFile(filepath.Join(root, successorPath))
	if successorErr == nil {
		if err := json.Unmarshal(successorBytes, &successor); err != nil {
			t.Fatal(err)
		}
	} else if !os.IsNotExist(successorErr) {
		t.Fatal(successorErr)
	}
	resolved := map[string]i18n.TranslationUnitAdapter{}
	templates := map[string]string{}
	reviewedBytes := map[string][]byte{}
	editedTemplates := map[string]string{}
	editedBytes := map[string][]byte{}
	for i, q := range r.Units {
		if q.Index != []int{2, 12, 17, 51}[i] {
			t.Fatal("fixture scope identity")
		}
		t.Run(fmt.Sprint(q.Index), func(t *testing.T) {
			b := r.SameUnitBridge.Bindings[i]
			if b.UnitID != q.UnitID {
				t.Fatal("binding mismatch")
			}
			u, err := c.Unit(q.UnitID)
			if err != nil {
				t.Fatal(err)
			}
			var a PageAdapter
			switch p := u.Adapter.(type) {
			case PageAdapter:
				a = p
			case adoptedPageAdapter:
				a = p.PageAdapter
			default:
				t.Fatalf("unknown adapter %T", p)
			}
			target := mustReadFixture(t, root, q.Snapshot.CandidatePath)
			if digest(target) != q.Snapshot.CandidateSHA256 {
				t.Fatal("candidate identity")
			}
			raw := mustReadFixture(t, root, b.Raw.Path)
			if digest(raw) != b.Raw.SHA256 {
				t.Fatal("raw identity")
			}
			archive := mustReadFixture(t, root, b.Archive.Path)
			if digest(archive) != b.Archive.SHA256 {
				t.Fatal("archive identity")
			}
			files, err := i18n.ReadTransportBundle(archive, 8192, 128<<20)
			if err != nil {
				t.Fatal(err)
			}
			var reviewed = []byte(target)
			var ws struct {
				OriginArchive i18n.GlossaryArchiveReference
				Repairs       []i18n.StructuralWhitespaceRepair
			}
			var wsCodec struct {
				OriginArchive i18n.GlossaryArchiveReference     `json:"origin_archive"`
				Repairs       []i18n.StructuralWhitespaceRepair `json:"repairs"`
			}
			if q.Index == 17 {
				if err := json.Unmarshal(files[b.TransportMember], &wsCodec); err != nil {
					t.Fatal(err)
				}
				ws.OriginArchive, ws.Repairs = wsCodec.OriginArchive, wsCodec.Repairs
				raw = files["formal/whitespace-attempt/origin-raw.article"]
				reviewed = files["formal/whitespace-attempt/origin-candidate.article"]
				archive = mustReadFixture(t, root, ws.OriginArchive.Path)
				if digest(archive) != ws.OriginArchive.SHA256 {
					t.Fatal("origin archive identity")
				}
				files, err = i18n.ReadTransportBundle(archive, 8192, 128<<20)
				if err != nil {
					t.Fatal(err)
				}
			}
			if q.Index != 17 && digest(files[b.TransportMember]) != b.TransportSHA256 {
				t.Fatal("archived mapping drift")
			}
			var auth i18n.SurfaceTransportAuthority
			if err := json.Unmarshal(files["formal/surface-transport-authority/"+q.UnitID+".json"], &auth); err != nil {
				t.Fatal(err)
			}
			var codec json.RawMessage
			for _, v := range auth.Bindings {
				if v.UnitID == q.UnitID {
					codec = v.Projection.Codec
				}
			}
			origin, err := a.ReadSurfaceTransportProjection(codec)
			if err != nil {
				t.Fatal(err)
			}
			d, template, _, err := a.BridgeSurfaceRevision(origin, raw, reviewed)
			if err != nil {
				t.Fatal(err)
			}
			if q.Index == 17 {
				d, template, err = d.(i18n.WhitespaceSameUnitBridgeAdapter).BridgeWhitespaceRevision(template, target, ws.Repairs)
				if err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(template, []byte(b.Template)) {
				t.Fatal("recorded template differs")
			}
			got, err := d.Restore(string(template))
			if err != nil || !bytes.Equal(bridgeEOF(got), target) {
				t.Fatal("exact inverse", err)
			}
			t.Log("BASELINE_EXACT=PASS")
			resolved[q.UnitID] = d
			templates[q.UnitID] = string(template)
			reviewedBytes[q.UnitID] = target

			// Non-formal test candidate: modify only exact known fixture strings. This
			// checks the existing validator, not Generation or language quality.
			edited := bytes.Clone(target)
			pairs := [][2]string{}
			switch q.Index {
			case 2:
				pairs = append(pairs, [2]string{"使用随机格式创建一条 message。", "使用随机格式创建一条消息。"})
			case 12:
				pairs = append(pairs, [2]string{"使用随机格式创建一个 message。", "使用随机格式创建一个消息。"}, [2]string{"获取一个 message，用于", "获取一个消息，用于"}, [2]string{"获取到的 message 与", "获取到的消息与"})
			case 17:
				pairs = append(pairs, [2]string{"使用随机格式创建一条 message。", "使用随机格式创建一条消息。"}, [2]string{"请求一条 message（问候消息）。", "请求一条问候消息。"}, [2]string{"将返回的 message", "将返回的消息"})
			case 51:
				pairs = append(pairs, [2]string{"在出现的 命令提示符 窗口中", "在出现的命令提示符窗口中"})
			}
			for _, p := range pairs {
				if bytes.Count(edited, []byte(p[0])) != 1 {
					t.Fatal("fixture occurrence mismatch", p[0])
				}
				edited = bytes.Replace(edited, []byte(p[0]), []byte(p[1]), 1)
			}
			if q.Index != 51 {
				discovery, _, err := a.surfaceTransportProjectionWithQC(d, template, nil, true)
				if err != nil {
					t.Fatal("QC discovery", err)
				}
				want := func(s string) bool {
					return strings.Contains(s, "Create a message") || strings.Contains(s, "get a message") || strings.Contains(s, "retrieved message") || strings.Contains(s, "Request a greeting message") || strings.Contains(s, "returned message")
				}
				var regions []string
				prefixes := []string{}
				for _, r := range discovery.Available {
					if r.Kind == "qc-teaching-body" && want(r.Preview) {
						regions = append(regions, r.ID)
						prefixes = append(prefixes, r.SourceCoordinate)
						t.Log("QC_EDITABLE_BODY", r.SourceCoordinate)
					}
				}
				if len(prefixes) != len(pairs) {
					t.Fatalf("expected %d bodies, got %d", len(pairs), len(prefixes))
				}
				for _, r := range discovery.Available {
					if r.Kind == "qc-teaching-noun" {
						for _, p := range prefixes {
							if strings.HasPrefix(r.SourceCoordinate, p+"/") {
								regions = append(regions, r.ID)
							}
						}
					}
				}
				projection, dec, err := a.BridgeQCTeachingProjection(d, template, target, regions)
				if err != nil {
					t.Fatal("QC projection", err)
				}
				v, err := dec.Restore(projection.Template)
				if err != nil || !bytes.Equal(bridgeEOF(v), target) {
					t.Fatal("QC baseline exact", err)
				}
				codec := dec.(*surfacePageTransport)
				out := projection.Template
				for _, part := range codec.Parts {
					if part.Comment == 0 || part.End == "" {
						continue
					}
					// Fixture edit only: source-owned region already fixed.
					old := part.Value
					next := old
					if old == "message" {
						next = "消息"
					} else {
						for _, p := range pairs {
							next = strings.ReplaceAll(next, p[0], p[1])
						}
					}
					if q.Index == 12 {
						if strings.HasSuffix(old, "创建一个 ") || strings.HasSuffix(old, "获取一个 ") || strings.HasSuffix(old, "获取到的 ") {
							next = strings.TrimSuffix(next, " ")
						}
						if old == " 与" {
							next = "与"
						}
					}
					if next != old {
						out = strings.Replace(out, part.Token+old+part.End, part.Token+next+part.End, 1)
					}
				}
				v, err = dec.Restore(out)
				if err != nil || !bytes.Equal(bridgeEOF(v), edited) {
					for _, part := range codec.Parts {
						if part.Comment > 0 && part.End != "" {
							t.Logf("PART C=%d VALUE=%q REGION=%s", part.Comment, part.Value, part.Region)
						}
					}
					lines, want := strings.Split(string(v), "\n"), strings.Split(string(edited), "\n")
					for i := range lines {
						if i < len(want) && lines[i] != want[i] {
							t.Logf("DIFF L%d GOT=%q WANT=%q", i+1, lines[i], want[i])
						}
					}
					t.Fatalf("QC edit mismatch: %v exact=%v", err, bytes.Equal(bridgeEOF(v), edited))
				}
				resolved[q.UnitID] = dec
				templates[q.UnitID] = string(bridgeEOF([]byte(projection.Template)))
				editedTemplates[q.UnitID] = out
				editedBytes[q.UnitID] = edited
				t.Log("QC_EDIT_EXACT=PASS")
				next, nextRaw, _, err := a.BridgeSurfaceRevision(dec, []byte(out), v)
				if err != nil {
					t.Fatal("QC successor composition", err)
				}
				inverse, err := next.Restore(string(nextRaw))
				if err != nil || !bytes.Equal(bridgeEOF(inverse), edited) {
					t.Fatal("QC successor inverse", err)
				}
				t.Log("QC_SUCCESSOR_EXACT=PASS")
				for _, r := range regions {
					t.Log("QC_SELECTED_REGION", r)
				}
				t.Log("QC_PROJECTION_SHA256", digest(projection.Codec))

				for _, part := range codec.Parts {
					if part.Comment > 0 && part.End == "" && strings.HasPrefix(part.Value, "⟦") {
						if _, err := dec.Restore(strings.Replace(out, part.Token, "bad", 1)); err == nil {
							t.Fatal("protected technical region mutation accepted")
						}
					}
				}
			} else {
				old := "在出现的 ⟦P141⟧ 窗口中"
				if strings.Count(string(template), old) != 1 {
					t.Fatal("Index 51 exact raw boundary missing")
				}
				v, err := d.Restore(strings.Replace(string(template), old, "在出现的⟦P141⟧窗口中", 1))
				if err != nil || !bytes.Equal(bridgeEOF(v), edited) {
					t.Fatal("Index 51 raw edit", err)
				}
				editedTemplates[q.UnitID] = strings.Replace(string(template), old, "在出现的⟦P141⟧窗口中", 1)
				editedBytes[q.UnitID] = edited
				t.Log("QC_EDIT_EXACT=PASS")
			}
			if err := a.Validate(edited, g); err != nil {
				t.Fatalf("PAGE_VALIDATOR=FAILED %v", err)
			} else {
				t.Log("PAGE_VALIDATOR=PASS")
			}
			if _, err := i18n.ValidateTranslationUnitCommentCoverage(root, c, u, "zh-CN", edited); err != nil {
				t.Fatalf("COMMENT_GATE=FAILED %v", err)
			} else {
				t.Log("COMMENT_GATE=PASS")
			}
			audit, err := i18n.TranslationUnitLanguageAudit(root, c, u, "zh-CN", edited, g)
			if err != nil {
				t.Fatal("language audit", err)
			}
			if err := languageaudit.Blocking(audit); err != nil {
				t.Fatal("LANGUAGE_AUDIT=FAILED", err)
			}
			t.Log("LANGUAGE_AUDIT=PASS")
		})
	}
	if successorErr != nil {
		t.Log("real successor receipt unavailable")
		return
	}
	if t.Failed() {
		return
	}
	if len(resolved) != 4 || len(successor.SameUnitBridge.Bindings) != 4 {
		t.Fatal("mixed real scope")
	}
	for _, b := range successor.SameUnitBridge.Bindings {
		if templates[b.UnitID] != b.Template {
			t.Fatal("current frozen template mismatch", b.UnitID)
		}
		if p, ok := resolved[b.UnitID].(*surfacePageTransport); ok {
			sha, err := p.QCTeachingProjectionIdentity()
			if err != nil || sha != b.TeachingProjectionSHA256 {
				t.Fatal("current frozen codec mismatch", err)
			}
		}
	}
	v := newClosureValidation(root)
	v.metrics = map[string]int{}
	ref := i18n.GlossaryArchiveReference{Path: successorPath, SHA256: digest(successorBytes)}
	build := func() (*i18n.SameUnitBridgeResolution, error) {
		return &i18n.SameUnitBridgeResolution{Receipt: &successor, Adapters: resolved}, nil
	}
	// Use the real complete catalog, including registered packages and
	// adopted source gates. Canonical history construction has already
	// been tested above; this isolates the actual resolver admission.
	check := func(c *i18n.Catalog, mode string) {
		started := time.Now()
		result, err := v.resolveBridgeReconstruction(root, c, mode, ref, build)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(result.Receipt, &successor) || len(result.Adapters) != 4 {
			t.Fatal("mixed receipt mismatch")
		}
		for id, dec := range result.Adapters {
			got, err := dec.Restore(templates[id])
			if err != nil || !bytes.Equal(bridgeEOF(got), reviewedBytes[id]) {
				t.Fatal("cached baseline", id, err)
			}
			got, err = dec.Restore(editedTemplates[id])
			if err != nil || !bytes.Equal(bridgeEOF(got), editedBytes[id]) {
				t.Fatal("cached editable mapping", id, err)
			}
		}
		t.Logf("REAL_MIXED_RESOLVER mode=%s elapsed=%s builds=%d hits=%d", mode, time.Since(started), v.metrics["bridge-reconstruction-build:"+ref.Path], v.metrics["bridge-reconstruction-reuse:"+ref.Path])
	}
	// Live historical readers close over private authority. The full catalog
	// must take the native path, with identical bytes on every reconstruction.
	if c.HistoricalPackageReader == nil {
		t.Fatal("expected registered historical package reader")
	}
	for _, mode := range []string{"current", "current", "historical", "historical"} {
		check(c, mode)
	}
	if v.metrics["bridge-reconstruction-build:"+ref.Path] != 4 || v.metrics["bridge-reconstruction-reuse:"+ref.Path] != 0 {
		t.Fatal("live authority entered the pure reconstruction memo", v.metrics)
	}
	// The isolated builder above has no repository callbacks. Exercise the
	// same mixed decoder inventory with only its closed data inputs.
	pure := &i18n.Catalog{Adapted: c.Adapted, TranslationPackages: c.TranslationPackages, TranslationScope: c.TranslationScope}
	for _, mode := range []string{"current", "current", "historical", "historical"} {
		check(pure, mode)
	}
	if v.metrics["bridge-reconstruction-build:"+ref.Path] != 6 || v.metrics["bridge-reconstruction-reuse:"+ref.Path] != 2 {
		t.Fatal("mixed closed decoder reuse failed", v.metrics)
	}
}
