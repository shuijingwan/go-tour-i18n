package i18n

import (
	"bytes"
	"fmt"
	"sort"
)

type roleUnitIdentity struct {
	ID             string   `json:"id"`
	Kind           UnitKind `json:"kind"`
	SourceSHA      string   `json:"source_sha256"`
	FormalInputSHA string   `json:"formal_input_sha256"`
}
type roleUnitProducer struct {
	Family            string `json:"family"`
	OriginVersion     int    `json:"origin_contract_version"`
	ComparisonVersion int    `json:"comparison_contract_version"`
}
type roleUnitExtraction struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Policy  string `json:"policy_identity"`
}
type roleProofRef struct {
	Ref      RecoveryFileReference `json:"ref"`
	Identity string                `json:"identity"`
}
type roleSemanticSlot struct {
	Slot  RoleSlotKey             `json:"slot"`
	Type  string                  `json:"type_identity"`
	Value string                  `json:"value_identity"`
	Facts []RecoveryFileReference `json:"fact_refs"`
}
type roleUnitOutputRoot struct {
	ID      string        `json:"id"`
	Kind    string        `json:"kind"`
	UnitID  string        `json:"unit_id"`
	Variant string        `json:"variant"`
	Role    TransportRole `json:"role_id"`
	Entry   string        `json:"entry_id"`
	Port    string        `json:"output_port"`
	Result  RoleOperand   `json:"result"`
	Type    string        `json:"type_identity"`
	Value   string        `json:"value_identity"`
}
type roleProjectionEdgeRef struct {
	Role TransportRole `json:"role_id"`
	Edge string        `json:"edge_id"`
}
type roleUnitDependencyEdge struct {
	Source          roleDependencyEndpoint  `json:"source"`
	Target          roleDependencyEndpoint  `json:"target"`
	Relation        string                  `json:"relation"`
	ProjectionEdges []roleProjectionEdgeRef `json:"projection_edges"`
	Facts           []RecoveryFileReference `json:"fact_refs"`
}
type roleLocalBinding struct {
	Global roleDependencyEndpoint `json:"global_endpoint"`
	Kind   string                 `json:"local_kind"`
	ID     string                 `json:"local_id"`
}
type roleLocalSlot struct {
	Slot  RoleSlotKey `json:"slot"`
	Type  string      `json:"type_identity"`
	Value string      `json:"value_identity"`
}
type roleUnitClosure struct {
	Roots      []roleUnitOutputRoot `json:"roots"`
	Entries    []RoleEntry          `json:"entries"`
	Blocks     []RoleBlock          `json:"blocks"`
	Nodes      []RoleIRNode         `json:"nodes"`
	Edges      []RoleEdge           `json:"edges"`
	Ports      []RolePort           `json:"ports"`
	Slots      []roleLocalSlot      `json:"slots"`
	Types      []RoleType           `json:"types"`
	Intrinsics []RoleIntrinsic      `json:"intrinsics"`
}
type roleUnitDependencyProof struct {
	Schema                   string                   `json:"schema"`
	Side                     string                   `json:"side"`
	Subject                  roleProjectionSubject    `json:"subject"`
	Unit                     roleUnitIdentity         `json:"unit"`
	Variant                  string                   `json:"variant"`
	Producer                 roleUnitProducer         `json:"producer"`
	Extraction               roleUnitExtraction       `json:"extraction"`
	Projection               roleProofRef             `json:"projection"`
	Slots                    []roleSemanticSlot       `json:"semantic_slots"`
	Roots                    []roleUnitOutputRoot     `json:"output_roots"`
	Edges                    []roleUnitDependencyEdge `json:"dependency_edges"`
	Bindings                 []roleLocalBinding       `json:"local_bindings"`
	Closure                  roleUnitClosure          `json:"closure"`
	ClosureIdentity          string                   `json:"closure_identity"`
	UnitConstructionIdentity string                   `json:"unit_construction_identity"`
	Identity                 string                   `json:"identity"`
}

