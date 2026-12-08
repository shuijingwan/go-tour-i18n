package sitecontent

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type cachedPageReplacement struct {
	input        *i18n.Catalog
	result       *i18n.TranslationUnitReplacementResolution
	derivedCodec bool
}

const catalogProvenanceField = "sameUnitProvenanceCatalog"

// Only the closed, stateless source-owned codec has a known implementation.
// Keep its presence in the data key, but not the function value: DeepEqual
// considers every nonnil function unequal, even to itself. Unknown readers
// retain the native path; a code pointer is never used to identify closures.
func reusableDerivedCodec(c *i18n.Catalog) bool {
	// Both invocation memos must leave a live membership provenance owner
	// with the canonical reader. Its private pointer cannot be cloned here.
	if owner := reflect.ValueOf(c).Elem().FieldByName(catalogProvenanceField); owner.IsValid() && !owner.IsZero() {
		return false
	}
	return c.DerivedTransportCodecReader == nil || reflect.ValueOf(c.DerivedTransportCodecReader).Pointer() == reflect.ValueOf(derivedApprovedCodec).Pointer()
}

// AttachPageReplacementInvocation gives one freshly built command Catalog the
// existing exact-input projection reuse. It caches no QC/currentness decision;
// every resolver call still reads and verifies the frozen representation file.
// Callers that retain a Catalog across commands must start a fresh invocation.
func AttachPageReplacementInvocation(root string, c *i18n.Catalog) {
	newClosureValidation(root).attachReplacementReuse(c)
}

func (v *closureValidation) attachReplacementReuse(c *i18n.Catalog) {
	if !v.disabled {
		c.ReadonlyInputContext = withReadonlyTranslationInputs
		c.ReplacementResolver = v.resolvePageReplacement
		c.BridgeResolver = v.resolveBridgeReconstruction
		c.BridgeConstructionContext = withBridgeConstructionEnvironment
	}
}

// The ordinary Page resolver has exactly two inputs: the frozen reference and
// the supplied inventory. Only its pure result is reused, with exact typed
// equality (including nil/empty slices). Shell foundations additionally read
// adoption/parser authority and always retain their original current reader.
func (v *closureValidation) resolvePageReplacement(root string, c *i18n.Catalog, ref i18n.GlossaryArchiveReference) (*i18n.TranslationUnitReplacementResolution, error) {
	// Representation reconciliation consumes the original owned source
	// adapters. It must not serialize or clone a readonly bridge proof owner.
	c = originalBridgeCatalog(c)
	v.count("replacement-resolution-call:" + ref.Path)
	if root != v.root {
		return nil, fmt.Errorf("validation root changed")
	}
	b, err := v.readRegular(root, ref.Path)
	if err != nil {
		return nil, err
	}
	if !validSHA(ref.SHA256) || v.deps[ref.Path] != ref.SHA256 {
		return nil, fmt.Errorf("historical Page representation hash mismatch")
	}
	var header struct {
		Schema      string                         `json:"schema"`
		Composition *PageRepresentationComposition `json:"composition"`
		Package     string                         `json:"package"`
		Authority   string                         `json:"package_sha256"`
	}
	if err := json.Unmarshal(b, &header); err != nil || header.Schema == ShellSuccessorSchema || header.Composition != nil {
		return resolvePageReplacements(root, c, ref)
	}
	// Admit only the repository-owned immutable adapters. Future adapters may
	// contain runtime state; they keep the canonical uncached resolver.
	for _, a := range c.Adapted {
		switch a.Adapter.(type) {
		case PageAdapter, ShellPageAdapter, adoptedPageAdapter:
		default:
			return resolvePageReplacements(root, c, ref)
		}
	}
	if !reusableDerivedCodec(c) {
		return resolvePageReplacements(root, c, ref)
	}
	input := replacementCatalogData(c)
	key := Reference{Path: ref.Path, SHA256: ref.SHA256}
	for _, cached := range v.reconciliations[key] {
		if cached.derivedCodec == (c.DerivedTransportCodecReader != nil) && reflect.DeepEqual(&input, cached.input) {
			v.count("replacement-resolution-reuse:" + ref.Path)
			r := cloneReplacementValue(reflect.ValueOf(cached.result)).Interface().(*i18n.TranslationUnitReplacementResolution)
			restoreReplacementReaders(r, c)
			for _, d := range c.TranslationPackages {
				if d.ID != header.Package || d.AuthoritySHA256 != header.Authority || d.Membership == nil {
					continue
				}
				// The pure projection memo excludes resolver closures. Rebind
				// this resolver to the private frozen Catalog on every hit.
				for _, frozen := range r.HistoricalCatalog.TranslationPackages {
					if frozen.ID == d.ID && frozen.AuthoritySHA256 == d.AuthoritySHA256 {
						attachFrozenPageMembershipResolver(r.HistoricalCatalog, frozen, d.Membership, ref)
					}
				}
			}
			return r, nil
		}
	}
	v.count("replacement-resolution-build:" + ref.Path)
	r, err := resolvePageReplacements(root, c, ref)
	if err != nil {
		return nil, err
	}
	if r.EventCatalog != nil {
		// A canonical successor bridge observes disk authority. It is not a
		// pure transform of the two ordinary Page reconciliation inputs.
		return r, nil
	}
	// Keep a small invocation-local set; no eviction, persistence or global
	// cache. A miss beyond this bound simply repeats the canonical calculation.
	count := 0
	for _, entries := range v.reconciliations {
		count += len(entries)
	}
	if count < 8 {
		privateInput := cloneReplacementValue(reflect.ValueOf(&input))
		if !privateInput.IsValid() {
			return r, nil
		}
		historical := replacementCatalogData(r.HistoricalCatalog)
		projection := *r
		projection.HistoricalCatalog = &historical
		privateResult := cloneReplacementValue(reflect.ValueOf(&projection))
		if !privateResult.IsValid() {
			return r, nil
		}
		if v.reconciliations == nil {
			v.reconciliations = map[Reference][]cachedPageReplacement{}
		}
		v.reconciliations[key] = append(v.reconciliations[key], cachedPageReplacement{
			input:        privateInput.Interface().(*i18n.Catalog),
			result:       privateResult.Interface().(*i18n.TranslationUnitReplacementResolution),
			derivedCodec: c.DerivedTransportCodecReader != nil,
		})
	}
	return r, nil
}

