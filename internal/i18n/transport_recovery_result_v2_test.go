package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func recoveryResultFixtureV2() TransportRecoveryResultV2 {
	a := recoverySchemaFixture()
	ref := recoveryAuthorityRef(&a, mustJSON(a))
	id, path := ref.Identity, ref.Path
	return TransportRecoveryResultV2{Schema: transportRecoveryPlanV2, Mode: "record", Operation: "record", Status: "RECORDED", Locale: a.Locale, ContentPackage: a.ContentPackage.ID, PredecessorBatch: a.Predecessor.BatchID, DirectDriftUnits: []string{a.DirectDrift[0].UnitID}, RecoveryUnits: append([]string{}, a.RecoveryUnits.UnitIDs...), DirectDriftCount: 1, RecoveryUnitCount: 1, Blockers: []TransportRecoveryBlocker{}, Identity: &id, Path: &path, Authority: &ref, Recorded: true, Mutation: "known"}
}

func TestTransportRecoveryRecordCommittedObservation(t *testing.T) {
	root := t.TempDir()
	a := recoverySchemaFixture()
	ab := mustJSON(a)
	ref := recoveryAuthorityRef(&a, ab)
	link := recoveryLink{Schema: "go-learning/transport-recovery-link/v1", Kind: "root", Locale: a.Locale, RootInvocationSHA256: a.Predecessor.Archive.SHA256, Next: ref}
	link.Identity = recoveryLinkIdentity(link)
	pending := recoveryRecordPending(&a)
	owner := sum(mustJSON([]string{pending, a.Identity}))
	tx := recoveryRecordTransaction{Schema: recoveryRecordTransactionV2, Owner: owner, Root: a.Predecessor.Archive.SHA256, Authority: ref, LinkPath: recoveryRootLinkPath(&a), Link: mustJSON(link), Members: []recoverySealedMember{{recoveryMemberReference("authority.json", ab), ab}}}
	for _, m := range a.Members {
		tx.Members = append(tx.Members, recoverySealedMember{m, []byte(m.Path)})
	}
	sort.Slice(tx.Members, func(i, j int) bool { return tx.Members[i].Reference.Path < tx.Members[j].Reference.Path })
	tx.Seal = recoveryRecordSeal(tx)
	for _, m := range tx.Members {
		if err := publishRecoverySealedFile(root, filepath.ToSlash(filepath.Dir(ref.Path))+"/"+m.Reference.Path, m.Data, false); err != nil {
			t.Fatal(err)
		}
	}
	o := TransportRecoveryOptions{Locale: a.Locale, ContentPackage: a.ContentPackage.ID, PredecessorBatch: a.Predecessor.BatchID}
	if _, e := committedRecoveryHandoff(root, ref); e == nil {
		t.Fatal("planned/uncommitted directory became a handoff")
	}
	if e := publishRecoverySealedFile(root, tx.LinkPath, tx.Link, false); e != nil {
		t.Fatal(e)
	}
	legacy := &TransportRecoveryRecordResult{Status: "RECORDED", Recorded: true, Mutation: "known", Authority: ref, verifiedOwner: &owner}
	r, e := recoveryRecordResultV2(root, o, a.Identity, false, legacy, nil)
	if e != nil || r.Status != "RECORDED" || r.Transaction != nil || r.Authority == nil || *r.Authority != ref {
		t.Fatal("actual committed four-field handoff", r, e)
	}
	actual, e := readCompatibilityFile(root, r.Authority.Path)
	if e != nil || r.Authority.SHA256 != sum(actual) || r.Authority.Size != int64(len(actual)) {
		t.Fatal("committed SHA/size were planned values")
	}
	if e = publishRecoverySealedFile(root, pending, mustJSON(tx), false); e != nil {
		t.Fatal(e)
	}
	legacy.Pending = pending
	r, e = recoveryRecordResultV2(root, o, a.Identity, false, legacy, errors.New("synthetic cleanup failed"))
	if e != nil || r.Status != "BLOCKED" || r.Mutation != "known" || !r.Recorded || r.Authority == nil || *r.Authority != ref || r.Transaction == nil || r.Transaction.CommitRef == nil {
		t.Fatal("known commit cleanup failure lost exact handoff", r, e)
	}
	if e = os.Remove(filepath.Join(root, tx.LinkPath)); e != nil {
		t.Fatal(e)
	}
	legacy.Recorded = false
	r, e = recoveryRecordResultV2(root, o, a.Identity, true, legacy, errors.New("synthetic precommit interruption"))
	if e != nil || r.Mutation != "known" || r.Recorded || r.Authority != nil || r.Transaction == nil || r.Transaction.Owner == nil || r.Transaction.CommitRef != nil {
		t.Fatal("known sealed partial observation", r, e)
	}
	if e = os.WriteFile(filepath.Join(root, pending), append(mustJSON(tx), []byte("corrupt")...), 0600); e != nil {
		t.Fatal(e)
	}
	r, e = recoveryRecordResultV2(root, o, a.Identity, true, legacy, errors.New("synthetic corrupt pending"))
	if e != nil || r.Mutation != "unknown" || r.Recorded || r.Authority != nil || r.Transaction == nil || r.Transaction.Owner != nil || r.Transaction.PendingRef == nil {
		t.Fatal("unknown seal was blindly replayed/classified", r, e)
	}
}

