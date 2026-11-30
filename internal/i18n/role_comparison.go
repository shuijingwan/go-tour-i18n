package i18n

import (
	"bytes"
	"sort"
)

const roleComparisonSchema = "go-learning/derived-transport-role-comparison/v1"

type roleComparisonBridge struct {
	ID      string `json:"id"`
	From    int    `json:"from_producer"`
	To      int    `json:"to_producer"`
	Version int    `json:"rule_version"`
}
type roleChangedRegion struct {
	Kind    string                   `json:"kind"`
	Old     []roleDependencyEndpoint `json:"old_endpoints"`
	Current []roleDependencyEndpoint `json:"current_endpoints"`
}
type roleDeclarationRef struct {
	Projection  RecoveryFileReference `json:"projection"`
	Declaration string                `json:"declaration_id"`
}
type roleChangedBinding struct {
	Old     *roleDeclarationRef `json:"old"`
	Current *roleDeclarationRef `json:"current"`
}
type roleComparisonDelta struct {
	Role        TransportRole        `json:"role_id"`
	OldCode     string               `json:"old_code_identity"`
	CurrentCode string               `json:"current_code_identity"`
	Regions     []roleChangedRegion  `json:"changed_regions"`
	Bindings    []roleChangedBinding `json:"changed_bindings"`
	Disposition string               `json:"disposition"`
}
type roleNonconstructionCheck struct {
	Role     TransportRole         `json:"role_id"`
	Contract string                `json:"contract_id"`
	Version  int                   `json:"contract_version"`
	Proof    RecoveryFileReference `json:"proof_ref"`
	Result   string                `json:"result"`
}
type roleProofCheck struct {
	Status string                `json:"status"`
	Proof  RecoveryFileReference `json:"proof_ref"`
}
type roleRootPath struct {
	Root  string `json:"root_id"`
	Edges []int  `json:"edge_indices"`
}
type roleRegionIntersection struct {
	Region   roleCRegionRef         `json:"region"`
	Endpoint roleDependencyEndpoint `json:"endpoint"`
	Paths    []roleRootPath         `json:"root_paths"`
}
type roleUnitDependencyChange struct {
	OldClosure     string           `json:"old_closure_identity"`
	CurrentClosure string           `json:"current_closure_identity"`
	OldUnit        string           `json:"old_unit_identity"`
	CurrentUnit    string           `json:"current_unit_identity"`
	Explaining     []roleCRegionRef `json:"explaining_regions"`
}
type roleProofDifference struct {
	Kind         string                  `json:"kind"`
	Slot         *RoleSlotKey            `json:"slot"`
	Path         *string                 `json:"logical_dependency_path"`
	Role         *TransportRole          `json:"role_id"`
	OldValue     string                  `json:"old_value_identity"`
	CurrentValue string                  `json:"current_value_identity"`
	Evidence     []RecoveryFileReference `json:"evidence_refs"`
}
type roleExactProofMismatch struct {
	Old         RecoveryFileReference `json:"old_proof"`
	Current     RecoveryFileReference `json:"current_proof"`
	Equal       bool                  `json:"exact_equal"`
	Differences []roleProofDifference `json:"differences"`
}
type roleUnitComparison struct {
	UnitID              string                   `json:"unit_id"`
	Variant             string                   `json:"variant"`
	Old                 roleProofRef             `json:"old_dependency_proof"`
	Current             roleProofRef             `json:"current_dependency_proof"`
	Changed             []roleCRegionRef         `json:"changed_C_regions"`
	OldIntersection     []roleRegionIntersection `json:"old_intersection"`
	CurrentIntersection []roleRegionIntersection `json:"current_intersection"`
	Change              roleUnitDependencyChange `json:"dependency_change"`
	Mismatch            roleExactProofMismatch   `json:"proof_mismatch"`
	Disposition         string                   `json:"unit_disposition"`
	Identity            string                   `json:"identity"`
}
type roleComparison struct {
	Schema            string                     `json:"schema"`
	Extraction        roleUnitExtraction         `json:"extraction_contract"`
	Bridge            roleComparisonBridge       `json:"bridge"`
	Subject           roleProjectionSubject      `json:"subject"`
	OldProjection     RecoveryFileReference      `json:"old_projection"`
	CurrentProjection RecoveryFileReference      `json:"current_projection"`
	Deltas            []roleComparisonDelta      `json:"role_deltas"`
	Units             []roleUnitComparison       `json:"unit_comparisons"`
	Nonconstruction   []roleNonconstructionCheck `json:"nonconstruction_checks"`
	Payload           roleProofCheck             `json:"payload_check"`
	Coverage          roleProofCheck             `json:"coverage_check"`
	Classification    string                     `json:"classification"`
	Identity          string                     `json:"identity"`
}