func replacementCatalogData(c *i18n.Catalog) i18n.Catalog {
	data := *c
	data.CandidateSnapshotConsumedFresh = nil
	data.DerivedTransportCodecReader = nil
	data.BridgeResolver = nil
	data.BridgeConstructionContext = nil
	data.ReadonlyInputContext = nil
	data.ReplacementResolver, data.SurfaceAuthorityReader, data.HistoricalContextReader, data.PreviewFailureReader = nil, nil, nil, nil
	return data
}

func restoreReplacementReaders(r *i18n.TranslationUnitReplacementResolution, c *i18n.Catalog) {
	h := r.HistoricalCatalog
	h.CandidateSnapshotConsumedFresh = c.CandidateSnapshotConsumedFresh
	h.DerivedTransportCodecReader = c.DerivedTransportCodecReader
	h.BridgeResolver = c.BridgeResolver
	h.BridgeConstructionContext = c.BridgeConstructionContext
	h.ReadonlyInputContext = c.ReadonlyInputContext
	h.ReplacementResolver, h.SurfaceAuthorityReader, h.HistoricalContextReader, h.PreviewFailureReader = c.ReplacementResolver, c.SurfaceAuthorityReader, c.HistoricalContextReader, c.PreviewFailureReader
}

// Private copies prevent caller mutations from changing either a memo key or
// result. An invalid clone means the value cannot be privately memoized.
func cloneReplacementValue(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	if !copyReplacementValue(out, v) {
		return reflect.Value{}
	}
	return out
}

