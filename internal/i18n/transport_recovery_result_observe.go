package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

const recoveryRecordTransactionV2 = "go-learning/transport-recovery-record-transaction/v2"
const recoveryMaxSealedBytes = 2 * TranslationUnitGenerationBundleMaxBytes

func syncRecoveryDirectory(root, path string) error {
	if err := checkRecoveryParents(root, path+"/.sync"); err != nil {
		return err
	}
	d, err := os.Open(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func readBoundedRecoveryObservation(root, path string) ([]byte, error) {
	if validateGenerationInstallPath(path) != nil {
		return nil, fmt.Errorf("unsafe observation path")
	}
	full, err := compatibilityPath(root, path, false)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(recoveryMaxSealedBytes) {
		return nil, fmt.Errorf("non-regular or oversized sealed observation")
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(recoveryMaxSealedBytes)+1))
	if err != nil || int64(len(b)) > int64(recoveryMaxSealedBytes) {
		return nil, fmt.Errorf("bounded observation read failed: %v", err)
	}
	return b, nil
}

// The sole expected root is reconstructed from the exact initial import. This
// observation never scans for a pending file or treats the caller's expect
// identity as a locator. Failure leaves the path explicitly unresolved.
func recoveryObservedPendingPath(root string, o TransportRecoveryOptions) (string, error) {
	if ValidateLocaleName(o.Locale) != nil || validateBatchID(o.PredecessorBatch) != nil {
		return "", fmt.Errorf("invalid observation scope")
	}
	base := "data/retranslation-runs/" + o.Locale + "/" + o.PredecessorBatch + "/"
	b, err := readBoundedRecoveryObservation(root, base+"generation-imports/initial-manifest.json")
	if err != nil {
		return "", err
	}
	var receipt GenerationResultBundleManifest
	if err = contentidentity.StrictJSON(b, &receipt); err != nil {
		return "", err
	}
	if receipt.Locale != o.Locale || receipt.BatchID != o.PredecessorBatch || receipt.Attempt != 1 || !validSHA256(receipt.GenerationBundleSHA256) {
		return "", fmt.Errorf("observation receipt identity mismatch")
	}
	archive, err := readCompatibilityFile(root, importedGenerationArchive(o.Locale, receipt.GenerationBundleSHA256))
	if err != nil {
		return "", err
	}
	gm, files, err := readGenerationBundle(archive)
	if err != nil {
		return "", err
	}
	if err = checkImportedGenerationIdentity(receipt, gm, archive, files); err != nil {
		return "", err
	}
	if gm.Locale != o.Locale || gm.BatchID != o.PredecessorBatch || gm.Attempt != 1 {
		return "", fmt.Errorf("observation initial archive scope mismatch")
	}
	manifest, err := readCompatibilityFile(root, base+"manifest.json")
	if err != nil || !bytes.Equal(manifest, files["formal/manifest.json"]) {
		return "", fmt.Errorf("observation installed manifest drift")
	}
	return recoveryRootDirectory(o.Locale) + "/roots/" + receipt.GenerationBundleSHA256 + ".record.pending", nil
}

func observeRecoveryTransaction(root, path, expect string, o TransportRecoveryOptions) (*RecoveryTransactionResultV2, *recoveryRecordTransaction, error) {
	if path == "" {
		return &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, PendingState: "unresolved"}, nil, fmt.Errorf("expected transaction path unresolved")
	}
	t := &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, Path: &path, PendingState: "unreadable"}
	b, err := readBoundedRecoveryObservation(root, path)
	if os.IsNotExist(err) {
		t.PendingState = "absent"
		return t, nil, nil
	}
	if err != nil {
		return t, nil, err
	}
	t.PendingState = "present"
	r := recoveryMemberReference(path, b)
	t.PendingRef = &r
	var tx recoveryRecordTransaction
	if err = contentidentity.StrictJSON(b, &tx); err != nil {
		return t, nil, err
	}
	if tx.Schema != recoveryRecordTransactionV2 || tx.Seal != recoveryRecordSeal(tx) || !validSHA256(expect) || tx.Owner != sum(mustJSON([]string{path, expect})) || tx.Authority.Identity != expect || !validCommittedRecoveryReference(&tx.Authority) {
		return t, nil, fmt.Errorf("sealed owner/schema/args mismatch")
	}
	if path != recoveryRootDirectory(o.Locale)+"/roots/"+tx.Root+".record.pending" || !validSHA256(tx.Root) {
		return t, nil, fmt.Errorf("sealed root path mismatch")
	}
	var a *InstalledDerivedTransportRecovery
	last := ""
	sealed := map[string]RecoveryFileReference{}
	for _, entry := range tx.Members {
		if !validRecoveryFileReference(entry.Reference) || entry.Reference.Path <= last || entry.Reference.SHA256 != sum(entry.Data) || entry.Reference.Size != int64(len(entry.Data)) {
			return t, nil, fmt.Errorf("sealed members incomplete")
		}
		last = entry.Reference.Path
		sealed[last] = entry.Reference
		if last == "authority.json" {
			a, err = decodeRecoveryAuthority(entry.Data)
			if err != nil {
				return t, nil, err
			}
			if recoveryAuthorityRef(a, entry.Data) != tx.Authority || a.Locale != o.Locale || a.ContentPackage.ID != o.ContentPackage || a.Predecessor.BatchID != o.PredecessorBatch || a.Predecessor.Archive.SHA256 != tx.Root {
				return t, nil, fmt.Errorf("sealed authority scope mismatch")
			}
		}
	}
	if a == nil {
		return t, nil, fmt.Errorf("sealed authority absent")
	}
	if len(sealed) != len(a.Members)+1 {
		return t, nil, fmt.Errorf("sealed authority member set incomplete")
	}
	for _, ref := range a.Members {
		if sealed[ref.Path] != ref {
			return t, nil, fmt.Errorf("sealed authority inventory mismatch")
		}
	}
	var link recoveryLink
	if err = contentidentity.StrictJSON(tx.Link, &link); err != nil {
		return t, nil, err
	}
	if link.Identity != recoveryLinkIdentity(link) || link.Locale != a.Locale || link.RootInvocationSHA256 != tx.Root || link.Next != tx.Authority {
		return t, nil, fmt.Errorf("sealed commit link mismatch")
	}
	want := recoveryRootLinkPath(a)
	if a.Supersedes != nil {
		want = recoveryRootDirectory(a.Locale) + "/supersessions/" + a.Supersedes.Identity + ".json"
	}
	if tx.LinkPath != want {
		return t, nil, fmt.Errorf("sealed commit path mismatch")
	}
	if (a.Supersedes == nil) != (link.Prior == nil) || (a.Supersedes != nil && *a.Supersedes != *link.Prior) {
		return t, nil, fmt.Errorf("sealed prior mismatch")
	}
	t.Owner = &tx.Owner
	return t, &tx, nil
}

