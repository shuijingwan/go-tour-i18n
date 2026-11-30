package i18n

import (
	"reflect"
	"strings"
)

// A typed output root cannot claim an unrelated value hash (for example an
// int64 SSA result relabelled as a complete context/decoder object). This checks
// the schema-owned semantic value against the complete resolved output type;
// source/def-use verification remains a separate mandatory proof.
func roleValueMatchesType(code RoleCodeCore, id string, value any) error {
	types := map[string]RoleType{}
	for _, t := range code.Types {
		types[t.ID] = t
	}
	if err := roleValueStaticType(types, id, reflect.TypeOf(value)); err != nil {
		return err
	}
	var check func(string, reflect.Value, int) error
	check = func(id string, v reflect.Value, depth int) error {
		if depth > 256 {
			return roleIRError("output value/type depth bound")
		}
		t, ok := types[id]
		if !ok {
			return roleIRError("output type absent")
		}
		if t.Kind == "named" {
			if len(t.Arguments) < 1 {
				return roleIRError("named output underlying type")
			}
			return check(t.Arguments[0], v, depth+1)
		}
		for v.IsValid() && (v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer) {
			if v.IsNil() {
				if roleOneOf(t.Kind, "pointer", "slice", "map", "interface", "signature") {
					return nil
				}
				return roleIRError("nil typed output")
			}
			v = v.Elem()
		}
		if t.Kind == "pointer" {
			if len(t.Arguments) != 1 {
				return roleIRError("output pointer type")
			}
			return check(t.Arguments[0], v, depth+1)
		}
		if !v.IsValid() {
			return roleIRError("missing typed output value")
		}
		switch t.Kind {
		case "primitive":
			if t.Representation == nil {
				return roleIRError("output primitive representation")
			}
			model := t.Representation.Model
			if model == "bool" && v.Kind() == reflect.Bool || model == "byte-string" && v.Kind() == reflect.String {
				return nil
			}
			if model == "signed-integer" && (v.Kind() >= reflect.Int && v.Kind() <= reflect.Int64) {
				if t.Representation.BitWidth == nil {
					return roleIRError("output integer width")
				}
				bits := *t.Representation.BitWidth
				n := v.Int()
				if bits == 64 || bits > 0 && bits < 64 && n >= -(int64(1)<<(bits-1)) && n <= (int64(1)<<(bits-1))-1 {
					return nil
				}
			}
			if model == "unsigned-integer" && (v.Kind() >= reflect.Uint && v.Kind() <= reflect.Uint64) {
				if t.Representation.BitWidth == nil {
					return roleIRError("output unsigned width")
				}
				bits := *t.Representation.BitWidth
				if bits == 64 || bits > 0 && bits < 64 && v.Uint() < uint64(1)<<bits {
					return nil
				}
			}
			if model == "float" && (v.Kind() == reflect.Float32 || v.Kind() == reflect.Float64) {
				return nil
			}
			return roleIRError("typed root scalar/value mismatch")
		case "array", "slice":
			if !roleOneOf(v.Kind().String(), "slice", "array") || len(t.Arguments) != 1 {
				return roleIRError("typed output sequence mismatch")
			}
			if t.Kind == "array" && (t.Length == nil || int64(v.Len()) != *t.Length) {
				return roleIRError("typed output array length")
			}
			for i := 0; i < v.Len(); i++ {
				if err := check(t.Arguments[0], v.Index(i), depth+1); err != nil {
					return err
				}
			}
			return nil
		case "struct":
			if v.Kind() != reflect.Struct {
				return roleIRError("typed root object/value mismatch")
			}
			fields := map[string]reflect.Value{}
			for i := 0; i < v.NumField(); i++ {
				f := v.Type().Field(i)
				if f.PkgPath != "" {
					continue
				}
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "-" {
					continue
				}
				if name == "" {
					name = f.Name
				}
				if f.Anonymous {
					return roleIRError("unmodelled embedded output value")
				}
				fields[name] = v.Field(i)
			}
			seen := map[string]bool{}
			for _, f := range t.Fields {
				name, _, _ := strings.Cut(reflect.StructTag(f.Tag).Get("json"), ",")
				if name == "-" {
					continue
				}
				if name == "" {
					name = f.Name
				}
				if f.Embedded {
					return roleIRError("unmodelled embedded output type")
				}
				field, exists := fields[name]
				if !exists {
					return roleIRError("output value lacks schema field %s", name)
				}
				seen[name] = true
				if err := check(f.TypeID, field, depth+1); err != nil {
					return err
				}
			}
			if len(seen) != len(fields) {
				return roleIRError("output type omits schema fields")
			}
			return nil
		case "interface":
			// A source-owned codec's interface value needs a matching concrete
			// type in the verified closure; an arbitrary JSON map is not a type.
			if v.Kind() == reflect.Map {
				return roleIRError("untyped map in output root")
			}
			name := v.Type().PkgPath() + "/" + v.Type().Name()
			for _, candidate := range code.Types {
				if candidate.Kind == "named" && candidate.Name == name {
					if err := roleValueStaticType(types, candidate.ID, v.Type()); err != nil {
						return err
					}
					return check(candidate.ID, v, depth+1)
				}
			}
			return roleIRError("output interface has no source-owned concrete type witness")
		default:
			return roleIRError("unmodelled typed output kind %s", t.Kind)
		}
	}
	return check(id, reflect.ValueOf(value), 0)
}

