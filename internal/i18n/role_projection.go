package i18n

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"strings"

	"golang.org/x/tools/go/ssa"
)

const roleProjectionSchema = "go-learning/derived-transport-role-projection/v1"

var transportRoleOrder = []TransportRole{RoleConstructionContext, RoleConstructionCodec, RoleInstalledProof, RoleExecution, RoleEncoding, RoleOrchestration}

type roleProjectionProducer struct {
	Family  string `json:"family"`
	Version int    `json:"contract_version"`
	Origin  string `json:"origin"`
}
type roleExtraction struct {
	ID             string                  `json:"id"`
	Version        int                     `json:"version"`
	Implementation []RecoveryFileReference `json:"implementation_refs"`
	Policy         string                  `json:"policy_identity"`
}
type roleProjectionSubject struct {
	Locale          string             `json:"locale"`
	Package         RecoveryPackage    `json:"content_package"`
	Invocation      RecoveryInvocation `json:"predecessor_invocation"`
	SemanticContext string             `json:"semantic_context_identity"`
	Domain          string             `json:"domain"`
}
type roleRawReference struct {
	Container *RecoveryFileReference `json:"container"`
	Member    *RecoveryFileReference `json:"member"`
	File      *RecoveryFileReference `json:"file"`
}
type roleHistoricalOrigin struct {
	Archive         RecoveryFileReference       `json:"archive"`
	Member          RecoveryFileReference       `json:"member"`
	ProducerVersion int                         `json:"producer_version"`
	Dependency      *HistoricalBytesDeclaration `json:"declared_dependency"`
}
type roleCurrentOrigin struct {
	ProducerVersion int                   `json:"producer_version"`
	EntryContract   RecoveryFileReference `json:"entry_contract_ref"`
}
type roleDeclarationOrigin struct {
	Kind       string                `json:"kind"`
	Historical *roleHistoricalOrigin `json:"historical"`
	Current    *roleCurrentOrigin    `json:"current"`
}
type roleBuildContext struct {
	Language     *string                `json:"language_contract"`
	GoOS         *string                `json:"goos"`
	GoArch       *string                `json:"goarch"`
	Tags         []string               `json:"tags"`
	VariantProof *RecoveryFileReference `json:"variant_proof"`
}
type roleSourceUnit struct {
	ID                string                  `json:"id"`
	Path              string                  `json:"logical_path"`
	Raw               roleRawReference        `json:"raw_ref"`
	DeclarationOrigin roleDeclarationOrigin   `json:"declaration_origin"`
	MaterialOrigin    string                  `json:"material_origin"`
	Evidence          []RecoveryFileReference `json:"material_evidence_refs"`
	Build             roleBuildContext        `json:"build_context"`
}
type roleSourceSpan struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Unit  string `json:"unit"`
}
type roleDeclaration struct {
	ID          string          `json:"id"`
	Symbol      RoleSymbol      `json:"symbol"`
	Kind        string          `json:"kind"`
	SourceID    string          `json:"source_id"`
	Span        roleSourceSpan  `json:"source_span"`
	Signature   string          `json:"signature_identity"`
	RawSHA      string          `json:"raw_declaration_sha256"`
	ASTIdentity string          `json:"ast_identity"`
	NodeIDs     []string        `json:"node_ids"`
	Roles       []TransportRole `json:"role_set"`
}
type roleProjectionEntry struct {
	EntryID       string        `json:"entry_id"`
	Role          TransportRole `json:"role_id"`
	DeclarationID string        `json:"declaration_id"`
	Signature     string        `json:"signature_identity"`
	Ports         []string      `json:"output_ports"`
}
type roleProjectionPort struct {
	ID          string                  `json:"id"`
	Kind        string                  `json:"kind"`
	Type        string                  `json:"type_identity"`
	Facts       []RecoveryFileReference `json:"fact_refs"`
	Obligations []string                `json:"obligations"`
}
type roleNodeBinding struct {
	Node        string         `json:"node_id"`
	Declaration string         `json:"declaration_id"`
	Span        roleSourceSpan `json:"source_span"`
	Edges       []string       `json:"edge_ids"`
}
type roleView struct {
	Role         TransportRole     `json:"role_id"`
	Contract     string            `json:"semantic_contract"`
	Code         RoleCodeCore      `json:"code"`
	CodeIdentity string            `json:"code_identity"`
	Bindings     []roleNodeBinding `json:"bindings"`
}
type roleSharedRegion struct {
	ID      string                 `json:"id"`
	Roles   []TransportRole        `json:"role_set"`
	Nodes   []string               `json:"node_ids"`
	Witness *RecoveryFileReference `json:"separation_witness"`
}
type roleCoverage struct {
	Covered     []string           `json:"covered_declarations"`
	Unreachable []string           `json:"unreachable_declarations"`
	Shared      []roleSharedRegion `json:"shared_regions"`
	Unresolved  []string           `json:"unresolved"`
	Identity    string             `json:"coverage_identity"`
}
type roleRouteValue struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}
type roleRouteFact struct {
	Predicate string                `json:"predicate_node"`
	Fact      RecoveryFileReference `json:"fact_ref"`
	Selector  string                `json:"fact_selector"`
	Relation  string                `json:"relation"`
	Value     roleRouteValue        `json:"value"`
	Regions   []string              `json:"affected_regions"`
}
type roleProjection struct {
	Schema       string                 `json:"schema"`
	Producer     roleProjectionProducer `json:"producer"`
	Extraction   roleExtraction         `json:"extraction"`
	Subject      roleProjectionSubject  `json:"subject"`
	Sources      []roleSourceUnit       `json:"source_files"`
	Declarations []roleDeclaration      `json:"declarations"`
	Entries      []roleProjectionEntry  `json:"entries"`
	Ports        []roleProjectionPort   `json:"ports"`
	Edges        []RoleEdge             `json:"edges"`
	Views        []roleView             `json:"role_views"`
	Coverage     roleCoverage           `json:"coverage"`
	Routes       []roleRouteFact        `json:"route_facts"`
	Identity     string                 `json:"identity"`
}