func observeRecoverySealedProgress(root string, tx *recoveryRecordTransaction) (*TransportRecoveryReference, *RecoveryFileReference, error) {
	for _, entry := range tx.Members {
		dest := filepath.ToSlash(filepath.Dir(tx.Authority.Path)) + "/" + entry.Reference.Path
		b, err := readBoundedRecoveryObservation(root, dest)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !bytes.Equal(b, entry.Data) {
			return nil, nil, fmt.Errorf("unknown/conflicting sealed target %s", dest)
		}
	}
	b, err := readBoundedRecoveryObservation(root, tx.LinkPath)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil || !bytes.Equal(b, tx.Link) {
		return nil, nil, fmt.Errorf("unknown/conflicting commit link")
	}
	actual, err := committedRecoveryHandoff(root, tx.Authority)
	if err != nil {
		return nil, nil, err
	}
	link := recoveryMemberReference(tx.LinkPath, b)
	return actual, &link, nil
}

func recoveryRecordResultV2(root string, o TransportRecoveryOptions, expect string, resume bool, legacy *TransportRecoveryRecordResult, cause error) (*TransportRecoveryResultV2, error) {
	op := "record"
	if resume {
		op = "resume"
	}
	r := &TransportRecoveryResultV2{Schema: transportRecoveryPlanV2, Mode: "record", Operation: op, Status: "BLOCKED", Locale: o.Locale, ContentPackage: o.ContentPackage, PredecessorBatch: o.PredecessorBatch, DirectDriftUnits: []string{}, RecoveryUnits: []string{}, Blockers: []TransportRecoveryBlocker{}, Mutation: "none"}
	if cause != nil {
		r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: recoveryBlockerCode(cause), Detail: cause.Error()})
	}
	path := ""
	if legacy != nil {
		path = legacy.Pending
	}
	if path == "" {
		path, _ = recoveryObservedPendingPath(root, o)
	}
	if legacy != nil && legacy.Recorded {
		actual, err := committedRecoveryHandoff(root, legacy.Authority)
		if err == nil {
			if a, members, readErr := readRecoveryExactAuthority(root, *actual); readErr == nil && a.Locale == o.Locale && a.ContentPackage.ID == o.ContentPackage && a.Predecessor.BatchID == o.PredecessorBatch && a.Identity == expect {
				assessment, assessmentErr := roleAssessmentFromAuthority(a, members)
				if assessmentErr != nil {
					r.Mutation = "unknown"
					r.Transaction = &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, PendingState: "unresolved"}
					r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "COMMIT_ROLE_OBSERVATION_FAILED", Detail: assessmentErr.Error()})
					return r, r.validate()
				}
				r.RoleAssessment = assessment
				path = recoveryRecordPending(a)
				for _, d := range a.DirectDrift {
					r.DirectDriftUnits = append(r.DirectDriftUnits, d.UnitID)
				}
				r.RecoveryUnits = append(r.RecoveryUnits, a.RecoveryUnits.UnitIDs...)
				r.DirectDriftCount = len(r.DirectDriftUnits)
				r.RecoveryUnitCount = len(r.RecoveryUnits)
			} else {
				r.Mutation = "unknown"
				r.Transaction = &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, PendingState: "unresolved"}
				r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "COMMIT_OBSERVATION_SCOPE_MISMATCH", Detail: "committed result invocation/expected identity could not be verified"})
				return r, r.validate()
			}
			r.Authority = actual
			r.Recorded = true
			r.Mutation = "known"
			if cause == nil {
				if path != "" {
					_, e := readBoundedRecoveryObservation(root, path)
					if !os.IsNotExist(e) {
						cause = fmt.Errorf("post-commit pending absence not proven")
					}
				} else {
					cause = fmt.Errorf("post-commit expected pending path unresolved")
				}
				if cause == nil {
					r.Status = "RECORDED"
					r.Identity = &actual.Identity
					r.Path = &actual.Path
					return r, r.validate()
				}
				r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "POST_COMMIT_CLEANUP_FAILED", Detail: cause.Error()})
			}
			t, tx, observeErr := observeRecoveryTransaction(root, path, expect, o)
			r.Transaction = t
			if observeErr == nil && tx != nil {
				ref, link, e := observeRecoverySealedProgress(root, tx)
				if e == nil && ref != nil && *ref == *actual {
					t.CommitRef = link
					return r, r.validate()
				}
			}
			// The commit is known even if pending removal already occurred before
			// a final directory sync error. Retain the exact verified root link.
			if t.PendingState == "absent" {
				a, _, e := readRecoveryExactAuthority(root, *actual)
				if e == nil {
					linkPath := recoveryRootLinkPath(a)
					if a.Supersedes != nil {
						linkPath = recoveryRootDirectory(a.Locale) + "/supersessions/" + a.Supersedes.Identity + ".json"
					}
					b, e := readBoundedRecoveryObservation(root, linkPath)
					if e == nil {
						ref := recoveryMemberReference(linkPath, b)
						t.CommitRef = &ref
						if legacy.verifiedOwner != nil && *legacy.verifiedOwner == sum(mustJSON([]string{path, expect})) {
							t.Owner = legacy.verifiedOwner
							return r, r.validate()
						}
					}
				}
			}
		}
		cause = fmt.Errorf("mutation=unknown: committed observation changed: %v", err)
		r.Authority = nil
		r.Recorded = false
	}
	t, tx, observeErr := observeRecoveryTransaction(root, path, expect, o)
	owned := legacy != nil && (legacy.Pending != "" || legacy.Recorded)
	if !owned && !resume && t.PendingState == "absent" {
		if len(r.Blockers) == 0 {
			r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "RECORD_FAILED", Detail: "record did not commit"})
		}
		return r, r.validate()
	}
	if !owned && resume && t.PendingState == "absent" {
		if len(r.Blockers) == 0 {
			r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "NO_MATCHING_PENDING", Detail: "resume has no matching sealed pending"})
		}
		return r, r.validate()
	}
	if !owned && !resume && t.PendingState == "unresolved" && legacy != nil && legacy.Mutation == "none" {
		if len(r.Blockers) == 0 {
			r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "RECORD_FAILED", Detail: "record rejected before publication"})
		}
		return r, r.validate()
	}
	r.Transaction = t
	r.Mutation = "unknown"
	if observeErr == nil && tx != nil {
		actual, link, e := observeRecoverySealedProgress(root, tx)
		if e == nil {
			r.Mutation = "known"
			r.Authority = actual
			r.Recorded = actual != nil
			t.CommitRef = link
		}
	}
	if len(r.Blockers) == 0 {
		r.Blockers = append(r.Blockers, TransportRecoveryBlocker{Code: "PUBLICATION_INCOMPLETE", Detail: "sealed publication requires explicit recovery"})
	}
	return r, r.validate()
}