// Inspect the complete static value type before walking its elements. A nil
// pointer or empty inventory is not evidence that its element schema matches.
// The source compiler separately proves methods, effects and actual def-use;
// this check binds the schema owner's typed value, including absent fields.
func roleValueStaticType(graph map[string]RoleType, id string, actual reflect.Type) error {
	type pair struct {
		id     string
		actual reflect.Type
	}
	seen := map[pair]bool{}
	var visit func(string, reflect.Type, int) error
	visit = func(id string, actual reflect.Type, depth int) error {
		if actual == nil || depth > 256 || len(seen) > 200000 {
			return roleIRError("missing/oversized static output type")
		}
		t, ok := graph[id]
		if !ok {
			return roleIRError("static output type absent")
		}
		key := pair{id, actual}
		if seen[key] {
			return nil
		}
		seen[key] = true
		bad := func() error { return roleIRError("complete output schema/type mismatch: %s versus %s", t.Kind, actual) }
		if t.Kind == "named" {
			if len(t.Arguments) == 0 || t.Name != actual.PkgPath()+"/"+actual.Name() {
				return bad()
			}
			return visit(t.Arguments[0], actual, depth+1)
		}
		switch t.Kind {
		case "primitive":
			p := t.Representation
			if p == nil {
				return bad()
			}
			switch p.Model {
			case "bool":
				if actual.Kind() == reflect.Bool {
					return nil
				}
			case "byte-string":
				if actual.Kind() == reflect.String {
					return nil
				}
			case "signed-integer":
				if actual.Kind() >= reflect.Int && actual.Kind() <= reflect.Int64 && p.BitWidth != nil && actual.Bits() == *p.BitWidth {
					return nil
				}
			case "unsigned-integer":
				if actual.Kind() >= reflect.Uint && actual.Kind() <= reflect.Uint64 && p.BitWidth != nil && actual.Bits() == *p.BitWidth {
					return nil
				}
			case "float":
				if (actual.Kind() == reflect.Float32 || actual.Kind() == reflect.Float64) && p.BitWidth != nil && actual.Bits() == *p.BitWidth {
					return nil
				}
			case "complex":
				if (actual.Kind() == reflect.Complex64 || actual.Kind() == reflect.Complex128) && p.BitWidth != nil && actual.Bits() == *p.BitWidth {
					return nil
				}
			}
			return bad()
		case "pointer", "slice", "array":
			k := map[string]reflect.Kind{"pointer": reflect.Pointer, "slice": reflect.Slice, "array": reflect.Array}[t.Kind]
			if actual.Kind() != k || len(t.Arguments) != 1 || t.Kind == "array" && (t.Length == nil || int64(actual.Len()) != *t.Length) {
				return bad()
			}
			return visit(t.Arguments[0], actual.Elem(), depth+1)
		case "map":
			if actual.Kind() != reflect.Map || len(t.Arguments) != 2 {
				return bad()
			}
			if err := visit(t.Arguments[0], actual.Key(), depth+1); err != nil {
				return err
			}
			return visit(t.Arguments[1], actual.Elem(), depth+1)
		case "struct":
			if actual.Kind() != reflect.Struct {
				return bad()
			}
			fields := map[string]reflect.Type{}
			for i := 0; i < actual.NumField(); i++ {
				f := actual.Field(i)
				if f.PkgPath != "" {
					continue
				}
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "-" {
					continue
				}
				if name == "" {
					name = f.Name
				}
				if f.Anonymous || fields[name] != nil {
					return bad()
				}
				fields[name] = f.Type
			}
			used := map[string]bool{}
			for _, f := range t.Fields {
				name, _, _ := strings.Cut(reflect.StructTag(f.Tag).Get("json"), ",")
				if name == "-" {
					continue
				}
				if name == "" {
					name = f.Name
				}
				field := fields[name]
				if f.Embedded || field == nil || used[name] {
					return bad()
				}
				used[name] = true
				if err := visit(f.TypeID, field, depth+1); err != nil {
					return err
				}
			}
			if len(used) != len(fields) {
				return bad()
			}
			return nil
		case "interface":
			if actual.Kind() != reflect.Interface || actual.NumMethod() != len(t.Methods) {
				return bad()
			}
			// Nonempty interface schemas need complete source-owned dispatch and
			// signature evidence, not reflection's exported method subset alone.
			if len(t.Methods) != 0 {
				return roleIRError("nonempty output interface schema needs a closed source witness")
			}
			return nil
		default:
			return bad()
		}
	}
	return visit(id, actual, 0)
}
