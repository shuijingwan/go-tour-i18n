package i18n

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path"
)

// CheckGlossaryReplacement admits only an existing archived glossary. A
// recorded failure also preserves the reviewed bytes for a finding repair.
// This is never evidence of eligibility for downstream language work.
func CheckGlossaryReplacement(root, locale, prior string, bundle, next []byte) error {
	m, err := CheckUnifiedGlossaryBundle(root, bundle)
	if err != nil {
		return err
	}
	if m.Role != "generation" || m.Locale != locale || m.GlossarySHA != prior {
		return fmt.Errorf("wrong glossary Generation role, locale or prior")
	}
	if _, _, err := LoadLanguageAuditPolicy(root, locale, nil); err != nil {
		return err
	}
	if err := validateUnifiedReviewGlossary(locale, next); err != nil {
		return err
	}
	if _, err := readArchivedGlossary(root, locale, prior); err != nil {
		return fmt.Errorf("preserved glossary required before replacement: %w", err)
	}
	reviews, err := unifiedReviewsForInstalledBytes(root, locale, true)
	if err != nil {
		return err
	}
	if len(reviews) == 0 {
		return RequireCurrentGlossaryReview(root, locale)
	}
	return nil
}

// ReplaceLocaleAsset installs one complete file. Pin the directory, serialize
// cooperating writers and repeat the caller's exact input/authority checks
// after staging. A failed rename, sync or final observation is never replayed.
func ReplaceLocaleAsset(root, locale, target, prior string, next []byte, check func() error) (mutation string, err error) {
	if locale == "en" || ValidateLocaleName(locale) != nil || (target != glossaryReviewGlossaryPath(locale) &&
		target != "internal/tour/ui/"+locale+".json" && target != "locales/"+locale+"/article-metadata.json") {
		return "none", fmt.Errorf("invalid locale replacement target")
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return "none", err
	}
	defer r.Close()
	old, info, err := readLocalePolicyAdoptionFile(r, target)
	if err != nil || sum(old) != prior {
		return "none", fmt.Errorf("missing, unsafe or changed target %s: %v", target, err)
	}
	parent := path.Dir(target)
	dir, err := r.Open(parent)
	if err != nil {
		return "none", err
	}
	defer dir.Close()
	unlock, err := lockLocalePolicyAdoption(dir)
	if err != nil {
		return "none", err
	}
	defer unlock()
	pinned, err := r.OpenRoot(parent)
	if err != nil {
		return "none", err
	}
	defer pinned.Close()
	locked, err := dir.Stat()
	st, e := pinned.Stat(".")
	if err != nil || e != nil || !os.SameFile(locked, st) {
		return "none", fmt.Errorf("replacement directory changed")
	}
	recheck := func() error {
		if err := check(); err != nil {
			return err
		}
		b, current, err := readLocalePolicyAdoptionFile(r, target)
		now, e := r.Stat(parent)
		if err != nil || e != nil || !os.SameFile(now, locked) || !os.SameFile(info, current) || !bytes.Equal(old, b) {
			return fmt.Errorf("concurrent locale asset mutation: %s", target)
		}
		return nil
	}
	if bytes.Equal(next, old) {
		return "none", recheck()
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "none", err
	}
	temp := ".locale-replacement-" + hex.EncodeToString(id[:])
	f, err := pinned.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "none", err
	}
	defer func() {
		if temp != "" {
			if e := pinned.Remove(temp); e != nil && !os.IsNotExist(e) {
				mutation, err = "unknown", fmt.Errorf("staging cleanup failed: %w (operation: %v)", e, err)
			}
		}
	}()
	if _, err = f.Write(next); err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "none", err
	}
	if err := recheck(); err != nil {
		return "none", err
	}
	staged, _, err := readLocalePolicyAdoptionFile(pinned, temp)
	if err != nil || !bytes.Equal(staged, next) {
		return "none", fmt.Errorf("staged replacement changed")
	}
	if err := pinned.Rename(temp, path.Base(target)); err != nil {
		return "unknown", err
	}
	temp = ""
	if err := dir.Sync(); err != nil {
		return "unknown", err
	}
	saved, _, err := readLocalePolicyAdoptionFile(r, target)
	if err != nil || !bytes.Equal(saved, next) {
		return "unknown", fmt.Errorf("unconfirmed locale asset publication: %v", err)
	}
	return "known", nil
}
