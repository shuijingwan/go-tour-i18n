package sitecontent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
	"golang.org/x/net/html"
)

func copiedSurfaceTransportRepository(t *testing.T) string {
	t.Helper()
	src := repositoryRoot(t)
	root := t.TempDir()
	if info, err := os.Stat(src); err != nil {
		t.Fatal(err)
	} else if err := os.Chmod(root, info.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"data", "locales", "_content", "internal", "docs", "tour", "cmd", "scripts"} {
		if err := filepath.WalkDir(filepath.Join(src, dir), func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(src, p)
			if e != nil {
				return e
			}
			dst := filepath.Join(root, rel)
			if d.IsDir() {
				if err := os.MkdirAll(dst, 0700); err != nil {
					return err
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				return os.Chmod(dst, info.Mode().Perm())
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("disposable proof refuses symlink: %s", rel)
			}
			in, e := os.Open(p)
			if e != nil {
				return e
			}
			defer in.Close()
			f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			_, e = io.Copy(f, in)
			closeErr := f.Close()
			if e != nil {
				return e
			}
			if closeErr != nil {
				return closeErr
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			return os.Chmod(dst, info.Mode().Perm())
		}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".zip") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		writeFixture(t, root, name, b)
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(root, name), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(src, "production/identity.json"))
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "production/identity.json", b)
	if info, err := os.Stat(filepath.Join(src, "production/identity.json")); err != nil {
		t.Fatal(err)
	} else if err := os.Chmod(filepath.Join(root, "production/identity.json"), info.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
	return root
}

// Opt-in engineering proof: copy immutable real inputs into TempDir, then run
// readonly discovery/preflight only. It performs no real record/export/process.
func TestSurfaceTransportRealFiveCapabilityFixture(t *testing.T) {
	out := os.Getenv("GO_TOUR_SURFACE_CAPABILITY_PROOF")
	if out == "" {
		t.Skip("explicit disposable real-fixture proof requested")
	}
	if err := os.MkdirAll(out, 0700); err != nil {
		t.Fatal(err)
	}
	root := copiedSurfaceTransportRepository(t)
	t.Log("REAL_FIXTURE_COPY_COMPLETE; original repository remains readonly")
	c, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	AttachIntegratedSurfaceAuthority(c)
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	discovery, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", "chatgpt-zh-CN-060", nil, false)
	if err != nil {
		t.Fatal("real fixture source-coordinate discovery", err)
	}
	data, _ := json.MarshalIndent(discovery, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "discovery.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	request := discovery.Authority.Request
	// These are explicit fixture scope proposals for the five known findings,
	// not production inference from reviewer prose. Every selected ID is a
	// source-adapter coordinate emitted above; the request is saved for review.
	ids := map[string][]string{
		"0895c1f2bf020716e82386c738f1b63ff49194250cf4cf254f9cf346a453fc10": {"randomFormat", "math/rand", "name"},
		"393fb67915a49876749590fd6480c9a3482597a9cebdd61e72c9a5f3d1449e2c": {"Hello", "go test", "TestHelloName", "Errorf", "TestHelloEmpty", "_test.go"},
		"66264496c6d846fefd6419e37c58df366152af07523cdd1f81088c8839f0e5ec": {"string", "errors.New", "log", "Fatal"},
		"b49a0f38f79787a87a714c55b10e2987434ebdcd78c2c1cc0480e46523893493": {"string", "Hello", "Hellos", "for", "range", "name/value"},
	}
	for _, binding := range discovery.Authority.Bindings {
		q := i18n.SurfaceTransportUnitRequest{UnitID: binding.UnitID, FindingSHA256: binding.FindingSHA256}
		for _, region := range binding.Projection.Available {
			selected := false
			if region.Kind == "inline-api-descriptor" {
				selected = (strings.Contains(region.Preview, "FormatDSN method") || strings.Contains(region.Preview, "sql.OpenDB function") || strings.Contains(region.Preview, "log package"))
			}
			if region.Kind == "ordinary-prose" {
				visible := surfaceFixtureVisible(region.RestoredPreview)
				for _, needle := range ids[binding.UnitID] {
					if needle == "name/value" {
						selected = selected || strings.Contains(visible, needle)
					} else {
						selected = selected || regexp.MustCompile(regexp.QuoteMeta(needle)+`\p{Han}`).MatchString(visible)
					}
				}
			}
			if selected {
				q.Regions = append(q.Regions, region.ID)
			}
		}
		if len(q.Regions) == 0 {
			t.Fatal("real finding has no source-owned capability", binding.UnitID)
		}
		request.Units = append(request.Units, q)
	}
	data, _ = json.MarshalIndent(request, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "request.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	p, err := i18n.PrepareSurfaceRevisionTransport(root, c, "zh-CN", "chatgpt-zh-CN-060", &request, false)
	if err != nil || !p.RevisionTransportCapable || p.Recorded {
		t.Fatal("real five-unit capability preflight", err)
	}
	if len(p.Authority.Bindings) != 5 {
		t.Fatal("real fixture exact scope changed")
	}
	report := []map[string]any{}
	for _, binding := range p.Authority.Bindings {
		if strings.HasPrefix(binding.UnitID, "872da6") && (!strings.Contains(binding.Projection.Template, "method") || !strings.Contains(binding.Projection.Template, "function")) {
			t.Fatal("real inline descriptor findings remain opaque")
		}
		if strings.HasPrefix(binding.UnitID, "662644") && !strings.Contains(binding.Projection.Template, "package") {
			t.Fatal("real log descriptor remains opaque")
		}
		if strings.HasPrefix(binding.UnitID, "b49a0f") && !strings.Contains(binding.Projection.Template, "name/value") {
			t.Fatal("real untranslated natural-language finding remains opaque")
		}
		u, err := c.Unit(binding.UnitID)
		if err != nil {
			t.Fatal(err)
		}
		factory := u.Adapter.(i18n.SurfaceTransportAdapter)
		adapter, err := factory.ReadSurfaceTransportProjection(binding.Projection.Codec)
		if err != nil {
			t.Fatal(err)
		}
		candidate, err := readRegular(root, binding.Predecessor.CandidatePath)
		if err != nil {
			t.Fatal(err)
		}
		got, err := adapter.Restore(binding.Projection.Template)
		if err != nil || !bytes.Equal(bridgeEOF(got), candidate) {
			t.Fatal("real exact restore", binding.UnitID, err)
		}
		var codec surfacePageTransport
		if err := json.Unmarshal(binding.Projection.Codec, &codec); err != nil {
			t.Fatal(err)
		}
		opened := map[string]bool{}
		for _, part := range codec.Parts {
			if part.Region == "" || opened[part.Region] {
				continue
			}
			opened[part.Region] = true
			value := " " + part.Value
			if part.Atom >= 0 {
				value = "词"
			} // structural capability probe only, never a language result
			test := strings.Replace(codec.Template, part.Token+part.Value+part.End, part.Token+value+part.End, 1)
			changed, err := adapter.Restore(test)
			if err != nil {
				t.Fatal("real authorized edit not executable", binding.UnitID, part.Region, err)
			}
			if err := i18n.ValidateTranslationUnitCandidate(root, c, u.ID, "zh-CN", changed); err != nil {
				t.Fatal("real active structural/identity validator", binding.UnitID, err)
			}
		}
		if len(opened) != len(binding.Projection.Editable) {
			t.Fatal("declared real regions are not editable", binding.UnitID)
		}
		if _, err := adapter.Restore(binding.Projection.Template + "outside"); err == nil {
			t.Fatal("real opaque boundary escaped")
		}
		raw, err := readRegular(root, binding.Raw.Path)
		if err != nil {
			t.Fatal(err)
		}
		old := "ordinary/inherited"
		if bytes.Contains(raw, []byte("⟪GTI18N_")) {
			old = "teaching-comment-restricted"
		}
		report = append(report, map[string]any{"unit_id": binding.UnitID, "old_representation_kind": old, "new_revision_transport_kind": binding.Projection.Kind, "editable_scope": binding.Projection.Editable, "opaque_scope_preserved": true, "restore_exact": true, "capability": "PASS", "synthetic_edit_probe_only": true})
	}
	data, _ = json.MarshalIndent(report, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "five-unit-capabilities.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, p.Path)); !os.IsNotExist(err) {
		t.Fatal("real fixture readonly preflight recorded authority", err)
	}
	t.Log("REAL_5_UNIT_CAPABILITY=PASS; RECORD=no; GENERATION=no; EXPORT=no; original formal artifacts unchanged")
}

func surfaceFixtureVisible(s string) string {
	z := html.NewTokenizer(strings.NewReader(s))
	var b strings.Builder
	for {
		switch z.Next() {
		case html.ErrorToken:
			return b.String()
		case html.TextToken:
			b.Write(z.Text())
		}
	}
}

// Run only in a maintainer-selected disposable repository. The explicit
// source coordinates below are the proposal for this finding set, not rules
// used by production discovery or output reconstruction.
func TestSurface093LocalAcceptance(t *testing.T) {
	output := os.Getenv("GO_TOUR_SURFACE_093_ACCEPTANCE")
	if output == "" {
		t.Skip("maintainer-only disposable repository acceptance")
	}
	root := repositoryRoot(t)
	if !filepath.IsAbs(output) || filepath.Dir(root) != output || filepath.Base(root) != "repo" {
		t.Fatal("acceptance requires the isolated repo directly under the output directory")
	}
	const locale = "zh-CN"
	const batch = "chatgpt-zh-CN-093"
	const manifestSHA = "4eac0ef047f3e7f62bd9a2453e97073fdc407f7d840122b282e180bf0c75d658"
	c, err := i18n.BuildSourceCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := AttachRegisteredTranslationPackagesReadonly(root, c); err != nil {
		t.Fatal(err)
	}
	AttachIntegratedSurfaceAuthority(c)
	if err := c.UseTranslationPackage("learn-docs-v1"); err != nil {
		t.Fatal(err)
	}
	discovery, err := i18n.PrepareSurfaceRevisionTransport(root, c, locale, batch, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if discovery.Recorded || discovery.RevisionTransportCapable || len(discovery.Authority.Bindings) != 8 || discovery.Authority.Request.ManifestSHA256 != manifestSHA {
		t.Fatal("discovery must be readonly and bind the eight manifest entries")
	}
	save := func(name string, value any) {
		t.Helper()
		b, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(output, name), append(b, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("discovery.json", discovery)
	t.Log("STAGE=discovery RESULT=PASS BINDINGS=8/8")
	request := discovery.Authority.Request
	byPage := map[string]map[int]string{
		"add-a-test.html":                {164: "message"},
		"database-access.md":             {398: "albums", 738: "albums"},
		"greetings-multiple-people.html": {47: "message", 57: "message"},
		"random-greeting.html":           {44: "message"},
		"web-service-gin.md":             {141: "album", 154: "album", 186: "albums", 344: "album", 354: "album", 599: "album", 607: "album", 628: "album", 638: "album", 643: "album", 644: "album", 649: "album"},
		"execute-transactions.md":        {128: "enough"},
	}
	for _, b := range discovery.Authority.Bindings {
		u, err := c.Unit(b.UnitID)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(u.SourcePath)
		row := i18n.SurfaceTransportUnitRequest{UnitID: b.UnitID, FindingSHA256: b.FindingSHA256}
		have := map[int]bool{}
		for _, r := range b.Projection.Available {
			switch name {
			case "install.html":
				if r.Kind == "natural-language-atom" && r.Preview == "Command Prompt" && strings.HasSuffix(r.SourceCoordinate, "/window-name") {
					row.Regions = append(row.Regions, r.ID)
				}
			case "policy.md":
				if r.Kind == "exact-prose" && (strings.HasPrefix(r.Preview, "For issues that are present in a [major version release candidate]") || strings.HasPrefix(r.Preview, "Fixes are prepared for the two most recent major releases")) {
					row.Regions = append(row.Regions, r.ID)
				}
			default:
				line := surface093CommentLine(t, u.Source, r)
				if line == 0 {
					continue
				}
				term, selected := byPage[name][line]
				if selected && (r.Kind == "teaching-comment" || r.Kind == "natural-language-atom" && r.Preview == term) {
					row.Regions = append(row.Regions, r.ID)
					if r.Kind == "teaching-comment" {
						if have[line] {
							t.Fatal("ambiguous teaching body", name, line)
						}
						have[line] = true
					}
				}
			}
		}
		if len(row.Regions) == 0 || len(have) != len(byPage[name]) || name == "install.html" && len(row.Regions) != 1 || name == "policy.md" && len(row.Regions) != 2 {
			t.Fatal("incomplete exact finding region proposal", name, row, have)
		}
		request.Units = append(request.Units, row)
	}
	save("request.json", request)
	t.Log("STAGE=exact-request RESULT=PASS")

	plan, err := i18n.PrepareSurfaceRevisionTransport(root, c, locale, batch, &request, false)
	if err != nil || !plan.CurrentInputs || !plan.RevisionTransportCapable || plan.Recorded {
		t.Fatal("exact capability preflight", err)
	}
	t.Log("STAGE=capability-proof RESULT=PASS; verifying edits")
	for _, b := range plan.Authority.Bindings {
		u, err := c.Unit(b.UnitID)
		if err != nil {
			t.Fatal(err)
		}
		candidate, err := readRegular(root, b.Predecessor.CandidatePath)
		if err != nil || digest(candidate) != b.Predecessor.CandidateSHA256 {
			t.Fatal("formal candidate drift", b.UnitID, err)
		}
		decoder, err := u.Adapter.(i18n.SurfaceTransportAdapter).ReadSurfaceTransportProjection(b.Projection.Codec)
		if err != nil {
			t.Fatal(err)
		}
		codec := decoder.(*surfacePageTransport)
		if restored, err := codec.Restore(codec.Template); err != nil || !bytes.Equal(bridgeEOF(restored), candidate) {
			t.Fatal("byte-exact reviewed candidate restore", u.SourcePath, err)
		}
		if _, err := codec.Restore(codec.Template + "outside"); err == nil {
			t.Fatal("outside edit accepted", u.SourcePath)
		}
		checkSurface093Edit(t, root, c, u, locale, candidate, b.Projection, codec, byPage[filepath.Base(u.SourcePath)])
	}
	save("preflight.json", plan)
	t.Log("REAL_093_DISCOVERY=8/8 EXACT_REGION_REQUEST=PASS BASELINE=8/8 EDITS=PASS PREFLIGHT=PASS")
}

var surface093Coordinate = regexp.MustCompile(`#teaching-body/[^@]+@([0-9]+)(?:/atom@.*)?$`)

func surface093CommentLine(t *testing.T, source []byte, region i18n.SurfaceTransportRegion) int {
	t.Helper()
	m := surface093Coordinate.FindStringSubmatch(region.SourceCoordinate)
	if len(m) == 0 {
		return 0
	}
	offset, err := strconv.Atoi(m[1])
	if err != nil || offset >= len(source) {
		t.Fatal("invalid source coordinate", region.SourceCoordinate)
	}
	return 1 + bytes.Count(source[:offset], []byte{'\n'})
}

func checkSurface093Edit(t *testing.T, root string, c *i18n.Catalog, u *i18n.TranslationUnit, locale string, candidate []byte, projection i18n.SurfaceTransportProjection, codec *surfacePageTransport, lines map[int]string) {
	t.Helper()
	name := filepath.Base(u.SourcePath)
	regions := map[string]i18n.SurfaceTransportRegion{}
	for _, r := range projection.Available {
		regions[r.ID] = r
	}
	changed := codec.Template
	opened := map[string]bool{}
	termEdited := map[int]bool{}
	for _, p := range codec.Parts {
		if p.Region == "" {
			continue
		}
		r := regions[p.Region]
		replacement := p.Value
		switch name {
		case "install.html":
			replacement = "命令提示符"
		case "policy.md":
			replacement = strings.ReplaceAll(replacement, "主要版本", "主版本")
		case "execute-transactions.md":
			replacement = ""
			if r.Kind == "teaching-comment" && !opened[p.Region] {
				replacement = "确认客户订购的唱片库存充足。"
			}
		default:
			line := surface093CommentLine(t, u.Source, r)
			term := lines[line]
			if term == "" {
				t.Fatal("an unselected source coordinate is editable", u.SourcePath, r.SourceCoordinate)
			}
			noun := map[string]string{"message": "消息", "album": "唱片", "albums": "唱片"}[term]
			if noun == "" {
				t.Fatal("missing local occurrence probe", term)
			}
			replacement = regexp.MustCompile(`\b`+regexp.QuoteMeta(term)+`\b`).ReplaceAllString(replacement, noun)
			if replacement != p.Value {
				termEdited[line] = true
			}
		}
		opened[p.Region] = true
		changed = strings.Replace(changed, p.Token+p.Value+p.End, p.Token+replacement+p.End, 1)
	}
	if len(opened) != len(projection.Editable) || changed == codec.Template || len(codec.Comments) != len(lines) {
		t.Fatal("declared exact coordinates are not executable", u.SourcePath)
	}
	if name != "execute-transactions.md" && len(termEdited) != len(lines) {
		t.Fatal("a proposed finding occurrence remains opaque", u.SourcePath, termEdited, lines)
	}
	restored, err := codec.Restore(changed)
	if err != nil || bytes.Equal(bridgeEOF(restored), candidate) {
		t.Fatal("authorized revision is not executable", u.SourcePath, err)
	}
	if name == "execute-transactions.md" {
		want := bytes.Replace(candidate, []byte("确认唱片库存变量 enough 表明库存足以满足订单。"), []byte("确认客户订购的唱片库存充足。"), 1)
		if bytes.Equal(want, candidate) || !bytes.Equal(want, bridgeEOF(restored)) {
			t.Fatal("execute-transactions revision escaped the line 128 teaching comment")
		}
	}
	if name == "install.html" {
		want := bytes.Replace(candidate, []byte("Command Prompt"), []byte("命令提示符"), 1)
		if bytes.Equal(want, candidate) || !bytes.Equal(want, bridgeEOF(restored)) {
			t.Fatal("install window-name region changed another coordinate")
		}
	}
	if name == "policy.md" {
		want := bytes.ReplaceAll(candidate, []byte("主要版本"), []byte("主版本"))
		if bytes.Equal(want, candidate) || !bytes.Equal(want, bridgeEOF(restored)) {
			t.Fatal("policy terminology scope is incomplete or changed a sibling")
		}
	}
	if err := i18n.ValidateTranslationUnitCandidate(root, c, u.ID, locale, restored); err != nil {
		t.Fatal("authorized probe failed canonical validator", u.SourcePath, err)
	}
}