func roleUnitProofIdentity(p roleUnitDependencyProof) string {
	p.Identity = ""
	return sum(mustJSON(p))
}
func roleUnitConstructionIdentity(p *roleUnitDependencyProof) string {
	type output struct {
		Kind  string `json:"kind"`
		Type  string `json:"type_identity"`
		Value string `json:"value_identity"`
	}
	outputs := []output{}
	for _, r := range p.Closure.Roots {
		outputs = append(outputs, output{r.Kind, r.Type, r.Value})
	}
	return sum(mustJSON(struct {
		Schema  string           `json:"schema"`
		Unit    roleUnitIdentity `json:"unit"`
		Variant string           `json:"variant"`
		Slots   []roleLocalSlot  `json:"semantic_slot_values"`
		Outputs []output         `json:"output_values"`
		Closure string           `json:"closure_identity"`
	}{roleUnitDependencySchema, p.Unit, p.Variant, p.Closure.Slots, outputs, p.ClosureIdentity}))
}

func validRoleSlot(s RoleSlotKey, variant string) bool {
	element := roleOneOf(s.Kind, "token", "approved-child", "approved-finding", "rebase-binding", "comment-slot", "comment-binding", "comment-opaque-boundary")
	if element != (s.Ordinal != nil) || (element && *s.Ordinal < 0) {
		return false
	}
	if roleOneOf(s.Kind, "semantic-context", "unit-source", "formal-input", "reviewed-candidate", "protected-baseline", "token-inventory", "token") {
		return true
	}
	switch variant {
	case "approved-interval":
		return roleOneOf(s.Kind, "approved-representation", "approved-namespace", "approved-parent", "approved-children", "approved-child", "approved-findings", "approved-finding", "approved-codec", "approved-provenance")
	case "deterministic-rebase":
		return roleOneOf(s.Kind, "rebase-transport", "rebase-binding")
	case "comment-transport":
		return roleOneOf(s.Kind, "comment-transport", "comment-slot", "comment-binding", "comment-opaque-boundary")
	}
	return false
}

type roleUnitParameter struct {
	Role  TransportRole
	Entry string
	Index int
	Slot  RoleSlotKey
}

// The schema-owned construction reader supplies the exact slot and output
// value bindings. The role graph and every transitive dependency are recomputed
// here; no caller-supplied nodes/edge subset is accepted.
type roleUnitInput struct {
	Projection *roleProjection
	Reference  RecoveryFileReference
	Side       string
	Unit       roleUnitIdentity
	Variant    string
	Slots      []roleSemanticSlot
	Roots      []roleUnitOutputRoot
	Parameters []roleUnitParameter
}

type roleDependencyGraph struct {
	Endpoints map[string]roleDependencyEndpoint
	Incoming  map[string][]int
	Edges     []roleUnitDependencyEdge
}

func newRoleDependencyGraph() *roleDependencyGraph {
	return &roleDependencyGraph{Endpoints: map[string]roleDependencyEndpoint{}, Incoming: map[string][]int{}, Edges: []roleUnitDependencyEdge{}}
}
func (g *roleDependencyGraph) add(a, b roleDependencyEndpoint, relation string, projection []roleProjectionEdgeRef, facts []RecoveryFileReference) {
	ai, bi := roleEndpointIdentity(a), roleEndpointIdentity(b)
	g.Endpoints[ai] = a
	g.Endpoints[bi] = b
	edge := roleUnitDependencyEdge{a, b, relation, projection, facts}
	key := sum(mustJSON(edge))
	for _, i := range g.Incoming[bi] {
		if sum(mustJSON(g.Edges[i])) == key {
			return
		}
	}
	g.Incoming[bi] = append(g.Incoming[bi], len(g.Edges))
	g.Edges = append(g.Edges, edge)
}
func roleNodeEndpoint(role TransportRole, n RoleIRNode, index int) roleDependencyEndpoint {
	var p *int
	if len(n.ResultTypes) > 0 {
		v := index
		p = &v
	}
	return roleEndpoint(&roleDependencyNode{role, n.ID, p})
}
func roleTypeEndpoint(role TransportRole, id string) roleDependencyEndpoint {
	return roleEndpoint(&roleDependencyType{role, id})
}

