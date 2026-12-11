package i18n

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

// VerifyActivationAuthorizationEpoch compares two exact, canonical
// checkpoints for an already reviewed activation. It grants no eligibility
// to the frozen machine epoch.
func VerifyActivationAuthorizationEpoch(root string, c *Catalog, locale, pkg string, frozen, current GlossaryArchiveReference) error {
	read := func(ref GlossaryArchiveReference) (CurrentTranslationAuthorization, error) {
		var a CurrentTranslationAuthorization
		b, err := readCompatibilityReference(root, ref)
		if err != nil {
			return a, err
		}
		if err := contentidentity.StrictJSON(b, &a); err != nil {
			return a, err
		}
		if a.Schema != CurrentTranslationAuthorizationSchema || a.Locale != locale || a.Package != pkg ||
			!a.Ready() || len(a.Canonical) != len(a.Units) || a.Identity != authorizationIdentity(a) ||
			ref.Path != CurrentTranslationAuthorizationPath(&a) {
			return a, fmt.Errorf("activation authorization identity or canonical scope mismatch: %s", ref.Path)
		}
		return a, nil
	}
	old, err := read(frozen)
	if err != nil {
		return err
	}
	now, err := read(current)
	if err != nil {
		return err
	}
	if !sameActivationAuthorizationEpoch(old, now) {
		return fmt.Errorf("activation authorization changed outside its machine epoch")
	}
	if err := checkFlatHistoricalIntegrity(root, c, &old.Historical); err != nil {
		return err
	}
	checked, err := CheckCurrentTranslationAuthorization(root, c, current.Path)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(*checked, now) {
		return fmt.Errorf("activation current authorization changed during verification")
	}
	for _, ref := range []GlossaryArchiveReference{frozen, current} {
		if _, err := readCompatibilityReference(root, ref); err != nil {
			return err
		}
	}
	return nil
}

func sameActivationAuthorizationEpoch(frozen, current CurrentTranslationAuthorization) bool {
	if len(frozen.Units) != len(current.Units) {
		return false
	}
	frozen.Identity = current.Identity
	frozen.Units = slices.Clone(frozen.Units)
	for i := range frozen.Units {
		if !validSHA256(frozen.Units[i].AuthoritySHA) || !validSHA256(frozen.Units[i].ValidationIdentity) {
			return false
		}
		frozen.Units[i].AuthoritySHA = current.Units[i].AuthoritySHA
		frozen.Units[i].ValidationIdentity = current.Units[i].ValidationIdentity
	}
	return reflect.DeepEqual(frozen, current)
}
