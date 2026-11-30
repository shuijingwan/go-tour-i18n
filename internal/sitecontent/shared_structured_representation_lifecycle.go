package sitecontent

import (
	"fmt"
	"reflect"
	"strings"
)

func (v *closureValidation) verifyArchivedSharedRepresentation(root string, a StructuredAsset, raw []byte, files map[string][]byte) error {
	ref, err := sharedDocumentAuthority(*a.Document)
	if err != nil {
		return err
	}
	if ref == nil {
		return nil
	}
	ctx := successorValidation(root, nil)
	r, err := readSharedRepresentationReceipt(root, *ref, raw, ctx, map[Reference]bool{})
	if err != nil {
		return err
	}
	if r.Request.Package != a.Package || r.Request.AssetID != a.ID || r.RegistrySHA != a.SourceSHA || !reflect.DeepEqual(sharedRepresentationDocument(*r), *a.Document) {
		return fmt.Errorf("archived shared representation owner mismatch")
	}
	for ref := *ref; ; {
		if digest(files["inputs/"+ref.Path]) != ref.SHA256 {
			return fmt.Errorf("shared representation receipt missing from frozen Bundle")
		}
		var node SharedRepresentationSuccessor
		if err := v.readReference(root, ref, &node); err != nil {
			return err
		}
		if node.Previous == nil {
			break
		}
		ref = *node.Previous
	}
	return ctx.aggregateVerify()
}

func (v *closureValidation) sharedRepresentationAssessment(root string, a, old StructuredAsset, raw, currentRaw []byte, current bool) (bool, error) {
	if a.Document == nil || old.Document == nil || !hasSharedDocumentAuthority(*a.Document) || a.ID != old.ID || a.Package != old.Package || a.TargetPath != old.TargetPath || a.Document.Path != old.Document.Path || old.Document.SourceSHA != digest(raw) {
		return false, nil
	}
	composed := a.Document.SourceSHA != old.Document.SourceSHA
	if !composed && a.SourceSHA != old.SourceSHA {
		return false, nil
	}
	if composed && !sharedTranslationOwner(a.Package, *a.Document) {
		return false, fmt.Errorf("unsupported shared source/representation composition owner")
	}
	ctx := successorValidation(root, nil)
	ref, err := sharedDocumentAuthority(*a.Document)
	if err != nil {
		return false, err
	}
	if composed {
		if current {
			g, err := v.loadCurrent(root)
			if err != nil {
				return false, err
			}
			var header SharedRepresentationSuccessor
			if err := ctx.guard.readReference(root, *ref, &header); err != nil {
				return false, err
			}
			currentRaw, err = currentSharedRepresentationRaw(root, g, header.Request, ctx)
			if err != nil {
				return false, err
			}
		}
		if digest(currentRaw) != a.Document.SourceSHA {
			return false, fmt.Errorf("shared composition current source bytes mismatch")
		}
	} else {
		currentRaw = raw
	}
	r, err := readSharedRepresentationReceipt(root, *ref, currentRaw, ctx, map[Reference]bool{})
	if err != nil {
		return false, err
	}
	if !reflect.DeepEqual(sharedRepresentationDocument(*r), *a.Document) || r.Request.Package != a.Package || r.Request.AssetID != a.ID || r.Request.Path != a.Document.Path || r.RegistrySHA != a.SourceSHA {
		return false, fmt.Errorf("shared representation assessment owner mismatch")
	}
	if current {
		g, err := v.loadCurrent(root)
		if err != nil {
			return false, err
		}
		head, _, err := readSharedRepresentationHead(root, a.Package, a.ID, ctx)
		if err != nil {
			return false, err
		}
		if head == nil || *head != *ref {
			return false, fmt.Errorf("shared representation is not exact current head")
		}
		if err := checkSharedRepresentationCurrent(root, g, *r, ctx); err != nil {
			return false, err
		}
	}
	if composed {
		if err := sharedSourceRepresentationComposition(root, *r, *old.Document, raw, current, ctx); err != nil {
			return false, err
		}
		return true, ctx.aggregateVerify()
	}
	matched := false
	for depth := 0; depth < 32; depth++ {
		previous := shellDocument(r.Old)
		if r.Previous != nil {
			previous = withSharedDocumentAuthority(previous, *r.Previous)
		}
		if reflect.DeepEqual(previous, *old.Document) {
			matched = true
			break
		}
		if r.Previous == nil {
			break
		}
		r, err = readSharedRepresentationReceipt(root, *r.Previous, raw, ctx, map[Reference]bool{})
		if err != nil {
			return false, err
		}
	}
	if err := ctx.aggregateVerify(); err != nil {
		return false, err
	}
	return matched, nil
}

// A source successor freezes its event representation. A later shared receipt
// owns the current representation, while retaining that exact source basis.
// Historical validation uses immutable receipts and archived raw bytes; only a
// current assessment additionally requires today's source selector.
func sharedSourceRepresentationComposition(root string, r SharedRepresentationSuccessor, old Document, oldRaw []byte, current bool, ctx *structuredSuccessorValidation) error {
	var source *StructuredSourceSuccessor
	var sourceRef Reference
	for _, ref := range r.SourceAuthority {
		if !strings.HasPrefix(ref.Path, StructuredSourceSuccessorRoot+"receipts/") {
			continue
		}
		s, err := checkStructuredSourceSuccessor(root, ref, 0, ctx)
		if err != nil {
			return err
		}
		if s.Package != r.Request.Package || s.Current.Path != r.Request.Path {
			continue
		}
		if source != nil {
			return fmt.Errorf("ambiguous shared composition source authority")
		}
		source, sourceRef = s, ref
	}
	if source == nil || source.Previous.Path != r.Request.Path || source.Body.SHA256 != r.Request.SourceSHA || source.Current.SourceSHA != r.Request.SourceSHA || r.Old.SourceSHA != r.Request.SourceSHA || r.New.SourceSHA != r.Request.SourceSHA {
		return fmt.Errorf("shared composition exact source authority mismatch")
	}
	if current {
		b, err := ctx.guard.readRegular(root, structuredSourceCurrent(r.Request.Path))
		if err != nil {
			return err
		}
		var selected Reference
		if err := StrictJSON(b, &selected); err != nil {
			return err
		}
		if selected != sourceRef {
			return fmt.Errorf("shared composition source is not exact current selector")
		}
	}
	// Compare the frozen source representation with the shared chain's frozen
	// basis, never with the downstream current Document.
	basis := r
	for depth := 0; basis.Previous != nil; depth++ {
		if depth >= 32 {
			return fmt.Errorf("shared composition ancestry exceeded")
		}
		var parent SharedRepresentationSuccessor
		if err := ctx.guard.readReference(root, *basis.Previous, &parent); err != nil {
			return err
		}
		basis = parent // readSharedRepresentationReceipt already verified this chain.
	}
	if !reflect.DeepEqual(shellDocument(basis.Old), source.Current) || !sourceBaselineInAncestry(root, *source, old, oldRaw, 0, ctx) {
		return fmt.Errorf("shared composition source/predecessor representation mismatch")
	}
	return nil
}
