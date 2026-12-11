package i18n

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestActivationAuthorizationEpoch(t *testing.T) {
	root, c, _, snapshot := checkpointFixture(t)
	a, err := AssessCurrentTranslation(root, c, "zh-CN", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	installCheckpointTargets(t, root, c, a)
	establish := func() (*CurrentTranslationAuthorization, GlossaryArchiveReference) {
		t.Helper()
		a, path, err := EstablishCurrentTranslationAuthorization(root, c, "zh-CN", snapshot, true)
		if err != nil {
			t.Fatal(err)
		}
		return a, GlossaryArchiveReference{path, sum(mustReadAuthorizationFixture(t, root, path))}
	}
	old, frozen := establish()
	const machine = "internal/i18n/bridge_successor.go"
	priorMachine := mustReadAuthorizationFixture(t, root, machine)
	writeSnapshotSource(t, root, machine, append(bytes.Clone(priorMachine), '\n'))
	now, current := establish()
	verify := func() error {
		return VerifyActivationAuthorizationEpoch(root, c, old.Locale, old.Package, frozen, current)
	}
	if current == frozen || now.Units[0].AuthoritySHA == old.Units[0].AuthoritySHA ||
		now.Units[0].ValidationIdentity == old.Units[0].ValidationIdentity {
		t.Fatal("fixture did not establish a new machine epoch")
	}
	if err := verify(); err != nil {
		t.Fatal(err)
	}
	if sum(mustReadAuthorizationFixture(t, root, frozen.Path)) != frozen.SHA256 {
		t.Fatal("frozen authorization was rewritten")
	}
	for name, path := range map[string]string{
		"frozen-receipt": frozen.Path, "current-receipt": current.Path,
		"source": old.Units[0].Snapshot.SourcePath, "candidate": old.Units[0].Snapshot.CandidatePath,
		"canonical": old.Canonical[0].Path, "glossary": old.Glossary.Path,
		"review": old.UnifiedReview.Path, "original-A": old.Historical.Finalization.QCResults[0].Path,
		"machine-stale": machine,
	} {
		t.Run(name, func(t *testing.T) {
			b := mustReadAuthorizationFixture(t, root, path)
			defer writeSnapshotSource(t, root, path, b)
			writeSnapshotSource(t, root, path, append(bytes.Clone(b), ' '))
			if err := verify(); err == nil {
				t.Fatal("drift accepted")
			}
		})
	}
	t.Run("missing-frozen", func(t *testing.T) {
		b := mustReadAuthorizationFixture(t, root, frozen.Path)
		defer writeSnapshotSource(t, root, frozen.Path, b)
		if err := os.Remove(filepath.Join(root, frozen.Path)); err != nil {
			t.Fatal(err)
		}
		if err := verify(); err == nil {
			t.Fatal("missing record accepted")
		}
	})
	for name, change := range map[string]func(*CurrentTranslationAuthorization){
		"membership":           func(a *CurrentTranslationAuthorization) { a.Units[0].Snapshot.UnitID = "different-unit" },
		"incomplete-canonical": func(a *CurrentTranslationAuthorization) { a.Canonical = a.Canonical[:1] },
		"protected-input": func(a *CurrentTranslationAuthorization) {
			a.Units[0].ProtectedInputSHA = sum([]byte("different input"))
		},
		"other-field": func(a *CurrentTranslationAuthorization) { a.Normalization += "-different" },
	} {
		t.Run(name, func(t *testing.T) {
			bad := *now
			bad.Units = append([]CurrentTranslationAssessmentUnit(nil), now.Units...)
			change(&bad)
			bad.Identity = authorizationIdentity(bad)
			body := mustJSON(bad)
			ref := GlossaryArchiveReference{CurrentTranslationAuthorizationPath(&bad), sum(body)}
			writeSnapshotSource(t, root, ref.Path, body)
			defer os.Remove(filepath.Join(root, ref.Path))
			if err := VerifyActivationAuthorizationEpoch(root, c, old.Locale, old.Package, frozen, ref); err == nil {
				t.Fatal("non-epoch change accepted")
			}
		})
	}
}
