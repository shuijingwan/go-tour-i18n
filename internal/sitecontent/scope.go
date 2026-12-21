// Package sitecontent owns repository content scope, independently of deployment identity.
package sitecontent

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

const GlobalPath = "data/site-content-scope.json"
const SnapshotPath = "data/site-content-sources.zip"
const GlobalSchema = "go-learning/site-content-scope/v1"
const LocaleSchema = contentidentity.LocaleSchema
const PublicName = "Go Learning & Documentation Translations"

type Version struct {
	ID       string   `json:"id"`
	Packages []string `json:"packages"`
}
type Surface struct {
	ID          string `json:"id"`
	Package     string `json:"package"`
	RouteFamily string `json:"route_family"`
	Parser      string `json:"parser"`
	Publication string `json:"publication"`
}
type Package struct {
	ID             string       `json:"id"`
	Activation     string       `json:"activation"`
	Routes         []string     `json:"canonical_routes"`
	Surfaces       []string     `json:"surfaces"`
	Dependencies   []Dependency `json:"contract_dependencies"`
	SourceIdentity string       `json:"source_identity_sha256"`
	Identity       string       `json:"identity_sha256"`
	ParserContract string       `json:"parser_contract,omitempty"`
}
type Dependency struct {
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
type Source struct {
	Body             *Reference   `json:"source_body,omitempty"`
	Path             string       `json:"source_path"`
	Kind             string       `json:"source_kind"`
	Origin           string       `json:"origin"`
	Package          string       `json:"package"`
	Surface          string       `json:"surface"`
	Route            string       `json:"canonical_route,omitempty"`
	Alias            string       `json:"redirect_alias,omitempty"`
	Redirect         string       `json:"redirect_destination,omitempty"`
	ResolvedRedirect string       `json:"resolved_redirect_destination,omitempty"`
	SHA256           string       `json:"source_sha256"`
	Dependencies     []Dependency `json:"dependencies"`
}
type Global struct {
	ShellRepresentation  *Reference  `json:"shell_canonical_representation,omitempty"`
	Membership           *Reference  `json:"package_membership_successor,omitempty"`
	StructuredSuccessors []Reference `json:"structured_source_successors,omitempty"`
	PackageAdoptions     []Reference `json:"page_package_adoptions,omitempty"`
	ShellAdoption        *Reference  `json:"shell_current_adoption,omitempty"`
	HistoricalPackages   []Package   `json:"historical_packages,omitempty"`
	Schema               string      `json:"schema"`
	PublicName           string      `json:"public_name"`
	UpstreamRepository   string      `json:"upstream_repository"`
	UpstreamCommit       string      `json:"upstream_commit"`
	SnapshotSHA256       string      `json:"snapshot_sha256"`
	Versions             []Version   `json:"site_versions"`
	Surfaces             []Surface   `json:"surfaces"`
	Packages             []Package   `json:"packages"`
	Sources              []Source    `json:"source_inventory"`
	Identity             string      `json:"identity_sha256"`
}
type Reference = contentidentity.Reference
type Completion = contentidentity.Completion
type Locale = contentidentity.Locale

func digest(b []byte) string { return contentidentity.SHA256Hex(b) }
func identity(v any) string  { b, _ := json.Marshal(v); return digest(b) }
func validPath(p string) bool {
	return fs.ValidPath(p) && p != "." && !bytes.ContainsAny([]byte(p), "\\\x00")
}

func validSHA(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && s == strings.ToLower(s)
}
func validRoute(s string) bool {
	return strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//") && !strings.ContainsAny(s, "?#\\") && (path.Clean(s) == s || path.Clean(s)+"/" == s)
}

// StrictJSON also rejects duplicate object members; encoding/json alone accepts them.
func StrictJSON(b []byte, v any) error { return contentidentity.StrictJSON(b, v) }

func readRegular(root, p string) ([]byte, error) {
	if !validPath(p) {
		return nil, fmt.Errorf("unsafe repository path %q", p)
	}
	current := root
	for _, part := range splitPath(p) {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if err != nil {
			return nil, err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink forbidden: %s", p)
		}
	}
	st, err := os.Stat(current)
	if err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file: %s", p)
	}
	return os.ReadFile(current)
}
func splitPath(p string) []string {
	var result []string
	for p != "." {
		result = append([]string{path.Base(p)}, result...)
		p = path.Dir(p)
	}
	return result
}