func roleComparisonIdentity(c roleComparison) string { c.Identity = ""; return sum(mustJSON(c)) }
func roleUnitComparisonIdentity(c roleUnitComparison) string {
	c.Identity = ""
	return sum(mustJSON(c))
}

// Match logical entries and their ordered output dataflow, independently of
// physical file offsets and SSA numbering. Ambiguous sharing/splitting requires
// a separately proved transparent expansion, never a guessed correspondence.
func compareRoleCodeRegions(a, b RoleCodeCore) ([]roleChangedRegion, error) {
	regions := []roleChangedRegion{}
	if err := validateRoleCode(&a); err != nil {
		return nil, err
	}
	if err := validateRoleCode(&b); err != nil {
		return nil, err
	}
	if a.RoleID != b.RoleID {
		return nil, roleIRError("role comparison domain")
	}
	if equalRoleCode(&a, &b) == nil {
		return regions, nil
	}
	if len(a.Entries) != len(b.Entries) {
		return nil, roleIRError("helper refactor needs a common transparent IR")
	}
	an, bn := map[string]RoleIRNode{}, map[string]RoleIRNode{}
	for _, n := range a.Nodes {
		an[n.ID] = n
	}
	for _, n := range b.Nodes {
		bn[n.ID] = n
	}
	am, bm := map[string]string{}, map[string]string{}
	var pair func(RoleOperand, RoleOperand) error
	pair = func(x, y RoleOperand) error {
		old, current := an[x.NodeID], bn[y.NodeID]
		if old.ID == "" || current.ID == "" || x.ResultIndex < 0 || x.ResultIndex >= len(old.ResultTypes) || y.ResultIndex < 0 || y.ResultIndex >= len(current.ResultTypes) {
			return roleIRError("comparison output result missing")
		}
		if mapped, ok := am[old.ID]; ok {
			if mapped != current.ID {
				return roleIRError("ambiguous old node correspondence")
			}
			return nil
		}
		if mapped, ok := bm[current.ID]; ok && mapped != old.ID {
			return roleIRError("ambiguous current node correspondence")
		}
		am[old.ID] = current.ID
		bm[current.ID] = old.ID
		if old.Kind != current.Kind {
			if roleOneOf(old.Kind, "call", "method-call") || roleOneOf(current.Kind, "call", "method-call") {
				return roleIRError("unproved helper expansion/refactor")
			}
			regions = append(regions, roleChangedRegion{"node-payload", []roleDependencyEndpoint{roleNodeEndpoint(a.RoleID, old, x.ResultIndex)}, []roleDependencyEndpoint{roleNodeEndpoint(b.RoleID, current, y.ResultIndex)}})
			return nil
		}
		if !bytes.Equal(mustJSON(old.Payload), mustJSON(current.Payload)) || !bytes.Equal(mustJSON(old.ResultTypes), mustJSON(current.ResultTypes)) {
			regions = append(regions, roleChangedRegion{"node-payload", []roleDependencyEndpoint{roleNodeEndpoint(a.RoleID, old, x.ResultIndex)}, []roleDependencyEndpoint{roleNodeEndpoint(b.RoleID, current, y.ResultIndex)}})
		}
		if len(old.Operands) != len(current.Operands) {
			return roleIRError("dependency arity change requires complete region alignment")
		}
		for i := range old.Operands {
			if err := pair(old.Operands[i], current.Operands[i]); err != nil {
				return err
			}
		}
		return nil
	}
	for i, entry := range a.Entries {
		other := b.Entries[i]
		if entry.EntryID != other.EntryID || entry.RoleID != other.RoleID || entry.SignatureIdentity != other.SignatureIdentity || len(entry.OutputPorts) != len(other.OutputPorts) {
			return nil, roleIRError("entry/type bridge incomplete")
		}
		returns := func(code RoleCodeCore, nodes map[string]RoleIRNode) []RoleIRNode {
			r := []RoleIRNode{}
			for _, block := range code.Blocks {
				n := nodes[block.Terminator]
				if n.Kind == "return" && roleNodeActivation(code, n.ID) == entry.EntryID {
					r = append(r, n)
				}
			}
			return r
		}
		old, new := returns(a, an), returns(b, bn)
		if len(old) != 1 || len(new) != 1 || len(old[0].Operands) != len(new[0].Operands) {
			return nil, roleIRError("CFG/output alignment requires a complete control witness")
		}
		for j := range old[0].Operands {
			if err := pair(old[0].Operands[j], new[0].Operands[j]); err != nil {
				return nil, err
			}
		}
	}
	// All code changes must be accounted for, including control, alias/effects,
	// unused declarations and types. The first accepted comparison subset has
	// identical topology/types/ports and uniquely aligned payload replacements.
	if !bytes.Equal(mustJSON(a.Types), mustJSON(b.Types)) || !bytes.Equal(mustJSON(a.Ports), mustJSON(b.Ports)) || !bytes.Equal(mustJSON(a.IntrinsicContracts), mustJSON(b.IntrinsicContracts)) {
		return nil, roleIRError("type/port/intrinsic change not fully aligned")
	}
	if len(a.Nodes) != len(b.Nodes) || !bytes.Equal(mustJSON(a.Blocks), mustJSON(b.Blocks)) || !bytes.Equal(mustJSON(a.Edges), mustJSON(b.Edges)) {
		return nil, roleIRError("control/data/alias topology change not fully explained")
	}
	for _, old := range a.Nodes {
		current := bn[old.ID]
		if current.ID == "" {
			return nil, roleIRError("node alignment incomplete")
		}
		if !bytes.Equal(mustJSON(old), mustJSON(current)) && am[old.ID] != current.ID {
			return nil, roleIRError("changed node outside proven output alignment")
		}
	}
	return regions, nil
}

