package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const transportRecoveryPlanV2 = "go-learning/transport-recovery-plan/v2"

type RecoveryRoleAssessmentV2 struct {
	OldProjection         *RecoveryFileReference `json:"old_projection"`
	CurrentProjection     *RecoveryFileReference `json:"current_projection"`
	ComparisonIdentity    string                 `json:"comparison_identity"`
	ChangedRoles          []TransportRole        `json:"construction_changed_roles"`
	NonconstructionStatus string                 `json:"nonconstruction_status"`
	CoverageStatus        string                 `json:"coverage_status"`
}

type RecoveryTransactionResultV2 struct {
	Schema       string                 `json:"schema"`
	Path         *string                `json:"path"`
	PendingState string                 `json:"pending_state"`
	PendingRef   *RecoveryFileReference `json:"pending_ref"`
	Owner        *string                `json:"owner"`
	CommitRef    *RecoveryFileReference `json:"commit_ref"`
}

// Preflight and record share the exact closed field set, but status/operation
// determine which nullable payloads may be present. A planned authority never
// implements or substitutes for a committed physical reference.
type TransportRecoveryResultV2 struct {
	Schema            string                             `json:"schema"`
	Mode              string                             `json:"mode"`
	Operation         string                             `json:"operation"`
	Status            string                             `json:"status"`
	Locale            string                             `json:"locale"`
	ContentPackage    string                             `json:"content_package"`
	PredecessorBatch  string                             `json:"predecessor_batch"`
	DirectDriftUnits  []string                           `json:"direct_drift_units"`
	RecoveryUnits     []string                           `json:"recovery_units"`
	DirectDriftCount  int                                `json:"direct_drift_count"`
	RecoveryUnitCount int                                `json:"recovery_unit_count"`
	Blockers          []TransportRecoveryBlocker         `json:"blockers"`
	RoleAssessment    *RecoveryRoleAssessmentV2          `json:"role_assessment"`
	PlannedAuthority  *InstalledDerivedTransportRecovery `json:"planned_authority"`
	Identity          *string                            `json:"identity"`
	Path              *string                            `json:"path"`
	Authority         *TransportRecoveryReference        `json:"authority"`
	Transaction       *RecoveryTransactionResultV2       `json:"transaction"`
	Recorded          bool                               `json:"recorded"`
	Mutation          string                             `json:"mutation"`
}

type TransportRecoveryCheckV2 struct {
	Schema                string                       `json:"schema"`
	Mode                  string                       `json:"mode"`
	Operation             string                       `json:"operation"`
	Status                string                       `json:"status"`
	Authority             *TransportRecoveryReference  `json:"authority"`
	ChildManifest         *RecoveryFileReference       `json:"child_manifest"`
	ChildBatch            *string                      `json:"child_batch"`
	UnitID                *string                      `json:"unit_id"`
	Attempt               *int                         `json:"attempt"`
	AllowedNextOperation  *string                      `json:"allowed_next_operation"`
	HistoricalIntegrity   bool                         `json:"historical_integrity"`
	CurrentActionEligible bool                         `json:"current_action_eligible"`
	Blockers              []TransportRecoveryBlocker   `json:"blockers"`
	RoleAssessment        *RecoveryRoleAssessmentV2    `json:"role_assessment"`
	Transaction           *RecoveryTransactionResultV2 `json:"transaction"`
	Recorded              bool                         `json:"recorded"`
	Mutation              string                       `json:"mutation"`
}

