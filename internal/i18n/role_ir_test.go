package i18n

import (
	"bytes"
	"strings"
	"testing"
)

func roleIRFixture(op string, role TransportRole) *RoleCodeCore {
	bits := 64
	signed := true
	integer := RoleType{ID: "i64", Kind: "primitive", Name: "int64", Arguments: []string{}, Fields: []RoleTypeField{}, Methods: []RoleTypeMethod{}, Parameters: []string{}, Results: []string{}, Representation: &RolePrimitive{"signed-integer", &bits, &signed}}
	boolean := RoleType{ID: "bool", Kind: "primitive", Name: "bool", Arguments: []string{}, Fields: []RoleTypeField{}, Methods: []RoleTypeMethod{}, Parameters: []string{}, Results: []string{}, Representation: &RolePrimitive{Model: "bool"}}
	result := "i64"
	if roleOneOf(op, "equal", "not-equal", "greater", "less", "greater-equal", "less-equal") {
		result = "bool"
	}
	sig := RoleType{ID: "sig", Kind: "signature", Name: "fixture", Arguments: []string{}, Fields: []RoleTypeField{}, Methods: []RoleTypeMethod{}, Parameters: []string{"i64", "i64"}, Results: []string{result}}
	c := &RoleCodeCore{Schema: RoleCodeSchema, RoleID: role, SemanticContract: RoleSemanticsV1, Types: []RoleType{integer, boolean, sig}, Entries: []RoleEntry{{"root", role, "sig", []string{"out"}}}, Ports: []RolePort{{"out", "construction-value", result, []RoleSlotKey{}, []string{}}}, IntrinsicContracts: []RoleIntrinsic{}, Edges: []RoleEdge{}}
	c.Nodes = []RoleIRNode{{"p0", "parameter", []string{"i64"}, []RoleOperand{}, &RoleParameterPayload{"root", 0}}, {"p1", "parameter", []string{"i64"}, []RoleOperand{}, &RoleParameterPayload{"root", 1}}, {"op", "binary", []string{result}, []RoleOperand{{"p0", 0}, {"p1", 0}}, &RoleBinaryPayload{op, "eager", nil}}, {"ret", "return", []string{}, []RoleOperand{{"op", 0}}, &RoleReturnPayload{"sig"}}}
	c.Blocks = []RoleBlock{{"entry", []RoleOperand{}, []string{"p0", "p1", "op"}, "ret"}}
	c.Identity = roleCodeIdentity(*c)
	return c
}
func TestRoleCodeOperatorsAreSemantic(t *testing.T) {
	for _, pair := range [][2]string{{"add", "subtract"}, {"greater", "less"}, {"equal", "not-equal"}} {
		a, b := roleIRFixture(pair[0], RoleConstructionCodec), roleIRFixture(pair[1], RoleConstructionCodec)
		for _, c := range []*RoleCodeCore{a, b} {
			if _, err := DecodeRoleCodeCore(mustJSON(c)); err != nil {
				t.Fatal(err)
			}
		}
		if a.Identity == b.Identity {
			t.Fatal("operator disappeared from typed identity", pair)
		}
	}
	a := roleIRFixture("subtract", RoleConstructionCodec)
	b := roleIRFixture("subtract", RoleConstructionCodec)
	b.Nodes[2].Operands[0], b.Nodes[2].Operands[1] = b.Nodes[2].Operands[1], b.Nodes[2].Operands[0]
	b.Identity = roleCodeIdentity(*b)
	if a.Identity == b.Identity {
		t.Fatal("operand order lost")
	}

	plus, minus := roleIRFixture("add", RoleConstructionCodec), roleIRFixture("add", RoleConstructionCodec)
	for _, c := range []*RoleCodeCore{plus, minus} {
		c.Nodes[2].Kind = "unary"
		c.Nodes[2].Operands = c.Nodes[2].Operands[:1]
	}
	plus.Nodes[2].Payload = &RoleUnaryPayload{"plus"}
	minus.Nodes[2].Payload = &RoleUnaryPayload{"minus"}
	plus.Identity = roleCodeIdentity(*plus)
	minus.Identity = roleCodeIdentity(*minus)
	for _, c := range []*RoleCodeCore{plus, minus} {
		if _, e := DecodeRoleCodeCore(mustJSON(c)); e != nil {
			t.Fatal(e)
		}
	}
	if plus.Identity == minus.Identity {
		t.Fatal("unary operator disappeared")
	}
	for _, role := range []TransportRole{RoleInstalledProof, RoleExecution} {
		if err := equalRoleCode(roleIRFixture("equal", role), roleIRFixture("not-equal", role)); err == nil {
			t.Fatal("active predicate obtained equality witness", role)
		}
	}
}
func TestRoleIRClosedUnion(t *testing.T) {
	c := roleIRFixture("equal", RoleConstructionCodec)
	source := mustJSON(c)
	for _, tc := range []struct {
		name     string
		old, new string
	}{
		{"missing-operator", `"operator":"equal",`, ``},
		{"unknown-operator", `"operator":"equal"`, `"operator":"best-effort"`},
		{"extra-payload", `"operator":"equal"`, `"operator":"equal","safe":true`},
		{"duplicate", `"operator":"equal"`, `"operator":"equal","operator":"not-equal"`},
		{"null-results", `"result_types":["bool"]`, `"result_types":null`},
		{"unknown-role", `"role_id":"construction-codec"`, `"role_id":"mixed-safe"`},
		{"unknown-kind", `"kind":"binary"`, `"kind":"unclassified"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := bytes.ReplaceAll(source, []byte(tc.old), []byte(tc.new))
			if bytes.Equal(b, source) {
				t.Fatal("ineffective mutation")
			}
			if _, err := DecodeRoleCodeCore(b); err == nil {
				t.Fatal("invalid union accepted")
			}
		})
	}
	c.Nodes[2].Payload = &RoleBinaryPayload{"equal", "eager", nil}
	c.Nodes[2].Operands[0].ResultIndex = 1
	c.Identity = roleCodeIdentity(*c)
	if err := validateRoleCode(c); err == nil || !strings.Contains(err.Error(), "operand/result") {
		t.Fatal("invalid operand binding", err)
	}
}

func TestRoleIRCannotAssertUnverifiedLowering(t *testing.T) {
	c := roleIRFixture("add", RoleConstructionCodec)
	c.Nodes[2].Kind = "field"
	c.Nodes[2].Operands = c.Nodes[2].Operands[:1]
	c.Nodes[2].Payload = &RoleFieldPayload{Access: "value", FieldPath: []string{"unverified-field"}}
	c.Identity = roleCodeIdentity(*c)
	if _, err := DecodeRoleCodeCore(mustJSON(c)); err == nil || !strings.Contains(err.Error(), "field source type") {
		t.Fatal("unproven source-owned lowering accepted", err)
	}
}
