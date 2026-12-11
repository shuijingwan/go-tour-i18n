package sitecontent

import (
	"reflect"
	"slices"
	"strings"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Compare only the private activation projection. Historical receipts and
// the ordinary Surface currentness reader retain their exact identities.
func activationScopeMatches(root string, frozen, current IntegratedSurfaceScope) (bool, error) {
	if reflect.DeepEqual(frozen, current) {
		return true, nil
	}
	if len(frozen.Carried) != len(current.Carried) {
		return false, nil
	}
	type epoch struct {
		pkg             string
		frozen, current Reference
	}
	epochs := map[epoch]bool{}
	current.Carried = slices.Clone(current.Carried)
	const prefix = "data/translation-authorizations/"
	for i, old := range frozen.Carried {
		now := &current.Carried[i]
		if old.ID != now.ID || old.Package != now.Package || old.State != "carry" || now.State != "carry" ||
			len(old.Evidence) != len(now.Evidence) {
			continue
		}
		now.Evidence = slices.Clone(now.Evidence)
		for j, ref := range old.Evidence {
			live := now.Evidence[j]
			if ref.Path == live.Path || !strings.HasPrefix(ref.Path, prefix) || !strings.HasPrefix(live.Path, prefix) {
				continue
			}
			epochs[epoch{old.Package, ref, live}] = true
			now.Evidence[j] = ref
		}
	}
	current.Identity = ""
	current.Identity = identity(current)
	if len(epochs) == 0 || !reflect.DeepEqual(frozen, current) {
		return false, nil
	}
	v := newClosureValidation(root)
	for e := range epochs {
		c, err := v.inventoryCatalog()
		if err != nil {
			return false, err
		}
		if e.pkg != "tour-v1" {
			if err := c.UseTranslationPackage(e.pkg); err != nil {
				return false, err
			}
		}
		if err := i18n.VerifyActivationAuthorizationEpoch(root, c, frozen.Locale, e.pkg,
			i18n.GlossaryArchiveReference(e.frozen), i18n.GlossaryArchiveReference(e.current)); err != nil {
			return false, err
		}
	}
	return true, nil
}