func roleProjectionIdentity(p roleProjection) string { p.Identity = ""; return sum(mustJSON(p)) }
func roleCoverageIdentity(c roleCoverage) string     { c.Identity = ""; return sum(mustJSON(c)) }
func roleExtractionPolicy() string {
	return sum(mustJSON(struct {
		ID        string
		Version   int
		Roles     []TransportRole
		Semantics string
	}{roleExtractionID, roleExtractionVersion, transportRoleOrder, RoleSemanticsV1}))
}

// An exact source is separately authenticated by its historical resolver or by
// the current producer inventory. Projection cannot promote arbitrary bytes to
// a historical declaration; the origin/evidence are retained in the proof.
type roleProjectionSource struct {
	Source   roleSourceFile
	Evidence roleSourceUnit
}
type roleProjectionInput struct {
	Producer   roleProjectionProducer
	Extraction roleExtraction
	Subject    roleProjectionSubject
	Sources    []roleProjectionSource
	Entries    []roleSourceEntry
}

func buildRoleProjection(in roleProjectionInput) (*roleProjection, error) {
	if in.Producer.Family != "go-learning/approved-interval-transport/v1" || !(in.Producer.Version == 3 && in.Producer.Origin == "frozen-explicit" || (in.Producer.Version == 1 || in.Producer.Version == 2) && in.Producer.Origin == "derived-legacy") {
		return nil, roleIRError("unknown origin producer bridge")
	}
	if in.Extraction.ID != roleExtractionID || in.Extraction.Version != roleExtractionVersion || in.Extraction.Policy != roleExtractionPolicy() || len(in.Extraction.Implementation) == 0 {
		return nil, roleIRError("unknown extraction version/policy/implementation")
	}
	for _, r := range in.Extraction.Implementation {
		if !validRecoveryFileReference(r) {
			return nil, roleIRError("invalid extraction source ref")
		}
	}
	p := &roleProjection{Schema: roleProjectionSchema, Producer: in.Producer, Extraction: in.Extraction, Subject: in.Subject, Sources: []roleSourceUnit{}, Declarations: []roleDeclaration{}, Entries: []roleProjectionEntry{}, Ports: []roleProjectionPort{}, Edges: []RoleEdge{}, Views: []roleView{}, Coverage: roleCoverage{Covered: []string{}, Unreachable: []string{}, Shared: []roleSharedRegion{}, Unresolved: []string{}}, Routes: []roleRouteFact{}}
	var files []roleSourceFile
	for _, s := range in.Sources {
		if err := verifyRoleSourceOrigin(s, in.Producer); err != nil {
			return nil, err
		}
		files = append(files, s.Source)
		p.Sources = append(p.Sources, s.Evidence)
	}
	sort.Slice(p.Sources, func(i, j int) bool { return p.Sources[i].Path < p.Sources[j].Path })
	var build *roleBuildContext
	if len(in.Sources) > 0 {
		b := in.Sources[0].Evidence.Build
		if b.Language != nil {
			build = &b
		}
		for _, s := range in.Sources {
			if !bytes.Equal(mustJSON(s.Evidence.Build), mustJSON(b)) {
				return nil, roleIRError("mixed source build/variant context")
			}
		}
	}
	program, err := newRoleSourceProgramWithBuild(files, build)
	if err != nil {
		return nil, err
	}
	// Roles label only the closed, code-owned boundary. Actual helper ownership
	// follows source/type/call dependencies; a boundary is not a purity summary.
	boundary := map[string]TransportRole{}
	program.boundaries = map[*ssa.Function]roleSourceEntry{}
	for _, e := range in.Entries {
		key := e.Package + "\x00" + e.Name
		if !validTransportRole(e.Role) || boundary[key] != "" {
			return nil, roleIRError("ambiguous role boundary")
		}
		boundary[key] = e.Role
		fn, err := program.entryFunction(e)
		if err != nil {
			return nil, err
		}
		if _, already := program.boundaries[fn]; already {
			return nil, roleIRError("ambiguous resolved role boundary")
		}
		program.boundaries[fn] = e
	}
	if len(in.Entries) != len(transportRoleOrder) {
		return nil, roleIRError("incomplete six-role entry contract")
	}
	compilers := map[TransportRole]*roleSourceCompiler{}
	for _, role := range transportRoleOrder {
		var entry *roleSourceEntry
		for i := range in.Entries {
			if in.Entries[i].Role == role {
				if entry != nil {
					return nil, roleIRError("duplicate role root")
				}
				entry = &in.Entries[i]
			}
		}
		if entry == nil {
			return nil, roleIRError("missing role root")
		}
		c, e := program.extract(*entry)
		if e != nil {
			return nil, e
		}
		compilers[role] = c
		for f := range c.declarations {
			if e, known := program.boundaries[f]; known && e.Role != role && (role == RoleConstructionContext || role == RoleConstructionCodec) {
				return nil, roleIRError("construction closure reaches %s role boundary", e.Role)
			}
		}
	}
	// The source declaration inventory is independent of the claimed reachable
	// set, so dropping a helper from a serialized projection cannot hide it.
	for _, s := range p.Sources {
		src := program.sources[s.Path]
		pkg := program.packages[src.Package]
		for _, f := range pkg.files {
			if program.fset.Position(f.Pos()).Filename != s.Path {
				continue
			}
			for _, d := range f.Decls {
				for _, decl := range roleASTDeclarations(d) {
					r, e := projectRoleDeclaration(program, s, src.Bytes, decl, compilers)
					if e != nil {
						return nil, e
					}
					p.Declarations = append(p.Declarations, *r)
					if len(p.Declarations) > 20000 {
						return nil, roleIRError("source declaration bound")
					}
				}
			}
		}
	}
	sort.Slice(p.Declarations, func(i, j int) bool {
		a, b := p.Declarations[i], p.Declarations[j]
		if a.SourceID != b.SourceID {
			return a.SourceID < b.SourceID
		}
		return a.Span.Start < b.Span.Start
	})
	for _, d := range p.Declarations {
		if len(d.Roles) == 0 {
			p.Coverage.Unreachable = append(p.Coverage.Unreachable, d.ID)
		} else {
			p.Coverage.Covered = append(p.Coverage.Covered, d.ID)
		}
		if len(d.Roles) > 1 {
			p.Coverage.Shared = append(p.Coverage.Shared, roleSharedRegion{sum(mustJSON(d.Roles)), d.Roles, d.NodeIDs, nil})
		}
	}
	for _, role := range transportRoleOrder {
		c := compilers[role]
		v := roleView{Role: role, Contract: RoleSemanticsV1, Code: c.core, CodeIdentity: c.core.Identity, Bindings: []roleNodeBinding{}}
		for _, n := range c.core.Nodes {
			pos := c.bindings[n.ID]
			position := program.fset.Position(pos)
			var d *roleDeclaration
			for i := range p.Declarations {
				x := &p.Declarations[i]
				if x.SourceID == roleSourceIDForPath(p, position.Filename) && x.Span.Start <= position.Offset && position.Offset < x.Span.End {
					d = x
					break
				}
			}
			if d == nil {
				return nil, roleIRError("missing node source/declaration binding")
			}
			es := []string{}
			for _, e := range c.core.Edges {
				if e.From == n.ID || e.To == n.ID {
					es = append(es, sum(mustJSON(e)))
				}
			}
			v.Bindings = append(v.Bindings, roleNodeBinding{n.ID, d.ID, d.Span, es})
		}
		for _, e := range c.core.Entries {
			var d *roleDeclaration
			for i := range p.Declarations {
				candidate := &p.Declarations[i]
				for _, b := range v.Bindings {
					if b.Declaration == candidate.ID && strings.HasPrefix(b.Node, e.EntryID+"/") {
						d = candidate
						break
					}
				}
				if d != nil {
					break
				}
			}
			if d == nil {
				return nil, roleIRError("unbound role entry")
			}
			p.Entries = append(p.Entries, roleProjectionEntry{e.EntryID, role, d.ID, e.SignatureIdentity, e.OutputPorts})
		}
		for _, port := range c.core.Ports {
			p.Ports = append(p.Ports, roleProjectionPort{port.ID, port.Kind, port.TypeIdentity, []RecoveryFileReference{}, port.Obligations})
		}
		p.Edges = append(p.Edges, c.core.Edges...)
		p.Edges = append(p.Edges, c.externalEdges...)
		p.Views = append(p.Views, v)
	}
	p.Coverage.Identity = roleCoverageIdentity(p.Coverage)
	p.Identity = roleProjectionIdentity(*p)
	return p, nil
}

