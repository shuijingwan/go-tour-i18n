package i18n

// This compiler is intentionally closed-world. In particular it does not use
// importer.Default, packages.Load, the working directory, or export data from a
// locally installed Go distribution to complete a historical source universe.
import (
	"encoding/base64"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ssa"
)

const roleExtractionID = "go-learning/go-role-extraction"
const roleExtractionVersion = 1

type roleSourceFile struct {
	Path    string
	Package string
	Bytes   []byte
}

type roleSourceEntry struct {
	ID      string
	Role    TransportRole
	Package string
	Name    string
}

func (p *roleSourceProgram) entryFunction(entry roleSourceEntry) (*ssa.Function, error) {
	pkg := p.packages[entry.Package]
	if pkg == nil {
		return nil, roleIRError("missing role entry source package")
	}
	receiver, name, method := strings.Cut(entry.Name, ".")
	if !method {
		fn, ok := pkg.ssa.Members[entry.Name].(*ssa.Function)
		if !ok {
			return nil, roleIRError("unresolved role entry function")
		}
		return fn, nil
	}
	if name == "" || strings.Contains(name, ".") {
		return nil, roleIRError("unsupported role entry symbol")
	}
	pointer := strings.HasPrefix(receiver, "*")
	if pointer {
		receiver = strings.TrimPrefix(receiver, "*")
	}
	object, ok := pkg.types.Scope().Lookup(receiver).(*types.TypeName)
	if !ok {
		return nil, roleIRError("unresolved role entry receiver")
	}
	t := types.Unalias(object.Type())
	if pointer {
		t = types.NewPointer(t)
	}
	if types.NewMethodSet(t).Lookup(pkg.types, name) == nil {
		return nil, roleIRError("unresolved source-owned role entry method")
	}
	fn := p.prog.LookupMethod(t, pkg.types, name)
	if fn == nil {
		return nil, roleIRError("unresolved source-owned role entry method")
	}
	return fn, nil
}

type roleCheckedPackage struct {
	files []*ast.File
	info  *types.Info
	types *types.Package
	ssa   *ssa.Package
}

type roleSourceProgram struct {
	fset         *token.FileSet
	packages     map[string]*roleCheckedPackage
	sources      map[string]roleSourceFile
	loading      map[string]bool
	prog         *ssa.Program
	boundaries   map[*ssa.Function]roleSourceEntry
	machineWidth int
	sizes        types.Sizes
}

// roleSourceProgram implements types.Importer only for packages whose exact
// source has already been supplied by the formal source resolver.
func (p *roleSourceProgram) Import(path string) (*types.Package, error) {
	x, err := p.check(path)
	if err != nil {
		return nil, err
	}
	return x.types, nil
}

func newRoleSourceProgram(files []roleSourceFile) (*roleSourceProgram, error) {
	return newRoleSourceProgramWithBuild(files, nil)
}

func newRoleSourceProgramWithBuild(files []roleSourceFile, build *roleBuildContext) (*roleSourceProgram, error) {
	if len(files) == 0 || len(files) > 8192 {
		return nil, roleIRError("source universe bound")
	}
	p := &roleSourceProgram{fset: token.NewFileSet(), packages: map[string]*roleCheckedPackage{}, sources: map[string]roleSourceFile{}, loading: map[string]bool{}}
	p.sizes = types.SizesFor("gc", "amd64")
	if build != nil && build.Language != nil && build.GoOS != nil && build.GoArch != nil {
		if *build.Language != "go1.25" {
			return nil, roleIRError("unsupported frozen language/build contract")
		}
		p.sizes = types.SizesFor("gc", *build.GoArch)
		if p.sizes == nil {
			return nil, roleIRError("unknown frozen architecture")
		}
		p.machineWidth = int(8 * p.sizes.Sizeof(types.Typ[types.Int]))
	}
	total := int64(0)
	for _, f := range files {
		if validateGenerationInstallPath(f.Path) != nil || f.Package == "" || len(f.Bytes) == 0 || p.sources[f.Path].Path != "" {
			return nil, roleIRError("invalid/duplicate source origin")
		}
		if err := verifyRoleFilenameBuild(path.Base(f.Path), build); err != nil {
			return nil, err
		}
		if int64(len(f.Bytes)) > int64(TranslationUnitGenerationBundleMaxBytes)-total {
			return nil, roleIRError("source universe logical byte bound")
		}
		total += int64(len(f.Bytes))
		p.sources[f.Path] = f
	}
	paths := make([]string, 0, len(p.sources))
	for path := range p.sources {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		f := p.sources[path]
		a, err := parser.ParseFile(p.fset, path, f.Bytes, parser.ParseComments|parser.AllErrors)
		if err != nil {
			return nil, roleIRError("source parse %s: %v", path, err)
		}
		for _, g := range a.Comments {
			for _, c := range g.List {
				if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "// +build") || strings.HasPrefix(c.Text, "//line ") || strings.HasPrefix(c.Text, "/*line ") {
					return nil, roleIRError("unproved build/directive fact in %s", path)
				}
			}
		}
		x := p.packages[f.Package]
		if x == nil {
			x = &roleCheckedPackage{}
			p.packages[f.Package] = x
		}
		x.files = append(x.files, a)
	}
	pkgs := make([]string, 0, len(p.packages))
	for path := range p.packages {
		pkgs = append(pkgs, path)
	}
	sort.Strings(pkgs)
	for _, path := range pkgs {
		if _, err := p.check(path); err != nil {
			return nil, err
		}
	}
	p.prog = ssa.NewProgram(p.fset, ssa.SanityCheckFunctions|ssa.InstantiateGenerics)
	created := map[string]bool{}
	var create func(string) error
	create = func(path string) error {
		if created[path] {
			return nil
		}
		x := p.packages[path]
		for _, d := range x.types.Imports() {
			if err := create(d.Path()); err != nil {
				return err
			}
		}
		x.ssa = p.prog.CreatePackage(x.types, x.files, x.info, true)
		created[path] = true
		return nil
	}
	for _, path := range pkgs {
		if err := create(path); err != nil {
			return nil, err
		}
	}
	// Build creates SSA data structures. It never compiles or executes recovered
	// code. Convert any unsupported builder form into a typed failure.
	if err := p.build(); err != nil {
		return nil, err
	}
	return p, nil
}