func RecordTransportRecovery(root string, c *Catalog, o TransportRecoveryOptions, expect string, resume bool) (*TransportRecoveryRecordResult, error) {
	r, err := recordTransportRecovery(root, c, o, expect, resume)
	if r == nil {
		r = &TransportRecoveryRecordResult{Mutation: "unknown", Status: "BLOCKED"}
	}
	w, wireErr := recoveryRecordResultV2(root, o, expect, resume, r, err)
	r.resultV2 = w
	r.Schema = transportRecoveryPlanV2
	r.Status = w.Status
	r.Recorded = w.Recorded
	r.Mutation = w.Mutation
	r.Authority = TransportRecoveryReference{}
	if w.Authority != nil {
		r.Authority = *w.Authority
	}
	if wireErr != nil {
		return r, fmt.Errorf("record result verification failed: %w (operation: %v)", wireErr, err)
	}
	if w.Status != "RECORDED" && err == nil {
		err = fmt.Errorf("record stopped after publication observation")
	}
	return r, err
}

func (r TransportRecoveryRecordResult) MarshalJSON() ([]byte, error) {
	if r.resultV2 != nil {
		if err := r.resultV2.validate(); err != nil {
			return nil, err
		}
		return json.Marshal(r.resultV2)
	}
	type wire TransportRecoveryRecordResult
	return json.Marshal(wire(r))
}
