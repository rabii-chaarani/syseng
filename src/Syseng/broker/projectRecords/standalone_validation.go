package projectRecords

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var standaloneStageOrder = standalone.Stages()

func validateStandaloneRevision(revision StandaloneRevision) error {
	if !canonicalPolicyValue(revision.ID) || !canonicalPolicyValue(revision.Stage) ||
		!canonicalPolicyValue(revision.Fingerprint) || len(revision.Files) == 0 {
		return errors.New("standalone revision is incomplete")
	}
	paths := make(map[string]struct{}, len(revision.Files))
	for _, file := range revision.Files {
		if !canonicalPolicyValue(file.Path) {
			return errors.New("standalone revision has an invalid file path")
		}
		if _, duplicate := paths[file.Path]; duplicate {
			return errors.New("standalone revision contains a duplicate file path")
		}
		paths[file.Path] = struct{}{}
	}
	seenInputs := make(map[string]struct{}, len(revision.Inputs))
	for _, input := range revision.Inputs {
		if !canonicalPolicyValue(input) {
			return errors.New("standalone revision has an invalid input")
		}
		if _, duplicate := seenInputs[input]; duplicate {
			return errors.New("standalone revision contains a duplicate input")
		}
		seenInputs[input] = struct{}{}
	}
	switch revision.Status {
	case "validating", "pending", "failed", "approved", "withheld":
	default:
		return errors.New("standalone revision has an invalid status")
	}
	return nil
}

func validateStandaloneStoredStatus(revision StandaloneRevision) error {
	if revision.PolicyRevision != "" && !canonicalPolicyValue(revision.PolicyRevision) {
		return errors.New("invalid workspace policy revision")
	}
	if revision.Reviewer == "automatic" && (revision.PolicyRevision == "" || revision.Status != "approved") {
		return errors.New("invalid automatic decision")
	}
	if revision.PolicyRevision != "" && revision.Reviewer != "" && revision.Reviewer != "automatic" && revision.Reviewer != "local-engineer" {
		return errors.New("invalid workspace reviewer")
	}
	switch revision.Status {
	case "validating":
		if revision.Offer != "" || revision.Reviewer != "" || len(revision.Findings) != 0 {
			return errors.New("validating standalone revision contains settlement data")
		}
	case "pending":
		if !canonicalPolicyValue(revision.Offer) || revision.Reviewer != "" || len(revision.Findings) != 0 {
			return errors.New("pending standalone revision has invalid review data")
		}
	case "failed":
		if revision.Offer != "" || revision.Reviewer != "" {
			return errors.New("failed standalone revision contains review data")
		}
	case "approved", "withheld":
		if !canonicalPolicyValue(revision.Offer) || !canonicalPolicyValue(revision.Reviewer) || len(revision.Findings) != 0 {
			return errors.New("settled standalone revision has invalid review data")
		}
	}
	for _, finding := range revision.Findings {
		if !canonicalPolicyValue(finding) {
			return errors.New("standalone revision has an invalid finding")
		}
	}
	return nil
}

func validateStandaloneSave(
	records []standaloneRevisionEnvelope,
	attempt api.AgentAttempt,
	design string,
	interview api.UC01CapturedNeeds,
	expected string,
	next StandaloneRevision,
) (insert bool, current string, err error) {
	if len(records) > 0 && (records[0].Revision.PolicyRevision == "") != (next.PolicyRevision == "") {
		return false, "", ErrStandaloneStale
	}
	if err := validateStandaloneStoredStatus(next); err != nil {
		return false, "", err
	}
	if len(records) == 0 {
		if expected != "" {
			return false, "", staleStandalone("expected revision does not match empty history")
		}
		if next.Parent != "" || next.Status != "validating" {
			return false, "", errors.New("standalone revision does not match the empty history")
		}
		if !standaloneInputsMatch(next, nil) || !standaloneStageMatches(next, 0) {
			return false, "", errors.New("standalone revision does not match the next approved stage")
		}
		return true, "", nil
	}

	head := records[len(records)-1]
	if !matchesStandaloneHead(head.Revision, expected, next) {
		return false, head.Revision.ID, staleStandalone("expected revision does not match current head")
	}
	if head.Design != design || head.Profile != attempt.ProfileId || !sameStandaloneInterview(head.Interview, interview) {
		return false, head.Revision.ID, errors.New("standalone revision changed its immutable design scope or interview")
	}
	if next.ID == head.Revision.ID {
		if !sameStandaloneRevisionBasis(head.Revision, next) {
			return false, head.Revision.ID, errors.New("standalone revision changed immutable files or inputs")
		}
		if err := validateStandaloneSettlement(head.Revision, next); err != nil {
			return false, head.Revision.ID, err
		}
		return false, head.Revision.ID, nil
	}
	if next.Status != "validating" || next.Parent != head.Revision.ID {
		return false, head.Revision.ID, errors.New("standalone revision does not append to the current head")
	}
	for _, record := range records {
		if record.Revision.ID == next.ID {
			return false, head.Revision.ID, errors.New("standalone revision ID already exists")
		}
	}
	approved := approvedStandaloneRevisionIDs(records)
	if !standaloneInputsMatch(next, approved) || !standaloneStageMatches(next, len(approved)) {
		return false, head.Revision.ID, errors.New("standalone revision does not match the next approved stage")
	}
	return true, head.Revision.ID, nil
}

