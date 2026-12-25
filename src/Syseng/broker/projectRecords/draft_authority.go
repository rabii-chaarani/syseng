package projectRecords

import (
	"context"
	"errors"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

var errDraftDenied = errors.New("draft edit denied by current authority or predecessor")

// Evaluate only the installed rules for the independently observed candidate.
// At entry db is the same immediate transaction that writes the successor.
func currentDraftRules(ctx context.Context, db rowQuerier, path string, anchor DraftRuleAnchor, work bc.UC01AffectedDraft) (bc.UC01DraftPolicyIdentity, bc.UC01EditRules, error) {
	var id bc.UC01DraftPolicyIdentity
	var result bc.UC01EditRules
	if err := checkPilotWork(path, work); err != nil {
		return id, result, err
	}
	base := work.Candidate.Base
	if base.Scope.ProjectId != anchor.Project || base.Scope.SnapshotId != anchor.Snapshot || base.ModelEntry != anchor.Entry {
		return id, result, errDraftDenied
	}
	raw, err := draftRuleState(ctx, db, anchor.Project)
	if err != nil {
		return id, result, err
	}
	transition, err := verifyDraftRulePackage(raw, anchor, path, true)
	if err != nil || transition.Status != "active" {
		return id, result, errDraftDenied
	}
	// Package verification already checked canonical encoding and both signatures.
	bundle, _ := canonicalDraftRuleJSON[draftRuleBundle](raw)
	policy, _ := canonicalDraftRuleJSON[draftRulePolicy](bundle.Policy.Body)
	rules, _ := canonicalDraftRuleJSON[[]installedDraftRule](policy.Rules)
	id = bc.UC01DraftPolicyIdentity{
		ProjectId: policy.Project, EngineerPrincipalId: policy.Engineer, EnrollmentId: policy.Enrollment,
		ActivationId: policy.Activation, PolicyId: policy.PolicyID, PolicyRevision: policy.Revision,
		RevisionScopeFingerprint: draftDigest([]byte(policy.Snapshot + "\x00" + policy.Entry)),
		RuleContentFingerprint:   draftDigest(policy.Rules),
	}
	return id, matchingDraftRules(rules, work), nil
}

func matchingDraftRules(rules []installedDraftRule, work bc.UC01AffectedDraft) bc.UC01EditRules {
	var result bc.UC01EditRules
	for _, rule := range rules {
		values := work.ModelElements
		if rule.SelectorKind == "pattern" {
			values = work.ModelingPatterns
		}
		if !slices.Contains(values, rule.Selector) {
			continue
		}
		switch rule.Kind {
		case "allow":
			result.HasAllowRule = true
		case "prohibit":
			result.Prohibitions = append(result.Prohibitions, rule.ID)
		case "exception":
			result.Exceptions = append(result.Exceptions, rule.Prohibition)
		}
	}
	return result
}

func draftAllowed(r bc.UC01EditRules) bool {
	for _, id := range r.Prohibitions {
		if !slices.Contains(r.Exceptions, id) {
			return false
		}
	}
	return r.HasAllowRule
}

// DraftEngineer resolves the signer of the active policy from the protected store.
func (w DraftWriter) DraftEngineer(ctx context.Context, base bc.BoundModelSelection) (string, error) {
	if w.Store == nil {
		return "", errDraftDenied
	}
	w.Store.mu.RLock()
	defer w.Store.mu.RUnlock()
	if !w.Store.live || w.Store.db == nil {
		return "", errDraftDenied
	}
	id, _, err := currentDraftRules(ctx, w.Store.db, w.Path, w.Anchor, bc.UC01AffectedDraft{Candidate: bc.UC01DraftCandidate{Base: base}})
	return id.EngineerPrincipalId, err
}