func verifyRoleSourceOrigin(s roleProjectionSource, p roleProjectionProducer) error {
	r := s.Evidence
	var ref *RecoveryFileReference
	if r.Raw.Container != nil && r.Raw.Member != nil && r.Raw.File == nil {
		if !validRecoveryFileReference(*r.Raw.Container) {
			return roleIRError("source archive ref")
		}
		ref = r.Raw.Member
	} else if r.Raw.Container == nil && r.Raw.Member == nil && r.Raw.File != nil {
		ref = r.Raw.File
	} else {
		return roleIRError("source ref tagged union")
	}
	if !validRecoveryFileReference(*ref) || ref.SHA256 != sum(s.Source.Bytes) || ref.Size != int64(len(s.Source.Bytes)) || r.Path != s.Source.Path {
		return roleIRError("exact source bytes missing or mismatched")
	}
	id := sum(mustJSON(struct {
		Path string           `json:"logical_path"`
		Raw  roleRawReference `json:"raw_ref"`
	}{r.Path, r.Raw}))
	if r.ID != id {
		return roleIRError("source identity")
	}
	if p.Version < 3 {
		old := r.DeclarationOrigin.Historical
		if r.DeclarationOrigin.Kind != "historical-declaration" || old == nil || r.DeclarationOrigin.Current != nil || old.ProducerVersion != p.Version || !roleOneOf(r.MaterialOrigin, "verified-archive", "surviving-repository", "recorded-supplemental") || !validRecoveryFileReference(old.Archive) || !validRecoveryFileReference(old.Member) {
			return roleIRError("historical source origin incomplete")
		}
		if old.Dependency != nil && (old.Dependency.LogicalPath != r.Path || old.Dependency.SHA256 != ref.SHA256 || old.Dependency.Producer.Version != p.Version || old.Dependency.Size != nil && *old.Dependency.Size != ref.Size) {
			return roleIRError("historical declaration mismatch")
		}
	} else {
		cur := r.DeclarationOrigin.Current
		if r.DeclarationOrigin.Kind != "current-contract" || cur == nil || r.DeclarationOrigin.Historical != nil || cur.ProducerVersion != 3 || r.MaterialOrigin != "current-source" || !validRecoveryFileReference(cur.EntryContract) {
			return roleIRError("current source origin incomplete")
		}
		if r.Build.Language == nil || r.Build.GoOS == nil || r.Build.GoArch == nil || *r.Build.Language == "" || *r.Build.GoOS == "" || *r.Build.GoArch == "" || r.Build.Tags == nil {
			return roleIRError("producer3 must freeze complete build context")
		}
	}
	return nil
}

