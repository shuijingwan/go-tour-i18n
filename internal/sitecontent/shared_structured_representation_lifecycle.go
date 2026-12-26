package sitecontent

import (
	"bytes"
	"fmt"
	"reflect"

	"github.com/shuijingwan/go-tour-i18n/internal/i18n"
)

// Resolve both immutable epochs. A release never substitutes for the new
// source authority or for an accepted language target.
func representedSourceDocument(root string, source StructuredSourceSuccessor, ref Reference, ctx *structuredSuccessorValidation) (Document, error) {
	var header SharedRepresentationSuccessor
	if err := ctx.guard.readReference(root, ref, &header); err != nil {
		return Document{}, err
	}
	prior, err := sharedRepresentationSourceHead(header, ctx)
	if err != nil || header.Request.Package != source.Package || source.Replacement == nil {
		return Document{}, fmt.Errorf("shared release source authority mismatch: %v", err)
	}
	if err := checkStructuredHeadAncestor(structuredSourceHead{authority: &source}, prior.ref, ctx); err != nil {
		return Document{}, err
	}
	old, err := readRegularReference(root, prior.authority.Body)
	if err != nil {
		return Document{}, err
	}
	r, err := readSharedRepresentationReceipt(root, ref, old, ctx, map[Reference]bool{})
	if err != nil {
		return Document{}, err
	}
	base, err := sharedRepresentationEpochBase(root, *r, ctx)
	if err != nil || !reflect.DeepEqual(base, prior.authority.Current) {
		return Document{}, fmt.Errorf("shared release epoch basis mismatch")
	}
	var consumed StructuredGeneration
	if err := ctx.guard.readReference(root, r.Request.Generation, &consumed); err != nil {
		return Document{}, err
	}
	if _, err := sharedFrozenProfilePaths(r.Inputs, consumed.Bundle.Path); err != nil {
		return Document{}, err
	}
	// Validate the frozen registry, not the replacement contributor.
	var corpusSHA string
	for _, input := range r.Inputs {
		if input.Reference.Path == i18n.GlossaryCorpusPath {
			corpusSHA = input.Reference.SHA256
		}
	}
	if _, err := historicalSharedOwnerCorpus(root, corpusSHA, *r, ctx); err != nil {
		return Document{}, err
	}
	raw, err := readRegularReference(root, source.Body)
	if err != nil {
		return Document{}, err
	}
	return projectSharedReleases(source.Current, raw, prior.authority.Current, *r)
}

func verifySourceDocument(root string, source StructuredSourceSuccessor, doc Document, ctx *structuredSuccessorValidation) error {
	want := source.Current
	ref, err := sharedDocumentAuthority(doc)
	if err != nil {
		return err
	}
	if ref != nil {
		want, err = representedSourceDocument(root, source, *ref, ctx)
		if err != nil {
			return err
		}
	}
	if !reflect.DeepEqual(doc, want) {
		return fmt.Errorf("source successor representation drift")
	}
	return ctx.verifyObserved()
}

func (v *closureValidation) verifyArchivedSharedRepresentation(root string, a StructuredAsset, raw []byte, files map[string][]byte) error {
	ref, err := sharedDocumentAuthority(*a.Document)
	if err != nil {
		return err
	}
	if ref == nil {
		return nil
	}
	ctx := successorValidation(root, []*structuredSuccessorValidation{v.readonlySuccessors})
	var header SharedRepresentationSuccessor
	if err := v.readReference(root, *ref, &header); err != nil {
		return err
	}
	if header.Request.AssetID != a.ID || header.Request.Package != a.Package || header.Request.Path != a.Document.Path {
		return fmt.Errorf("archived shared owner mismatch")
	}
	if header.Request.SourceSHA != digest(raw) {
		var sourceRef Reference
		if err := StrictJSON(files["inputs/"+structuredSourceCurrent(a.Document.Path)], &sourceRef); err != nil {
			return err
		}
		pointer, err := Encode(*ref)
		if err != nil || !bytes.Equal(pointer, files["inputs/"+sharedRepresentationHead(a.Package, a.ID)]) || (a.Assessment != nil && a.Assessment.SourceSuccessor != nil && *a.Assessment.SourceSuccessor != sourceRef) {
			return fmt.Errorf("archived shared source pointer mismatch")
		}
		source, err := ctx.check(sourceRef, 0)
		if err != nil || source.Package != a.Package || digest(files["inputs/"+sourceRef.Path]) != sourceRef.SHA256 || source.Body.SHA256 != digest(raw) {
			return fmt.Errorf("archived shared source binding mismatch: %v", err)
		}
		if err := verifySourceDocument(root, *source, *a.Document, ctx); err != nil {
			return err
		}
	} else {
		r, err := readSharedRepresentationReceipt(root, *ref, raw, ctx, map[Reference]bool{})
		if err != nil {
			return err
		}
		if r.RegistrySHA != a.SourceSHA || !reflect.DeepEqual(sharedRepresentationDocument(*r), *a.Document) {
			return fmt.Errorf("archived shared representation owner mismatch")
		}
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
	return ctx.verifyObserved()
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
	ctx := successorValidation(root, []*structuredSuccessorValidation{v.readonlySuccessors})
	ref, err := sharedDocumentAuthority(*a.Document)
	if err != nil {
		return false, err
	}
	if composed {
		if current {
			var header SharedRepresentationSuccessor
			if err := ctx.guard.readReference(root, *ref, &header); err != nil {
				return false, err
			}
			if header.Request.SourceSHA != a.Document.SourceSHA {
				// The unchanged release is part of a source delta, not a new release.
				return false, nil
			}
			g, err := v.loadCurrent(root)
			if err != nil {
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
		var parent SharedRepresentationSuccessor
		sameEpoch := false
		if r.Previous != nil {
			if err := ctx.guard.readReference(root, *r.Previous, &parent); err != nil {
				return false, err
			}
			sameEpoch = parent.Request.SourceSHA == r.Request.SourceSHA
			if sameEpoch || hasSharedDocumentAuthority(*old.Document) {
				previous = withSharedDocumentAuthority(previous, *r.Previous)
			}
		}
		if reflect.DeepEqual(previous, *old.Document) {
			matched = true
			break
		}
		if !sameEpoch {
			break
		}
		r = &parent // The full receipt chain was already validated above.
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
	head, err := sharedRepresentationSourceHead(r, ctx)
	if err != nil {
		return err
	}
	source, sourceRef := head.authority, head.ref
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
	basis, err := sharedRepresentationEpochBase(root, r, ctx)
	if err != nil || !reflect.DeepEqual(basis, source.Current) || !sourceBaselineInAncestry(root, *source, old, oldRaw, 0, ctx) {
		return fmt.Errorf("shared composition source/predecessor representation mismatch")
	}
	return nil
}