func validateRecoveryTransactionResultV2(t *RecoveryTransactionResultV2) error {
	if t == nil {
		return nil
	}
	if !roleOneOf(t.Schema, "go-learning/transport-recovery-record-transaction/v2", "go-learning/transport-recovery-export-transaction/v2") || !roleOneOf(t.PendingState, "present", "absent", "unreadable", "unresolved") {
		return fmt.Errorf("invalid recovery transaction result discriminator")
	}
	if t.PendingState == "unresolved" {
		if t.Path != nil || t.PendingRef != nil {
			return fmt.Errorf("unresolved pending has a guessed path/ref")
		}
	} else {
		if t.Path == nil || validateGenerationInstallPath(*t.Path) != nil {
			return fmt.Errorf("missing/unsafe expected pending path")
		}
	}
	if t.PendingState == "present" {
		if t.PendingRef == nil || !validRecoveryFileReference(*t.PendingRef) || t.PendingRef.Path != *t.Path {
			return fmt.Errorf("present pending needs actual bounded physical reference")
		}
	} else if t.PendingRef != nil {
		return fmt.Errorf("non-present pending cannot have physical reference")
	}
	if t.Owner != nil && !validSHA256(*t.Owner) {
		return fmt.Errorf("invalid transaction owner")
	}
	if t.CommitRef != nil && !validRecoveryFileReference(*t.CommitRef) {
		return fmt.Errorf("invalid commit link reference")
	}
	return nil
}

func validCommittedRecoveryReference(r *TransportRecoveryReference) bool {
	if r == nil || !validRecoveryFileReference(RecoveryFileReference{r.Path, r.SHA256, r.Size}) || !validSHA256(r.Identity) {
		return false
	}
	parts := bytes.Split([]byte(r.Path), []byte("/"))
	return len(parts) == 5 && string(parts[0]) == "data" && string(parts[1]) == "translation-transport-recoveries" && ValidateLocaleName(string(parts[2])) == nil && string(parts[3]) == r.Identity && string(parts[4]) == "authority.json"
}

func validateRecoveryRoleAssessmentV2(a *RecoveryRoleAssessmentV2) error {
	if a == nil {
		return nil
	}
	if a.OldProjection == nil || a.CurrentProjection == nil || !validRecoveryFileReference(*a.OldProjection) || !validRecoveryFileReference(*a.CurrentProjection) || !validSHA256(a.ComparisonIdentity) || a.ChangedRoles == nil || !roleOneOf(a.NonconstructionStatus, "pass", "blocked") || !roleOneOf(a.CoverageStatus, "pass", "blocked") {
		return fmt.Errorf("invalid role assessment binding/status")
	}
	last := -1
	for _, role := range a.ChangedRoles {
		position := -1
		for i, candidate := range []TransportRole{RoleConstructionContext, RoleConstructionCodec} {
			if role == candidate {
				position = i
			}
		}
		if position <= last {
			return fmt.Errorf("role assessment changed roles must be ordered unique C roles")
		}
		last = position
	}
	return nil
}

