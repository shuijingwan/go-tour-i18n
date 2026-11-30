package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const RoleCodeSchema = "go-learning/derived-transport-role-code/v1"
const RoleSemanticsV1 = "go-learning/approved-role-semantics/v1"

type TransportRole string

const (
	RoleConstructionContext TransportRole = "construction-context"
	RoleConstructionCodec   TransportRole = "construction-codec"
	RoleInstalledProof      TransportRole = "installed-proof-validation"
	RoleExecution           TransportRole = "execution-lifecycle-validation"
	RoleEncoding            TransportRole = "artifact-encoding"
	RoleOrchestration       TransportRole = "orchestration"
)

func validTransportRole(r TransportRole) bool {
	switch r {
	case RoleConstructionContext, RoleConstructionCodec, RoleInstalledProof, RoleExecution, RoleEncoding, RoleOrchestration:
		return true
	}
	return false
}

type RoleSymbol struct {
	Package       string   `json:"package"`
	Receiver      string   `json:"receiver"`
	Name          string   `json:"name"`
	Instantiation []string `json:"instantiation"`
	Signature     string   `json:"signature"`
}
type RoleOperand struct {
	NodeID      string `json:"node_id"`
	ResultIndex int    `json:"result_index"`
}
type RoleDispatch struct {
	Kind         string       `json:"kind"`
	ReceiverType string       `json:"receiver_type"`
	Targets      []RoleSymbol `json:"targets"`
}
type RoleActivation struct {
	EntryID     string   `json:"entry_id"`
	CallContext []string `json:"call_context"`
}
type RoleConstructItem struct {
	ItemKind     string  `json:"item_kind"`
	FieldID      *string `json:"field_id"`
	Index        *int64  `json:"index"`
	KeyOperand   *int    `json:"key_operand"`
	ValueOperand *int    `json:"value_operand"`
}
type RoleCapture struct {
	Symbol       RoleSymbol `json:"symbol"`
	Mode         string     `json:"mode"`
	OperandIndex int        `json:"operand_index"`
}
type RolePhiIncoming struct {
	PredecessorBlock string `json:"predecessor_block"`
	OperandIndex     int    `json:"operand_index"`
}

// A sealed union: outside this package no arbitrary map/RawMessage can become
// a payload. Raw JSON below is solely a bounded decoding discriminator.
type RoleNodePayload interface{ roleNodeKind() string }

type RoleParameterPayload struct {
	EntryID string `json:"entry_id"`
	Index   int    `json:"index"`
}

func (*RoleParameterPayload) roleNodeKind() string { return "parameter" }

type RoleLiteralPayload struct {
	LiteralKind string `json:"literal_kind"`
	Value       string `json:"value"`
}

func (*RoleLiteralPayload) roleNodeKind() string { return "literal" }

type RoleReferencePayload struct {
	ReferenceKind string     `json:"reference_kind"`
	Symbol        RoleSymbol `json:"symbol"`
}

func (*RoleReferencePayload) roleNodeKind() string { return "reference" }

type RoleFieldPayload struct {
	Access    string   `json:"access"`
	FieldPath []string `json:"field_path"`
}

func (*RoleFieldPayload) roleNodeKind() string { return "field" }

type RoleIndexPayload struct {
	Access        string `json:"access"`
	ContainerKind string `json:"container_kind"`
}

func (*RoleIndexPayload) roleNodeKind() string { return "index" }

type RoleSlicePayload struct {
	Form    string `json:"form"`
	HasLow  bool   `json:"has_low"`
	HasHigh bool   `json:"has_high"`
	HasMax  bool   `json:"has_max"`
}

func (*RoleSlicePayload) roleNodeKind() string { return "slice" }

type RoleConstructPayload struct {
	ConstructionKind string              `json:"construction_kind"`
	ConstructedType  string              `json:"constructed_type"`
	Items            []RoleConstructItem `json:"items"`
	Function         *RoleSymbol         `json:"function"`
	Captures         []RoleCapture       `json:"captures"`
}