// This exact finite subgraph contains all dependency paths to a root, including
// SCC edges. It does not sample a trace or enumerate unbounded walks.
func intersectRoleUnitRegions(proof *roleUnitDependencyProof, role TransportRole, regionIndex int, region roleChangedRegion, old bool) []roleRegionIntersection {
	endpoints := region.Current
	if old {
		endpoints = region.Old
	}
	present := map[string]bool{}
	for _, b := range proof.Bindings {
		present[roleEndpointIdentity(b.Global)] = true
	}
	out := []roleRegionIntersection{}
	for _, endpoint := range endpoints {
		if !present[roleEndpointIdentity(endpoint)] {
			continue
		}
		paths := []roleRootPath{}
		forward, back := map[string][]int{}, map[string][]int{}
		for i, e := range proof.Edges {
			a, b := roleEndpointIdentity(e.Source), roleEndpointIdentity(e.Target)
			forward[a] = append(forward[a], i)
			back[b] = append(back[b], i)
		}
		start := roleEndpointIdentity(endpoint)
		canReach := map[string]bool{}
		var walk func(string)
		walk = func(n string) {
			if canReach[n] {
				return
			}
			canReach[n] = true
			for _, i := range forward[n] {
				walk(roleEndpointIdentity(proof.Edges[i].Target))
			}
		}
		walk(start)
		for _, root := range proof.Roots {
			r := roleEndpointIdentity(roleEndpoint(&roleDependencyRoot{root.ID}))
			if !canReach[r] {
				continue
			}
			toRoot := map[string]bool{}
			var reverse func(string)
			reverse = func(n string) {
				if toRoot[n] {
					return
				}
				toRoot[n] = true
				for _, i := range back[n] {
					reverse(roleEndpointIdentity(proof.Edges[i].Source))
				}
			}
			reverse(r)
			indices := []int{}
			for i, e := range proof.Edges {
				if canReach[roleEndpointIdentity(e.Source)] && toRoot[roleEndpointIdentity(e.Target)] {
					indices = append(indices, i)
				}
			}
			paths = append(paths, roleRootPath{root.ID, indices})
		}
		if len(paths) > 0 {
			out = append(out, roleRegionIntersection{roleCRegionRef{role, regionIndex}, endpoint, paths})
		}
	}
	return out
}