func verifyRoleFilenameBuild(name string, build *roleBuildContext) error {
	if !strings.HasSuffix(name, ".go") || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || strings.HasSuffix(name, "_test.go") {
		return roleIRError("unproved ignored/test source variant")
	}
	parts := strings.Split(strings.TrimSuffix(name, ".go"), "_")
	if len(parts) < 2 {
		return nil
	}
	last := len(parts) - 1
	arch := ""
	os := ""
	if roleOneOf(parts[last], "386", "amd64", "arm", "arm64", "loong64", "mips", "mipsle", "mips64", "mips64le", "ppc64", "ppc64le", "riscv64", "s390x", "wasm") {
		arch = parts[last]
		last--
	}
	if last > 0 && roleOneOf(parts[last], "aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows") {
		os = parts[last]
	}
	if arch != "" && (build == nil || build.GoArch == nil || *build.GoArch != arch) || os != "" && (build == nil || build.GoOS == nil || *build.GoOS != os) {
		return roleIRError("filename build selection has no exact compatible witness")
	}
	return nil
}

func (p *roleSourceProgram) build() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = roleIRError("unsupported source lowering: %v", r)
		}
	}()
	p.prog.Build()
	return nil
}

func (p *roleSourceProgram) check(path string) (*roleCheckedPackage, error) {
	x := p.packages[path]
	if x == nil {
		return nil, roleIRError("missing exact source-owned package %s", path)
	}
	if x.types != nil {
		return x, nil
	}
	if p.loading[path] {
		return nil, roleIRError("source import cycle")
	}
	p.loading[path] = true
	defer delete(p.loading, path)
	x.info = &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Scopes: map[ast.Node]*types.Scope{}, Instances: map[*ast.Ident]types.Instance{}}
	// Explicit widths are a policy fact of this extraction domain. int/uint/
	// uintptr are rejected below; historical platform defaults cannot leak in.
	cfg := types.Config{Importer: p, GoVersion: "go1.25", Sizes: p.sizes}
	t, err := cfg.Check(path, p.fset, x.files, x.info)
	if err != nil {
		return nil, roleIRError("unresolved source/type dependency %s: %v", path, err)
	}
	x.types = t
	return x, nil
}

type roleSourceCompiler struct {
	p               *roleSourceProgram
	core            RoleCodeCore
	functions       []roleFunctionInstance
	callTargets     map[roleCallSite]string
	resolvedCalls   map[ssa.CallInstruction]*ssa.Function
	invokeReceivers map[ssa.CallInstruction]ssa.Value
	active          map[*ssa.Function]bool
	externalCalls   map[roleCallSite]roleSourceEntry
	externalEdges   []RoleEdge
	values          map[ssa.Value]RoleOperand
	blockIDs        map[*ssa.BasicBlock]string
	typeIDs         map[types.Type]string
	typeReserved    map[string]bool
	nodes           map[string]*RoleIRNode
	role            TransportRole
	// Binding is evidence only and deliberately excluded from RoleCodeCore.
	bindings     map[string]token.Pos
	declarations map[*ssa.Function]bool
	position     token.Pos
}

type roleFunctionInstance struct {
	Function *ssa.Function
	ID       string
}
type roleCallSite struct {
	Context string
	Call    ssa.CallInstruction
}

