package i18n

import (
	"bytes"
	"encoding/base64"
	"math/big"
	"reflect"
	"strings"
)

type RolePrimitive struct {
	Model    string `json:"model"`
	BitWidth *int   `json:"bit_width"`
	Signed   *bool  `json:"signed"`
}
type RoleTypeField struct {
	Name     string `json:"name"`
	TypeID   string `json:"type_id"`
	Tag      string `json:"tag"`
	Embedded bool   `json:"embedded"`
}
type RoleTypeMethod struct {
	Name          string `json:"name"`
	SignatureType string `json:"signature_type"`
	ReceiverKind  string `json:"receiver_kind"`
}
type RoleType struct {
	ID             string           `json:"id"`
	Kind           string           `json:"kind"`
	Name           string           `json:"name"`
	Arguments      []string         `json:"arguments"`
	Fields         []RoleTypeField  `json:"fields"`
	Methods        []RoleTypeMethod `json:"methods"`
	Length         *int64           `json:"length"`
	Parameters     []string         `json:"parameters"`
	Results        []string         `json:"results"`
	Variadic       bool             `json:"variadic"`
	Representation *RolePrimitive   `json:"representation"`
}
type RoleEntry struct {
	EntryID           string        `json:"entry_id"`
	RoleID            TransportRole `json:"role_id"`
	SignatureIdentity string        `json:"signature_identity"`
	OutputPorts       []string      `json:"output_ports"`
}
type RoleBlock struct {
	ID         string        `json:"id"`
	Parameters []RoleOperand `json:"parameters"`
	Body       []string      `json:"body"`
	Terminator string        `json:"terminator"`
}
type RoleSlotKey struct {
	Kind    string `json:"kind"`
	Ordinal *int   `json:"ordinal"`
}
type RolePort struct {
	ID           string        `json:"id"`
	Kind         string        `json:"kind"`
	TypeIdentity string        `json:"type_identity"`
	FactSlots    []RoleSlotKey `json:"fact_slots"`
	Obligations  []string      `json:"obligations"`
}
type RoleEdge struct {
	From            string       `json:"from"`
	To              string       `json:"to"`
	Kind            string       `json:"kind"`
	PortID          string       `json:"port_id"`
	DispatchTargets []RoleSymbol `json:"dispatch_targets"`
	Effects         []string     `json:"effects"`
}
type RoleIntrinsic struct {
	ID        string   `json:"id"`
	Version   int      `json:"version"`
	Signature string   `json:"signature"`
	Effects   []string `json:"effects"`
}
type RoleCodeCore struct {
	Schema             string          `json:"schema"`
	RoleID             TransportRole   `json:"role_id"`
	SemanticContract   string          `json:"semantic_contract"`
	Entries            []RoleEntry     `json:"entries"`
	Types              []RoleType      `json:"types"`
	Blocks             []RoleBlock     `json:"blocks"`
	Nodes              []RoleIRNode    `json:"nodes"`
	Edges              []RoleEdge      `json:"edges"`
	Ports              []RolePort      `json:"ports"`
	IntrinsicContracts []RoleIntrinsic `json:"intrinsic_contracts"`
	Identity           string          `json:"identity"`
}

func roleCodeIdentity(c RoleCodeCore) string { c.Identity = ""; return sum(mustJSON(c)) }

// Source-owned call instances are nested logical activations. A prefix of the
// root also prefixes its helpers; select the longest exact entry binding so a
// helper return cannot masquerade as the root's successful output.
func roleNodeActivation(c RoleCodeCore, node string) string {
	owner := ""
	for _, entry := range c.Entries {
		if strings.HasPrefix(node, entry.EntryID+"/") && len(entry.EntryID) > len(owner) {
			owner = entry.EntryID
		}
	}
	if owner == "" && len(c.Entries) == 1 {
		owner = c.Entries[0].EntryID
	}
	return owner
}

// DecodeRoleCodeCore validates the wire/semantic kernel. It is deliberately
// not a source-projection, closure, or formal recovery authority verifier.
func DecodeRoleCodeCore(b []byte) (*RoleCodeCore, error) {
	var c RoleCodeCore
	if err := decodeRoleWire(b, &c); err != nil {
		return nil, err
	}
	if err := validateRoleCode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}
