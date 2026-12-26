package sitecontent

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const installedShared008Receipt = "data/site-shell/shared-representation-successors/receipts/758c4e4888a3bb1d7fdbc324ea3cfd0c7ced531c6514deab75520bed0db27fa3.json"
const installedShared008ReceiptSHA = "0167896bdcab112a6eb7b6810aa70c341be8e411554a116b37e2a3ea9fca0da6"

// The original source epoch is still provable after another asset in the
// same package has advanced. Only the actual head can claim currentness.
func TestSharedRepresentationInstalledBasisDiagnosis(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root := repositoryRoot(t)
	ref := Reference{installedShared008Receipt, installedShared008ReceiptSHA}
	var r SharedRepresentationSuccessor
	if err := readReference(root, ref, &r); err != nil {
		t.Fatal(err)
	}
	if err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		g, err := loadSourceCurrent(root, v)
		if err != nil {
			return err
		}
		if err := checkSharedRepresentationSource(root, g, r, v); err != nil {
			return err
		}
		head, _, err := readSharedRepresentationHead(root, r.Request.Package, r.Request.AssetID, v)
		if err != nil || head == nil {
			t.Fatal("missing current head", err)
		}
		_, current, _, err := sharedReattestationBase(root, g, *head, v)
		if err != nil {
			return err
		}
		return checkSharedRepresentationCurrent(root, g, *current, v)
	}); err != nil {
		t.Fatal(err)
	}
}

// Engineering cannot silently adopt re-attestation in the real checkout.
// The positive acceptance path is covered by isolated publication tests.
// This optional checkout diagnostic is not a deterministic first-real-use
// gate. Both settled current dependencies and canonical stale dependencies are
// valid observations; corruption, pending publication and unrelated errors fail.
func installedRepresentationDependencyStaleSignal(err error) bool {
	if err == nil {
		return false
	}
	switch err.Error() {
	case "dependency re-attestation is stale", "shared dependency re-attestation stale", "canonical representation dependencies stale; exact dependency re-attestation required":
		return true
	}
	const prefix = "shared representation dependencies stale; exact shared dependency re-attestation required: "
	return strings.HasPrefix(err.Error(), prefix) && validPath(strings.TrimPrefix(err.Error(), prefix))
}

func TestSharedRepresentationInstalledNeedsReattestation(t *testing.T) {
	for _, example := range []struct {
		message string
		stale   bool
	}{
		{"dependency re-attestation is stale", true}, {"shared dependency re-attestation stale", true},
		{"canonical representation dependencies stale; exact dependency re-attestation required", true},
		{"shared representation dependencies stale; exact shared dependency re-attestation required: internal/sitecontent/structured.go", true},
		{"unexpected EOF", false}, {"current authorization stale", false}, {"mutation=unknown: pending publication", false},
		{"unrelated error: dependency re-attestation is stale", false},
		{"shared representation dependencies stale; exact shared dependency re-attestation required: ../outside", false},
	} {
		if got := installedRepresentationDependencyStaleSignal(fmt.Errorf("%s", example.message)); got != example.stale {
			t.Fatalf("currentness signal classification: %q -> %t", example.message, got)
		}
	}
	root := repositoryRoot(t)
	if _, err := os.Stat(pathJoin(root, installedShared008Receipt)); os.IsNotExist(err) {
		t.Skip("installed authority unavailable")
	} else if err != nil {
		t.Fatal(err)
	}
	var observed error
	// Inspect representation/source currentness only, not the whole locale's
	// language plan, completion, or current Translation authorization assessment.
	err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		_, observed = LoadCurrent(root, v)
		if observed != nil && !installedRepresentationDependencyStaleSignal(observed) {
			return observed
		}
		return nil
	})
	if err != nil {
		t.Fatal("installed representation currentness diagnostic failed", err)
	}
	if observed == nil {
		t.Log("INSTALLED_REPRESENTATION_DEPENDENCIES=current")
	} else {
		t.Logf("INSTALLED_REPRESENTATION_DEPENDENCIES=stale CANONICAL_ERROR=%v", observed)
	}
}