func (r *TransportRecoveryResultV2) validate() error {
	if r == nil || r.Schema != transportRecoveryPlanV2 || !((r.Mode == "preflight" && r.Operation == "preflight") || (r.Mode == "record" && roleOneOf(r.Operation, "record", "resume"))) || !roleOneOf(r.Status, "READY", "CURRENT", "BLOCKED", "RECORDED") || !roleOneOf(r.Mutation, "none", "known", "unknown") {
		return fmt.Errorf("invalid recovery result union")
	}
	if r.DirectDriftUnits == nil || r.RecoveryUnits == nil || r.Blockers == nil || r.DirectDriftCount != len(r.DirectDriftUnits) || r.RecoveryUnitCount != len(r.RecoveryUnits) {
		return fmt.Errorf("recovery result exact set/count mismatch")
	}
	if len(r.RecoveryUnits) > MaxRetranslationExportLimit {
		return fmt.Errorf("result R exceeds contract")
	}
	positions := map[string]int{}
	for i, id := range r.RecoveryUnits {
		if !validSHA256(id) {
			return fmt.Errorf("invalid result R Unit")
		}
		if _, exists := positions[id]; exists {
			return fmt.Errorf("duplicate result R Unit")
		}
		positions[id] = i
	}
	last := -1
	for _, id := range r.DirectDriftUnits {
		i, ok := positions[id]
		if !ok || i <= last {
			return fmt.Errorf("result D is not an ordered subset of R")
		}
		last = i
	}
	if (r.Status == "READY" || r.Recorded) && (len(r.DirectDriftUnits) == 0 || len(r.RecoveryUnits) == 0) {
		return fmt.Errorf("result lacks complete D/R")
	}
	if r.Status == "READY" || r.Status == "CURRENT" || r.Recorded {
		if ValidateLocaleName(r.Locale) != nil || validateBatchID(r.PredecessorBatch) != nil || r.ContentPackage == "" {
			return fmt.Errorf("completed result requires exact invocation scope")
		}
	}
	if err := validateRecoveryTransactionResultV2(r.Transaction); err != nil {
		return err
	}
	if err := validateRecoveryRoleAssessmentV2(r.RoleAssessment); err != nil {
		return err
	}
	if r.Authority != nil && !validCommittedRecoveryReference(r.Authority) {
		return fmt.Errorf("invalid committed authority physical ref")
	}
	if r.Mode == "preflight" {
		if r.Recorded || r.Mutation != "none" || r.Authority != nil || r.Status == "RECORDED" {
			return fmt.Errorf("readonly result cannot claim publication")
		}
		if r.Status == "READY" {
			if r.PlannedAuthority == nil || r.Identity == nil || r.Path == nil || *r.Identity != r.PlannedAuthority.Identity || *r.Path != transportRecoveryDirectory(r.Locale, *r.Identity)+"/authority.json" || r.Transaction != nil || len(r.Blockers) > 0 || len(r.DirectDriftUnits) == 0 {
				return fmt.Errorf("incomplete READY plan")
			}
			if err := validateRecoveryAuthority(r.PlannedAuthority); err != nil {
				return err
			}
			a := r.PlannedAuthority
			if a.Locale != r.Locale || a.ContentPackage.ID != r.ContentPackage || a.Predecessor.BatchID != r.PredecessorBatch || !bytes.Equal(mustJSON(a.RecoveryUnits.UnitIDs), mustJSON(r.RecoveryUnits)) || len(a.DirectDrift) != len(r.DirectDriftUnits) {
				return fmt.Errorf("READY result differs from planned scope")
			}
			for i, d := range a.DirectDrift {
				if d.UnitID != r.DirectDriftUnits[i] {
					return fmt.Errorf("READY result D differs from planned authority")
				}
			}
			if a.Schema == transportRecoverySchemaV2 && (r.RoleAssessment == nil || r.RoleAssessment.CoverageStatus != "pass" || r.RoleAssessment.NonconstructionStatus != "pass") {
				return fmt.Errorf("successor READY lacks complete role assessment")
			}
		} else if r.PlannedAuthority != nil || r.Identity != nil || r.Path != nil {
			return fmt.Errorf("non-READY has recordable planned authority")
		}
		if r.Status == "CURRENT" && (len(r.DirectDriftUnits) != 0 || len(r.RecoveryUnits) != 0 || r.Transaction != nil || len(r.Blockers) != 0) {
			return fmt.Errorf("CURRENT cannot carry drift/pending")
		}
		return nil
	}
	if !roleOneOf(r.Status, "BLOCKED", "RECORDED") || r.PlannedAuthority != nil {
		return fmt.Errorf("record cannot return planned authority/readonly status")
	}
	if r.Status == "RECORDED" {
		if r.Authority == nil || !r.Recorded || r.Mutation != "known" || r.Transaction != nil || len(r.Blockers) != 0 || r.Identity == nil || *r.Identity != r.Authority.Identity || r.Path == nil || *r.Path != r.Authority.Path {
			return fmt.Errorf("record success lacks exact committed handoff/clean completion")
		}
		if r.Authority.Path != transportRecoveryDirectory(r.Locale, r.Authority.Identity)+"/authority.json" {
			return fmt.Errorf("record committed authority locale differs from result")
		}
		return nil
	}
	if len(r.Blockers) == 0 || r.Identity != nil || r.Path != nil {
		return fmt.Errorf("BLOCKED needs typed failure and no recordable identity")
	}
	switch r.Mutation {
	case "none":
		if r.Authority != nil || r.Recorded || r.Transaction != nil {
			return fmt.Errorf("none cannot conceal owned progress")
		}
	case "unknown":
		if r.Authority != nil || r.Recorded || r.Transaction == nil {
			return fmt.Errorf("unknown cannot claim commit or hide progress")
		}
	case "known":
		if r.Transaction == nil {
			return fmt.Errorf("known publication needs transaction observation")
		}
		if r.Recorded != (r.Authority != nil) || (r.Recorded && r.Transaction.CommitRef == nil) || (!r.Recorded && r.Transaction.CommitRef != nil) {
			return fmt.Errorf("known commit/ref inconsistent")
		}
		if r.Transaction.Owner == nil {
			return fmt.Errorf("known progress requires verified owner")
		}
	}
	return nil
}