func copyReplacementValue(out, v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			out.Set(reflect.New(v.Type().Elem()))
			return copyReplacementValue(out.Elem(), v.Elem())
		}
	case reflect.Interface:
		if !v.IsNil() {
			value := cloneReplacementValue(v.Elem())
			if !value.IsValid() {
				return false
			}
			out.Set(value)
		}
	case reflect.Slice:
		if !v.IsNil() {
			out.Set(reflect.MakeSlice(v.Type(), v.Len(), v.Len()))
			// Source/archive buffers contain no mutable references. Bulk-copy
			// their bytes into private storage instead of reflecting each byte;
			// named byte slices and nil/empty distinctions remain unchanged.
			if v.Type().Elem().Kind() == reflect.Uint8 {
				reflect.Copy(out, v)
				break
			}
		}
		fallthrough
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if !copyReplacementValue(out.Index(i), v.Index(i)) {
				return false
			}
		}
	case reflect.Struct:
		// The approved ordinary response is another closed data decoder. Its
		// private Page and token slice need private copies just like PageAdapter;
		// immutable strings can be copied directly. No factory/gate is changed.
		switch v.Type() {
		case reflect.TypeFor[whitespaceOrdinaryBridge]():
			p := v.Interface().(whitespaceOrdinaryBridge)
			var copy whitespaceOrdinaryBridge
			if !cloneBridgeField(p.page, &copy.page) || !cloneBridgeField(p.sourceUnit, &copy.sourceUnit) {
				return false
			}
			copy.teaching = maps.Clone(p.teaching)
			copy.canonicalTeaching = maps.Clone(p.canonicalTeaching)
			copy.qcTeachingProof = p.qcTeachingProof
			if p.originalAtoms != nil {
				copy.originalAtoms = make(map[int]map[string]string, len(p.originalAtoms))
				for k, m := range p.originalAtoms {
					copy.originalAtoms[k] = maps.Clone(m)
				}
			}
			if !reflect.DeepEqual(p, copy) {
				return false
			}
			out.Set(reflect.ValueOf(copy))
			return true
		case reflect.TypeFor[surfacePageTransport]():
			p := v.Interface().(surfacePageTransport)
			copy := surfacePageTransport{
				Ordinary: p.Ordinary, Schema: p.Schema, UnitID: p.UnitID,
				CanonicalSourceSHA256: p.CanonicalSourceSHA256, Template: p.Template,
				QCTeachingProof: p.QCTeachingProof, WhitespaceTeaching: maps.Clone(p.WhitespaceTeaching),
			}
			if !cloneBridgeField(p.Origin, &copy.Origin) ||
				!cloneBridgeField(p.Parts, &copy.Parts) ||
				!cloneBridgeField(p.Comments, &copy.Comments) ||
				!cloneBridgeField(p.canonicalCommentSource, &copy.canonicalCommentSource) ||
				!cloneBridgeField(p.ordinaryBridge, &copy.ordinaryBridge) {
				return false
			}
			if !reflect.DeepEqual(p, copy) {
				return false
			}
			out.Set(reflect.ValueOf(copy))
			return true
		case reflect.TypeFor[approvedOrdinaryBridge]():
			p := v.Interface().(approvedOrdinaryBridge)
			page := cloneReplacementValue(reflect.ValueOf(p.old))
			if !page.IsValid() {
				return false
			}
			p.old = page.Interface().(PageAdapter)
			p.tokens = slices.Clone(p.tokens)
			out.Set(reflect.ValueOf(p))
			return true
		// This owned wrapper adds only an immutable root string. Its current
		// corpus gate lives in ProtectedInput, never in pure reconciliation.
		// Copy the private field explicitly and retain it in the typed key.
		case reflect.TypeFor[adoptedPageAdapter]():
			a := v.Interface().(adoptedPageAdapter)
			page := cloneReplacementValue(reflect.ValueOf(a.PageAdapter))
			if !page.IsValid() {
				return false
			}
			a.PageAdapter = page.Interface().(PageAdapter)
			out.Set(reflect.ValueOf(a))
			return true
		}
		for i := 0; i < v.NumField(); i++ {
			field := out.Field(i)
			if !field.CanSet() {
				// The destination already has an identical nil owner. A live
				// owner or any other private field is outside the clone contract.
				if v.Type() == reflect.TypeFor[i18n.Catalog]() && v.Type().Field(i).Name == catalogProvenanceField && v.Field(i).IsZero() {
					continue
				}
				return false
			}
			if !copyReplacementValue(field, v.Field(i)) {
				return false
			}
		}
	case reflect.Map:
		if !v.IsNil() {
			// Memo maps use string keys, which can be copied without aliases.
			if v.Type().Key().Kind() != reflect.String {
				return false
			}
			out.Set(reflect.MakeMapWithSize(v.Type(), v.Len()))
			it := v.MapRange()
			for it.Next() {
				value := cloneReplacementValue(it.Value())
				if !value.IsValid() {
					return false
				}
				out.SetMapIndex(it.Key(), value)
			}
		}
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return v.IsZero()
	default:
		out.Set(v)
	}
	return true
}

// Preserve the private decoder fields without serializing them or losing
// nil/empty distinctions. Unknown data must retain the canonical reader.
func cloneBridgeField[T any](source T, destination *T) bool {
	copy := cloneReplacementValue(reflect.ValueOf(source))
	if !copy.IsValid() {
		return false
	}
	*destination = copy.Interface().(T)
	return true
}