func (p *roleSourceProgram) extract(entry roleSourceEntry) (*roleSourceCompiler, error) {
	if !validTransportRole(entry.Role) || entry.ID == "" {
		return nil, roleIRError("unknown role entry")
	}
	x := p.packages[entry.Package]
	if x == nil {
		return nil, roleIRError("entry package absent")
	}
	f, err := p.entryFunction(entry)
	if err != nil {
		return nil, err
	}
	c := &roleSourceCompiler{p: p, core: RoleCodeCore{Schema: RoleCodeSchema, RoleID: entry.Role, SemanticContract: RoleSemanticsV1, Entries: []RoleEntry{}, Types: []RoleType{}, Blocks: []RoleBlock{}, Nodes: []RoleIRNode{}, Edges: []RoleEdge{}, Ports: []RolePort{}, IntrinsicContracts: []RoleIntrinsic{}}, callTargets: map[roleCallSite]string{}, resolvedCalls: map[ssa.CallInstruction]*ssa.Function{}, invokeReceivers: map[ssa.CallInstruction]ssa.Value{}, active: map[*ssa.Function]bool{}, externalCalls: map[roleCallSite]roleSourceEntry{}, externalEdges: []RoleEdge{}, values: map[ssa.Value]RoleOperand{}, blockIDs: map[*ssa.BasicBlock]string{}, typeIDs: map[types.Type]string{}, nodes: map[string]*RoleIRNode{}, role: entry.Role, bindings: map[string]token.Pos{}, declarations: map[*ssa.Function]bool{}}
	if err := c.discover(f, entry.ID); err != nil {
		return nil, err
	}
	for _, fn := range c.functions {
		if err := c.lower(fn.Function, fn.ID); err != nil {
			return nil, err
		}
	}
	// Package initialization is part of the dependency world, including imports.
	// This supported subset accepts only the SSA init guard and pure constants;
	// any user-defined initializer/call is a dependency, not an invisible effect.
	checkedInit := map[*ssa.Package]bool{}
	for _, instance := range c.functions {
		fn := instance.Function
		if fn.Pkg != nil {
			if err := c.verifyPackageInitialization(fn.Pkg, checkedInit); err != nil {
				return nil, err
			}
		}
	}
	if err := c.expandTransparentHelpers(); err != nil {
		return nil, err
	}
	c.core.Identity = roleCodeIdentity(c.core)
	if err := validateRoleCode(&c.core); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *roleSourceCompiler) verifyPackageInitialization(pkg *ssa.Package, seen map[*ssa.Package]bool) error {
	if seen[pkg] {
		return nil
	}
	seen[pkg] = true
	for name, m := range pkg.Members {
		if _, ok := m.(*ssa.Global); ok && name != "init$guard" {
			return roleIRError("mutable/global initialization dependency %s", name)
		}
	}
	f := pkg.Func("init")
	if f == nil || f.Synthetic != "package initializer" {
		return roleIRError("unbound package initialization")
	}
	for _, b := range f.Blocks {
		for _, instruction := range b.Instrs {
			switch i := instruction.(type) {
			case *ssa.UnOp:
				g, ok := i.X.(*ssa.Global)
				if !ok || g.Pkg != pkg || g.Name() != "init$guard" || i.Op != token.MUL {
					return roleIRError("unmodelled package init read")
				}
			case *ssa.Store:
				g, ok := i.Addr.(*ssa.Global)
				v, constantValue := i.Val.(*ssa.Const)
				if !ok || g.Pkg != pkg || g.Name() != "init$guard" || !constantValue || v.Value.Kind() != constant.Bool || !constant.BoolVal(v.Value) {
					return roleIRError("unmodelled package init write")
				}
			case *ssa.Call:
				target := i.Common().StaticCallee()
				if target == nil || target.Pkg == nil || target != target.Pkg.Func("init") || c.p.packages[target.Pkg.Pkg.Path()] == nil {
					return roleIRError("unmodelled package init call")
				}
				if err := c.verifyPackageInitialization(target.Pkg, seen); err != nil {
					return err
				}
			case *ssa.If, *ssa.Jump, *ssa.Return, *ssa.DebugRef:
			default:
				return roleIRError("unmodelled package initializer instruction %T", instruction)
			}
		}
	}
	return nil
}

