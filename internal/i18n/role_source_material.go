package i18n

import (
	"bytes"
	"path"
	"sort"
	"strings"
)

// A source universe is a derived view of one verified invocation, never a
// lookup by digest across unrelated invocations. Each root is resolved for
// every participating approved Unit by the existing historical reader.
func historicalRoleSources(r *historicalConstructionResolver, construction *DerivedTransportConstruction) ([]roleProjectionSource, error) {
	if r == nil || construction == nil || !roleOneOfInt(construction.Producer.Version, 1, 2) || construction.Identity != derivedConstructionIdentity(*construction) {
		return nil, roleIRError("historical source universe requires a verified versioned construction")
	}
	version := construction.Producer.Version
	var gm GenerationBundleManifest
	if err := decodeRoleSuccessorWire(r.files["manifest.json"], &gm); err != nil {
		return nil, err
	}
	// The resolver authenticates this manifest against the actual initial
	// receipt/archive. Callees below must have RepositoryPath bindings in that
	// same inventory. Neither a sibling directory nor a current import resolver
	// is an admissible source of old declarations.
	sources := map[string]roleProjectionSource{}
	var origin *HistoricalBytesDeclaration
	for _, implementation := range construction.Producer.Implementation {
		ref := implementation.Ref
		b, err := r.ReadProducer(GlossaryArchiveReference{ref.Path, ref.SHA256}, implementation.Role, version)
		if err != nil {
			return nil, err
		}
		if int64(len(b)) != ref.Size {
			return nil, roleIRError("historical source size disagrees with producer")
		}
		var g *historicalBytesGraph
		for _, u := range r.manifest.Units {
			if len(r.files[approvedIntervalProofMember(u.UnitID)]) != 0 {
				g, err = r.graph(u.UnitID, ref.Path)
				break
			}
		}
		if err != nil || g == nil {
			return nil, roleIRError("historical source declaration missing")
		}
		d := g.Declaration
		if origin == nil {
			copy := d
			origin = &copy
		}
		material, kind, evidence, err := resolveHistoricalBytesMaterial(r.root, r.catalog, g, false)
		if err != nil {
			return nil, err
		}
		if material == nil || !bytes.Equal(material, b) {
			return nil, roleIRError("historical source material changed during projection")
		}
		raw := roleRawReference{}
		switch kind {
		case "verified-archive":
			member := exactRoleArchiveMaterial(r.files, b)
			if member == nil {
				return nil, roleIRError("historical archive source member missing")
			}
			raw.Container, raw.Member = &d.Archive, member
		case "surviving-repository":
			copy := ref
			raw.File = &copy
		case "recorded-supplemental":
			for _, e := range evidence {
				if e.Path == historicalBytesBlobPath(ref.SHA256) && e.SHA256 == ref.SHA256 && e.Size == ref.Size {
					copy := e
					raw.File = &copy
				}
			}
			if raw.File == nil {
				return nil, roleIRError("recorded source blob has no exact physical ref")
			}
		default:
			return nil, roleIRError("unknown historical material origin")
		}
		s, err := historicalRoleSource(ref.Path, b, raw, roleHistoricalOrigin{d.Archive, d.Declaration.Member, version, &d}, kind, evidence)
		if err != nil {
			return nil, err
		}
		if prior, exists := sources[ref.Path]; exists && !bytes.Equal(mustJSON(prior.Evidence), mustJSON(s.Evidence)) {
			return nil, roleIRError("conflicting historical producer source declaration")
		}
		sources[ref.Path] = s
	}
	if origin == nil {
		return nil, roleIRError("no historical implementation roots")
	}
	for _, f := range gm.Files {
		if f.RepositoryPath == "" || !strings.HasSuffix(f.RepositoryPath, ".go") {
			continue
		}
		b, ok := r.files[f.BundlePath]
		if !ok || sum(b) != f.SHA256 || int64(len(b)) != f.Size {
			return nil, roleIRError("historical callee inventory mismatch")
		}
		if root, ok := sources[f.RepositoryPath]; ok {
			if !bytes.Equal(root.Source.Bytes, b) {
				return nil, roleIRError("root and archive source claims conflict")
			}
			continue
		}
		member := recoveryMemberReference(f.BundlePath, b)
		archive := origin.Archive
		s, err := historicalRoleSource(f.RepositoryPath, b, roleRawReference{Container: &archive, Member: &member}, roleHistoricalOrigin{archive, member, version, nil}, "verified-archive", []RecoveryFileReference{})
		if err != nil {
			return nil, err
		}
		sources[f.RepositoryPath] = s
	}
	keys := make([]string, 0, len(sources))
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]roleProjectionSource, 0, len(keys))
	for _, k := range keys {
		out = append(out, sources[k])
	}
	if len(out) > 8192 {
		return nil, roleIRError("historical source universe bound")
	}
	if err := r.Verify(); err != nil {
		return nil, err
	}
	return out, nil
}

func exactRoleArchiveMaterial(files map[string][]byte, b []byte) *RecoveryFileReference {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if bytes.Equal(files[k], b) {
			ref := recoveryMemberReference(k, b)
			return &ref
		}
	}
	return nil
}

func historicalRoleSource(logical string, b []byte, raw roleRawReference, origin roleHistoricalOrigin, kind string, evidence []RecoveryFileReference) (roleProjectionSource, error) {
	if validateGenerationInstallPath(logical) != nil || !strings.HasSuffix(logical, ".go") || strings.HasSuffix(logical, "_test.go") {
		return roleProjectionSource{}, roleIRError("unknown historical source/build variant")
	}
	// Import paths are the versioned repository owner's logical namespace; this
	// does not read today's go.mod or borrow any current declaration body.
	pkg := "github.com/shuijingwan/go-tour-i18n/" + path.Dir(logical)
	s := roleSourceUnit{Path: logical, Raw: raw, DeclarationOrigin: roleDeclarationOrigin{Kind: "historical-declaration", Historical: &origin}, MaterialOrigin: kind, Evidence: append([]RecoveryFileReference{}, evidence...), Build: roleBuildContext{Tags: []string{}}}
	s.ID = roleMaterialSourceIdentity(s)
	result := roleProjectionSource{roleSourceFile{logical, pkg, append([]byte{}, b...)}, s}
	if err := verifyRoleSourceOrigin(result, roleProjectionProducer{ApprovedIntervalTransportSchema, origin.ProducerVersion, "derived-legacy"}); err != nil {
		return roleProjectionSource{}, err
	}
	return result, nil
}

func roleMaterialSourceIdentity(s roleSourceUnit) string {
	return sum(mustJSON(struct {
		Path string           `json:"logical_path"`
		Raw  roleRawReference `json:"raw_ref"`
	}{s.Path, s.Raw}))
}

func roleOneOfInt(v int, values ...int) bool {
	for _, candidate := range values {
		if v == candidate {
			return true
		}
	}
	return false
}
