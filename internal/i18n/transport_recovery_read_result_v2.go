package i18n

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/shuijingwan/go-tour-i18n/internal/contentidentity"
)

func roleAssessmentFromAuthority(a *InstalledDerivedTransportRecovery, members map[string][]byte) (*RecoveryRoleAssessmentV2, error) {
	if a == nil || a.Schema != transportRecoverySchemaV2 || a.roleSeparated == nil {
		return nil, nil
	}
	b := members[a.roleSeparated.Comparison.Path]
	if sum(b) != a.roleSeparated.Comparison.SHA256 || int64(len(b)) != a.roleSeparated.Comparison.Size {
		return nil, fmt.Errorf("role assessment comparison byte ref")
	}
	var c roleComparison
	if err := decodeRoleSuccessorWire(b, &c); err != nil {
		return nil, err
	}
	if c.Schema != roleComparisonSchema || c.Identity != roleComparisonIdentity(c) {
		return nil, roleIRError("role assessment comparison identity")
	}
	r := &RecoveryRoleAssessmentV2{OldProjection: &c.OldProjection, CurrentProjection: &c.CurrentProjection, ComparisonIdentity: c.Identity, ChangedRoles: []TransportRole{}, NonconstructionStatus: "pass", CoverageStatus: c.Coverage.Status}
	for _, d := range c.Deltas {
		if d.Disposition == "construction-dependency" {
			if d.Role != RoleConstructionContext && d.Role != RoleConstructionCodec {
				return nil, roleIRError("non-C role in construction assessment")
			}
			r.ChangedRoles = append(r.ChangedRoles, d.Role)
		}
	}
	for _, check := range c.Nonconstruction {
		if check.Result != "pass" {
			r.NonconstructionStatus = "blocked"
		}
	}
	return r, nil
}

func (p TransportRecoveryPlan) MarshalJSON() ([]byte, error) {
	if p.Schema != transportRecoveryPlanV2 {
		type oldWire TransportRecoveryPlan
		return json.Marshal(oldWire(p))
	}
	r := TransportRecoveryResultV2{Schema: transportRecoveryPlanV2, Mode: "preflight", Operation: "preflight", Status: p.Status, Locale: p.Locale, ContentPackage: p.ContentPackage, PredecessorBatch: p.PredecessorBatch, DirectDriftUnits: p.DirectDriftUnits, RecoveryUnits: p.RecoveryUnits, DirectDriftCount: p.DirectDriftCount, RecoveryUnitCount: p.RecoveryCount, Blockers: p.Blockers, RoleAssessment: p.roleAssessment, PlannedAuthority: p.PlannedAuthority, Identity: p.Identity, Path: p.Path, Transaction: p.transaction, Mutation: "none"}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return json.Marshal(r)
}

func observeRecoveryReadonlyPending(root string, o TransportRecoveryOptions) *RecoveryTransactionResultV2 {
	path, err := recoveryObservedPendingPath(root, o)
	if err != nil {
		return nil // no authenticated expected root; never scan for another one
	}
	b, err := readBoundedRecoveryObservation(root, path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, Path: &path, PendingState: "unreadable"}
	}
	ref := recoveryMemberReference(path, b)
	unknown := &RecoveryTransactionResultV2{Schema: recoveryRecordTransactionV2, Path: &path, PendingState: "present", PendingRef: &ref}
	var candidate recoveryRecordTransaction
	if contentidentity.StrictJSON(b, &candidate) != nil {
		return unknown
	}
	// The identity is only an observed seal selector, never an action token.
	// The strict observer independently verifies root, args, owner and members.
	t, tx, err := observeRecoveryTransaction(root, path, candidate.Authority.Identity, o)
	if err != nil || tx == nil {
		return unknown
	}
	_, commit, err := observeRecoverySealedProgress(root, tx)
	if err != nil {
		return unknown
	}
	t.CommitRef = commit
	return t
}

func (r TransportRecoveryCheck) MarshalJSON() ([]byte, error) {
	if r.Schema != transportRecoveryPlanV2 {
		type oldWire TransportRecoveryCheck
		return json.Marshal(oldWire(r))
	}
	w := TransportRecoveryCheckV2{Schema: transportRecoveryPlanV2, Mode: "check", Operation: "check", Status: r.Status, Authority: r.committedAuthority, ChildManifest: r.Child, AllowedNextOperation: r.AllowedNextOperation, HistoricalIntegrity: r.HistoricalIntegrity, CurrentActionEligible: r.CurrentActionEligible, Blockers: r.Blockers, RoleAssessment: r.roleAssessment, Transaction: r.transaction, Mutation: "none"}
	if r.ChildBatch != "" {
		w.ChildBatch = &r.ChildBatch
	}
	if r.UnitID != "" {
		w.UnitID = &r.UnitID
	}
	if r.Attempt > 0 {
		w.Attempt = &r.Attempt
	}
	if err := w.validate(); err != nil {
		return nil, err
	}
	return json.Marshal(w)
}

func observeRecoveryExportPending(root, path string, a *InstalledDerivedTransportRecovery, ref TransportRecoveryReference) *RecoveryTransactionResultV2 {
	t := &RecoveryTransactionResultV2{Schema: "go-learning/transport-recovery-export-transaction/v2", Path: &path, PendingState: "unreadable"}
	b, err := readBoundedRecoveryObservation(root, path)
	if os.IsNotExist(err) {
		t.PendingState = "absent"
		return t
	}
	if err != nil {
		return t
	}
	t.PendingState = "present"
	actual := recoveryMemberReference(path, b)
	t.PendingRef = &actual
	var tx recoveryExportTransaction
	if contentidentity.StrictJSON(b, &tx) != nil || tx.Schema != t.Schema || tx.Seal != recoveryExportSeal(tx) || tx.Authority != ref || validateRecoveryChildManifest(a, &tx.Manifest) != nil {
		return t
	}
	seen := map[string]bool{}
	for _, member := range tx.Members {
		r := member.Reference
		if !validRecoveryFileReference(r) || seen[r.Path] || sum(member.Data) != r.SHA256 || int64(len(member.Data)) != r.Size {
			return t
		}
		seen[r.Path] = true
	}
	if !seen["manifest.json"] {
		return t
	}
	owner := sum(mustJSON(struct {
		Path      string
		Seal      string
		Authority TransportRecoveryReference
	}{path, tx.Seal, ref}))
	t.Owner = &owner
	manifestPath := "data/retranslation-runs/" + a.Locale + "/" + tx.Manifest.BatchID + "/manifest.json"
	actualManifest, err := readBoundedRecoveryObservation(root, manifestPath)
	if err != nil || string(actualManifest) != string(mustJSON(tx.Manifest)) {
		return t
	}
	for _, member := range tx.Members {
		dest := "data/retranslation-runs/" + a.Locale + "/" + tx.Manifest.BatchID + "/" + member.Reference.Path
		actual, err := readBoundedRecoveryObservation(root, dest)
		if err != nil || sum(actual) != member.Reference.SHA256 || int64(len(actual)) != member.Reference.Size {
			return t
		}
	}
	commit := recoveryMemberReference(manifestPath, actualManifest)
	t.CommitRef = &commit
	return t
}
