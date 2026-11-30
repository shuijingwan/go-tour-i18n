package i18n

import "go/types"

// Each type is described from its own root. Only active recursion is numbered;
// sharing or allocation order in go/types cannot change the semantic identity.
type roleTypeShape struct {
	Kind         string                `json:"kind"`
	Name         string                `json:"name"`
	Arguments    []roleTypeShape       `json:"arguments"`
	Fields       []roleTypeShapeField  `json:"fields"`
	Methods      []roleTypeShapeMethod `json:"methods"`
	Length       *int64                `json:"length"`
	Parameters   []roleTypeShape       `json:"parameters"`
	Results      []roleTypeShape       `json:"results"`
	Variadic     bool                  `json:"variadic"`
	Cycle        *int                  `json:"cycle"`
	MachineWidth *int                  `json:"machine_width"`
}
type roleTypeShapeField struct {
	Name     string        `json:"name"`
	Type     roleTypeShape `json:"type"`
	Tag      string        `json:"tag"`
	Embedded bool          `json:"embedded"`
}
type roleTypeShapeMethod struct {
	Name      string        `json:"name"`
	Signature roleTypeShape `json:"signature"`
}

func roleResolvedTypeIdentity(t types.Type, width int) (string, error) {
	s, e := roleDescribeType(t, map[types.Type]int{}, width)
	if e != nil {
		return "", e
	}
	return sum(mustJSON(s)), nil
}
func roleDescribeType(t types.Type, active map[types.Type]int, width int) (roleTypeShape, error) {
	t = types.Unalias(t)
	r := roleTypeShape{Arguments: []roleTypeShape{}, Fields: []roleTypeShapeField{}, Methods: []roleTypeShapeMethod{}, Parameters: []roleTypeShape{}, Results: []roleTypeShape{}}
	if i, ok := active[t]; ok {
		r.Kind = "recursive-reference"
		r.Cycle = &i
		return r, nil
	}
	if len(active) > 512 {
		return r, roleIRError("type recursion bound")
	}
	active[t] = len(active)
	defer delete(active, t)
	add := func(t types.Type) (roleTypeShape, error) { return roleDescribeType(t, active, width) }
	addArg := func(t types.Type) error {
		v, e := add(t)
		if e == nil {
			r.Arguments = append(r.Arguments, v)
		}
		return e
	}
	switch t := t.(type) {
	case *types.Basic:
		r.Kind = "primitive"
		r.Name = t.Name()
		if t.Kind() == types.Int || t.Kind() == types.Uint {
			if width == 0 {
				return r, roleIRError("historical machine width has no exact build witness")
			}
			r.MachineWidth = &width
		}
	case *types.Pointer:
		r.Kind = "pointer"
		if e := addArg(t.Elem()); e != nil {
			return r, e
		}
	case *types.Array:
		r.Kind = "array"
		n := t.Len()
		r.Length = &n
		if e := addArg(t.Elem()); e != nil {
			return r, e
		}
	case *types.Slice:
		r.Kind = "slice"
		if e := addArg(t.Elem()); e != nil {
			return r, e
		}
	case *types.Map:
		r.Kind = "map"
		if e := addArg(t.Key()); e != nil {
			return r, e
		}
		if e := addArg(t.Elem()); e != nil {
			return r, e
		}
	case *types.Struct:
		r.Kind = "struct"
		for i := 0; i < t.NumFields(); i++ {
			f := t.Field(i)
			v, e := add(f.Type())
			if e != nil {
				return r, e
			}
			r.Fields = append(r.Fields, roleTypeShapeField{f.Name(), v, t.Tag(i), f.Embedded()})
		}
	case *types.Named:
		r.Kind = "named"
		r.Name = t.Obj().Name()
		if t.Obj().Pkg() != nil {
			r.Name = t.Obj().Pkg().Path() + "/" + r.Name
		}
		if e := addArg(t.Underlying()); e != nil {
			return r, e
		}
		for i := 0; i < t.TypeArgs().Len(); i++ {
			if e := addArg(t.TypeArgs().At(i)); e != nil {
				return r, e
			}
		}
		for i := 0; i < t.NumMethods(); i++ {
			m := t.Method(i)
			v, e := add(m.Type())
			if e != nil {
				return r, e
			}
			r.Methods = append(r.Methods, roleTypeShapeMethod{m.Name(), v})
		}
	case *types.Signature:
		r.Kind = "signature"
		r.Variadic = t.Variadic()
		if t.TypeParams() != nil && t.TypeParams().Len() > 0 {
			return r, roleIRError("uninstantiated signature")
		}
		if t.Recv() != nil {
			v, e := add(t.Recv().Type())
			if e != nil {
				return r, e
			}
			r.Parameters = append(r.Parameters, v)
		}
		for _, v := range []struct {
			tuple *types.Tuple
			dst   *[]roleTypeShape
		}{{t.Params(), &r.Parameters}, {t.Results(), &r.Results}} {
			for i := 0; i < v.tuple.Len(); i++ {
				x, e := add(v.tuple.At(i).Type())
				if e != nil {
					return r, e
				}
				*v.dst = append(*v.dst, x)
			}
		}
	case *types.Interface:
		r.Kind = "interface"
		t.Complete()
		if !t.IsMethodSet() {
			return r, roleIRError("unresolved type-set constraint")
		}
		for i := 0; i < t.NumMethods(); i++ {
			m := t.Method(i)
			v, e := add(m.Type())
			if e != nil {
				return r, e
			}
			r.Methods = append(r.Methods, roleTypeShapeMethod{m.Name(), v})
		}
	default:
		return r, roleIRError("unsupported resolved type shape %T", t)
	}
	return r, nil
}