func (r *TransportRecoveryCheckV2) validate() error {
	if r == nil || r.Schema != transportRecoveryPlanV2 || r.Mode != "check" || r.Operation != "check" || r.Recorded || r.Mutation != "none" || r.Blockers == nil || !roleOneOf(r.Status, "READY_FOR_EXPORT", "EXPORTED", "IMPORTED", "RESTORE_FAILED", "VALIDATION_FAILED", "VALIDATED", "STALE", "BLOCKED") {
		return fmt.Errorf("invalid check result union")
	}
	if err := validateRecoveryTransactionResultV2(r.Transaction); err != nil {
		return err
	}
	if err := validateRecoveryRoleAssessmentV2(r.RoleAssessment); err != nil {
		return err
	}
	if r.Authority != nil && !validCommittedRecoveryReference(r.Authority) {
		return fmt.Errorf("check authority physical ref")
	}
	if r.ChildManifest != nil && !validRecoveryFileReference(*r.ChildManifest) {
		return fmt.Errorf("check child ref")
	}
	if r.Attempt != nil && *r.Attempt < 1 {
		return fmt.Errorf("check attempt")
	}
	if roleOneOf(r.Status, "BLOCKED", "STALE") || r.Transaction != nil {
		if r.AllowedNextOperation != nil || r.CurrentActionEligible {
			return fmt.Errorf("blocked/stale/pending cannot continue")
		}
		return nil
	}
	if r.Authority == nil || !r.HistoricalIntegrity || !r.CurrentActionEligible || r.AllowedNextOperation == nil {
		return fmt.Errorf("eligible check lacks verified exact authority")
	}
	want := map[string][]string{"READY_FOR_EXPORT": {"retranslation-export-with-transport-recovery"}, "EXPORTED": {"verify-or-export-child-generation-bundle"}, "IMPORTED": {"retranslation-process", "retranslation-retry"}, "RESTORE_FAILED": {"generation-bundle-export-exact-retry"}, "VALIDATION_FAILED": {"generation-bundle-export-exact-retry"}, "VALIDATED": {"quality-check-snapshot-preflight"}}
	if !roleOneOf(*r.AllowedNextOperation, want[r.Status]...) {
		return fmt.Errorf("check allowed-next mismatch")
	}
	return nil
}

// DecodeTransportRecoveryResultV2 is the closed wire dispatcher. A parsed
// physical ref still confers no authority: a consumer must reread and verify its
// actual committed file, members, root link, pending/currentness before action.
func DecodeTransportRecoveryResultV2(b []byte) (any, error) {
	var header struct {
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(b, &header); err != nil {
		return nil, err
	}
	if header.Mode == "check" {
		var r TransportRecoveryCheckV2
		if err := decodeRoleSuccessorWire(b, &r); err != nil {
			return nil, err
		}
		return &r, r.validate()
	}
	var r TransportRecoveryResultV2
	if err := decodeRoleSuccessorWire(b, &r); err != nil {
		return nil, err
	}
	return &r, r.validate()
}

// Actual committed bytes, complete members and the root/leaf commit point are
// reverified here. A planned path/identity with guessed size/SHA is insufficient.
func committedRecoveryHandoff(root string, expected TransportRecoveryReference) (*TransportRecoveryReference, error) {
	if !validCommittedRecoveryReference(&expected) {
		return nil, fmt.Errorf("exact committed ref required")
	}
	if _, _, err := readRecoveryExactAuthority(root, expected); err != nil {
		return nil, err
	}
	actual, err := ReadTransportRecoveryReference(root, expected.Path, expected.SHA256)
	if err != nil {
		return nil, err
	}
	if actual != expected {
		return nil, fmt.Errorf("committed physical ref mismatch")
	}
	return &actual, nil
}
