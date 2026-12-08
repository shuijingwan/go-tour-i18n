package sitecontent

import (
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

type bridgeReconstructionKey struct {
	reference    Reference
	mode         string
	derivedCodec bool
}

type cachedBridgeReconstruction struct {
	input  *i18n.Catalog
	result *i18n.SameUnitBridgeResolution
}

// Share the existing command-owned closure/projection scope. The i18n reader
// validates all disk dependencies before AND after every resolver invocation.
// This function only memoizes a deterministic typed reconstruction result.
func (v *closureValidation) resolveBridgeReconstruction(root string, c *i18n.Catalog, mode string, ref i18n.GlossaryArchiveReference, build func() (*i18n.SameUnitBridgeResolution, error)) (*i18n.SameUnitBridgeResolution, error) {
	if root != v.root {
		return nil, fmt.Errorf("bridge invocation root drift")
	}
	// A construction decorator carries a readonly proof lifetime, not a new
	// representation. Keep it in the native callback but exclude that mutable
	// owner from the immutable key, as the Page replacement resolver does.
	construction := c
	c = originalBridgeCatalog(c)
	canonical := func() (*i18n.SameUnitBridgeResolution, error) {
		v.count("bridge-reconstruction-build:" + ref.Path)
		return build()
	}
	// Historical reconstruction keys bind an exact Unit. The legacy whole
	// historical mode remains distinct for existing resolver clients/tests.
	historicalUnit, exactHistorical := strings.CutPrefix(mode, "historical:")
	_, hexErr := hex.DecodeString(historicalUnit)
	knownMode := mode == "current" || mode == "historical" || (exactHistorical && len(historicalUnit) == 64 && hexErr == nil)
	adopted := false
	for _, a := range c.Adapted {
		switch page := a.Adapter.(type) {
		case PageAdapter, ShellPageAdapter:
		case adoptedPageAdapter:
			// This closed adapter adds only its immutable root plus the current
			// corpus gate to PageAdapter. The root remains in the exact typed
			// key. Current and historical entries remain separate; foreign roots
			// and unknown domains retain their native reader.
			if !knownMode || page.root != root {
				return canonical()
			}
			adopted = true
		default:
			return canonical()
		}
	}
	input := replacementCatalogData(c)
	if !reusableDerivedCodec(c) {
		return canonical()
	}
	key := bridgeReconstructionKey{Reference{Path: ref.Path, SHA256: ref.SHA256}, mode, c.DerivedTransportCodecReader != nil}
	for _, cached := range v.bridgeReconstructions[key] {
		if reflect.DeepEqual(&input, cached.input) {
			if adopted {
				// Re-observe the extra adapter condition on EVERY hit. It is not
				// a saved currentness verdict. An unavailable/failed preparation
				// falls back to the native builder, preserving its own result and
				// failure semantics even if this gate was outside its scope.
				v.count("bridge-source-observation:" + ref.Path)
				if err := observeBridgeCorpus(root, construction); err != nil {
					v.count("bridge-source-observation-fallback:" + ref.Path)
					return canonical()
				}
			}
			private := cloneReplacementValue(reflect.ValueOf(cached.result))
			if !private.IsValid() {
				return canonical()
			}
			v.count("bridge-reconstruction-reuse:" + ref.Path)
			return private.Interface().(*i18n.SameUnitBridgeResolution), nil
		}
	}
	r, err := canonical()
	if err != nil {
		return nil, err
	}
	for _, a := range r.Adapters {
		switch a.(type) {
		case PageAdapter, *approvedOrdinaryBridge, *whitespaceOrdinaryBridge, *surfacePageTransport:
			// Closed source-owned data decoders. The private copies retain
			// all teaching mappings, opaque payloads and source coordinates.
			// No runtime reader or authorization verdict is copied.
		default:
			return r, nil
		}
	}
	count := 0
	for _, entries := range v.bridgeReconstructions {
		count += len(entries)
	}
	if count < 8 {
		privateInput := cloneReplacementValue(reflect.ValueOf(&input))
		privateResult := cloneReplacementValue(reflect.ValueOf(r))
		if !privateInput.IsValid() || !privateResult.IsValid() {
			return r, nil
		}
		if v.bridgeReconstructions == nil {
			v.bridgeReconstructions = map[bridgeReconstructionKey][]cachedBridgeReconstruction{}
		}
		v.bridgeReconstructions[key] = append(v.bridgeReconstructions[key], cachedBridgeReconstruction{
			privateInput.Interface().(*i18n.Catalog),
			privateResult.Interface().(*i18n.SameUnitBridgeResolution),
		})
	}
	return r, nil
}

// Preserve the native decorator's observation owner as well as its gate. An
// unwrapped caller remains eager. A wrapped caller may share only the proof
// lifetime already owned/closed by withBridgeConstructionEnvironment; this
// function creates no scope and cannot carry a verdict across invocations.
func observeBridgeCorpus(root string, c *i18n.Catalog) error {
	for _, unit := range c.Adapted {
		page, ok := unit.Adapter.(observedBridgePage)
		if !ok || page.root != root || page.proof == nil || page.proof.guard.root != root {
			continue
		}
		adopted, ok := page.original.(adoptedPageAdapter)
		if ok && adopted.root == root {
			return CheckUnifiedCorpus(root, page.proof)
		}
	}
	return CheckUnifiedCorpus(root)
}