// ValidateGlobal validates static schema and relational identity before current checks.
func ValidateGlobal(g Global) error {
	if g.Schema != GlobalSchema || g.PublicName != PublicName || g.UpstreamRepository != "https://github.com/golang/website.git" || !gitObjectID(g.UpstreamCommit) || !validSHA(g.SnapshotSHA256) || len(g.Packages) < 3 || len(g.Versions) != 2 {
		return fmt.Errorf("incompatible global content scope")
	}
	packages := map[string]Package{}
	if g.Versions[0].ID != "site-v1" || !reflect.DeepEqual(g.Versions[0].Packages, []string{"tour-v1"}) || g.Versions[1].ID != "site-v2" {
		return fmt.Errorf("unknown site version/package contract")
	}
	surfaces := map[string]Surface{}
	routes := map[string]bool{}
	for _, s := range g.Surfaces {
		if s.ID == "" || surfaces[s.ID].ID != "" {
			return fmt.Errorf("duplicate/empty surface")
		}
		surfaces[s.ID] = s
	}
	for _, p := range g.Packages {
		if p.ID == "" || packages[p.ID].ID != "" {
			return fmt.Errorf("duplicate/empty package")
		}
		packages[p.ID] = p
		if p.ID != "tour-v1" && p.ParserContract != UnitContract && !(g.ShellAdoption != nil && p.ID == "site-v2-shell" && p.ParserContract == ShellExtractionContract) {
			return fmt.Errorf("unknown package parser contract: %s", p.ID)
		}
		for _, r := range p.Routes {
			if !validRoute(r) || routes[r] {
				return fmt.Errorf("duplicate/invalid canonical route %q", r)
			}
			routes[r] = true
		}
		for _, id := range p.Surfaces {
			if surfaces[id].Package != p.ID {
				return fmt.Errorf("unknown or wrong package surface %s", id)
			}
		}
		for _, d := range p.Dependencies {
			if d.Kind != "contract" || !validPath(d.Path) || !validSHA(d.SHA256) {
				return fmt.Errorf("invalid package contract dependency")
			}
		}
		copy := p
		copy.Identity = ""
		if p.Identity != identity(copy) {
			return fmt.Errorf("package identity mismatch: %s", p.ID)
		}
	}
	for _, s := range g.Surfaces {
		if packages[s.Package].ID == "" {
			return fmt.Errorf("unknown surface package")
		}
	}
	for _, v := range g.Versions {
		members := map[string]bool{}
		for _, id := range v.Packages {
			if packages[id].ID == "" || members[id] {
				return fmt.Errorf("unknown version package")
			}
			members[id] = true
		}
		if v.ID == "site-v2" {
			for id := range packages {
				if !members[id] {
					return fmt.Errorf("package absent from site-v2: %s", id)
				}
			}
			for _, id := range []string{"tour-v1", "site-v2-shell", "learn-docs-v1"} {
				if !members[id] {
					return fmt.Errorf("missing required package %s", id)
				}
			}
		}
	}
	seen := map[string]bool{}
	for _, s := range g.Sources {
		if !validPath(s.Path) || !validSHA(s.SHA256) || (s.Origin != "repository" && s.Origin != "frozen-upstream") || seen[s.Path] || surfaces[s.Surface].Package != s.Package {
			return fmt.Errorf("invalid source membership/path %s", s.Path)
		}
		seen[s.Path] = true
		if s.Body != nil && (s.Origin != "repository" || !validPath(s.Body.Path) || s.Body.Path == s.Path || s.Body.SHA256 != s.SHA256) {
			return fmt.Errorf("invalid source body authority: %s", s.Path)
		}
		switch s.Kind {
		case "page":
			if s.Package != "tour-v1" && !routes[s.Route] {
				return fmt.Errorf("page without canonical route %s", s.Path)
			}
		case "data", "asset":
			if s.Route != "" {
				return fmt.Errorf("data/asset cannot be canonical page")
			}
		case "redirect":
			if s.Route != "" || !validRoute(s.Alias) || s.Redirect == "" || s.ResolvedRedirect == "" || routes[s.Alias] {
				return fmt.Errorf("redirect masquerades as page %s", s.Path)
			}
		default:
			return fmt.Errorf("unknown source kind")
		}
		for _, d := range s.Dependencies {
			if !validPath(d.Path) || !validSHA(d.SHA256) || (d.Kind != "data" && d.Kind != "asset" && d.Kind != "contract") {
				return fmt.Errorf("invalid dependency %s", d.Path)
			}
		}
	}
	copy := g
	copy.Identity = ""
	if g.Identity != identity(copy) {
		return fmt.Errorf("global scope identity mismatch")
	}
	return nil
}