// Later retries must still own the observed state when the write fence is held.
func matchesStandaloneHead(head StandaloneRevision, expected string, next StandaloneRevision) bool {
	if (len(head.Inputs) < 3 && head.PolicyRevision == "") || head.Stage != next.Stage {
		return expected == head.ID
	}
	if next.ID == head.ID {
		return expected == head.ID && !(head.Status == "pending" && next.Status == "pending")
	}
	if !slices.Equal(head.Files, next.Files) {
		return expected == head.ID
	}
	if next.Fingerprint != head.Fingerprint || !slices.Equal(next.Inputs, head.Inputs) {
		return false
	}
	return head.Status == "pending" && expected == "review:"+head.ID ||
		head.Status == "validating" && expected == "validate:"+head.ID
}

func sameStandaloneRevisionBasis(current, next StandaloneRevision) bool {
	return current.PolicyRevision == next.PolicyRevision && current.ID == next.ID && current.Parent == next.Parent && current.Stage == next.Stage &&
		current.Fingerprint == next.Fingerprint && slices.Equal(current.Files, next.Files) &&
		slices.Equal(current.Inputs, next.Inputs)
}

func validateStandaloneSettlement(current, next StandaloneRevision) error {
	switch current.Status {
	case "validating":
		if next.Status != "pending" && next.Status != "failed" {
			return errors.New("validating standalone revision must settle as pending or failed")
		}
		if next.Reviewer != "" {
			return errors.New("validation settlement cannot name a reviewer")
		}
		if next.Status == "pending" && !canonicalPolicyValue(next.Offer) {
			return errors.New("pending standalone revision requires a review offer")
		}
		if next.Status == "failed" && next.Offer != "" {
			return errors.New("failed standalone revision cannot retain a review offer")
		}
	case "pending":
		switch next.Status {
		case "pending":
			if !canonicalPolicyValue(next.Offer) || next.Offer == current.Offer || next.Reviewer != "" {
				return staleStandalone("pending review offer was not rotated")
			}
		case "approved", "withheld":
			if next.Offer != current.Offer {
				return staleStandalone("review offer does not match current offer")
			}
			if !canonicalPolicyValue(next.Reviewer) {
				return errors.New("standalone decision requires a reviewer")
			}
		default:
			return errors.New("pending standalone revision requires reoffer or engineer decision")
		}
		if !slices.Equal(current.Findings, next.Findings) {
			return errors.New("standalone review settlement changed validation findings")
		}
	default:
		return errors.New("standalone revision is already settled")
	}
	return validateStandaloneStoredStatus(next)
}

func sameStandaloneInterview(left, right api.UC01CapturedNeeds) bool {
	a, err := json.Marshal(left)
	if err != nil {
		return false
	}
	b, err := json.Marshal(right)
	return err == nil && string(a) == string(b)
}

func standaloneInputsMatch(revision StandaloneRevision, approved []string) bool {
	return slices.Equal(revision.Inputs, approved)
}

func standaloneStageMatches(revision StandaloneRevision, approved int) bool {
	order := standalone.StagesFor(revision)
	return approved < len(order)-1 && revision.Stage == order[approved]
}

func approvedStandaloneRevisionIDs(records []standaloneRevisionEnvelope) []string {
	approved := make([]string, 0, len(records))
	for _, record := range records {
		if record.Revision.Status == "approved" {
			approved = append(approved, record.Revision.ID)
		}
	}
	return approved
}

func staleStandalone(reason string) error {
	return fmt.Errorf("%w: %s", ErrStandaloneStale, reason)
}
