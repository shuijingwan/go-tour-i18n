package sitecontent

import (
	"archive/zip"
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const shared008RequestPath = "tmp/shared-structured-representation/site-v2-shell-site-tmpl-surface008-request.json"
const shared008RequestSHA = "f792f1df3a59d1cda519dd42b932f7b96bf50b8749253b20fef9eade8eac6f9b"

func shared008Request(t *testing.T) (string, SharedRepresentationRequest) {
	t.Helper()
	root := repositoryRoot(t)
	// The immutable receipt contains the complete original request. Its
	// canonical encoding must match the separately pinned first-use SHA.
	// The optional local copy, if present, must still be exactly the same.
	var receipt SharedRepresentationSuccessor
	if err := readReference(root, Reference{installedShared008Receipt, installedShared008ReceiptSHA}, &receipt); err != nil {
		t.Fatal(err)
	}
	b, err := Encode(receipt.Request)
	if err != nil || digest(b) != shared008RequestSHA {
		t.Fatal("retained request bytes/SHA", err)
	}
	if local, err := readRegular(root, shared008RequestPath); err == nil {
		if !bytes.Equal(local, b) {
			t.Fatal("local request differs from the exact retained request")
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var q SharedRepresentationRequest
	if err := StrictJSON(b, &q); err != nil {
		t.Fatal(err)
	}
	return root, q
}

func TestSharedRepresentationHistoricalUnitsEvidence(t *testing.T) {
	root, q := shared008Request(t)
	r, _, _, err := readStructuredGeneration(root, q.Generation)
	if err != nil {
		t.Fatal(err)
	}
	refs := []Reference{r.Bundle}
	if r.CarryForward != nil {
		refs = append(refs, r.CarryForward.CurrentBundle)
	}
	for _, ref := range refs {
		b, err := readRegular(root, ref.Path)
		if err != nil || digest(b) != ref.SHA256 {
			t.Fatal("frozen archive", err)
		}
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range z.File {
			if strings.HasSuffix(f.Name, "internal/sitecontent/units.go") {
				t.Fatal("classification assumption changed: units.go is now a historical Bundle member")
			}
		}
	}
	var head Reference
	b, err := readRegular(root, ShellRepresentationCurrent)
	if err != nil {
		t.Fatal(err)
	}
	if err := StrictJSON(b, &head); err != nil {
		t.Fatal(err)
	}
	// The stored inputs remain exact historical evidence. Current eligibility
	// independently checks the installed Homepage and its parser provenance.
	if err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		g, err := loadSourceCurrent(root, v)
		if err != nil {
			return err
		}
		home, err := currentShellRepresentationDependencies(root, g, head, v)
		if err != nil {
			return err
		}
		for _, name := range []string{"internal/sitecontent/units.go", "internal/sitecontent/shell_reconstruction.go", "internal/sitecontent/shell_representation_successor.go"} {
			found := false
			for _, input := range home.Inputs {
				if input.Reference.Path == name && validSHA(input.Reference.SHA256) {
					found = true
				}
			}
			if !found {
				t.Fatal("missing frozen Homepage dependency", name)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSharedRepresentationExactRequestHistoricalBoundary(t *testing.T) {
	done := contentidentity.BeginMemoization()
	defer done()
	root, q := shared008Request(t)
	ref := Reference{installedShared008Receipt, installedShared008ReceiptSHA}
	if err := withReadonlyStructuredValidation(root, func(v *structuredSuccessorValidation) error {
		raw, err := readRegular(root, q.Path)
		if err != nil {
			return err
		}
		r, err := readSharedRepresentationReceipt(root, ref, raw, v, map[Reference]bool{})
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(r.Request, q) || len(r.Released) != 1 || r.Released[0].SlotID != q.Slots[0] {
			t.Fatal("request/consumed evidence/topology changed")
		}
		g, err := loadSourceCurrent(root, v)
		if err != nil {
			return err
		}
		return checkSharedRepresentationSource(root, g, *r, v)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSharedRepresentationIndependentAuthorityDrift(t *testing.T) {
	for _, name := range []string{"internal/sitecontent/units.go", "internal/sitecontent/unclassified-authority.go"} {
		old := []ShellRepresentationInput{{Reference: Reference{name, strings.Repeat("a", 64)}, Mode: 0644}}
		current := []ShellRepresentationInput{{Reference: Reference{name, strings.Repeat("b", 64)}, Mode: 0644}}
		if _, err := shellDependencyChanges(old, current); err == nil || !strings.Contains(err.Error(), "non-parser representation authority drift") {
			t.Fatal("another family's parser list granted drift permission", name, err)
		}
	}
}