func roleSourceIDForPath(p *roleProjection, path string) string {
	for _, s := range p.Sources {
		if s.Path == path {
			return s.ID
		}
	}
	return ""
}
func roleASTDeclarations(d ast.Decl) []ast.Node {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return []ast.Node{d}
	case *ast.GenDecl:
		r := []ast.Node{}
		for _, s := range d.Specs {
			r = append(r, s)
		}
		return r
	}
	return nil
}

func projectRoleDeclaration(p *roleSourceProgram, s roleSourceUnit, raw []byte, n ast.Node, cs map[TransportRole]*roleSourceCompiler) (*roleDeclaration, error) {
	a, b := p.fset.Position(n.Pos()).Offset, p.fset.Position(n.End()).Offset
	if a < 0 || b < a || b > len(raw) {
		return nil, roleIRError("source span")
	}
	r := &roleDeclaration{SourceID: s.ID, Span: roleSourceSpan{a, b, "byte"}, RawSHA: sum(raw[a:b]), NodeIDs: []string{}, Roles: []TransportRole{}}
	switch n := n.(type) {
	case *ast.FuncDecl:
		r.Kind = "function"
		if n.Recv != nil {
			r.Kind = "method"
		}
		r.Symbol.Name = n.Name.Name
	case *ast.TypeSpec:
		r.Kind = "type"
		r.Symbol.Name = n.Name.Name
	case *ast.ValueSpec:
		r.Kind = "value"
		for _, name := range n.Names {
			r.Symbol.Name += name.Name + ";"
		}
	case *ast.ImportSpec:
		r.Kind = "import"
		r.Symbol.Name = n.Path.Value
	default:
		return nil, roleIRError("uncovered declaration")
	}
	r.Symbol.Package = p.sources[s.Path].Package
	r.Symbol.Instantiation = []string{}
	// Bind the declaration's own resolved receiver/signature even when another
	// role does not call it. Equal method names on different receiver types must
	// not collapse into the same declaration key.
	pkg := p.packages[r.Symbol.Package]
	var object types.Object
	switch decl := n.(type) {
	case *ast.FuncDecl:
		object = pkg.info.Defs[decl.Name]
	case *ast.TypeSpec:
		object = pkg.info.Defs[decl.Name]
	case *ast.ValueSpec:
		if len(decl.Names) == 1 {
			object = pkg.info.Defs[decl.Names[0]]
		}
		if len(decl.Names) > 1 {
			type binding struct {
				Name string `json:"name"`
				Type string `json:"type_identity"`
				Kind string `json:"kind"`
			}
			bindings := []binding{}
			constant := true
			for _, name := range decl.Names {
				obj := pkg.info.Defs[name]
				if obj == nil {
					return nil, roleIRError("value declaration binding missing")
				}
				t, err := roleResolvedTypeIdentity(obj.Type(), p.machineWidth)
				if err != nil {
					return nil, err
				}
				kind := "value"
				if _, ok := obj.(*types.Const); ok {
					kind = "constant"
				} else {
					constant = false
				}
				bindings = append(bindings, binding{name.Name, t, kind})
			}
			r.Signature = sum(mustJSON(bindings))
			r.Symbol.Signature = r.Signature
			if constant {
				r.Kind = "constant"
			}
		}
	case *ast.ImportSpec:
		var object types.Object
		if decl.Name != nil {
			object = pkg.info.Defs[decl.Name]
		} else {
			object = pkg.info.Implicits[decl]
		}
		if imported, ok := object.(*types.PkgName); ok {
			r.Signature = sum(mustJSON(struct {
				Path string `json:"import_path"`
				Name string `json:"local_name"`
			}{imported.Imported().Path(), imported.Name()}))
			r.Symbol.Signature = r.Signature
		}
	}
	if object != nil {
		var err error
		r.Signature, err = roleResolvedTypeIdentity(object.Type(), p.machineWidth)
		if err != nil {
			return nil, err
		}
		r.Symbol.Signature = r.Signature
		if fn, ok := object.(*types.Func); ok {
			if signature, ok := fn.Type().(*types.Signature); ok && signature.Recv() != nil {
				r.Symbol.Receiver = types.TypeString(signature.Recv().Type(), func(pkg *types.Package) string { return pkg.Path() })
			}
		}
		if _, ok := object.(*types.Const); ok {
			r.Kind = "constant"
		}
	}
	for _, role := range transportRoleOrder {
		c := cs[role]
		reached := false
		for fn := range c.declarations {
			if fn.Syntax() == n {
				reached = true
			}
		}
		// Types/constants/imports referenced by every actual reachable declaration
		// are included using go/types resolution, not filename/function-name tags.
		if r.Kind != "function" && r.Kind != "method" {
			defs := map[types.Object]bool{}
			if imported, ok := n.(*ast.ImportSpec); ok {
				if obj := pkg.info.Implicits[imported]; obj != nil {
					defs[obj] = true
				}
			}
			ast.Inspect(n, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok {
					pkg := p.packages[r.Symbol.Package]
					if obj := pkg.info.Defs[id]; obj != nil {
						defs[obj] = true
					}
				}
				return true
			})
			for fn := range c.declarations {
				ast.Inspect(fn.Syntax(), func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok {
						pkg := p.packages[fn.Pkg.Pkg.Path()]
						if defs[pkg.info.Uses[id]] {
							reached = true
						}
					}
					return true
				})
			}
		}
		if reached {
			r.Roles = append(r.Roles, role)
			for _, node := range c.core.Nodes {
				pos := p.fset.Position(c.bindings[node.ID])
				if pos.Filename == s.Path && a <= pos.Offset && pos.Offset < b {
					r.NodeIDs = append(r.NodeIDs, node.ID)
				}
			}
		}
	}
	astCore, err := roleASTEvidence(reflect.ValueOf(n))
	if err != nil {
		return nil, err
	}
	r.ASTIdentity = sum(mustJSON(astCore))
	r.ID = sum(mustJSON(struct {
		Symbol RoleSymbol
		Source string
		Span   roleSourceSpan
		Raw    string
	}{r.Symbol, r.SourceID, r.Span, r.RawSHA}))
	return r, nil
}