func compareRoleUnit(old, current *roleUnitDependencyProof, oldRef, currentRef RecoveryFileReference, deltas []roleComparisonDelta, mismatch roleExactProofMismatch) (*roleUnitComparison, error) {
	if old == nil || current == nil || old.Schema != roleUnitDependencySchema || current.Schema != roleUnitDependencySchema || old.Identity != roleUnitProofIdentity(*old) || current.Identity != roleUnitProofIdentity(*current) || old.Unit != current.Unit || old.Variant != current.Variant || !bytes.Equal(mustJSON(old.Subject), mustJSON(current.Subject)) || old.Extraction != current.Extraction {
		return nil, roleIRError("Unit comparison domain/version/proof mismatch")
	}
	if oldRef.SHA256 != sum(mustJSON(old)) || currentRef.SHA256 != sum(mustJSON(current)) || oldRef.Size != int64(len(mustJSON(old))) || currentRef.Size != int64(len(mustJSON(current))) {
		return nil, roleIRError("Unit comparison exact proof refs")
	}
	if !validRecoveryFileReference(mismatch.Old) || !validRecoveryFileReference(mismatch.Current) || mismatch.Equal != (mismatch.Old.SHA256 == mismatch.Current.SHA256 && mismatch.Old.Size == mismatch.Current.Size) || mismatch.Differences == nil || mismatch.Equal && len(mismatch.Differences) != 0 {
		return nil, roleIRError("exact mismatch physical refs/typed differences disagree")
	}
	c := &roleUnitComparison{UnitID: old.Unit.ID, Variant: old.Variant, Old: roleProofRef{oldRef, old.Identity}, Current: roleProofRef{currentRef, current.Identity}, Changed: []roleCRegionRef{}, OldIntersection: []roleRegionIntersection{}, CurrentIntersection: []roleRegionIntersection{}, Change: roleUnitDependencyChange{old.ClosureIdentity, current.ClosureIdentity, old.UnitConstructionIdentity, current.UnitConstructionIdentity, []roleCRegionRef{}}, Mismatch: mismatch, Disposition: "current"}
	for _, delta := range deltas {
		if delta.Role != RoleConstructionContext && delta.Role != RoleConstructionCodec {
			continue
		}
		for i, region := range delta.Regions {
			a, b := intersectRoleUnitRegions(old, delta.Role, i, region, true), intersectRoleUnitRegions(current, delta.Role, i, region, false)
			if len(a)+len(b) == 0 {
				continue
			}
			ref := roleCRegionRef{delta.Role, i}
			c.Changed = append(c.Changed, ref)
			c.OldIntersection = append(c.OldIntersection, a...)
			c.CurrentIntersection = append(c.CurrentIntersection, b...)
			c.Change.Explaining = append(c.Change.Explaining, ref)
		}
	}
	semanticChanged := old.UnitConstructionIdentity != current.UnitConstructionIdentity
	if semanticChanged && len(c.Changed) == 0 {
		return nil, roleIRError("unexplained Unit construction/dependency change")
	}
	if !semanticChanged && len(c.Changed) > 0 {
		return nil, roleIRError("changed C region intersected a semantically unchanged local closure; alignment is not exact")
	}
	if mismatch.Equal {
		if semanticChanged {
			return nil, roleIRError("construction claims changed while installed proof remains exact")
		}
		c.Disposition = "current"
	} else if semanticChanged {
		c.Disposition = "direct-construction-drift"
	} else {
		c.Disposition = "context-only-proof-drift"
	}
	for _, d := range mismatch.Differences {
		if !validSHA256(d.OldValue) || !validSHA256(d.CurrentValue) || d.OldValue == d.CurrentValue || d.Evidence == nil {
			return nil, roleIRError("proof difference lacks exact distinct value identities")
		}
		for _, ref := range d.Evidence {
			if !validRecoveryFileReference(ref) {
				return nil, roleIRError("proof difference evidence ref")
			}
		}
		if d.Kind != "construction-dependency-reference" {
			return nil, roleIRError("Unit mismatch includes unsupported nonconstruction/encoding/payload delta")
		}
		if d.Path == nil || d.Slot != nil || d.Role == nil || (*d.Role != RoleConstructionContext && *d.Role != RoleConstructionCodec) {
			return nil, roleIRError("invalid classified proof difference")
		}
	}
	if !mismatch.Equal && len(mismatch.Differences) == 0 {
		return nil, recoveryTypedBlocker{"ENCODING_ONLY_MISMATCH", "exact mismatch without a classified typed field difference"}
	}
	c.Identity = roleUnitComparisonIdentity(*c)
	return c, nil
}

