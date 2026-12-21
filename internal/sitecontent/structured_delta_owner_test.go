package sitecontent

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStructuredDeltaAncestryReadonlyOwner(t *testing.T) {
	root, parent, consumption, baseline, _ := consumedReplacementFixture(t)
	proposal, input := replacementProposalFixture(t, root, parent, consumption)
	installed, err := ApplyConsumedStructuredSourceReplacement(root, proposal, input.PredecessorIdentity, input.PriorPointer.SHA256, currentFixtureCorpusSHA(t, root))
	if err != nil {
		t.Fatal(err)
	}
	a, err := CheckStructuredSourceSuccessor(root, installed.Receipt)
	if err != nil {
		t.Fatal(err)
	}
	b, err := newClosureValidation(root).historicalStructuredClosure(root, baseline, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	plan := StructuredPlan{Locale: "zh-CN"}
	asset := StructuredAsset{Package: a.Package, Document: &a.Current, Assessment: &StructuredAssessment{SourceSuccessor: &installed.Receipt}}
	// The unchanged eager path is the differential semantic oracle.
	want, err := sourceDeltaFromBaseline(root, plan.Locale, *a, b)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, _ := Encode(want)
	var previous *structuredSuccessorValidation
	for invocation := 0; invocation < 2; invocation++ {
		var owned *structuredSuccessorValidation
		err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
			owned = owner
			if owner == previous || len(owner.proofs) != 0 {
				return fmt.Errorf("proof escaped invocation")
			}
			owner.builds = map[Reference]int{}
			validation := newClosureValidation(root)
			validation.readonlySuccessors = owner
			for consumer := 0; consumer < 4; consumer++ {
				carry, err := sourceDeltaCarry(root, plan, asset, b, owner)
				if err != nil {
					return err
				}
				delta, err := sourceDeltaFromBaseline(root, plan.Locale, *a, b, owner)
				if err != nil {
					return err
				}
				got, _ := Encode(delta)
				if !bytes.Equal(got, wantBytes) || !reflect.DeepEqual(carry, want.Carry) {
					return fmt.Errorf("delta bytes/identity or carry changed")
				}
				var assessment StructuredAssessment
				ok, err := validation.sourceExpansionAssessment(root, plan, asset, b, &assessment)
				if err != nil {
					return err
				}
				if !ok || assessment.Classification != "affected" || assessment.SourceSuccessor == nil || *assessment.SourceSuccessor != installed.Receipt {
					return fmt.Errorf("source assessment/owner changed")
				}
			}
			if len(owner.builds) != 2 || owner.builds[parent] != 1 || owner.builds[installed.Receipt] != 1 {
				return fmt.Errorf("repeated/non-exact rebuilds: %v", owner.builds)
			}
			// A different exact ref cannot reuse a proof just because the bytes match.
			bad := installed.Receipt
			bad.SHA256 = digest([]byte("wrong SHA"))
			if _, err := owner.check(bad, 0); err == nil {
				return fmt.Errorf("wrong SHA reused")
			}
			bad = installed.Receipt
			bad.Path = "data/same-successor-copy.json"
			writeFixture(t, root, bad.Path, mustSharedFixtureBytes(t, root, installed.Receipt.Path))
			if _, err := owner.check(bad, 0); err == nil {
				return fmt.Errorf("noncanonical path reused")
			}
			other, err := owner.check(parent, 0)
			if err != nil || other.Identity == a.Identity {
				return fmt.Errorf("different successor aliased: %v", err)
			}
			if _, err := owner.check(installed.Receipt, 32); err == nil {
				return fmt.Errorf("memo bypassed ancestry depth")
			}
			return validation.verify()
		})
		if err != nil {
			t.Fatal(err)
		}
		if owned.readonlyOwner {
			t.Fatal("readonly lifetime escaped")
		}
		previous = owned
	}
	// Reuse may defer observations only until this same invocation's exit.
	// Changes with identical lengths/mtime and altered modes still fail closed.
	for _, kind := range []string{"body", "receipt", "parent", "consumption", "source", "manifest", "mode", "missing", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			name := input.Body.Path
			switch kind {
			case "receipt":
				name = installed.Receipt.Path
			case "parent":
				name = parent.Path
			case "consumption":
				name = consumption.Path
			case "source":
				name = a.Previous.Path
			case "manifest":
				name = SourceManifestPath
			}
			full := filepath.Join(root, filepath.FromSlash(name))
			original, readErr := os.ReadFile(full)
			info, statErr := os.Lstat(full)
			existed := readErr == nil && statErr == nil
			if !existed && !os.IsNotExist(readErr) {
				t.Fatal(readErr)
			}
			defer func() {
				_ = os.Remove(full)
				if existed {
					writeFixture(t, root, name, original)
					if err := os.Chmod(full, info.Mode().Perm()); err != nil {
						t.Fatal(err)
					}
				}
			}()
			err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
				if _, err := sourceDeltaCarry(root, plan, asset, b, owner); err != nil {
					return err
				}
				switch kind {
				case "mode":
					return os.Chmod(full, info.Mode().Perm()^0100)
				case "missing":
					return os.Remove(full)
				case "symlink":
					if err := os.Remove(full); err != nil {
						return err
					}
					target := filepath.Join(t.TempDir(), "same-bytes")
					if err := os.WriteFile(target, original, 0600); err != nil {
						return err
					}
					return os.Symlink(target, full)
				default:
					changed := bytes.Clone(original)
					if len(changed) > 0 {
						changed[len(changed)/2] ^= 1
					} else {
						changed = []byte("unexpected new manifest")
					}
					writeFixture(t, root, name, changed)
					if existed {
						return os.Chtimes(full, info.ModTime(), info.ModTime())
					}
					return nil
				}
			})
			if err == nil {
				t.Fatal("warm invocation concealed dependency drift", kind)
			}
		})
	}
	// Failed invocations cannot poison a later independent exact reconstruction.
	if err := withReadonlyStructuredValidation(root, func(owner *structuredSuccessorValidation) error {
		delta, err := sourceDeltaFromBaseline(root, plan.Locale, *a, b, owner)
		if err != nil {
			return err
		}
		got, _ := Encode(delta)
		if !bytes.Equal(got, wantBytes) {
			return fmt.Errorf("restored delta differs")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
