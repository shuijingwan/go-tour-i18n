package i18n

import (
	"strings"
	"testing"
)

type roleValueSchemaFixture struct {
	Values   []int64
	Optional *int64
}

func TestRoleIRCompleteTypedRootIncludesEmptyInventories(t *testing.T) {
	const owner = "github.com/shuijingwan/go-tour-i18n/internal/i18n"
	source := `package i18n; type roleValueSchemaFixture struct {Values []int64; Optional *int64};func Root(v []int64,p *int64)roleValueSchemaFixture{return roleValueSchemaFixture{Values:v,Optional:p}}`
	extract := func(source string) RoleCodeCore {
		t.Helper()
		p, err := newRoleSourceProgram([]roleSourceFile{{"internal/i18n/typed.go", owner, []byte(source)}})
		if err != nil {
			t.Fatal(err)
		}
		c, err := p.extract(roleSourceEntry{"codec/projection-and-inverse", RoleConstructionCodec, owner, "Root"})
		if err != nil {
			t.Fatal(err)
		}
		return c.core
	}
	code := extract(source)
	typ := code.Ports[0].TypeIdentity
	value := roleValueSchemaFixture{}
	if err := roleValueMatchesType(code, typ, value); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{strings.ReplaceAll(source, "[]int64", "[]string"), strings.ReplaceAll(source, "*int64", "*uint64")} {
		changed := extract(bad)
		if err := roleValueMatchesType(changed, changed.Ports[0].TypeIdentity, value); err == nil {
			t.Fatal("nil/empty inventory concealed an incompatible element schema")
		}
	}
	if err := roleValueMatchesType(code, typ, struct {
		Values   []int64
		Optional *int64
	}{}); err == nil {
		t.Fatal("unbound same-shaped anonymous object replaced source-owned named root")
	}
}