// AST evidence is a closed recursive tagged representation of the Go parser's
// syntax fields. Positions/objects/comments are bound by separate exact source
// refs; opcode fields and expression order remain explicit. This is evidence,
// never a replacement for source-to-IR validation or the role semantic core.
type roleASTValue struct {
	Tag      string         `json:"tag"`
	Name     string         `json:"name"`
	Text     string         `json:"text"`
	Children []roleASTValue `json:"children"`
}

func roleASTEvidence(v reflect.Value) (roleASTValue, error) {
	r := roleASTValue{Children: []roleASTValue{}}
	if !v.IsValid() {
		r.Tag = "null"
		return r, nil
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			r.Tag = "null"
			return r, nil
		}
		return roleASTEvidence(v.Elem())
	}
	if v.Type() == reflect.TypeOf(token.Pos(0)) {
		r.Tag = "position-bound-separately"
		return r, nil
	}
	switch v.Kind() {
	case reflect.Struct:
		if v.Type().PkgPath() != "go/ast" {
			return r, roleIRError("unknown AST evidence struct")
		}
		r.Tag = v.Type().Name()
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if roleOneOf(name, "Obj", "Scope", "Unresolved", "Comments", "Doc", "Comment") {
				continue
			}
			x, e := roleASTEvidence(v.Field(i))
			if e != nil {
				return r, e
			}
			x.Name = name
			r.Children = append(r.Children, x)
		}
	case reflect.Slice:
		r.Tag = "ordered"
		for i := 0; i < v.Len(); i++ {
			x, e := roleASTEvidence(v.Index(i))
			if e != nil {
				return r, e
			}
			r.Children = append(r.Children, x)
		}
	case reflect.String:
		r.Tag = "string"
		r.Text = v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		r.Tag = v.Type().String()
		r.Text = fmt.Sprint(v.Int())
	case reflect.Bool:
		r.Tag = "bool"
		r.Text = fmt.Sprint(v.Bool())
	default:
		return r, roleIRError("unsupported AST evidence field")
	}
	return r, nil
}

func verifyRoleProjection(in roleProjectionInput, b []byte) (*roleProjection, error) {
	var stored roleProjection
	if err := decodeRoleSuccessorWire(b, &stored); err != nil {
		return nil, err
	}
	if stored.Schema != roleProjectionSchema || stored.Identity != roleProjectionIdentity(stored) {
		return nil, roleIRError("projection identity/version")
	}
	fresh, err := buildRoleProjection(in)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(mustJSON(fresh), mustJSON(stored)) {
		return nil, roleIRError("projection source/closure independently recomputed mismatch")
	}
	return fresh, nil
}