func equalRoleCode(a, b *RoleCodeCore) error {
	if err := validateRoleCode(a); err != nil {
		return err
	}
	if err := validateRoleCode(b); err != nil {
		return err
	}
	if !bytes.Equal(mustJSON(a), mustJSON(b)) {
		return roleIRError("role-ir-equality witness failed")
	}
	return nil
}
func roleOneOf(v string, choices ...string) bool {
	for _, x := range choices {
		if v == x {
			return true
		}
	}
	return false
}

func validateRoleCode(c *RoleCodeCore) error {
	if c == nil || c.Schema != RoleCodeSchema || c.SemanticContract != RoleSemanticsV1 || !validTransportRole(c.RoleID) || c.Identity != roleCodeIdentity(*c) {
		return roleIRError("schema/role/identity mismatch")
	}
	if len(c.Nodes) > 200000 || len(c.Edges) > 1000000 {
		return roleIRError("bounded graph exceeded")
	}
	types := map[string]RoleType{}
	nodes := map[string]RoleIRNode{}
	blocks := map[string]RoleBlock{}
	ports := map[string]RolePort{}
	entries := map[string]RoleEntry{}
	for _, t := range c.Types {
		if t.ID == "" || types[t.ID].ID != "" {
			return roleIRError("duplicate/missing type")
		}
		types[t.ID] = t
	}
	checkType := func(id string) bool { return types[id].ID != "" }
	for _, t := range c.Types {
		if !roleOneOf(t.Kind, "primitive", "array", "slice", "map", "pointer", "struct", "interface", "signature", "named", "type-parameter") {
			return roleIRError("unknown type kind")
		}
		refs := append(append(append([]string{}, t.Arguments...), t.Parameters...), t.Results...)
		for _, f := range t.Fields {
			refs = append(refs, f.TypeID)
		}
		for _, m := range t.Methods {
			if !roleOneOf(m.ReceiverKind, "value", "pointer") {
				return roleIRError("receiver kind")
			}
			refs = append(refs, m.SignatureType)
		}
		for _, r := range refs {
			if !checkType(r) {
				return roleIRError("missing type dependency %s", r)
			}
		}
		if t.Kind == "type-parameter" {
			return roleIRError("unresolved type parameter")
		}
		if t.Kind == "array" {
			if t.Length == nil || *t.Length < 0 || len(t.Arguments) != 1 {
				return roleIRError("array layout")
			}
		} else if t.Length != nil {
			return roleIRError("extra array length")
		}
		if t.Kind != "signature" && (len(t.Parameters) > 0 || len(t.Results) > 0 || t.Variadic) {
			return roleIRError("extra signature payload")
		}
		if t.Kind == "primitive" {
			p := t.Representation
			if p == nil {
				return roleIRError("missing primitive representation")
			}
			switch p.Model {
			case "signed-integer", "unsigned-integer":
				if p.BitWidth == nil || *p.BitWidth <= 0 || p.Signed == nil || *p.Signed != (p.Model == "signed-integer") {
					return roleIRError("integer representation")
				}
			case "float", "complex":
				if p.BitWidth == nil || *p.BitWidth <= 0 || p.Signed != nil {
					return roleIRError("numeric representation")
				}
			case "bool", "byte-string", "nil", "untyped-integer", "untyped-rational", "untyped-complex":
				if p.BitWidth != nil || p.Signed != nil {
					return roleIRError("extra primitive bits")
				}
			default:
				return roleIRError("unknown primitive model")
			}
		} else if t.Representation != nil {
			return roleIRError("extra primitive representation")
		}
	}
	for _, p := range c.Ports {
		if p.ID == "" || ports[p.ID].ID != "" || !checkType(p.TypeIdentity) {
			return roleIRError("port/type binding")
		}
		ports[p.ID] = p
	}
	for _, e := range c.Entries {
		if e.EntryID == "" || entries[e.EntryID].EntryID != "" || e.RoleID != c.RoleID || types[e.SignatureIdentity].Kind != "signature" {
			return roleIRError("entry/signature binding")
		}
		if len(e.OutputPorts) != len(types[e.SignatureIdentity].Results) {
			return roleIRError("entry result/output port arity")
		}
		for i, p := range e.OutputPorts {
			if ports[p].ID == "" || ports[p].TypeIdentity != types[e.SignatureIdentity].Results[i] {
				return roleIRError("missing output port")
			}
		}
		entries[e.EntryID] = e
	}
	intrinsics := map[string]RoleIntrinsic{}
	for _, in := range c.IntrinsicContracts {
		key := in.ID + "/" + string(mustJSON(in.Version))
		if _, exists := intrinsics[key]; exists || in.Version != 1 || !roleOneOf(in.ID, "go/new-local", "go/interface-box") || types[in.Signature].Kind != "signature" {
			return roleIRError("unknown/ambiguous intrinsic contract")
		}
		want := []string{"pure"}
		if in.ID == "go/new-local" {
			want = []string{"write-local"}
		}
		if !bytes.Equal(mustJSON(in.Effects), mustJSON(want)) {
			return roleIRError("intrinsic effect contract")
		}
		intrinsics[key] = in
	}
	for _, b := range c.Blocks {
		if b.ID == "" || blocks[b.ID].ID != "" {
			return roleIRError("block identity")
		}
		blocks[b.ID] = b
	}
	for _, n := range c.Nodes {
		if n.ID == "" || nodes[n.ID].ID != "" || n.Payload == nil || reflect.ValueOf(n.Payload).IsNil() || n.Payload.roleNodeKind() != n.Kind {
			return roleIRError("node/tag binding")
		}
		for _, id := range n.ResultTypes {
			if !checkType(id) {
				return roleIRError("result type missing")
			}
		}
		nodes[n.ID] = n
	}
	for _, n := range c.Nodes {
		operands := []string{}
		for _, o := range n.Operands {
			v, ok := nodes[o.NodeID]
			if !ok || o.ResultIndex < 0 || o.ResultIndex >= len(v.ResultTypes) {
				return roleIRError("operand/result binding")
			}
			operands = append(operands, v.ResultTypes[o.ResultIndex])
		}
		if err := validateRoleNode(n, operands, types, blocks, entries); err != nil {
			return err
		}
		if c.RoleID == RoleConstructionContext || c.RoleID == RoleConstructionCodec {
			var target *RoleSymbol
			switch p := n.Payload.(type) {
			case *RoleCallPayload:
				target = p.Callee
			case *RoleMethodCallPayload:
				target = &p.Method
			default:
				break
			}
			if roleOneOf(n.Kind, "call", "method-call") && (target == nil || entries[target.Name].EntryID == "" || entries[target.Name].SignatureIdentity != target.Signature) {
				return roleIRError("construction called/helper closure incomplete")
			}
		}
		if builtin, ok := n.Payload.(*RoleBuiltinPayload); ok {
			contract, exists := intrinsics[builtin.ContractID+"/"+string(mustJSON(builtin.ContractVersion))]
			sig := types[contract.Signature]
			if !exists || sig.Variadic || !bytes.Equal(mustJSON(sig.Parameters), mustJSON(operands)) || !bytes.Equal(mustJSON(sig.Results), mustJSON(n.ResultTypes)) {
				return roleIRError("intrinsic node/signature binding")
			}
		}
	}
	owned := map[string]bool{}
	for _, b := range c.Blocks {
		if nodes[b.Terminator].ID == "" || !roleOneOf(nodes[b.Terminator].Kind, "return", "branch", "jump") {
			return roleIRError("block terminator")
		}
		for _, id := range append(append([]string{}, b.Body...), b.Terminator) {
			if nodes[id].ID == "" || owned[id] {
				return roleIRError("node outside unique block")
			}
			owned[id] = true
		}
		for _, p := range b.Parameters {
			n, ok := nodes[p.NodeID]
			if !ok || p.ResultIndex < 0 || p.ResultIndex >= len(n.ResultTypes) {
				return roleIRError("block parameter")
			}
		}
	}
	if len(owned) != len(nodes) {
		return roleIRError("incomplete block coverage")
	}
	for _, e := range c.Edges {
		if nodes[e.From].ID == "" || nodes[e.To].ID == "" || !roleOneOf(e.Kind, "call", "method", "value", "type", "data", "control", "alias", "init", "port") {
			return roleIRError("edge dependency missing")
		}
		if e.PortID != "" && ports[e.PortID].ID == "" {
			return roleIRError("edge port missing")
		}
		for _, effect := range e.Effects {
			if !roleOneOf(effect, "pure", "read-fact", "read-installed", "encode", "reject", "write-local", "publish") {
				return roleIRError("unknown effect")
			}
			if (c.RoleID == RoleConstructionContext || c.RoleID == RoleConstructionCodec) && roleOneOf(effect, "read-installed", "encode", "publish") {
				return roleIRError("nonconstruction effect reachable")
			}
		}
	}
	return nil
}

