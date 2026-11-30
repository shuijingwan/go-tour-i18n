package i18n

import "encoding/json"

const roleUnitDependencySchema = "go-learning/derived-transport-unit-dependency/v1"

type roleDependencyPayload interface{ dependencyKind() string }
type roleDependencyNode struct {
	Role  TransportRole `json:"role_id"`
	Node  string        `json:"node_id"`
	Index *int          `json:"result_index"`
}

func (*roleDependencyNode) dependencyKind() string { return "role-node" }

type roleDependencyPort struct {
	Role TransportRole `json:"role_id"`
	Port string        `json:"port_id"`
}

func (*roleDependencyPort) dependencyKind() string { return "role-port" }

type roleDependencyEntry struct {
	Role  TransportRole `json:"role_id"`
	Entry string        `json:"entry_id"`
}

func (*roleDependencyEntry) dependencyKind() string { return "role-entry" }

type roleDependencyType struct {
	Role TransportRole `json:"role_id"`
	Type string        `json:"type_id"`
}

func (*roleDependencyType) dependencyKind() string { return "role-type" }

type roleDependencyIntrinsic struct {
	Role     TransportRole `json:"role_id"`
	Contract string        `json:"contract_id"`
	Version  int           `json:"contract_version"`
}

func (*roleDependencyIntrinsic) dependencyKind() string { return "role-intrinsic" }

type roleDependencyEdge struct {
	Role TransportRole `json:"role_id"`
	Edge string        `json:"edge_id"`
}

func (*roleDependencyEdge) dependencyKind() string { return "role-edge" }

type roleDependencyBlock struct {
	Role  TransportRole `json:"role_id"`
	Block string        `json:"block_id"`
}

func (*roleDependencyBlock) dependencyKind() string { return "role-block" }

type roleDependencySlot struct {
	Slot RoleSlotKey `json:"slot"`
}

func (*roleDependencySlot) dependencyKind() string { return "semantic-slot" }

type roleDependencyRoot struct {
	Root string `json:"root_id"`
}

func (*roleDependencyRoot) dependencyKind() string { return "unit-root" }

type roleDependencyEndpoint struct {
	Kind    string                `json:"kind"`
	Payload roleDependencyPayload `json:"payload"`
}

func (e *roleDependencyEndpoint) UnmarshalJSON(b []byte) error {
	var w struct {
		Kind    string          `json:"kind"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := decodeRoleWire(b, &w); err != nil {
		return err
	}
	var p roleDependencyPayload
	switch w.Kind {
	case "role-node":
		p = &roleDependencyNode{}
	case "role-port":
		p = &roleDependencyPort{}
	case "role-entry":
		p = &roleDependencyEntry{}
	case "role-type":
		p = &roleDependencyType{}
	case "role-intrinsic":
		p = &roleDependencyIntrinsic{}
	case "role-edge":
		p = &roleDependencyEdge{}
	case "role-block":
		p = &roleDependencyBlock{}
	case "semantic-slot":
		p = &roleDependencySlot{}
	case "unit-root":
		p = &roleDependencyRoot{}
	default:
		return roleIRError("unknown dependency endpoint")
	}
	if err := decodeRoleWire(w.Payload, p); err != nil {
		return err
	}
	e.Kind = w.Kind
	e.Payload = p
	return nil
}
func roleEndpoint(p roleDependencyPayload) roleDependencyEndpoint {
	return roleDependencyEndpoint{p.dependencyKind(), p}
}
func roleEndpointIdentity(e roleDependencyEndpoint) string { return sum(mustJSON(e)) }
