package i18n

import (
	"strings"
	"testing"
)

func roleProjectionTestInput(source string, version int) roleProjectionInput {
	path := "codec/roles.go"
	raw := []byte(source)
	ref := recoveryMemberReference(path, raw)
	archive := recoveryMemberReference("data/generation-archives/xx/archive.zip", []byte("archive"))
	binding := recoveryMemberReference("internal/i18n/role_source.go", []byte("binding"))
	s := roleSourceUnit{Path: path, Raw: roleRawReference{File: &ref}, MaterialOrigin: "current-source", Evidence: []RecoveryFileReference{}, Build: roleBuildContext{Tags: []string{}}}
	producer := roleProjectionProducer{"go-learning/approved-interval-transport/v1", version, "frozen-explicit"}
	if version == 3 {
		s.DeclarationOrigin = roleDeclarationOrigin{Kind: "current-contract", Current: &roleCurrentOrigin{3, binding}}
		language, goos, goarch := "go1.25", "linux", "amd64"
		s.Build.Language, s.Build.GoOS, s.Build.GoArch = &language, &goos, &goarch
	} else {
		producer.Origin = "derived-legacy"
		s.MaterialOrigin = "recorded-supplemental"
		s.DeclarationOrigin = roleDeclarationOrigin{Kind: "historical-declaration", Historical: &roleHistoricalOrigin{archive, ref, version, &HistoricalBytesDeclaration{LogicalPath: path, SHA256: ref.SHA256, Role: "approved-construction-implementation", Producer: HistoricalBytesProducer{ApprovedIntervalTransportSchema, version, "versioned-reader"}}}}
	}
	s.ID = sum(mustJSON(struct {
		Path string           `json:"logical_path"`
		Raw  roleRawReference `json:"raw_ref"`
	}{s.Path, s.Raw}))
	entries := []roleSourceEntry{}
	names := []string{"Context", "Root", "Proof", "Execution", "Encoding", "Orchestration"}
	ids := []string{"context/from-language-facts", "codec/projection-and-inverse", "proof/installed-exact", "execution/installed-origin", "encoding/envelope", "orchestration/response-inputs"}
	for i, role := range transportRoleOrder {
		entries = append(entries, roleSourceEntry{ids[i], role, "fixture/codec", names[i]})
	}
	a := recoverySchemaFixture()
	a.ContentPackage.References = []RecoveryDependency{}
	for i := range a.Predecessor.FinalUnits {
		a.Predecessor.FinalUnits[i].History = []RecoveryDependency{}
	}
	return roleProjectionInput{Producer: producer, Extraction: roleExtraction{roleExtractionID, 1, []RecoveryFileReference{binding}, roleExtractionPolicy()}, Subject: roleProjectionSubject{Locale: a.Locale, Package: a.ContentPackage, Invocation: a.Predecessor, SemanticContext: sum([]byte("semantic context")), Domain: "original-revision-context"}, Sources: []roleProjectionSource{{roleSourceFile{path, "fixture/codec", raw}, s}}, Entries: entries}
}

const roleProjectionTestSource = `package codec
func Context(a,b int64)int64{return a}
func Root(a,b int64)int64{return helper(a,b)}
func helper(a,b int64)int64{return a+b}
func Proof(a,b int64)bool{return a==b}
func Execution(a,b int64)bool{return a==b}
func Encoding(a,b int64)int64{return a}
func Orchestration(a,b int64)int64{if Proof(a,b){return Root(a,b)};return Context(a,b)}
`

func TestRoleIRProjectionEvidence(t *testing.T) {
	for _, version := range []int{1, 2, 3} {
		in := roleProjectionTestInput(roleProjectionTestSource, version)
		p, e := buildRoleProjection(in)
		if e != nil {
			t.Fatal(version, e)
		}
		if _, e = verifyRoleProjection(in, mustJSON(p)); e != nil {
			t.Fatal(e)
		}
		if len(p.Views) != 6 || len(p.Declarations) != 7 || len(p.Coverage.Unresolved) != 0 {
			t.Fatal("incomplete projection inventory")
		}
		p.Views[1].Code.Edges = []RoleEdge{}
		p.Views[1].Code.Identity = roleCodeIdentity(p.Views[1].Code)
		p.Views[1].CodeIdentity = p.Views[1].Code.Identity
		p.Identity = roleProjectionIdentity(*p)
		if _, e = verifyRoleProjection(in, mustJSON(p)); e == nil {
			t.Fatal("manually excluded call/data dependencies accepted")
		}
	}
}

func TestRoleIRProjectionBoundary(t *testing.T) {
	in := roleProjectionTestInput(strings.Replace(roleProjectionTestSource, "return helper(a,b)", "if Proof(a,b){return helper(a,b)};return b", 1), 3)
	if _, e := buildRoleProjection(in); e == nil {
		t.Fatal("construction calls a pure-looking V boundary")
	}
	in = roleProjectionTestInput(roleProjectionTestSource, 2)
	in.Extraction.Version = 2
	if _, e := buildRoleProjection(in); e == nil {
		t.Fatal("unknown historical extractor")
	}
	in = roleProjectionTestInput(roleProjectionTestSource, 1)
	in.Sources[0].Source.Bytes = append(in.Sources[0].Source.Bytes, byte(' '))
	if _, e := buildRoleProjection(in); e == nil {
		t.Fatal("current bytes substituted for historical")
	}
}