func TestTransportRecoveryClosedRecordResult(t *testing.T) {
	r := recoveryResultFixtureV2()
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name   string
		change func(*TransportRecoveryResultV2)
	}{
		{"missing-sha", func(r *TransportRecoveryResultV2) { r.Authority.SHA256 = "" }},
		{"negative-size", func(r *TransportRecoveryResultV2) { r.Authority.Size = -1 }},
		{"missing-committed", func(r *TransportRecoveryResultV2) { r.Authority = nil }},
		{"planned-instead-of-committed", func(r *TransportRecoveryResultV2) {
			a := recoverySchemaFixture()
			r.PlannedAuthority = &a
			r.Authority = nil
		}},
		{"wrong-canonical-path", func(r *TransportRecoveryResultV2) { r.Authority.Path = "authority.json" }},
		{"none-after-commit", func(r *TransportRecoveryResultV2) { r.Mutation = "none" }},
		{"unknown-claims-commit", func(r *TransportRecoveryResultV2) { r.Mutation = "unknown" }},
		{"success-with-pending", func(r *TransportRecoveryResultV2) {
			p := "data/pending"
			r.Transaction = &RecoveryTransactionResultV2{Schema: "go-learning/transport-recovery-record-transaction/v2", Path: &p, PendingState: "absent"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := recoveryResultFixtureV2()
			tc.change(&v)
			if _, e := DecodeTransportRecoveryResultV2(mustJSON(v)); e == nil {
				t.Fatal("invalid result accepted")
			}
		})
	}
	b := bytes.Replace(mustJSON(r), []byte(`"size":`+jsonNumber(r.Authority.Size)+`,`), []byte{}, 1)
	if bytes.Equal(b, mustJSON(r)) {
		t.Fatal("ineffective mutation")
	}
	if _, e := DecodeTransportRecoveryResultV2(b); e == nil {
		t.Fatal("missing committed size")
	}
}
func jsonNumber(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestTransportRecoveryClosedResultProgress(t *testing.T) {
	r := recoveryResultFixtureV2()
	r.Status = "BLOCKED"
	r.Identity = nil
	r.Path = nil
	r.Blockers = []TransportRecoveryBlocker{{Code: "CLEANUP_FAILED", Detail: "synthetic cleanup failure"}}
	p, owner := "data/recovery.record.pending", sum([]byte("owner"))
	pending := recoveryMemberReference(p, []byte("sealed"))
	link := recoveryMemberReference("data/link.json", []byte("commit"))
	r.Transaction = &RecoveryTransactionResultV2{Schema: "go-learning/transport-recovery-record-transaction/v2", Path: &p, PendingState: "present", PendingRef: &pending, Owner: &owner, CommitRef: &link}
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal("known commit + cleanup failure must retain actual handoff", e)
	}
	r.Recorded = false
	r.Authority = nil
	r.Mutation = "unknown"
	r.Transaction.Owner = nil
	r.Transaction.CommitRef = nil
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal("unknown observation", e)
	}
	r.Mutation = "known"
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e == nil {
		t.Fatal("unknown owner promoted to known")
	}
	r.Mutation = "none"
	r.Transaction = nil
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal("pre-mutation failure", e)
	}
	r.Operation = "resume"
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal("no matching progress resume reject", e)
	}
	r = recoveryResultFixtureV2()
	r.Operation = "resume"
	if _, e := DecodeTransportRecoveryResultV2(mustJSON(r)); e != nil {
		t.Fatal("resume success", e)
	}
}