func buildRoleUnitDependency(in roleUnitInput) (*roleUnitDependencyProof, error) {
	p := in.Projection
	if p == nil || p.Schema != roleProjectionSchema || p.Identity != roleProjectionIdentity(*p) || !validRecoveryFileReference(in.Reference) || in.Reference.SHA256 != sum(mustJSON(p)) || in.Reference.Size != int64(len(mustJSON(p))) || !roleOneOf(in.Side, "old", "current") || !roleOneOf(in.Variant, "ordinary", "deterministic-rebase", "comment-transport", "approved-interval") || !validSHA256(in.Unit.ID) || in.Unit.Kind != UnitKindPage || !validSHA256(in.Unit.SourceSHA) || !validSHA256(in.Unit.FormalInputSHA) {
		return nil, roleIRError("invalid Unit projection/identity/variant")
	}
	if len(in.Roots) != 2 || in.Roots[0].Kind != "context" || in.Roots[1].Kind != "decoder" {
		return nil, roleIRError("two complete output roots required")
	}
	g := newRoleDependencyGraph()
	views := map[TransportRole]RoleCodeCore{}
	nodes := map[TransportRole]map[string]RoleIRNode{}
	slots := map[string]roleSemanticSlot{}
	for _, s := range in.Slots {
		key := sum(mustJSON(s.Slot))
		if !validRoleSlot(s.Slot, in.Variant) || slots[key].Type != "" || s.Type == "" || !validSHA256(s.Value) || s.Facts == nil {
			return nil, roleIRError("invalid/duplicate closed semantic slot")
		}
		for _, r := range s.Facts {
			if !validRecoveryFileReference(r) {
				return nil, roleIRError("slot fact reference")
			}
		}
		slots[key] = s
	}
	for _, v := range p.Views {
		if v.Role != RoleConstructionContext && v.Role != RoleConstructionCodec {
			continue
		}
		if err := validateRoleCode(&v.Code); err != nil {
			return nil, err
		}
		views[v.Role] = v.Code
		nodes[v.Role] = map[string]RoleIRNode{}
		for _, n := range v.Code.Nodes {
			nodes[v.Role][n.ID] = n
		}
	}
	for _, binding := range in.Parameters {
		root := false
		for _, r := range in.Roots {
			root = root || binding.Role == r.Role && binding.Entry == r.Entry
		}
		if !root {
			return nil, roleIRError("external slot cannot override called helper parameter origin")
		}
	}
	for _, role := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
		code, ok := views[role]
		if !ok {
			return nil, roleIRError("missing construction role")
		}
		for _, entry := range code.Entries {
			ep := roleEndpoint(&roleDependencyEntry{role, entry.EntryID})
			g.add(roleTypeEndpoint(role, entry.SignatureIdentity), ep, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
			for _, id := range entry.OutputPorts {
				for _, port := range code.Ports {
					if port.ID != id {
						continue
					}
					pe := roleEndpoint(&roleDependencyPort{role, id})
					g.add(roleTypeEndpoint(role, port.TypeIdentity), pe, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
					g.add(pe, ep, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
				}
			}
		}
		for _, t := range code.Types {
			to := roleTypeEndpoint(role, t.ID)
			refs := append(append(append([]string{}, t.Arguments...), t.Parameters...), t.Results...)
			for _, f := range t.Fields {
				refs = append(refs, f.TypeID)
			}
			for _, m := range t.Methods {
				refs = append(refs, m.SignatureType)
			}
			for _, r := range refs {
				g.add(roleTypeEndpoint(role, r), to, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
			}
		}
		for _, n := range code.Nodes {
			count := len(n.ResultTypes)
			if count == 0 {
				count = 1
			}
			for result := 0; result < count; result++ {
				to := roleNodeEndpoint(role, n, result)
				if primitive, ok := n.Payload.(*RoleBuiltinPayload); ok {
					found := false
					for _, intrinsic := range code.IntrinsicContracts {
						if intrinsic.ID != primitive.ContractID || intrinsic.Version != primitive.ContractVersion {
							continue
						}
						if found {
							return nil, roleIRError("ambiguous intrinsic dependency binding")
						}
						found = true
						endpoint := roleEndpoint(&roleDependencyIntrinsic{role, intrinsic.ID, intrinsic.Version})
						g.add(roleTypeEndpoint(role, intrinsic.Signature), endpoint, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
						g.add(endpoint, to, "intrinsic", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
					}
					if !found {
						return nil, roleIRError("missing intrinsic dependency contract")
					}
					for _, t := range primitive.TypeArguments {
						g.add(roleTypeEndpoint(role, t), to, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
					}
				}
				for _, o := range n.Operands {
					if _, call := n.Payload.(*RoleCallPayload); call {
						arg := nodes[role][o.NodeID]
						if arg.Kind != "parameter" && arg.Kind != "literal" {
							return nil, roleIRError("call argument evaluation effects require a complete proof")
						}
						continue
					}
					g.add(roleNodeEndpoint(role, nodes[role][o.NodeID], o.ResultIndex), to, "data", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
				}
				for _, t := range n.ResultTypes {
					g.add(roleTypeEndpoint(role, t), to, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
				}
				if param, ok := n.Payload.(*RoleParameterPayload); ok {
					g.add(roleEndpoint(&roleDependencyEntry{role, param.EntryID}), to, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
					found := false
					for _, b := range in.Parameters {
						if b.Role == role && b.Entry == param.EntryID && b.Index == param.Index {
							if found {
								return nil, roleIRError("duplicate parameter binding")
							}
							s, ok := slots[sum(mustJSON(b.Slot))]
							if !ok || s.Type != n.ResultTypes[0] {
								return nil, roleIRError("parameter slot type mismatch")
							}
							found = true
							g.add(roleEndpoint(&roleDependencySlot{b.Slot}), to, "slot-binding", []roleProjectionEdgeRef{}, s.Facts)
						}
					}
					for _, r := range in.Roots {
						if r.Role == role && r.Entry == param.EntryID && !found {
							return nil, roleIRError("unprovable complete Unit entry parameter %s/%d", param.EntryID, param.Index)
						}
					}
				}
			}
		}
		for _, edge := range code.Edges {
			// SSA operands preserve exact result indices. Reinterpreting a coarse
			// node edge as every result would pollute unrelated Unit roots.
			if edge.Kind == "data" || edge.Kind == "call" {
				continue
			}
			a, b := nodes[role][edge.From], nodes[role][edge.To]
			if a.ID == "" || b.ID == "" {
				return nil, roleIRError("incomplete role edge")
			}
			if len(a.ResultTypes) > 1 {
				return nil, roleIRError("ambiguous dependency result port")
			}
			relation := edge.Kind
			if !roleOneOf(relation, "control", "alias", "type") {
				return nil, roleIRError("unsupported dependency edge relationship")
			}
			count := len(b.ResultTypes)
			if count == 0 {
				count = 1
			}
			for i := 0; i < count; i++ {
				g.add(roleNodeEndpoint(role, a, 0), roleNodeEndpoint(role, b, i), relation, []roleProjectionEdgeRef{{role, sum(mustJSON(edge))}}, []RecoveryFileReference{})
			}
		}
		for _, n := range code.Nodes {
			var callee *RoleSymbol
			var signature string
			switch call := n.Payload.(type) {
			case *RoleCallPayload:
				callee, signature = call.Callee, call.Signature
			case *RoleMethodCallPayload:
				if len(call.Dispatch.Targets) != 1 {
					return nil, roleIRError("complete singleton method dispatch required")
				}
				callee, signature = &call.Method, call.Signature
			default:
				continue
			}
			if callee == nil {
				return nil, roleIRError("unresolved call dependency")
			}
			for result := range n.ResultTypes {
				g.add(roleTypeEndpoint(role, signature), roleNodeEndpoint(role, n, result), "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
				g.add(roleEndpoint(&roleDependencyEntry{role, callee.Name}), roleNodeEndpoint(role, n, result), "dispatch", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
			}
			for _, param := range code.Nodes {
				binding, ok := param.Payload.(*RoleParameterPayload)
				if !ok || binding.EntryID != callee.Name {
					continue
				}
				if binding.Index >= len(n.Operands) {
					return nil, roleIRError("callee argument binding")
				}
				arg := n.Operands[binding.Index]
				g.add(roleNodeEndpoint(role, nodes[role][arg.NodeID], arg.ResultIndex), roleNodeEndpoint(role, param, 0), "data", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
			}
			for _, block := range code.Blocks {
				ret := nodes[role][block.Terminator]
				if roleNodeActivation(code, ret.ID) != callee.Name {
					continue
				}
				if ret.Kind != "return" {
					return nil, roleIRError("callee control/output merge requires a complete dependency witness")
				}
				if len(ret.Operands) != len(n.ResultTypes) {
					return nil, roleIRError("call return coverage")
				}
				for i, o := range ret.Operands {
					g.add(roleNodeEndpoint(role, nodes[role][o.NodeID], o.ResultIndex), roleNodeEndpoint(role, n, i), "dispatch", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
				}
			}
		}
	}
	for i, r := range in.Roots {
		role := RoleConstructionContext
		if i == 1 {
			role = RoleConstructionCodec
		}
		if r.Role != role || r.UnitID != in.Unit.ID || r.Variant != in.Variant || r.ID != roleOutputRootID(in.Unit.ID, in.Variant, r.Kind) || !validSHA256(r.Value) {
			return nil, roleIRError("root Unit/role/value binding")
		}
		code := views[role]
		node, ok := nodes[role][r.Result.NodeID]
		if !ok || r.Result.ResultIndex < 0 || r.Result.ResultIndex >= len(node.ResultTypes) || node.ResultTypes[r.Result.ResultIndex] != r.Type {
			return nil, roleIRError("root result/type missing")
		}
		entryFound, portFound := false, false
		index := -1
		for _, e := range code.Entries {
			if e.EntryID == r.Entry {
				entryFound = true
				for i, p := range e.OutputPorts {
					if p == r.Port {
						index = i
					}
				}
			}
		}
		for _, port := range code.Ports {
			if port.ID == r.Port && port.TypeIdentity == r.Type {
				portFound = true
			}
		}
		if !entryFound || !portFound || index < 0 {
			return nil, roleIRError("root entry/output port")
		}
		returns := 0
		for _, block := range code.Blocks {
			ret := nodes[role][block.Terminator]
			if roleNodeActivation(code, ret.ID) != r.Entry {
				continue
			}
			if ret.Kind != "return" {
				return nil, roleIRError("Unit control/output merge requires a complete dependency witness")
			}
			returns++
			if index >= len(ret.Operands) || ret.Operands[index] != r.Result {
				return nil, roleIRError("output root must merge every successful return")
			}
		}
		if returns == 0 {
			return nil, roleIRError("output has no return binding")
		}
		port := roleEndpoint(&roleDependencyPort{role, r.Port})
		g.add(roleEndpoint(&roleDependencyEntry{role, r.Entry}), port, "type", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
		g.add(roleNodeEndpoint(role, node, r.Result.ResultIndex), port, "output-binding", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
		g.add(port, roleEndpoint(&roleDependencyRoot{r.ID}), "output-binding", []roleProjectionEdgeRef{}, []RecoveryFileReference{})
	}
	// Least fixed point over all feasible data/control/alias/type/dispatch edges.
	visited := map[string]bool{}
	order := []string{}
	indices := map[int]bool{}
	var visit func(roleDependencyEndpoint)
	visit = func(e roleDependencyEndpoint) {
		id := roleEndpointIdentity(e)
		if visited[id] {
			return
		}
		visited[id] = true
		order = append(order, id)
		for _, i := range g.Incoming[id] {
			indices[i] = true
			visit(g.Edges[i].Source)
		}
	}
	for _, root := range in.Roots {
		visit(roleEndpoint(&roleDependencyRoot{root.ID}))
	}
	for _, id := range order {
		if node, ok := g.Endpoints[id].Payload.(*roleDependencyNode); ok {
			n := nodes[node.Role][node.Node]
			if param, ok := n.Payload.(*RoleParameterPayload); ok {
				has := false
				for _, i := range g.Incoming[id] {
					if g.Edges[i].Relation == "slot-binding" || g.Edges[i].Relation == "data" {
						has = true
					}
				}
				if !has {
					return nil, roleIRError("unprovable Unit parameter %s/%d", param.EntryID, param.Index)
				}
			}
		}
	}
	proof := &roleUnitDependencyProof{Schema: roleUnitDependencySchema, Side: in.Side, Subject: p.Subject, Unit: in.Unit, Variant: in.Variant, Producer: roleUnitProducer{p.Producer.Family, p.Producer.Version, 3}, Extraction: roleUnitExtraction{p.Extraction.ID, p.Extraction.Version, p.Extraction.Policy}, Projection: roleProofRef{in.Reference, p.Identity}, Slots: in.Slots, Roots: in.Roots, Edges: []roleUnitDependencyEdge{}, Bindings: []roleLocalBinding{}}
	for i, e := range g.Edges {
		if indices[i] {
			proof.Edges = append(proof.Edges, e)
		}
	}
	closure, bindings, err := localizeRoleUnit(in, views, nodes, g, order, indices)
	if err != nil {
		return nil, err
	}
	proof.Closure = closure
	proof.Bindings = bindings
	proof.ClosureIdentity = sum(mustJSON(closure))
	proof.UnitConstructionIdentity = roleUnitConstructionIdentity(proof)
	proof.Identity = roleUnitProofIdentity(*proof)
	return proof, nil
}

func roleOutputRootID(unit, variant, kind string) string {
	return sum(mustJSON(struct {
		Unit    string `json:"unit_id"`
		Variant string `json:"variant"`
		Kind    string `json:"kind"`
	}{unit, variant, kind}))
}

func localizeRoleUnit(in roleUnitInput, views map[TransportRole]RoleCodeCore, nodes map[TransportRole]map[string]RoleIRNode, g *roleDependencyGraph, order []string, indices map[int]bool) (roleUnitClosure, []roleLocalBinding, error) {
	cl := roleUnitClosure{Roots: []roleUnitOutputRoot{}, Entries: []RoleEntry{}, Blocks: []RoleBlock{}, Nodes: []RoleIRNode{}, Edges: []RoleEdge{}, Ports: []RolePort{}, Slots: []roleLocalSlot{}, Types: []RoleType{}, Intrinsics: []RoleIntrinsic{}}
	bindings := []roleLocalBinding{}
	ids := map[string]string{}
	nodeMap := map[string]string{}
	typeMap := map[string]string{}
	portMap := map[string]string{}
	entryMap := map[string]string{}
	prefix := func(r TransportRole, s string) string { return string(r) + "\x00" + s }
	for _, key := range order {
		e := g.Endpoints[key]
		kind := map[string]string{"role-node": "node", "role-type": "type", "role-port": "port", "role-entry": "entry", "role-intrinsic": "intrinsic", "semantic-slot": "slot", "unit-root": "root"}[e.Kind]
		if kind == "" {
			return cl, nil, roleIRError("unmodelled local endpoint")
		}
		id := fmt.Sprintf("%s%d", kind, len(ids))
		ids[key] = id
		bindings = append(bindings, roleLocalBinding{e, kind, id})
		switch p := e.Payload.(type) {
		case *roleDependencyNode:
			k := prefix(p.Role, p.Node)
			if nodeMap[k] == "" {
				nodeMap[k] = id
			}
		case *roleDependencyType:
			typeMap[prefix(p.Role, p.Type)] = id
		case *roleDependencyPort:
			portMap[prefix(p.Role, p.Port)] = id
		case *roleDependencyEntry:
			entryMap[prefix(p.Role, p.Entry)] = id
		}
	}
	remapType := func(r TransportRole, id string) (string, error) {
		s := typeMap[prefix(r, id)]
		if s == "" {
			return "", roleIRError("incomplete local type closure")
		}
		return s, nil
	}
	seenNode := map[string]bool{}
	for _, key := range order {
		e := g.Endpoints[key]
		switch p := e.Payload.(type) {
		case *roleDependencyEntry:
			for _, entry := range views[p.Role].Entries {
				if entry.EntryID != p.Entry {
					continue
				}
				var err error
				entry.EntryID = ids[key]
				entry.SignatureIdentity, err = remapType(p.Role, entry.SignatureIdentity)
				if err != nil {
					return cl, nil, err
				}
				entry.OutputPorts = append([]string{}, entry.OutputPorts...)
				for i, pid := range entry.OutputPorts {
					entry.OutputPorts[i] = portMap[prefix(p.Role, pid)]
					if entry.OutputPorts[i] == "" {
						return cl, nil, roleIRError("local entry output port omitted")
					}
				}
				cl.Entries = append(cl.Entries, entry)
			}
		case *roleDependencyIntrinsic:
			// The fixed intrinsic contract name/version has semantic meaning;
			// preserve it while rebinding its complete signature type locally.
			for _, intrinsic := range views[p.Role].IntrinsicContracts {
				if intrinsic.ID != p.Contract || intrinsic.Version != p.Version {
					continue
				}
				var err error
				intrinsic.Signature, err = remapType(p.Role, intrinsic.Signature)
				if err != nil {
					return cl, nil, err
				}
				cl.Intrinsics = append(cl.Intrinsics, intrinsic)
			}
		case *roleDependencyRoot:
			for _, root := range in.Roots {
				if root.ID == p.Root {
					root.ID = ids[key]
					root.Result.NodeID = nodeMap[prefix(root.Role, root.Result.NodeID)]
					root.Port = portMap[prefix(root.Role, root.Port)]
					t, err := remapType(root.Role, root.Type)
					if err != nil {
						return cl, nil, err
					}
					root.Type = t
					root.Entry = entryMap[prefix(root.Role, root.Entry)]
					cl.Roots = append(cl.Roots, root)
				}
			}
		case *roleDependencySlot:
			for _, s := range in.Slots {
				if bytes.Equal(mustJSON(s.Slot), mustJSON(p.Slot)) { // The type is bound by its consuming role parameter; all copies must agree.
					local := ""
					var sourceType *RoleType
					for _, edge := range g.Edges {
						if edge.Relation != "slot-binding" || roleEndpointIdentity(edge.Source) != key {
							continue
						}
						consumer, ok := edge.Target.Payload.(*roleDependencyNode)
						if !ok {
							return cl, nil, roleIRError("slot consumer binding")
						}
						if t := typeMap[prefix(consumer.Role, s.Type)]; t != "" {
							var schema *RoleType
							for _, candidate := range views[consumer.Role].Types {
								if candidate.ID == s.Type {
									copy := candidate
									schema = &copy
									break
								}
							}
							if schema == nil || sourceType != nil && !bytes.Equal(mustJSON(sourceType), mustJSON(schema)) {
								return cl, nil, roleIRError("cross-role slot type correspondence missing")
							}
							if sourceType == nil {
								sourceType = schema
							}
							if local == "" {
								local = t
							}
						}
					}
					if local == "" {
						return cl, nil, roleIRError("slot type absent from closure")
					}
					cl.Slots = append(cl.Slots, roleLocalSlot{s.Slot, local, s.Value})
				}
			}
		case *roleDependencyType:
			t := RoleType{}
			for _, x := range views[p.Role].Types {
				if x.ID == p.Type {
					t = x
					break
				}
			}
			var copied RoleType
			if err := decodeRoleWire(mustJSON(t), &copied); err != nil {
				return cl, nil, err
			}
			t = copied
			t.ID = ids[key]
			var err error
			for i, r := range t.Arguments {
				t.Arguments[i], err = remapType(p.Role, r)
				if err != nil {
					return cl, nil, err
				}
			}
			for i, r := range t.Parameters {
				t.Parameters[i], err = remapType(p.Role, r)
				if err != nil {
					return cl, nil, err
				}
			}
			for i, r := range t.Results {
				t.Results[i], err = remapType(p.Role, r)
				if err != nil {
					return cl, nil, err
				}
			}
			for i := range t.Fields {
				t.Fields[i].TypeID, err = remapType(p.Role, t.Fields[i].TypeID)
				if err != nil {
					return cl, nil, err
				}
			}
			for i := range t.Methods {
				t.Methods[i].SignatureType, err = remapType(p.Role, t.Methods[i].SignatureType)
				if err != nil {
					return cl, nil, err
				}
			}
			cl.Types = append(cl.Types, t)
		case *roleDependencyPort:
			for _, port := range views[p.Role].Ports {
				if port.ID == p.Port {
					port.ID = ids[key]
					t, err := remapType(p.Role, port.TypeIdentity)
					if err != nil {
						return cl, nil, err
					}
					port.TypeIdentity = t
					cl.Ports = append(cl.Ports, port)
				}
			}
		case *roleDependencyNode:
			k := prefix(p.Role, p.Node)
			if seenNode[k] {
				continue
			}
			seenNode[k] = true
			n := nodes[p.Role][p.Node]
			var clone RoleIRNode
			if err := decodeRoleWire(mustJSON(n), &clone); err != nil {
				return cl, nil, err
			}
			n = clone
			n.ID = nodeMap[k]
			for i, t := range n.ResultTypes {
				v, err := remapType(p.Role, t)
				if err != nil {
					return cl, nil, err
				}
				n.ResultTypes[i] = v
			}
			for i, o := range n.Operands {
				v := nodeMap[prefix(p.Role, o.NodeID)]
				if v == "" {
					return cl, nil, roleIRError("local closure omitted operand")
				}
				n.Operands[i].NodeID = v
			}
			switch payload := n.Payload.(type) {
			case *RoleParameterPayload:
				payload.EntryID = entryMap[prefix(p.Role, payload.EntryID)]
				if payload.EntryID == "" {
					return cl, nil, roleIRError("local parameter activation omitted")
				}
			case *RoleCallPayload:
				if payload.Callee == nil {
					return cl, nil, roleIRError("local unresolved callee")
				}
				var err error
				payload.Signature, err = remapType(p.Role, payload.Signature)
				if err != nil {
					return cl, nil, err
				}
				payload.Callee.Name = entryMap[prefix(p.Role, payload.Callee.Name)]
				payload.Callee.Signature = payload.Signature
				if payload.Callee.Name == "" {
					return cl, nil, roleIRError("local called entry omitted")
				}
			case *RoleMethodCallPayload:
				var err error
				payload.Signature, err = remapType(p.Role, payload.Signature)
				if err != nil {
					return cl, nil, err
				}
				payload.Dispatch.ReceiverType, err = remapType(p.Role, payload.Dispatch.ReceiverType)
				if err != nil {
					return cl, nil, err
				}
				payload.Method.Name = entryMap[prefix(p.Role, payload.Method.Name)]
				payload.Method.Signature = payload.Signature
				if payload.Method.Name == "" {
					return cl, nil, roleIRError("local method entry omitted")
				}
				for i := range payload.Dispatch.Targets {
					payload.Dispatch.Targets[i].Name = entryMap[prefix(p.Role, payload.Dispatch.Targets[i].Name)]
					payload.Dispatch.Targets[i].Signature = payload.Signature
					if payload.Dispatch.Targets[i].Name == "" {
						return cl, nil, roleIRError("local method target omitted")
					}
				}
			case *RoleLiteralPayload, *RoleUnaryPayload, *RoleBinaryPayload, *RoleAssignPayload, *RoleFieldPayload, *RoleIndexPayload, *RoleSlicePayload:
			case *RoleBuiltinPayload:
				for i, t := range payload.TypeArguments {
					var err error
					payload.TypeArguments[i], err = remapType(p.Role, t)
					if err != nil {
						return cl, nil, err
					}
				}
			default:
				return cl, nil, roleIRError("local source operation requires complete control/call/type remapping")
			}
			cl.Nodes = append(cl.Nodes, n)
		}
	}
	for i, edge := range g.Edges {
		if !indices[i] {
			continue
		}
		a, b := ids[roleEndpointIdentity(edge.Source)], ids[roleEndpointIdentity(edge.Target)]
		if a == "" || b == "" {
			return cl, nil, roleIRError("local edge omitted endpoint")
		}
		cl.Edges = append(cl.Edges, RoleEdge{From: a, To: b, Kind: edge.Relation, PortID: "", DispatchTargets: []RoleSymbol{}, Effects: []string{}})
	}
	sort.Slice(cl.Edges, func(i, j int) bool { return bytes.Compare(mustJSON(cl.Edges[i]), mustJSON(cl.Edges[j])) < 0 })
	return cl, bindings, nil
}

func verifyRoleUnitDependency(in roleUnitInput, b []byte) (*roleUnitDependencyProof, error) {
	var p roleUnitDependencyProof
	if err := decodeRoleSuccessorWire(b, &p); err != nil {
		return nil, err
	}
	if p.Schema != roleUnitDependencySchema || p.Identity != roleUnitProofIdentity(p) {
		return nil, roleIRError("Unit proof schema/identity")
	}
	fresh, err := buildRoleUnitDependency(in)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(fresh), mustJSON(p)) {
		return nil, roleIRError("Unit dependency closure independently recomputed mismatch")
	}
	return fresh, nil
}