func LoadCurrent(root string, contexts ...*structuredSuccessorValidation) (*Global, error) {
	g, err := loadSourceCurrent(root, contexts...)
	if err != nil {
		return nil, err
	}
	if g.UpstreamCommit != UpstreamCommit {
		return applyShellRepresentationAuthority(root, g, contexts...)
	}
	return projectCurrentPackageAuthority(root, g, contexts...)
}

// Both the full current reader and the non-recursive activation proof use
// the same package projection after reconstructing source authorities.
func projectCurrentPackageAuthority(root string, g *Global, contexts ...*structuredSuccessorValidation) (*Global, error) {
	g, err := applyPackageMembership(root, g)
	if err != nil {
		return nil, err
	}
	return applyShellRepresentationAuthority(root, g, contexts...)
}

// Source/corpus identity is independent of grouping already adopted content
// into one lifecycle package. Historical source authorities are not rewritten.
func loadSourceCurrent(root string, contexts ...*structuredSuccessorValidation) (*Global, error) {
	if err := sharedRepresentationPublicationGuard(root); err != nil {
		return nil, err
	}
	if g, err := readAdoptedScope(root, contexts...); g != nil || err != nil {
		if err != nil {
			return nil, err
		}
		return applyStructuredSourceSuccessors(root, g, contexts...)
	}
	g, err := loadHistoricalGlobal(root, contexts...)
	if err != nil {
		return nil, err
	}
	if len(contexts) > 0 && contexts[0] != nil && contexts[0].currentSourcePhase {
		return contexts[0].projectCurrentSource(root, g)
	}
	return rebuildCurrentSource(root, g, contexts...)
}

func rebuildCurrentSource(root string, g *Global, contexts ...*structuredSuccessorValidation) (*Global, error) {
	if len(contexts) > 0 && contexts[0] != nil {
		contexts[0].countHistorical("current-source-projection-build")
	}
	var err error
	g, err = applyCurrentShellAuthority(root, g, contexts...)
	if err != nil {
		return nil, err
	}
	g, err = applyStructuredSourceSuccessors(root, g, contexts...)
	if err != nil {
		return nil, err
	}
	return applyPagePackageAdoptions(root, g, contexts...)
}

// The recorded predecessor remains byte-identical and independently readable.
func loadHistoricalGlobal(root string, contexts ...*structuredSuccessorValidation) (*Global, error) {
	if len(contexts) > 0 && contexts[0] != nil {
		contexts[0].countHistorical("loadHistoricalGlobal")
		if !contexts[0].disableHistoricalReuse {
			return contexts[0].historicalGlobal(root)
		}
	}
	return rebuildHistoricalGlobal(root, contexts...)
}