func validateRoleNode(n RoleIRNode, operands []string, types map[string]RoleType, blocks map[string]RoleBlock, entries map[string]RoleEntry) error {
	bad := func(s string) error { return roleIRError("%s: %s", n.ID, s) }
	arity := func(a, r int) bool { return len(operands) == a && len(n.ResultTypes) == r }
	primitive := func(t string) string {
		seen := map[string]bool{}
		for types[t].Kind == "named" {
			if seen[t] || len(types[t].Arguments) == 0 {
				return ""
			}
			seen[t] = true
			t = types[t].Arguments[0]
		}
		if types[t].Representation != nil {
			return types[t].Representation.Model
		}
		return ""
	}
	integer := func(t string) bool {
		return roleOneOf(primitive(t), "signed-integer", "unsigned-integer", "untyped-integer")
	}
	numeric := func(t string) bool {
		return roleOneOf(primitive(t), "signed-integer", "unsigned-integer", "untyped-integer", "float", "complex", "untyped-rational", "untyped-complex")
	}
	signature := func(id string) bool { return types[id].Kind == "signature" }
	block := func(id string) bool { return blocks[id].ID != "" }
	underlying := func(id string) RoleType {
		seen := map[string]bool{}
		for types[id].Kind == "named" && len(types[id].Arguments) > 0 && !seen[id] {
			seen[id] = true
			id = types[id].Arguments[0]
		}
		return types[id]
	}
	switch p := n.Payload.(type) {
	case *RoleParameterPayload:
		e, ok := entries[p.EntryID]
		if !ok || !arity(0, 1) || p.Index < 0 || p.Index >= len(types[e.SignatureIdentity].Parameters) || n.ResultTypes[0] != types[e.SignatureIdentity].Parameters[p.Index] {
			return bad("parameter")
		}
	case *RoleLiteralPayload:
		if !arity(0, 1) || !roleOneOf(p.LiteralKind, "string", "bytes", "integer", "float", "complex", "boolean", "nil") {
			return bad("literal")
		}

		model := primitive(n.ResultTypes[0])
		switch p.LiteralKind {
		case "boolean":
			if model != "bool" || !roleOneOf(p.Value, "true", "false") {
				return bad("boolean literal")
			}
		case "string", "bytes":
			if p.LiteralKind == "string" && model != "byte-string" {
				return bad("string literal type")
			}
			decoded, e := base64.StdEncoding.DecodeString(p.Value)
			if e != nil || base64.StdEncoding.EncodeToString(decoded) != p.Value {
				return bad("byte-preserving literal encoding")
			}
			if p.LiteralKind == "bytes" {
				t := underlying(n.ResultTypes[0])
				if !roleOneOf(t.Kind, "array", "slice") || len(t.Arguments) != 1 {
					return bad("bytes literal type")
				}
				element := underlying(t.Arguments[0]).Representation
				if element == nil || element.Model != "unsigned-integer" || element.BitWidth == nil || *element.BitWidth != 8 || t.Kind == "array" && (t.Length == nil || *t.Length != int64(len(decoded))) {
					return bad("bytes literal layout")
				}
			}
		case "integer":
			v, ok := new(big.Int).SetString(p.Value, 10)
			if !ok || v.String() != p.Value || !integer(n.ResultTypes[0]) {
				return bad("integer literal")
			}
			if model != "untyped-integer" {
				r := underlying(n.ResultTypes[0]).Representation
				if r == nil || r.BitWidth == nil || *r.BitWidth > 64 {
					return bad("integer literal representation")
				}
				bits := *r.BitWidth
				if model == "signed-integer" {
					bound := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
					if v.Cmp(new(big.Int).Neg(new(big.Int).Set(bound))) < 0 || v.Cmp(bound) >= 0 {
						return bad("integer literal overflow")
					}
				} else if v.Sign() < 0 || v.BitLen() > bits {
					return bad("integer literal overflow")
				}
			}
		case "float":
			if _, ok := roleRationalLiteral(p.Value); !ok || !roleOneOf(model, "float", "untyped-rational") {
				return bad("rational literal")
			}
		case "complex":
			parts := strings.Split(p.Value, ";")
			if len(parts) != 2 || !roleOneOf(model, "complex", "untyped-complex") {
				return bad("complex literal")
			}
			for _, v := range parts {
				if _, ok := roleRationalLiteral(v); !ok {
					return bad("complex component")
				}
			}
		case "nil":
			if p.Value != "" || (!roleOneOf(types[n.ResultTypes[0]].Kind, "pointer", "slice", "map", "interface", "signature") && model != "nil") {
				return bad("nil literal")
			}
		}
	case *RoleReferencePayload:
		if !arity(0, 1) || !roleOneOf(p.ReferenceKind, "function", "constant", "immutable-global") || p.Symbol.Name == "" {
			return bad("reference")
		}
	case *RoleUnaryPayload:
		if !arity(1, 1) {
			return bad("unary arity")
		}
		a, r := operands[0], n.ResultTypes[0]
		switch p.Operator {
		case "plus", "minus":
			if !numeric(a) || r != a {
				return bad("unary numeric")
			}
		case "logical-not":
			if primitive(a) != "bool" || r != a {
				return bad("logical-not")
			}
		case "bitwise-not":
			if !integer(a) || r != a {
				return bad("bitwise-not")
			}
		case "address-of":
			if types[r].Kind != "pointer" || len(types[r].Arguments) != 1 || types[r].Arguments[0] != a {
				return bad("address-of")
			}
		case "dereference":
			if types[a].Kind != "pointer" || len(types[a].Arguments) != 1 || types[a].Arguments[0] != r {
				return bad("dereference")
			}
		default:
			return bad("unknown unary operator")
		}
	case *RoleBinaryPayload:
		if !arity(2, 1) {
			return bad("binary arity")
		}
		a, b, r := operands[0], operands[1], n.ResultTypes[0]
		short := p.Operator == "logical-and" || p.Operator == "logical-or"
		if short {
			if p.Evaluation != "short-circuit" || p.RightBlock == nil || !block(*p.RightBlock) || primitive(a) != "bool" || a != b || r != a {
				return bad("short-circuit")
			}
		} else if p.Evaluation != "eager" || p.RightBlock != nil {
			return bad("eager evaluation")
		}
		switch p.Operator {
		case "add":
			if a != b || r != a || (!numeric(a) && primitive(a) != "byte-string") {
				return bad("add")
			}
		case "subtract", "multiply", "divide":
			if a != b || r != a || !numeric(a) {
				return bad("numeric binary")
			}
		case "remainder", "bit-and", "bit-or", "bit-xor", "bit-and-not":
			if a != b || r != a || !integer(a) {
				return bad("integer binary")
			}
		case "shift-left", "shift-right":
			if !integer(a) || !integer(b) || r != a {
				return bad("shift")
			}
		case "equal", "not-equal":
			if a != b || primitive(r) != "bool" || (!numeric(a) && !roleOneOf(primitive(a), "bool", "byte-string")) {
				return bad("equality requires comparable type/lowering proof")
			}
		case "less", "less-equal", "greater", "greater-equal":
			if a != b || primitive(r) != "bool" || (!numeric(a) && primitive(a) != "byte-string") || roleOneOf(primitive(a), "complex", "untyped-complex") {
				return bad("ordered comparison")
			}
		case "logical-and", "logical-or":
		default:
			return bad("unknown binary operator")
		}
	case *RoleAssignPayload:
		switch p.AssignmentKind {
		case "ssa-copy":
			if !arity(1, 1) || operands[0] != n.ResultTypes[0] {
				return bad("copy")
			}
		case "store":
			if !arity(2, 0) || types[operands[0]].Kind != "pointer" || len(types[operands[0]].Arguments) != 1 || types[operands[0]].Arguments[0] != operands[1] {
				return bad("store")
			}
		default:
			return bad("assignment kind")
		}
	case *RoleBranchPayload:
		if !arity(1, 0) || primitive(operands[0]) != "bool" || !block(p.TrueBlock) || !block(p.FalseBlock) {
			return bad("branch")
		}
	case *RoleJumpPayload:
		if len(n.ResultTypes) != 0 || !block(p.TargetBlock) || len(blocks[p.TargetBlock].Parameters) != len(operands) {
			return bad("jump")
		}
	case *RoleLoopPayload:
		if !arity(0, 0) || !block(p.ConditionBlock) || !block(p.BodyBlock) || !block(p.ExitBlock) || (p.PostBlock != nil && !block(*p.PostBlock)) {
			return bad("loop")
		}
	case *RoleReturnPayload:
		if !signature(p.Signature) || len(n.ResultTypes) != 0 || !bytes.Equal(mustJSON(operands), mustJSON(types[p.Signature].Results)) {
			return bad("return signature")
		}
	case *RolePhiPayload:
		if len(n.ResultTypes) != 1 || len(p.Incoming) != len(operands) {
			return bad("phi")
		}
		seen := map[string]bool{}
		for _, in := range p.Incoming {
			if !block(in.PredecessorBlock) || seen[in.PredecessorBlock] || in.OperandIndex < 0 || in.OperandIndex >= len(operands) || operands[in.OperandIndex] != n.ResultTypes[0] {
				return bad("phi predecessor")
			}
			seen[in.PredecessorBlock] = true
		}
	case *RoleCallPayload:
		if !signature(p.Signature) || !roleOneOf(p.VariadicMode, "fixed", "expanded") {
			return bad("call signature")
		}
		args := operands
		if p.CallKind == "function-value" {
			if p.Callee != nil || len(args) == 0 {
				return bad("function value")
			}
			args = args[1:]
		} else if p.CallKind != "direct" || p.Callee == nil || p.Callee.Signature != p.Signature {
			return bad("callee")
		}
		if p.VariadicMode != "fixed" || types[p.Signature].Variadic {
			return bad("variadic lowering needs full call proof")
		}
		if !bytes.Equal(mustJSON(args), mustJSON(types[p.Signature].Parameters)) || !bytes.Equal(mustJSON(n.ResultTypes), mustJSON(types[p.Signature].Results)) {
			return bad("call type binding")
		}
	case *RoleFieldPayload:
		if !arity(1, 1) || len(p.FieldPath) == 0 || !roleOneOf(p.Access, "value", "address") {
			return bad("field access")
		}
		t := underlying(operands[0])
		if p.Access == "address" {
			if t.Kind != "pointer" || len(t.Arguments) != 1 {
				return bad("address base")
			}
			t = underlying(t.Arguments[0])
		}
		var result string
		for _, name := range p.FieldPath {
			if t.Kind != "struct" {
				return bad("field source type")
			}
			result = ""
			for _, f := range t.Fields {
				if f.Name == name {
					if result != "" {
						return bad("ambiguous field")
					}
					result = f.TypeID
				}
			}
			if result == "" {
				return bad("missing field")
			}
			t = underlying(result)
		}
		if p.Access == "value" {
			if n.ResultTypes[0] != result {
				return bad("field result")
			}
		} else {
			r := underlying(n.ResultTypes[0])
			if r.Kind != "pointer" || len(r.Arguments) != 1 || r.Arguments[0] != result {
				return bad("field address result")
			}
		}
	case *RoleIndexPayload:
		if len(operands) != 2 || !roleOneOf(p.Access, "value", "address", "map-value", "map-value-present") {
			return bad("index access")
		}
		base := underlying(operands[0])
		kind := base.Kind
		if primitive(operands[0]) == "byte-string" {
			kind = "string"
		}
		if kind == "pointer" && len(base.Arguments) == 1 {
			base = underlying(base.Arguments[0])
			kind = "pointer-array"
			if base.Kind != "array" {
				return bad("index pointer")
			}
		}
		if kind != p.ContainerKind {
			return bad("index container")
		}
		var element string
		if kind == "map" {
			if !roleOneOf(p.Access, "map-value", "map-value-present") || len(base.Arguments) != 2 || base.Arguments[0] != operands[1] {
				return bad("map index")
			}
			element = base.Arguments[1]
		} else {
			if !integer(operands[1]) || !roleOneOf(kind, "array", "pointer-array", "slice", "string") {
				return bad("index type")
			}
			if kind != "string" {
				if len(base.Arguments) != 1 {
					return bad("index element")
				}
				element = base.Arguments[0]
			}
			if !roleOneOf(p.Access, "value", "address") {
				return bad("index form")
			}
		}
		count := 1
		if p.Access == "map-value-present" {
			count = 2
		}
		if len(n.ResultTypes) != count {
			return bad("index result count")
		}
		if count == 2 && primitive(n.ResultTypes[1]) != "bool" {
			return bad("map presence type")
		}
		if p.Access == "address" {
			r := underlying(n.ResultTypes[0])
			if kind == "string" || r.Kind != "pointer" || len(r.Arguments) != 1 || r.Arguments[0] != element {
				return bad("index address")
			}
		} else if kind == "string" {
			r := types[n.ResultTypes[0]].Representation
			if r == nil || r.Model != "unsigned-integer" || r.BitWidth == nil || *r.BitWidth != 8 {
				return bad("string byte index")
			}
		} else if n.ResultTypes[0] != element {
			return bad("index value result")
		}
	case *RoleSlicePayload:
		count := 1
		for _, yes := range []bool{p.HasLow, p.HasHigh, p.HasMax} {
			if yes {
				count++
			}
		}
		if !arity(count, 1) || !roleOneOf(p.Form, "two-index", "three-index") || (p.Form == "three-index") != p.HasMax {
			return bad("slice bounds")
		}
		for _, t := range operands[1:] {
			if !integer(t) {
				return bad("slice index type")
			}
		}
		b := underlying(operands[0])
		r := underlying(n.ResultTypes[0])
		if primitive(operands[0]) == "byte-string" {
			if p.HasMax || n.ResultTypes[0] != operands[0] {
				return bad("string slice")
			}
		} else {
			if b.Kind == "pointer" && len(b.Arguments) == 1 {
				b = underlying(b.Arguments[0])
				if b.Kind != "array" {
					return bad("slice pointer")
				}
			}
			if !roleOneOf(b.Kind, "array", "slice") || r.Kind != "slice" || len(b.Arguments) != 1 || len(r.Arguments) != 1 || b.Arguments[0] != r.Arguments[0] {
				return bad("slice result type")
			}
		}
	case *RoleBuiltinPayload:
		if p.ContractVersion != 1 || p.VariadicMode != "fixed" {
			return bad("unknown primitive contract version")
		}
		switch p.ContractID {
		case "go/new-local":
			if !arity(0, 1) || len(p.TypeArguments) != 1 {
				return bad("new-local signature")
			}
			r := underlying(n.ResultTypes[0])
			if r.Kind != "pointer" || len(r.Arguments) != 1 || r.Arguments[0] != p.TypeArguments[0] {
				return bad("new-local result")
			}
		case "go/interface-box":
			if !arity(1, 1) || len(p.TypeArguments) != 1 || p.TypeArguments[0] != operands[0] || underlying(n.ResultTypes[0]).Kind != "interface" {
				return bad("interface boxing source/target types")
			}
		default:
			return bad("unmodelled primitive intrinsic")
		}
	case *RoleMethodCallPayload:
		if !signature(p.Signature) || p.Method.Signature != p.Signature || len(p.TypeArguments) != 0 || p.VariadicMode != "fixed" || types[p.Signature].Variadic || !roleOneOf(p.Dispatch.Kind, "static", "closed-interface") || len(p.Dispatch.Targets) != 1 || !bytes.Equal(mustJSON(p.Method), mustJSON(p.Dispatch.Targets[0])) || len(operands) == 0 || p.Dispatch.ReceiverType != operands[0] || !bytes.Equal(mustJSON(operands), mustJSON(types[p.Signature].Parameters)) || !bytes.Equal(mustJSON(n.ResultTypes), mustJSON(types[p.Signature].Results)) {
			return bad("method source/receiver/dispatch signature")
		}
	// These operations require a fixed lowering/effect contract beyond the
	// currently accepted source subset; wire completeness is not such a proof.
	case *RoleConstructPayload, *RoleRangePayload, *RoleDeferPayload:
		return bad("source-owned lowering/effect proof required")
	default:
		return bad("unknown payload")
	}
	return nil
}

func roleRationalLiteral(s string) (*big.Rat, bool) {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, false
	}
	canonical := r.Num().String() + "/" + r.Denom().String()
	return r, canonical == s
}
