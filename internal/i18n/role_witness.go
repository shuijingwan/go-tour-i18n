package i18n

import "bytes"

const roleWitnessSchema = "go-learning/role-separation-witness/v1"

type roleWitnessRole struct {
	Role TransportRole `json:"role_id"`
	Code string        `json:"code_identity"`
}
type roleWitnessObligation struct {
	Kind   string                  `json:"kind"`
	Nodes  []string                `json:"nodes"`
	Edges  []string                `json:"edges"`
	Ports  []string                `json:"ports"`
	Facts  []RecoveryFileReference `json:"facts"`
	Result string                  `json:"result"`
}
type roleSeparationWitness struct {
	Schema      string                  `json:"schema"`
	Contract    string                  `json:"contract_id"`
	Version     int                     `json:"contract_version"`
	Old         []roleWitnessRole       `json:"old_role"`
	Current     []roleWitnessRole       `json:"current_role"`
	Sources     []roleChangedBinding    `json:"source_bindings"`
	Obligations []roleWitnessObligation `json:"obligations"`
	Identity    string                  `json:"identity"`
}

func roleWitnessIdentity(w roleSeparationWitness) string { w.Identity = ""; return sum(mustJSON(w)) }

// Equality consumes complete, independently reconstructed cores. Source spans,
// declaration hashes or a claimed equality flag cannot substitute for a missing
// semantic payload (notably an operator in an active validation predicate).
func roleEqualityWitness(old, current roleView, sources []roleChangedBinding) (*roleSeparationWitness, error) {
	if old.Role != current.Role || old.CodeIdentity != old.Code.Identity || current.CodeIdentity != current.Code.Identity {
		return nil, roleIRError("equality witness role/code binding")
	}
	if err := equalRoleCode(&old.Code, &current.Code); err != nil {
		return nil, err
	}
	w := &roleSeparationWitness{Schema: roleWitnessSchema, Contract: "role-ir-equality/v1", Version: 1, Old: []roleWitnessRole{{old.Role, old.CodeIdentity}}, Current: []roleWitnessRole{{current.Role, current.CodeIdentity}}, Sources: append([]roleChangedBinding{}, sources...), Obligations: []roleWitnessObligation{}}
	o := roleWitnessObligation{Kind: "closed-ir-equal", Nodes: []string{}, Edges: []string{}, Ports: []string{}, Facts: []RecoveryFileReference{}, Result: "pass"}
	for _, n := range old.Code.Nodes {
		o.Nodes = append(o.Nodes, n.ID)
	}
	for _, e := range old.Code.Edges {
		o.Edges = append(o.Edges, sum(mustJSON(e)))
	}
	for _, p := range old.Code.Ports {
		o.Ports = append(o.Ports, p.ID)
	}
	w.Obligations = append(w.Obligations, o)
	w.Identity = roleWitnessIdentity(*w)
	return w, nil
}

func verifyRoleEqualityWitness(old, current roleView, sources []roleChangedBinding, b []byte) (*roleSeparationWitness, error) {
	var declared roleSeparationWitness
	if err := decodeRoleSuccessorWire(b, &declared); err != nil {
		return nil, err
	}
	fresh, err := roleEqualityWitness(old, current, sources)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(fresh), mustJSON(declared)) {
		return nil, roleIRError("equality witness independent reconstruction failed")
	}
	return fresh, nil
}

// These two witnesses do not assert that arbitrary bytes are compatible. They
// compare the strict source-owned typed recipe and the full projection coverage
// already reconstructed by the source compiler. All physical evidence remains
// bound separately, including unchanged reachable and unreachable declarations.
func rolePayloadWitness(old, current *DerivedTransportConstruction, a, b *roleProjection) (*roleSeparationWitness, error) {
	if old == nil || current == nil || old.Identity != derivedConstructionIdentity(*old) || current.Identity != derivedConstructionIdentity(*current) || a == nil || b == nil || a.Subject.SemanticContext != sum(mustJSON(old.SemanticContext)) || b.Subject.SemanticContext != sum(mustJSON(current.SemanticContext)) || !bytes.Equal(mustJSON(old.SemanticContext), mustJSON(current.SemanticContext)) || !bytes.Equal(mustJSON(old.Decoders), mustJSON(current.Decoders)) {
		return nil, roleIRError("complete typed construction equality failed")
	}
	w := &roleSeparationWitness{Schema: roleWitnessSchema, Contract: "typed-construction-equality/v1", Version: 1, Old: []roleWitnessRole{}, Current: []roleWitnessRole{}, Sources: []roleChangedBinding{}, Obligations: []roleWitnessObligation{}}
	for i, role := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
		if len(a.Views) != 6 || len(b.Views) != 6 || a.Views[i].Role != role || b.Views[i].Role != role {
			return nil, roleIRError("payload role domain")
		}
		w.Old = append(w.Old, roleWitnessRole{role, a.Views[i].CodeIdentity})
		w.Current = append(w.Current, roleWitnessRole{role, b.Views[i].CodeIdentity})
	}
	for _, kind := range []string{"same-semantic-context", "same-typed-decoder"} {
		w.Obligations = append(w.Obligations, roleWitnessObligation{kind, []string{}, []string{}, []string{}, []RecoveryFileReference{}, "pass"})
	}
	w.Identity = roleWitnessIdentity(*w)
	return w, nil
}

func roleCoverageWitness(a, b *roleProjection, oldRef, currentRef RecoveryFileReference) (*roleSeparationWitness, error) {
	if a == nil || b == nil || a.Identity != roleProjectionIdentity(*a) || b.Identity != roleProjectionIdentity(*b) || len(a.Coverage.Unresolved) != 0 || len(b.Coverage.Unresolved) != 0 || a.Coverage.Identity != roleCoverageIdentity(a.Coverage) || b.Coverage.Identity != roleCoverageIdentity(b.Coverage) {
		return nil, roleIRError("incomplete role coverage")
	}
	sources, err := roleChangedSourceBindings(a, b, oldRef, currentRef)
	if err != nil {
		return nil, err
	}
	w := &roleSeparationWitness{Schema: roleWitnessSchema, Contract: "closed-role-coverage/v1", Version: 1, Old: []roleWitnessRole{}, Current: []roleWitnessRole{}, Sources: []roleChangedBinding{}, Obligations: []roleWitnessObligation{}}
	for i, role := range transportRoleOrder {
		if len(a.Views) != 6 || len(b.Views) != 6 || a.Views[i].Role != role || b.Views[i].Role != role {
			return nil, roleIRError("incomplete coverage role views")
		}
		w.Old = append(w.Old, roleWitnessRole{role, a.Views[i].CodeIdentity})
		w.Current = append(w.Current, roleWitnessRole{role, b.Views[i].CodeIdentity})
		w.Sources = append(w.Sources, sources[role]...)
	}
	for _, kind := range []string{"complete-node-coverage", "complete-dispatch-targets", "separated-shared-regions"} {
		o := roleWitnessObligation{kind, []string{}, []string{}, []string{}, []RecoveryFileReference{oldRef, currentRef}, "pass"}
		for _, p := range []*roleProjection{a, b} {
			for _, view := range p.Views {
				for _, n := range view.Code.Nodes {
					o.Nodes = append(o.Nodes, string(view.Role)+"/"+n.ID)
				}
				for _, e := range view.Code.Edges {
					o.Edges = append(o.Edges, sum(mustJSON(e)))
				}
			}
		}
		w.Obligations = append(w.Obligations, o)
	}
	w.Identity = roleWitnessIdentity(*w)
	return w, nil
}