func (c *roleSourceCompiler) discover(f *ssa.Function, id string) error {
	if c.active[f] {
		return roleIRError("recursive call context requires a termination/SCC proof")
	}
	if len(c.functions) >= 20000 || len(f.Blocks) == 0 || f.Pkg == nil || c.p.packages[f.Pkg.Pkg.Path()] == nil {
		return roleIRError("missing source-owned callee %s", f.String())
	}
	if f.Signature.TypeParams() != nil && f.Signature.TypeParams().Len() > 0 {
		return roleIRError("unresolved generic callee")
	}
	if err := c.verifySourceSubset(f); err != nil {
		return err
	}
	c.active[f] = true
	defer delete(c.active, f)
	c.functions = append(c.functions, roleFunctionInstance{f, id})
	c.declarations[f] = true
	for _, b := range f.Blocks {
		for j, i := range b.Instrs {
			if store, ok := i.(*ssa.Store); ok && !roleLocalAddress(store.Addr, map[ssa.Value]bool{}) {
				return roleIRError("write through input/global/shared alias")
			}
			switch i.(type) {
			case *ssa.Go, *ssa.Defer, *ssa.Send, *ssa.Select, *ssa.RunDefers, *ssa.Panic:
				return roleIRError("unmodelled concurrency/unwind effect")
			}
			if call, ok := i.(ssa.CallInstruction); ok {
				common := call.Common()
				if _, ok := common.Value.(*ssa.Builtin); ok {
					continue
				}
				callee := common.StaticCallee()
				if callee == nil && common.IsInvoke() {
					box, ok := common.Value.(*ssa.MakeInterface)
					if !ok {
						return roleIRError("interface dispatch has no closed concrete source witness")
					}
					callee = c.p.prog.LookupMethod(box.X.Type(), common.Method.Pkg(), common.Method.Name())
					c.invokeReceivers[call] = box.X
				}
				if callee == nil {
					return roleIRError("unresolved dynamic dispatch/callback")
				}
				c.resolvedCalls[call] = callee
				if entry, ok := c.p.boundaries[callee]; ok && entry.Role != c.role {
					if c.role == RoleConstructionContext || c.role == RoleConstructionCodec {
						if entry.Role != RoleConstructionContext && entry.Role != RoleConstructionCodec {
							return roleIRError("construction closure reaches %s role boundary", entry.Role)
						}
					} else {
						c.callTargets[roleCallSite{id, call}] = entry.ID
						c.externalCalls[roleCallSite{id, call}] = entry
						continue
					}
				}
				// No role label or helper name is trusted as an effect summary.
				target := fmt.Sprintf("%s/c%d_%d", id, b.Index, j)
				c.callTargets[roleCallSite{id, call}] = target
				if err := c.discover(callee, target); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *roleSourceCompiler) verifySourceSubset(f *ssa.Function) error {
	info := c.p.packages[f.Pkg.Pkg.Path()].info
	var failure error
	positions := map[token.Pos]bool{}
	for _, b := range f.Blocks {
		for _, i := range b.Instrs {
			switch i := i.(type) {
			case *ssa.BinOp:
				positions[i.Pos()] = true
			case *ssa.UnOp:
				positions[i.Pos()] = true
			}
			switch i := i.(type) {
			case *ssa.BinOp:
				if i.Op == token.QUO || i.Op == token.REM {
					k, ok := i.Y.(*ssa.Const)
					if !ok || k.IsNil() || constant.Sign(k.Value) == 0 {
						failure = roleIRError("unproved implicit division failure path")
					}
				}
			case *ssa.UnOp:
				if i.Op == token.MUL && !roleLocalAddress(i.X, map[ssa.Value]bool{}) {
					failure = roleIRError("unproved input pointer nil/alias path")
				}
			case *ssa.FieldAddr:
				if !roleLocalAddress(i.X, map[ssa.Value]bool{}) {
					failure = roleIRError("unproved receiver address/nil path")
				}
			case *ssa.Index, *ssa.IndexAddr, *ssa.Slice:
				failure = roleIRError("bounds/failure proof required for indexed operation")
			}
		}
	}
	// The accepted CFG is acyclic. A loop is not silently truncated or sampled;
	// it needs a termination/iteration proof before this extractor can lower it.
	colors := map[*ssa.BasicBlock]int{}
	var walk func(*ssa.BasicBlock) bool
	walk = func(b *ssa.BasicBlock) bool {
		if colors[b] == 1 {
			return false
		}
		if colors[b] == 2 {
			return true
		}
		colors[b] = 1
		for _, s := range b.Succs {
			if !walk(s) {
				return false
			}
		}
		colors[b] = 2
		return true
	}
	if len(f.Blocks) > 0 && !walk(f.Blocks[0]) {
		return roleIRError("loop termination/iteration binding unproved")
	}
	ast.Inspect(f.Syntax(), func(n ast.Node) bool {
		if failure != nil {
			return false
		}
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if info.Types[n].Value != nil || !positions[n.OpPos] {
				failure = roleIRError("source operator has no complete unfurled semantic lowering")
			}
		case *ast.UnaryExpr:
			if info.Types[n].Value != nil || n.Op == token.ADD || !positions[n.OpPos] {
				failure = roleIRError("source unary operator has no complete semantic lowering")
			}
		case *ast.CallExpr:
			if info.Types[n].Value != nil {
				failure = roleIRError("folded intrinsic requires a versioned semantic contract")
			}
		case *ast.IfStmt:
			if info.Types[n.Cond].Value != nil {
				failure = roleIRError("inactive route requires an immutable-fact witness")
			}
		}
		return true
	})
	return failure
}

func (c *roleSourceCompiler) typeID(t types.Type) (string, error) {
	t = types.Unalias(t)
	if id := c.typeIDs[t]; id != "" {
		return id, nil
	}
	// Full resolved shape is retained below. The traversal-local key handles
	// recursive named types; physical source locations never enter this key.
	id, identityErr := roleResolvedTypeIdentity(t, c.p.machineWidth)
	if identityErr != nil {
		return "", identityErr
	}
	c.typeIDs[t] = id
	if c.typeReserved == nil {
		c.typeReserved = map[string]bool{}
	}
	if c.typeReserved[id] {
		return id, nil
	}
	c.typeReserved[id] = true
	x := RoleType{ID: id, Name: "", Arguments: []string{}, Fields: []RoleTypeField{}, Methods: []RoleTypeMethod{}, Parameters: []string{}, Results: []string{}}
	add := func(t types.Type) (string, error) { return c.typeID(t) }
	var err error
	switch t := t.(type) {
	case *types.Basic:
		x.Kind = "primitive"
		x.Name = t.Name()
		p := &RolePrimitive{}
		x.Representation = p
		bits := 0
		signed := false
		switch t.Kind() {
		case types.Bool, types.UntypedBool:
			p.Model = "bool"
		case types.String, types.UntypedString:
			p.Model = "byte-string"
		case types.Int8:
			bits = 8
			signed = true
		case types.Int16:
			bits = 16
			signed = true
		case types.Int32:
			bits = 32
			signed = true
		case types.Int64:
			bits = 64
			signed = true
		case types.Int, types.Uint:
			if c.p.machineWidth == 0 {
				return "", roleIRError("historical machine width has no exact build witness")
			}
			bits = c.p.machineWidth
			signed = t.Kind() == types.Int
		case types.Uint8:
			bits = 8
		case types.Uint16:
			bits = 16
		case types.Uint32:
			bits = 32
		case types.Uint64:
			bits = 64
		case types.Float32:
			bits = 32
			p.Model = "float"
		case types.Float64:
			bits = 64
			p.Model = "float"
		case types.Complex64:
			bits = 64
			p.Model = "complex"
		case types.Complex128:
			bits = 128
			p.Model = "complex"
		case types.UntypedInt, types.UntypedRune:
			p.Model = "untyped-integer"
		case types.UntypedFloat:
			p.Model = "untyped-rational"
		case types.UntypedComplex:
			p.Model = "untyped-complex"
		case types.UntypedNil:
			p.Model = "nil"
		default:
			return "", roleIRError("historical machine-width/unsafe type needs build witness: %s", t)
		}
		if bits > 0 {
			p.BitWidth = &bits
			if p.Model == "" {
				p.Model = "unsigned-integer"
				if signed {
					p.Model = "signed-integer"
				}
				p.Signed = &signed
			}
		}
	case *types.Pointer:
		x.Kind = "pointer"
		var v string
		v, err = add(t.Elem())
		x.Arguments = append(x.Arguments, v)
	case *types.Slice:
		x.Kind = "slice"
		var v string
		v, err = add(t.Elem())
		x.Arguments = append(x.Arguments, v)
	case *types.Array:
		x.Kind = "array"
		n := t.Len()
		x.Length = &n
		var v string
		v, err = add(t.Elem())
		x.Arguments = append(x.Arguments, v)
	case *types.Map:
		x.Kind = "map"
		for _, v := range []types.Type{t.Key(), t.Elem()} {
			var s string
			s, err = add(v)
			if err != nil {
				return "", err
			}
			x.Arguments = append(x.Arguments, s)
		}
	case *types.Struct:
		x.Kind = "struct"
		for i := 0; i < t.NumFields(); i++ {
			f := t.Field(i)
			s, e := add(f.Type())
			if e != nil {
				return "", e
			}
			x.Fields = append(x.Fields, RoleTypeField{f.Name(), s, t.Tag(i), f.Embedded()})
		}
	case *types.Signature:
		x.Kind = "signature"
		x.Variadic = t.Variadic()
		if t.Recv() != nil {
			s, e := add(t.Recv().Type())
			if e != nil {
				return "", e
			}
			x.Parameters = append(x.Parameters, s)
		}
		for _, pair := range []struct {
			tuple *types.Tuple
			dst   *[]string
		}{{t.Params(), &x.Parameters}, {t.Results(), &x.Results}} {
			for i := 0; i < pair.tuple.Len(); i++ {
				s, e := add(pair.tuple.At(i).Type())
				if e != nil {
					return "", e
				}
				*pair.dst = append(*pair.dst, s)
			}
		}
	case *types.Named:
		x.Kind = "named"
		if t.Obj().Pkg() == nil {
			return "", roleIRError("unowned named type")
		}
		x.Name = t.Obj().Pkg().Path() + "/" + t.Obj().Name()
		var s string
		s, err = add(t.Underlying())
		x.Arguments = append(x.Arguments, s)
		for i := 0; i < t.TypeArgs().Len(); i++ {
			v, e := add(t.TypeArgs().At(i))
			if e != nil {
				return "", e
			}
			x.Arguments = append(x.Arguments, v)
		}
		for i := 0; i < t.NumMethods(); i++ {
			m := t.Method(i)
			sig := m.Type().(*types.Signature)
			v, e := add(sig)
			if e != nil {
				return "", e
			}
			kind := "value"
			if _, ok := sig.Recv().Type().(*types.Pointer); ok {
				kind = "pointer"
			}
			x.Methods = append(x.Methods, RoleTypeMethod{m.Name(), v, kind})
		}
	case *types.Interface:
		x.Kind = "interface"
		t.Complete()
		for i := 0; i < t.NumMethods(); i++ {
			m := t.Method(i)
			s, e := add(m.Type())
			if e != nil {
				return "", e
			}
			x.Methods = append(x.Methods, RoleTypeMethod{m.Name(), s, "value"})
		}
	default:
		return "", roleIRError("unsupported complete type %T", t)
	}
	if err != nil {
		return "", err
	}
	c.core.Types = append(c.core.Types, x)
	return id, nil
}

func (c *roleSourceCompiler) node(n RoleIRNode, pos token.Pos) RoleOperand {
	if !pos.IsValid() {
		pos = c.position
	}
	c.core.Nodes = append(c.core.Nodes, n)
	c.bindings[n.ID] = pos
	return RoleOperand{NodeID: n.ID, ResultIndex: 0}
}

func (c *roleSourceCompiler) operand(v ssa.Value, b *RoleBlock) (RoleOperand, error) {
	if r, ok := c.values[v]; ok {
		return r, nil
	}
	k, ok := v.(*ssa.Const)
	if !ok {
		return RoleOperand{}, roleIRError("unresolved value %T", v)
	}
	id, err := c.typeID(k.Type())
	if err != nil {
		return RoleOperand{}, err
	}
	p := &RoleLiteralPayload{}
	if k.IsNil() {
		p.LiteralKind = "nil"
	} else {
		switch k.Value.Kind() {
		case constant.Bool:
			p.LiteralKind = "boolean"
			p.Value = strconv.FormatBool(constant.BoolVal(k.Value))
		case constant.String:
			p.LiteralKind = "string"
			p.Value = base64.StdEncoding.EncodeToString([]byte(constant.StringVal(k.Value)))
		case constant.Int:
			p.LiteralKind = "integer"
			p.Value = k.Value.ExactString()
		case constant.Float:
			p.LiteralKind = "float"
			p.Value = constant.Num(k.Value).ExactString() + "/" + constant.Denom(k.Value).ExactString()
		case constant.Complex:
			p.LiteralKind = "complex"
			r, i := constant.Real(k.Value), constant.Imag(k.Value)
			p.Value = constant.Num(r).ExactString() + "/" + constant.Denom(r).ExactString() + ";" + constant.Num(i).ExactString() + "/" + constant.Denom(i).ExactString()
		default:
			return RoleOperand{}, roleIRError("unsupported constant")
		}
	}
	nid := fmt.Sprintf("n%d", len(c.core.Nodes))
	r := c.node(RoleIRNode{nid, "literal", []string{id}, []RoleOperand{}, p}, v.Pos())
	b.Body = append(b.Body, nid)
	return r, nil
}

func roleBinaryOperator(t token.Token) (string, bool) {
	ops := map[token.Token]string{token.ADD: "add", token.SUB: "subtract", token.MUL: "multiply", token.QUO: "divide", token.REM: "remainder", token.AND: "bit-and", token.OR: "bit-or", token.XOR: "bit-xor", token.AND_NOT: "bit-and-not", token.SHL: "shift-left", token.SHR: "shift-right", token.EQL: "equal", token.NEQ: "not-equal", token.LSS: "less", token.LEQ: "less-equal", token.GTR: "greater", token.GEQ: "greater-equal"}
	s, ok := ops[t]
	return s, ok
}

func (c *roleSourceCompiler) lower(f *ssa.Function, id string) error {
	c.position = f.Pos()
	c.values = map[ssa.Value]RoleOperand{}
	sig, e := c.typeID(f.Signature)
	if e != nil {
		return e
	}
	ports := []string{}
	for i, r := range c.typeByID(sig).Results {
		pid := fmt.Sprintf("%s/out%d", id, i)
		ports = append(ports, pid)
		c.core.Ports = append(c.core.Ports, RolePort{pid, "construction-value", r, []RoleSlotKey{}, []string{}})
	}
	c.core.Entries = append(c.core.Entries, RoleEntry{id, c.role, sig, ports})
	for i, b := range f.Blocks {
		c.blockIDs[b] = fmt.Sprintf("%s/b%d", id, i)
	}
	// Reserve all SSA instruction result IDs before lowering phi/back edges.
	for _, b := range f.Blocks {
		for j, i := range b.Instrs {
			if v, ok := i.(ssa.Value); ok {
				c.values[v] = RoleOperand{fmt.Sprintf("%s/b%d/n%d", id, b.Index, j), 0}
			}
		}
	}
	var resultRef func(ssa.Value) (RoleOperand, error)
	resultRef = func(v ssa.Value) (RoleOperand, error) {
		if x, ok := v.(*ssa.Extract); ok {
			r, e := resultRef(x.Tuple)
			r.ResultIndex = x.Index
			return r, e
		}
		r, ok := c.values[v]
		if !ok {
			return r, roleIRError("unresolved tuple dependency")
		}
		return r, nil
	}
	for _, b := range f.Blocks {
		for _, i := range b.Instrs {
			if x, ok := i.(*ssa.Extract); ok {
				r, e := resultRef(x)
				if e != nil {
					return e
				}
				c.values[x] = r
			}
		}
	}
	for _, sb := range f.Blocks {
		b := RoleBlock{ID: c.blockIDs[sb], Parameters: []RoleOperand{}, Body: []string{}}
		if sb.Index == 0 {
			for i, p := range f.Params {
				t, e := c.typeID(p.Type())
				if e != nil {
					return e
				}
				n := RoleIRNode{fmt.Sprintf("%s/p%d", id, i), "parameter", []string{t}, []RoleOperand{}, &RoleParameterPayload{id, i}}
				c.values[p] = c.node(n, p.Pos())
				b.Body = append(b.Body, n.ID)
			}
		}
		for j, si := range sb.Instrs {
			c.position = si.Pos()
			if !c.position.IsValid() {
				c.position = f.Pos()
			}
			n := RoleIRNode{ID: fmt.Sprintf("%s/b%d/n%d", id, sb.Index, j), ResultTypes: []string{}, Operands: []RoleOperand{}}
			if v, ok := si.(ssa.Value); ok {
				if tuple, ok := v.Type().(*types.Tuple); ok {
					for i := 0; i < tuple.Len(); i++ {
						t, e := c.typeID(tuple.At(i).Type())
						if e != nil {
							return e
						}
						n.ResultTypes = append(n.ResultTypes, t)
					}
				} else {
					t, e := c.typeID(v.Type())
					if e != nil {
						return e
					}
					n.ResultTypes = append(n.ResultTypes, t)
				}
			}
			arg := func(v ssa.Value) error {
				r, e := c.operand(v, &b)
				if e == nil {
					n.Operands = append(n.Operands, r)
				}
				return e
			}
			switch i := si.(type) {
			case *ssa.DebugRef:
				continue
			case *ssa.BinOp:
				op, ok := roleBinaryOperator(i.Op)
				if !ok {
					return roleIRError("unknown binary operator")
				}
				n.Kind = "binary"
				n.Payload = &RoleBinaryPayload{op, "eager", nil}
				if e := arg(i.X); e != nil {
					return e
				}
				if e := arg(i.Y); e != nil {
					return e
				}
			case *ssa.UnOp:
				op := map[token.Token]string{token.SUB: "minus", token.NOT: "logical-not", token.XOR: "bitwise-not", token.MUL: "dereference"}[i.Op]
				if op == "" || i.CommaOk {
					return roleIRError("unsupported unary/receive")
				}
				n.Kind = "unary"
				n.Payload = &RoleUnaryPayload{op}
				if e := arg(i.X); e != nil {
					return e
				}
			case *ssa.Phi:
				n.Kind = "phi"
				p := &RolePhiPayload{Incoming: []RolePhiIncoming{}}
				n.Payload = p
				for k, v := range i.Edges {
					if e := arg(v); e != nil {
						return e
					}
					p.Incoming = append(p.Incoming, RolePhiIncoming{c.blockIDs[sb.Preds[k]], k})
				}
			case *ssa.Field:
				t := i.X.Type().Underlying().(*types.Struct)
				n.Kind = "field"
				n.Payload = &RoleFieldPayload{"value", []string{t.Field(i.Field).Name()}}
				if e := arg(i.X); e != nil {
					return e
				}
			case *ssa.FieldAddr:
				t := i.X.Type().Underlying().(*types.Pointer).Elem().Underlying().(*types.Struct)
				n.Kind = "field"
				n.Payload = &RoleFieldPayload{"address", []string{t.Field(i.Field).Name()}}
				if e := arg(i.X); e != nil {
					return e
				}
			case *ssa.Index:
				n.Kind = "index"
				kind := roleContainerKind(i.X.Type())
				n.Payload = &RoleIndexPayload{"value", kind}
				if e := arg(i.X); e != nil {
					return e
				}
				if e := arg(i.Index); e != nil {
					return e
				}
			case *ssa.IndexAddr:
				n.Kind = "index"
				n.Payload = &RoleIndexPayload{"address", roleContainerKind(i.X.Type())}
				if e := arg(i.X); e != nil {
					return e
				}
				if e := arg(i.Index); e != nil {
					return e
				}
			case *ssa.Slice:
				n.Kind = "slice"
				form := "two-index"
				if i.Max != nil {
					form = "three-index"
				}
				n.Payload = &RoleSlicePayload{form, i.Low != nil, i.High != nil, i.Max != nil}
				if e := arg(i.X); e != nil {
					return e
				}
				for _, v := range []ssa.Value{i.Low, i.High, i.Max} {
					if v != nil {
						if e := arg(v); e != nil {
							return e
						}
					}
				}
			case *ssa.Alloc:
				t, e := c.typeID(i.Type().Underlying().(*types.Pointer).Elem())
				if e != nil {
					return e
				}
				n.Kind = "builtin"
				n.Payload = &RoleBuiltinPayload{"go/new-local", 1, []string{t}, "fixed"}
				signature, e := c.typeID(types.NewSignatureType(nil, nil, nil, types.NewTuple(), types.NewTuple(types.NewVar(token.NoPos, nil, "", i.Type())), false))
				if e != nil {
					return e
				}
				if e := c.intrinsic(RoleIntrinsic{"go/new-local", 1, signature, []string{"write-local"}}); e != nil {
					return e
				}
			case *ssa.Store:
				n.Kind = "assign"
				n.Payload = &RoleAssignPayload{"store"}
				if e := arg(i.Addr); e != nil {
					return e
				}
				if e := arg(i.Val); e != nil {
					return e
				}
			case *ssa.MakeInterface:
				t, e := c.typeID(i.X.Type())
				if e != nil {
					return e
				}
				n.Kind = "builtin"
				n.Payload = &RoleBuiltinPayload{"go/interface-box", 1, []string{t}, "fixed"}
				if e := arg(i.X); e != nil {
					return e
				}
				signature, e := c.typeID(types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", i.X.Type())), types.NewTuple(types.NewVar(token.NoPos, nil, "", i.Type())), false))
				if e != nil {
					return e
				}
				if e := c.intrinsic(RoleIntrinsic{"go/interface-box", 1, signature, []string{"pure"}}); e != nil {
					return e
				}
			case *ssa.If:
				n.Kind = "branch"
				n.Payload = &RoleBranchPayload{c.blockIDs[sb.Succs[0]], c.blockIDs[sb.Succs[1]]}
				if e := arg(i.Cond); e != nil {
					return e
				}
			case *ssa.Jump:
				n.Kind = "jump"
				n.Payload = &RoleJumpPayload{c.blockIDs[sb.Succs[0]]}
			case *ssa.Return:
				n.Kind = "return"
				n.Payload = &RoleReturnPayload{sig}
				for _, v := range i.Results {
					if e := arg(v); e != nil {
						return e
					}
				}
			case *ssa.Extract:
				r, ok := c.values[i.Tuple]
				if !ok {
					return roleIRError("unresolved tuple")
				}
				r.ResultIndex = i.Index
				c.values[i] = r
				continue
			case *ssa.Call:
				co := i.Common()
				callee := c.resolvedCalls[i]
				if callee == nil {
					return roleIRError("unresolved call/intrinsic")
				}
				s, e := c.typeID(callee.Signature)
				if e != nil {
					return e
				}
				sym := c.symbol(callee, s, c.callTargets[roleCallSite{id, i}])
				n.Kind = "call"
				n.Payload = &RoleCallPayload{CallKind: "direct", Callee: &sym, Signature: s, TypeArguments: []string{}, VariadicMode: "fixed"}
				if callee.Signature.Recv() != nil {
					receiver, e := c.typeID(callee.Signature.Recv().Type())
					if e != nil {
						return e
					}
					n.Kind = "method-call"
					n.Payload = &RoleMethodCallPayload{Method: sym, Signature: s, TypeArguments: []string{}, VariadicMode: "fixed", Dispatch: RoleDispatch{Kind: "static", ReceiverType: receiver, Targets: []RoleSymbol{sym}}}
					if co.IsInvoke() {
						n.Payload.(*RoleMethodCallPayload).Dispatch.Kind = "closed-interface"
						if e := arg(c.invokeReceivers[i]); e != nil {
							return e
						}
					}
				}
				for _, v := range co.Args {
					if e := arg(v); e != nil {
						return e
					}
				}
			default:
				return roleIRError("unsupported semantic form %T", si)
			}
			c.node(n, si.Pos())
			if roleOneOf(n.Kind, "branch", "jump", "return") {
				b.Terminator = n.ID
			} else {
				b.Body = append(b.Body, n.ID)
			}
			for _, v := range n.Operands {
				c.core.Edges = append(c.core.Edges, RoleEdge{v.NodeID, n.ID, "data", "", []RoleSymbol{}, []string{"pure"}})
			}
			if store, ok := si.(*ssa.Store); ok {
				root := roleAddressRoot(store.Addr)
				address, e := c.operand(root, &b)
				if e != nil {
					return e
				}
				c.core.Edges = append(c.core.Edges, RoleEdge{n.ID, address.NodeID, "alias", "", []RoleSymbol{}, []string{"write-local"}})
			}
			if call, ok := si.(*ssa.Call); ok {
				callee := c.resolvedCalls[call]
				target := c.callTargets[roleCallSite{id, call}]
				_, external := c.externalCalls[roleCallSite{id, call}]
				for _, r := range c.returnNodes(callee, target) {
					edge := RoleEdge{r, n.ID, "call", "", []RoleSymbol{c.symbol(callee, c.mustType(callee.Signature), target)}, []string{"pure"}}
					if external {
						c.externalEdges = append(c.externalEdges, edge)
					} else {
						c.core.Edges = append(c.core.Edges, edge)
					}
				}
				for index, arg := range n.Operands {
					if external {
						continue
					}
					c.core.Edges = append(c.core.Edges, RoleEdge{arg.NodeID, fmt.Sprintf("%s/p%d", target, index), "data", "", []RoleSymbol{}, []string{"pure"}})
				}
			}
		}
		if b.Terminator == "" {
			return roleIRError("incomplete CFG terminator")
		}
		c.core.Blocks = append(c.core.Blocks, b)
	}
	// A conservative control closure includes every predecessor terminator, and
	// reaches a fixed point when a consumer slices this graph. No trace pruning.
	for _, sb := range f.Blocks {
		for _, pred := range sb.Preds {
			from := fmt.Sprintf("%s/b%d/n%d", id, pred.Index, len(pred.Instrs)-1)
			for j, i := range sb.Instrs {
				if _, ok := i.(*ssa.DebugRef); ok {
					continue
				}
				if _, ok := i.(*ssa.Extract); ok {
					continue
				}
				to := fmt.Sprintf("%s/b%d/n%d", id, sb.Index, j)
				c.core.Edges = append(c.core.Edges, RoleEdge{from, to, "control", "", []RoleSymbol{}, []string{"pure"}})
			}
		}
	}
	return nil
}

func (c *roleSourceCompiler) typeByID(id string) RoleType {
	for _, t := range c.core.Types {
		if t.ID == id {
			return t
		}
	}
	return RoleType{}
}

func (c *roleSourceCompiler) intrinsic(contract RoleIntrinsic) error {
	for _, prior := range c.core.IntrinsicContracts {
		if prior.ID != contract.ID || prior.Version != contract.Version {
			continue
		}
		if string(mustJSON(prior)) != string(mustJSON(contract)) {
			return roleIRError("intrinsic specialization requires a unique typed contract")
		}
		return nil
	}
	c.core.IntrinsicContracts = append(c.core.IntrinsicContracts, contract)
	return nil
}
func (c *roleSourceCompiler) mustType(t types.Type) string { id, _ := c.typeID(t); return id }
func (c *roleSourceCompiler) symbol(f *ssa.Function, sig, id string) RoleSymbol {
	recv := ""
	if f.Signature.Recv() != nil {
		recv = types.TypeString(f.Signature.Recv().Type(), func(p *types.Package) string { return p.Path() })
	}
	return RoleSymbol{Package: f.Pkg.Pkg.Path(), Receiver: recv, Name: id, Instantiation: []string{}, Signature: sig}
}

func roleAddressRoot(v ssa.Value) ssa.Value {
	switch x := v.(type) {
	case *ssa.FieldAddr:
		return roleAddressRoot(x.X)
	case *ssa.IndexAddr:
		return roleAddressRoot(x.X)
	}
	return v
}
func (c *roleSourceCompiler) returnNodes(f *ssa.Function, id string) []string {
	var r []string
	for _, b := range f.Blocks {
		for j, i := range b.Instrs {
			if _, ok := i.(*ssa.Return); ok {
				r = append(r, fmt.Sprintf("%s/b%d/n%d", id, b.Index, j))
			}
		}
	}
	return r
}

func roleLocalAddress(v ssa.Value, seen map[ssa.Value]bool) bool {
	if seen[v] {
		return false
	}
	seen[v] = true
	switch v := v.(type) {
	case *ssa.Alloc:
		return true
	case *ssa.FieldAddr:
		return roleLocalAddress(v.X, seen)
	case *ssa.IndexAddr:
		return roleLocalAddress(v.X, seen)
	}
	return false
}
func roleContainerKind(t types.Type) string {
	switch x := t.Underlying().(type) {
	case *types.Array:
		return "array"
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	case *types.Pointer:
		if _, ok := x.Elem().Underlying().(*types.Array); ok {
			return "pointer-array"
		}
	case *types.Basic:
		if x.Info()&types.IsString != 0 {
			return "string"
		}
	}
	return "unsupported"
}