func rebuildHistoricalGlobal(root string, contexts ...*structuredSuccessorValidation) (*Global, error) {
	b, err := readRegular(root, GlobalPath)
	if err != nil {
		return nil, err
	}
	var g Global
	if err := StrictJSON(b, &g); err != nil {
		return nil, err
	}
	if err := ValidateGlobal(g); err != nil {
		return nil, err
	}
	if m, err := loadSourceManifest(root); err == nil && m.Adoption != nil {
		if m.Adoption.LegacyScope != (Reference{GlobalPath, digest(b)}) || g.UpstreamCommit != UpstreamCommit || g.SnapshotSHA256 != m.Legacy.SHA256 {
			return nil, fmt.Errorf("historical Content Scope does not match the enrolled base")
		}
		return &g, nil
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if g.UpstreamCommit != UpstreamCommit {
		return nil, fmt.Errorf("unregistered historical Content Scope commit")
	}
	snapshot, err := ReadSourceSnapshot(root)
	if err != nil {
		return nil, err
	}
	if len(contexts) > 0 && contexts[0] != nil && contexts[0].historicalIdentities != nil {
		contexts[0].historicalIdentities[digest(b)+":"+digest(snapshot)]++
	}
	want, err := BuildGlobal(root, snapshot, contexts...)
	if err != nil {
		return nil, err
	}
	if !matchesHistoricalGlobal(&g, want) {
		return nil, fmt.Errorf("content scope STALE: source inventory, roles, routes, dependencies or package contract changed")
	}
	return &g, nil
}

// The original pre-adoption comparison admits only its established script
// override rule. Project template/partial updates require the adopted source
// maintenance path and an exact current manifest.
func tourRuntimeScript(s Source) bool {
	return tourSurfaceRuntime(s) && path.Dir(s.Path) == "_content/tour/static/js"
}

// Immutable Content Scope fixes the first-party Tour presentation inventory,
// roles and dependencies. The adopted manifest validates registered current
// bytes; exact-current Surface and sealed release inputs validate composition.
func tourSurfaceRuntime(s Source) bool {
	return s.Package == "tour-v1" && s.Kind == "asset" && s.Origin == "repository" && tourSurfaceRuntimePath(s.Path)
}

func tourSurfaceRuntimePath(name string) bool {
	switch path.Dir(name) {
	case "_content/tour/static/js":
		return path.Ext(name) == ".js"
	case "_content/tour/template":
		return path.Ext(name) == ".tmpl"
	case "_content/tour/static/partials":
		return path.Ext(name) == ".html"
	}
	return false
}

func matchesHistoricalGlobal(recorded, rebuilt *Global) bool {
	if len(rebuilt.Sources) != len(recorded.Sources) {
		return false
	}
	changed := false
	for i, s := range recorded.Sources {
		actual := &rebuilt.Sources[i]
		if tourRuntimeScript(s) && actual.Path == s.Path && actual.SHA256 != s.SHA256 {
			actual.SHA256 = s.SHA256
			changed = true
		}
	}
	if changed {
		// Re-derive only the hashes that embed these SHA fields. The
		// comparison value is discarded, and readers receive the original.
		for i := range rebuilt.Packages {
			if rebuilt.Packages[i].ID == "tour-v1" {
				bindGlobalPackageSources(&rebuilt.Packages[i], rebuilt.Sources)
				break
			}
		}
		rebuilt.Identity = ""
		rebuilt.Identity = identity(rebuilt)
	}
	return reflect.DeepEqual(recorded, rebuilt)
}

func packageByID(g *Global, id string) (Package, error) {
	for _, p := range g.Packages {
		if p.ID == id {
			return p, nil
		}
	}
	return Package{}, fmt.Errorf("unknown package %s", id)
}
func LocalePath(locale string) string { return "locales/" + locale + "/content-scope.json" }

// Missing sparse authority is incomplete, never a completion claim. The locale
// itself must already have its existing canonical identity; no second init.
func readLocaleAuthority(root string, g *Global, locale string) (*Locale, error) {
	if err := i18n.ValidateLocaleName(locale); err != nil {
		return nil, err
	}
	b, err := readRegular(root, LocalePath(locale))
	if os.IsNotExist(err) {
		identityBytes, err := readRegular(root, "locales/"+locale+"/locale.json")
		if err != nil {
			return nil, err
		}
		if err := i18n.ValidateLocaleIdentityBytes(locale, identityBytes); err != nil {
			return nil, err
		}
		return &Locale{Schema: LocaleSchema, Locale: locale, Packages: []Completion{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var l Locale
	if err := StrictJSON(b, &l); err != nil {
		return nil, err
	}
	if l.Locale != locale {
		return nil, fmt.Errorf("locale scope identity mismatch")
	}
	if err := ValidateLocale(g, l); err != nil {
		return nil, err
	}
	return &l, nil
}

func ValidateLocale(g *Global, l Locale) error {
	if l.Schema != LocaleSchema || !validPath(l.Locale) || path.Base(l.Locale) != l.Locale || l.Packages == nil {
		return fmt.Errorf("invalid locale content scope")
	}
	seen := map[string]bool{}
	for _, c := range l.Packages {
		p, err := packageByID(g, c.Package)
		if err != nil {
			return err
		}
		if seen[c.Package] {
			return fmt.Errorf("duplicate locale package")
		}
		seen[c.Package] = true
		if c.PackageIdentity != p.Identity || c.SourceIdentity != p.SourceIdentity {
			matched := false
			for _, old := range g.HistoricalPackages {
				if old.ID == c.Package && old.Identity == c.PackageIdentity && old.SourceIdentity == c.SourceIdentity {
					p = old
					matched = true
				}
			}
			if !matched {
				return fmt.Errorf("locale package scope STALE: %s", c.Package)
			}
		}
		switch c.State {
		case "complete":
			if packageWorkflow(c.Package) || (p.ID != "tour-v1" && p.ParserContract == UnitContract) {
				if c.EvidenceKind != PackageCompletionKind || c.LegacySurfaceState != "" || len(c.Evidence) != 2 || !validSHA(c.ContextIdentity) || c.EvidenceIdentity != identity(c.Evidence) || !reflect.DeepEqual(c.Routes, p.Routes) || !reflect.DeepEqual(c.Surfaces, p.Surfaces) || !reflect.DeepEqual(c.RouteFamilies, packageRouteFamilies(p)) {
					return fmt.Errorf("unsupported/unproven atomic package completion")
				}
				for _, r := range c.Evidence {
					if !validPath(r.Path) || !validSHA(r.SHA256) {
						return fmt.Errorf("invalid completion evidence reference")
					}
				}
				continue
			}
			// V2-A only admits the verified existing Tour closure; future activation requires new gates.
			if c.Package != "tour-v1" || c.EvidenceKind != "legacy-tour-closure/v1" || (c.LegacySurfaceState != "current" && c.LegacySurfaceState != "historical-verified") || len(c.Evidence) == 0 || !validSHA(c.ContextIdentity) || c.EvidenceIdentity != identity(c.Evidence) || !reflect.DeepEqual(c.Routes, p.Routes) || !reflect.DeepEqual(c.Surfaces, p.Surfaces) || !reflect.DeepEqual(c.RouteFamilies, []string{"/tour/**"}) {
				return fmt.Errorf("unsupported/unproven completion")
			}
			last := ""
			for _, r := range c.Evidence {
				if !validPath(r.Path) || !validSHA(r.SHA256) || r.Path <= last {
					return fmt.Errorf("invalid completion evidence reference")
				}
				last = r.Path
			}
		default:
			return fmt.Errorf("sparse authority stores only complete packages; omit incomplete packages")
		}
	}
	return nil
}

// PackageStates projects missing completion records as incomplete without
// binding unfinished work to global source/package identities.
func PackageStates(g *Global, l *Locale) []Completion {
	completed := map[string]Completion{}
	for _, c := range l.Packages {
		completed[c.Package] = c
	}
	states := []Completion{}
	for _, p := range g.Packages {
		c, ok := completed[p.ID]
		if !ok || c.PackageIdentity != p.Identity {
			c = Completion{Package: p.ID, State: "incomplete"}
		}
		states = append(states, c)
	}
	return states
}

func sortedReferences(root string, paths []string) ([]Reference, error) {
	sort.Strings(paths)
	refs := []Reference{}
	last := ""
	for _, p := range paths {
		if p == last {
			continue
		}
		last = p
		b, err := readRegular(root, p)
		if err != nil {
			return nil, err
		}
		refs = append(refs, Reference{p, digest(b)})
	}
	return refs, nil
}

// WriteNew never overwrites authority or historical evidence.
func WriteNew(root, p string, b []byte) error {
	if !validPath(p) {
		return fmt.Errorf("unsafe output")
	}
	current := root
	for _, part := range splitPath(path.Dir(p)) {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unsafe output parent %s", p)
		}
	}
	f, err := os.OpenFile(filepath.Join(root, filepath.FromSlash(p)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func Encode(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}
