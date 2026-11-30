package i18n

import (
	"strings"
	"testing"
)

func extractRoleSourceTest(t *testing.T, files []roleSourceFile, role TransportRole) (*roleSourceCompiler, error) {
	t.Helper()
	p, e := newRoleSourceProgram(files)
	if e != nil {
		return nil, e
	}
	return p.extract(roleSourceEntry{"codec/projection-and-inverse", role, "fixture/codec", "Root"})
}

func TestRoleIRSourceExtraction(t *testing.T) {
	for _, pair := range [][2]string{{"+", "-"}, {">", "<"}, {"==", "!="}} {
		var codes []*RoleCodeCore
		for _, op := range pair {
			result := "bool"
			if op == "+" || op == "-" {
				result = "int64"
			}
			src := "package codec; func Root(a,b int64) " + result + " { return a " + op + " b }"
			c, e := extractRoleSourceTest(t, []roleSourceFile{{"codec/root.go", "fixture/codec", []byte(src)}}, RoleConstructionCodec)
			if e != nil {
				t.Fatal(e)
			}
			codes = append(codes, &c.core)
		}
		if codes[0].Identity == codes[1].Identity {
			t.Fatal("source operator lost", pair)
		}
	}
	files := []roleSourceFile{{"codec/root.go", "fixture/codec", []byte("package codec; func Root(a,b int64) int64 { if a>b{return helper(a)}; return helper(b) }")}, {"codec/helper.go", "fixture/codec", []byte("package codec; func helper(v int64) int64 {return v+1}")}}
	c, e := extractRoleSourceTest(t, files, RoleConstructionCodec)
	if e != nil {
		t.Fatal(e)
	}
	if len(c.declarations) != 2 {
		t.Fatal("helper closure absent")
	}
	var call, control, data bool
	for _, e := range c.core.Edges {
		call = call || e.Kind == "call"
		control = control || e.Kind == "control"
		data = data || e.Kind == "data"
	}
	if !call || !control || !data {
		t.Fatal("incomplete machine-derived edge families")
	}
	files[0].Bytes = []byte("package codec; func Root(a,b int64) int64 { if a>b{return helper(a)}; return helper(b) } // formatting only\n")
	d, e := extractRoleSourceTest(t, files, RoleConstructionCodec)
	if e != nil {
		t.Fatal(e)
	}
	if c.core.Identity != d.core.Identity {
		t.Fatal("physical source polluted semantic core")
	}
}

func TestRoleIRSourceFailClosed(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"missing-helper", "package codec; func Root(a,b int64)int64{return absent(a)}"},
		{"missing-import", "package codec; import \"os\"; func Root(a,b int64)int64{os.Getenv(\"secret\");return a}"},
		{"callback", "package codec; func Root(f func(int64)int64,a int64)int64{return f(a)}"},
		{"mutable-global", "package codec; var state int64; func Root(a,b int64)int64{return state+a}"},
		{"hidden-effect", "package codec; func Root(a,b int64)int64{return helper(a)};func helper(v int64)int64{panic(v)}"},
		{"machine-width", "package codec; func Root(a,b int)int{return a+b}"},
		{"concurrency", "package codec;func helper(){};func Root(a,b int64)int64{go helper();return a}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, e := extractRoleSourceTest(t, []roleSourceFile{{"codec/root.go", "fixture/codec", []byte(tc.source)}}, RoleConstructionCodec)
			if e == nil || !strings.Contains(e.Error(), "UNCLASSIFIED_PROOF_MISMATCH") {
				t.Fatal("unproved closure accepted", e)
			}
		})
	}
}

func TestRoleIRSourceImplicitFilenameVariant(t *testing.T) {
	for _, name := range []string{"root_windows.go", "root_amd64.go", "root_linux_arm64.go", "root_test.go", "_ignored.go"} {
		if _, err := newRoleSourceProgram([]roleSourceFile{{"codec/" + name, "fixture/codec", []byte("package codec;func Root(a int64)int64{return a}")}}); err == nil {
			t.Fatal("implicit build variant borrowed current platform", name)
		}
	}
}

func TestRoleIRSourceTransparentHelperEquivalence(t *testing.T) {
	compile := func(source string) RoleCodeCore {
		t.Helper()
		c, err := extractRoleSourceTest(t, []roleSourceFile{{"codec/root.go", "fixture/codec", []byte(source)}}, RoleConstructionCodec)
		if err != nil {
			t.Fatal(err)
		}
		return c.core
	}
	a := compile("package codec;func Root(a,b int64)int64{return a-b}")
	b := compile("package codec;func Root(a,b int64)int64{return helper(a,b)};func helper(x,y int64)int64{return x-y}")
	if err := equalRoleCode(&a, &b); err != nil {
		t.Fatal("physical helper extraction manufactured semantic drift", err)
	}
	c := compile("package codec;func Root(a,b int64)int64{return helper(a,b)};func helper(x,y int64)int64{return y-x}")
	if err := equalRoleCode(&a, &c); err == nil {
		t.Fatal("operand order was normalized during transparent expansion")
	}
}

func TestRoleIRSourceOwnedInterface(t *testing.T) {
	files := []roleSourceFile{{"codec/root.go", "fixture/codec", []byte(`package codec;import "fixture/owned";func Root(a,b int64)int64{var c owned.Decoder=owned.Page{Seed:b};return c.Decode(a)}`)},
		{"owned/codec.go", "fixture/owned", []byte(`package owned;type Decoder interface{Decode(int64)int64};type Page struct{Seed int64};func(p Page)Decode(v int64)int64{return v+p.Seed}`)}}
	c, e := extractRoleSourceTest(t, files, RoleConstructionCodec)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, n := range c.core.Nodes {
		if p, ok := n.Payload.(*RoleMethodCallPayload); ok {
			found = true
			if p.Dispatch.Kind != "closed-interface" || len(p.Dispatch.Targets) != 1 {
				t.Fatal("unclosed source-owned target set")
			}
		}
	}
	if !found || len(c.declarations) != 2 {
		t.Fatal("source-owned inverse method missing")
	}
	if _, e = extractRoleSourceTest(t, files[:1], RoleConstructionCodec); e == nil {
		t.Fatal("missing exact cross-package codec accepted")
	}
}

func TestRoleIRSourceOwnedMethodEntry(t *testing.T) {
	p, err := newRoleSourceProgram([]roleSourceFile{{"codec/entry.go", "fixture/codec", []byte(`package codec;type Box struct{Seed int64};func(p Box)Decode(v int64)int64{return v+p.Seed}`)}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.extract(roleSourceEntry{"codec/projection-and-inverse", RoleConstructionCodec, "fixture/codec", "Box.Decode"})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.core.Entries) != 1 || len(c.declarations) != 1 {
		t.Fatal("method entry source/activation closure missing")
	}
	for _, name := range []string{"Missing.Decode", "Box.Absent", "Box.Decode.Extra"} {
		if _, err := p.extract(roleSourceEntry{"codec/projection-and-inverse", RoleConstructionCodec, "fixture/codec", name}); err == nil {
			t.Fatal("unknown method entry accepted", name)
		}
	}
}