func (*RoleConstructPayload) roleNodeKind() string { return "construct" }

type RoleUnaryPayload struct {
	Operator string `json:"operator"`
}

func (*RoleUnaryPayload) roleNodeKind() string { return "unary" }

type RoleBinaryPayload struct {
	Operator   string  `json:"operator"`
	Evaluation string  `json:"evaluation"`
	RightBlock *string `json:"right_block"`
}

func (*RoleBinaryPayload) roleNodeKind() string { return "binary" }

type RoleCallPayload struct {
	CallKind      string      `json:"call_kind"`
	Callee        *RoleSymbol `json:"callee"`
	Signature     string      `json:"signature"`
	TypeArguments []string    `json:"type_arguments"`
	VariadicMode  string      `json:"variadic_mode"`
}

func (*RoleCallPayload) roleNodeKind() string { return "call" }

type RoleMethodCallPayload struct {
	Method        RoleSymbol   `json:"method"`
	Signature     string       `json:"signature"`
	TypeArguments []string     `json:"type_arguments"`
	VariadicMode  string       `json:"variadic_mode"`
	Dispatch      RoleDispatch `json:"dispatch"`
}

func (*RoleMethodCallPayload) roleNodeKind() string { return "method-call" }

type RoleBuiltinPayload struct {
	ContractID      string   `json:"contract_id"`
	ContractVersion int      `json:"contract_version"`
	TypeArguments   []string `json:"type_arguments"`
	VariadicMode    string   `json:"variadic_mode"`
}

func (*RoleBuiltinPayload) roleNodeKind() string { return "builtin" }

type RoleAssignPayload struct {
	AssignmentKind string `json:"assignment_kind"`
}

func (*RoleAssignPayload) roleNodeKind() string { return "assign" }

type RolePhiPayload struct {
	Incoming []RolePhiIncoming `json:"incoming"`
}

func (*RolePhiPayload) roleNodeKind() string { return "phi" }

type RoleBranchPayload struct {
	TrueBlock  string `json:"true_block"`
	FalseBlock string `json:"false_block"`
}

func (*RoleBranchPayload) roleNodeKind() string { return "branch" }

type RoleJumpPayload struct {
	TargetBlock string `json:"target_block"`
}

func (*RoleJumpPayload) roleNodeKind() string { return "jump" }

type RoleLoopPayload struct {
	ConditionBlock string  `json:"condition_block"`
	BodyBlock      string  `json:"body_block"`
	PostBlock      *string `json:"post_block"`
	ExitBlock      string  `json:"exit_block"`
}

func (*RoleLoopPayload) roleNodeKind() string { return "loop" }

type RoleRangePayload struct {
	Phase            string `json:"phase"`
	SourceKind       string `json:"source_kind"`
	Order            string `json:"order"`
	IterationBinding string `json:"iteration_binding"`
}

func (*RoleRangePayload) roleNodeKind() string { return "range" }

type RoleReturnPayload struct {
	Signature string `json:"signature"`
}

func (*RoleReturnPayload) roleNodeKind() string { return "return" }

type RoleDeferPayload struct {
	CalleeKind    string         `json:"callee_kind"`
	Callee        *RoleSymbol    `json:"callee"`
	Signature     string         `json:"signature"`
	TypeArguments []string       `json:"type_arguments"`
	VariadicMode  string         `json:"variadic_mode"`
	Dispatch      *RoleDispatch  `json:"dispatch"`
	Activation    RoleActivation `json:"activation"`
	Capture       string         `json:"capture"`
	Unwind        string         `json:"unwind"`
}

func (*RoleDeferPayload) roleNodeKind() string { return "defer" }

type RoleIRNode struct {
	ID          string          `json:"id"`
	Kind        string          `json:"kind"`
	ResultTypes []string        `json:"result_types"`
	Operands    []RoleOperand   `json:"operands"`
	Payload     RoleNodePayload `json:"payload"`
}