func directUnitsFromRoleComparison(c *roleComparison) ([]string, error) {
	if c == nil || c.Schema != roleComparisonSchema || c.Identity != roleComparisonIdentity(*c) || c.Classification != "construction-dependency-drift" || c.Payload.Status != "pass" || c.Coverage.Status != "pass" || len(c.Nonconstruction) != 4 {
		return nil, roleIRError("incomplete role comparison")
	}
	for i, r := range []TransportRole{RoleInstalledProof, RoleExecution, RoleEncoding, RoleOrchestration} {
		check := c.Nonconstruction[i]
		if check.Role != r || check.Result != "pass" {
			return nil, roleIRError("non-C compatibility witness missing")
		}
	}
	units := []string{}
	seen := map[string]bool{}
	for _, u := range c.Units {
		if u.Identity != roleUnitComparisonIdentity(u) || seen[u.UnitID] || !validSHA256(u.UnitID) {
			return nil, roleIRError("Unit comparison identity/order")
		}
		seen[u.UnitID] = true
		switch u.Disposition {
		case "direct-construction-drift":
			if u.Mismatch.Equal || len(u.Change.Explaining) == 0 {
				return nil, roleIRError("direct Unit lacks explained region intersection")
			}
			units = append(units, u.UnitID)
		case "current", "context-only-proof-drift":
		default:
			return nil, roleIRError("unclassified Unit comparison")
		}
	}
	return units, nil
}

func roleChangedSourceBindings(a, b *roleProjection, ar, br RecoveryFileReference) (map[TransportRole][]roleChangedBinding, error) {
	key := func(d roleDeclaration) string {
		return d.Symbol.Package + "\x00" + d.Symbol.Receiver + "\x00" + d.Symbol.Name + "\x00" + d.Kind
	}
	am, bm := map[string]roleDeclaration{}, map[string]roleDeclaration{}
	keys := map[string]bool{}
	for _, d := range a.Declarations {
		k := key(d)
		if _, ok := am[k]; ok {
			return nil, roleIRError("ambiguous old declaration")
		}
		am[k] = d
		keys[k] = true
	}
	for _, d := range b.Declarations {
		k := key(d)
		if _, ok := bm[k]; ok {
			return nil, roleIRError("ambiguous current declaration")
		}
		bm[k] = d
		keys[k] = true
	}
	ordered := []string{}
	for k := range keys {
		ordered = append(ordered, k)
	}
	sort.Strings(ordered)
	out := map[TransportRole][]roleChangedBinding{}
	for _, k := range ordered {
		old, oldOK := am[k]
		now, nowOK := bm[k]
		if oldOK && nowOK && old.ASTIdentity == now.ASTIdentity {
			continue
		}
		roles := map[TransportRole]bool{}
		for _, r := range append(append([]TransportRole{}, old.Roles...), now.Roles...) {
			roles[r] = true
		}
		if len(roles) == 0 {
			return nil, roleIRError("unknown changed declaration %s", k)
		}
		hasC, hasNonC := false, false
		for r := range roles {
			if r == RoleConstructionContext || r == RoleConstructionCodec {
				hasC = true
			} else {
				hasNonC = true
			}
		}
		if hasC && hasNonC {
			return nil, roleIRError("inseparable changed shared declaration %s", k)
		}
		binding := roleChangedBinding{}
		if oldOK {
			binding.Old = &roleDeclarationRef{ar, old.ID}
		}
		if nowOK {
			binding.Current = &roleDeclarationRef{br, now.ID}
		}
		for r := range roles {
			out[r] = append(out[r], binding)
		}
	}
	return out, nil
}
