package i18n

import (
	"fmt"
	"go/token"
	"sort"
)

// Canonicalize only proved acyclic, single-block, effect-free data helpers.
// Discovery/type checking happened on the complete exact source first. Every
// actual callee remains in c.declarations and every surviving operation keeps
// its original source position. No role annotation grants transparency.
func (c *roleSourceCompiler) expandTransparentHelpers() error {
	code := c.core
	if len(code.Entries) == 0 || len(code.Blocks) != len(code.Entries) || len(code.IntrinsicContracts) != 0 || len(c.externalEdges) != 0 {
		return nil
	}
	nodes := map[string]RoleIRNode{}
	blocks := map[string]RoleBlock{}
	entries := map[string]RoleEntry{}
	for _, entry := range code.Entries {
		entries[entry.EntryID] = entry
	}
	for _, n := range code.Nodes {
		switch p := n.Payload.(type) {
		case *RoleParameterPayload, *RoleLiteralPayload, *RoleReturnPayload:
		case *RoleUnaryPayload:
			if p.Operator == "dereference" || p.Operator == "address-of" {
				return nil
			}
		case *RoleBinaryPayload:
			if p.Evaluation != "eager" {
				return nil
			}
		case *RoleFieldPayload:
			if p.Access != "value" {
				return nil
			}
		case *RoleAssignPayload:
			if p.AssignmentKind != "ssa-copy" {
				return nil
			}
		case *RoleCallPayload:
			if p.CallKind != "direct" || p.Callee == nil || entries[p.Callee.Name].EntryID == "" || len(p.TypeArguments) != 0 || p.VariadicMode != "fixed" {
				return nil
			}
		default:
			return nil
		}
		nodes[n.ID] = n
	}
	for _, edge := range code.Edges {
		if !roleOneOf(edge.Kind, "data", "call") {
			return nil
		}
		for _, effect := range edge.Effects {
			if effect != "pure" {
				return nil
			}
		}
	}
	for _, block := range code.Blocks {
		owner := roleNodeActivation(code, block.Terminator)
		if owner == "" || blocks[owner].ID != "" || len(block.Parameters) != 0 || nodes[block.Terminator].Kind != "return" {
			return nil
		}
		blocks[owner] = block
	}
	root := code.Entries[0]
	if blocks[root.EntryID].ID == "" {
		return roleIRError("transparent root block incomplete")
	}
	out := RoleCodeCore{Schema: code.Schema, RoleID: code.RoleID, SemanticContract: code.SemanticContract, Entries: []RoleEntry{root}, Types: []RoleType{}, Blocks: []RoleBlock{}, Nodes: []RoleIRNode{}, Edges: []RoleEdge{}, Ports: []RolePort{}, IntrinsicContracts: []RoleIntrinsic{}}
	block := RoleBlock{ID: root.EntryID + "/b0", Parameters: []RoleOperand{}, Body: []string{}}
	values := map[RoleOperand]RoleOperand{}
	bindings := map[string]token.Pos{}
	active := map[string]bool{}
	mapOperand := func(old RoleOperand) (RoleOperand, error) {
		next, ok := values[old]
		if !ok {
			return RoleOperand{}, roleIRError("transparent expansion unresolved ordered operand")
		}
		return next, nil
	}
	var expand func(string, []RoleOperand, bool) ([]RoleOperand, error)
	expand = func(entry string, args []RoleOperand, isRoot bool) ([]RoleOperand, error) {
		if active[entry] {
			return nil, roleIRError("recursive transparent expansion")
		}
		active[entry] = true
		defer delete(active, entry)
		b, ok := blocks[entry]
		if !ok {
			return nil, roleIRError("transparent helper block missing")
		}
		for _, id := range b.Body {
			n := nodes[id]
			if p, ok := n.Payload.(*RoleParameterPayload); ok && !isRoot {
				if p.EntryID != entry || p.Index < 0 || p.Index >= len(args) {
					return nil, roleIRError("transparent helper parameter coverage")
				}
				values[RoleOperand{id, 0}] = args[p.Index]
				continue
			}
			operands := []RoleOperand{}
			for _, old := range n.Operands {
				op, err := mapOperand(old)
				if err != nil {
					return nil, err
				}
				operands = append(operands, op)
			}
			if call, ok := n.Payload.(*RoleCallPayload); ok {
				results, err := expand(call.Callee.Name, operands, false)
				if err != nil {
					return nil, err
				}
				if len(results) != len(n.ResultTypes) {
					return nil, roleIRError("transparent call result coverage")
				}
				for i, result := range results {
					values[RoleOperand{id, i}] = result
				}
				continue
			}
			var clone RoleIRNode
			if err := decodeRoleWire(mustJSON(n), &clone); err != nil {
				return nil, err
			}
			clone.ID = fmt.Sprintf("%s/n%d", block.ID, len(block.Body))
			clone.Operands = operands
			if param, ok := clone.Payload.(*RoleParameterPayload); ok {
				if !isRoot || param.EntryID != root.EntryID {
					return nil, roleIRError("transparent parameter activation")
				}
			}
			out.Nodes = append(out.Nodes, clone)
			block.Body = append(block.Body, clone.ID)
			bindings[clone.ID] = c.bindings[id]
			for i := range n.ResultTypes {
				values[RoleOperand{id, i}] = RoleOperand{clone.ID, i}
			}
		}
		ret := nodes[b.Terminator]
		results := []RoleOperand{}
		for _, old := range ret.Operands {
			next, err := mapOperand(old)
			if err != nil {
				return nil, err
			}
			results = append(results, next)
		}
		return results, nil
	}
	results, err := expand(root.EntryID, nil, true)
	if err != nil {
		return err
	}
	ret := RoleIRNode{ID: block.ID + "/return", Kind: "return", ResultTypes: []string{}, Operands: results, Payload: &RoleReturnPayload{root.SignatureIdentity}}
	block.Terminator = ret.ID
	out.Nodes = append(out.Nodes, ret)
	bindings[ret.ID] = c.bindings[blocks[root.EntryID].Terminator]
	out.Blocks = append(out.Blocks, block)
	for _, n := range out.Nodes {
		for _, arg := range n.Operands {
			out.Edges = append(out.Edges, RoleEdge{arg.NodeID, n.ID, "data", "", []RoleSymbol{}, []string{"pure"}})
		}
	}
	for _, port := range code.Ports {
		for _, pid := range root.OutputPorts {
			if port.ID == pid {
				out.Ports = append(out.Ports, port)
			}
		}
	}
	types := map[string]RoleType{}
	for _, t := range code.Types {
		types[t.ID] = t
	}
	used := map[string]bool{}
	var mark func(string) error
	mark = func(id string) error {
		if used[id] {
			return nil
		}
		t, ok := types[id]
		if !ok {
			return roleIRError("transparent type closure incomplete")
		}
		used[id] = true
		refs := append(append(append([]string{}, t.Arguments...), t.Parameters...), t.Results...)
		for _, f := range t.Fields {
			refs = append(refs, f.TypeID)
		}
		for _, m := range t.Methods {
			refs = append(refs, m.SignatureType)
		}
		for _, ref := range refs {
			if err := mark(ref); err != nil {
				return err
			}
		}
		return nil
	}
	if err := mark(root.SignatureIdentity); err != nil {
		return err
	}
	for _, n := range out.Nodes {
		for _, id := range n.ResultTypes {
			if err := mark(id); err != nil {
				return err
			}
		}
	}
	ids := []string{}
	for id := range used {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		out.Types = append(out.Types, types[id])
	}
	out.Identity = roleCodeIdentity(out)
	if err := validateRoleCode(&out); err != nil {
		return err
	}
	c.core, c.bindings = out, bindings
	return nil
}