func (n *RoleIRNode) UnmarshalJSON(b []byte) error {
	var w struct {
		ID          string          `json:"id"`
		Kind        string          `json:"kind"`
		ResultTypes []string        `json:"result_types"`
		Operands    []RoleOperand   `json:"operands"`
		Payload     json.RawMessage `json:"payload"`
	}
	if err := decodeRoleWire(b, &w); err != nil {
		return err
	}
	var p RoleNodePayload
	switch w.Kind {
	case "parameter":
		p = &RoleParameterPayload{}
	case "literal":
		p = &RoleLiteralPayload{}
	case "reference":
		p = &RoleReferencePayload{}
	case "field":
		p = &RoleFieldPayload{}
	case "index":
		p = &RoleIndexPayload{}
	case "slice":
		p = &RoleSlicePayload{}
	case "construct":
		p = &RoleConstructPayload{}
	case "unary":
		p = &RoleUnaryPayload{}
	case "binary":
		p = &RoleBinaryPayload{}
	case "call":
		p = &RoleCallPayload{}
	case "method-call":
		p = &RoleMethodCallPayload{}
	case "builtin":
		p = &RoleBuiltinPayload{}
	case "assign":
		p = &RoleAssignPayload{}
	case "phi":
		p = &RolePhiPayload{}
	case "branch":
		p = &RoleBranchPayload{}
	case "jump":
		p = &RoleJumpPayload{}
	case "loop":
		p = &RoleLoopPayload{}
	case "range":
		p = &RoleRangePayload{}
	case "return":
		p = &RoleReturnPayload{}
	case "defer":
		p = &RoleDeferPayload{}
	default:
		return roleIRError("unsupported node kind %q", w.Kind)
	}
	if err := decodeRoleWire(w.Payload, p); err != nil {
		return err
	}
	*n = RoleIRNode{w.ID, w.Kind, w.ResultTypes, w.Operands, p}
	return nil
}

func roleIRError(format string, args ...any) error {
	return recoveryTypedBlocker{"UNCLASSIFIED_PROOF_MISMATCH", fmt.Sprintf("role IR: "+format, args...)}
}

// Duplicate/UTF-8 checks precede typed decoding. Required-member checks operate
// on the resulting concrete union member, preserving nullable fields rather
// than interpreting omission as a zero-value operator or result.
func decodeRoleWire(b []byte, out any) error {
	if len(b) > int(TranslationUnitGenerationBundleMaxBytes) {
		return roleIRError("wire exceeds logical bound")
	}
	var raw json.RawMessage
	if err := contentidentity.StrictJSON(b, &raw); err != nil {
		return roleIRError("%v", err)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return roleIRError("%v", err)
	}
	return requireRoleMembers(b, reflect.ValueOf(out).Elem())
}
func requireRoleMembers(b []byte, v reflect.Value) error {
	if v.Type() == reflect.TypeOf(json.RawMessage{}) {
		return nil
	} // private wire dispatcher only
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return roleIRError("null tagged payload")
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Pointer {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return nil
		}
		if v.IsNil() {
			return roleIRError("invalid pointer")
		}
		return requireRoleMembers(b, v.Elem())
	}
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return roleIRError("null required member")
	}
	switch v.Kind() {
	case reflect.Struct:
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(b, &obj); err != nil {
			return err
		}
		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)
			if f.PkgPath != "" {
				continue
			}
			name, options, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			if name == "" {
				name = f.Name
			}
			value, ok := obj[name]
			if !ok {
				// Existing nested v1 types retain their explicitly optional wire
				// fields. New role schema fields never use omitempty.
				if options == "omitempty" {
					continue
				}
				return roleIRError("missing required member %s", name)
			}
			if err := requireRoleMembers(value, v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice:
		var values []json.RawMessage
		if err := json.Unmarshal(b, &values); err != nil {
			return err
		}
		if len(values) != v.Len() {
			return roleIRError("array length mismatch")
		}
		for i := range values {
			if err := requireRoleMembers(values[i], v.Index(i)); err != nil {
				return err
			}
		}
	}
	return nil
}
