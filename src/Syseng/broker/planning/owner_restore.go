package planning

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func restorePlanningSave(ctx context.Context, port brokercontracts.WorkflowDispatchPort, pending map[string]*planningSaveAttempt, observation *brokercontracts.PlanningSaveCheckpointObservation) error {
	if observation == nil || !observation.SoleOwnerVerified {
		return errors.New("Planning restore lacks sole-owner evidence")
	}
	checkpoint := observation.Checkpoint
	checkpointIdentity, err := brokercontracts.PlanningCheckpointIdentity(checkpoint)
	if err != nil || checkpointIdentity == "" || checkpointIdentity != checkpoint.CheckpointIdentity ||
		checkpointIdentity != observation.VerifiedContextIdentity || observation.VerifiedPayloadIdentity != checkpoint.Original.PayloadId {
		return errors.New("Planning restore checkpoint identity is unverified")
	}
	encoded, err := brokercontracts.DecodePlanningOwnerContext(checkpoint.OwnerContextBase64)
	if err != nil {
		return fmt.Errorf("decode Planning save owner context: %w", err)
	}
	ownerContext, err := modelvalue.ToGo[planningcontracts.RecordedPlanningSaveContext](encoded, planningOwnerContextType)
	if err != nil {
		return fmt.Errorf("read Planning save owner context: %w", err)
	}
	ownerContext, admission, active, activeIdentity, completed, err := validatePlanningRestoreContext(checkpoint, observation, ownerContext)
	if err != nil {
		return err
	}
	lifecycle, err := restartFencedSaveLifecycle(ctx, ownerContext)
	if err != nil {
		return fmt.Errorf("restore Planning lifecycle: %w", err)
	}
	if err := ensureNoPlanningSaveProvider(lifecycle.Snapshot().Trace); err != nil {
		return err
	}

	if port.RecordSelection == nil || port.ProjectRecords == nil {
		return errors.New("Planning recovery read ports are unavailable")
	}
	query := brokercontracts.PlanningSaveRead{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: rand.Text(), RequestId: "reconciliation"},
		Original: checkpoint.Original,
	}
	if query.Exchange.InvocationId == checkpoint.Original.Exchange.InvocationId {
		query.Exchange.InvocationId = rand.Text()
	}
	if err := sendPlanningChannel(ctx, port.RecordSelection, &brokercontracts.RecordSelection{
		Caller: checkpoint.Original.Caller, PlanningSaveRead: &query,
	}); err != nil {
		return err
	}
	selected, err := receivePlanningChannel(ctx, port.ProjectRecords)
	if err != nil {
		return err
	}
	if selected == nil || selected.Blocker != nil || selected.PlanningSaveRead == nil {
		return errors.New("independent Planning save read is unavailable")
	}
	read := selected.PlanningSaveRead
	if read.Query.Exchange != query.Exchange || !brokercontracts.SamePlanningSaveExchange(read.Query.Original, checkpoint.Original) ||
		read.CurrentCheckpoint == nil || !samePlanningJSON(read.CurrentCheckpoint, &checkpoint) || read.OwnerApplication != nil {
		return errors.New("independent Planning save read does not match the restored checkpoint")
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(checkpoint.Original, read.OriginalReceipt)
	if err != nil {
		return fmt.Errorf("verify original Planning store receipt: %w", err)
	}
	if previous := pending[checkpoint.Original.EffectId]; previous != nil {
		state := ""
		if previous.lifecycle != nil {
			state = previous.lifecycle.Snapshot().State
		}
		if state != "awaitingTrustedOutcome" && state != "reconcilingTrustedEffect" ||
			!brokercontracts.SamePlanningSaveExchange(previous.expected, checkpoint.Original) ||
			!sameLiveCheckpointOrVerifiedAppend(previous, checkpoint, ownerContext) || previous.receipt == nil ||
			!samePlanningJSON(previous.receipt, read.OriginalReceipt) {
			return errors.New("live Planning save owner does not match the independently confirmed non-commit")
		}
	}

	receipt := read.OriginalReceipt
	var result planningcontracts.PlanningCallResult
	var retainedPublicationIdentity string
	switch disposition {
	case brokercontracts.PlanningStoreDispositionNotCommitted:
		if receipt.Blocker == nil || read.RetainedPublication != nil || selected.Planning == nil ||
			selected.Planning.Closed {
			return errors.New("confirmed Planning non-commit does not retain the original open request")
		}
		storedIdentity, err := brokercontracts.PlanningSavePayloadIdentity(checkpoint.Original.Caller, checkpoint.Original.PinnedRevisionKey, *selected.Planning)
		if err != nil || storedIdentity != activeIdentity {
			return errors.New("confirmed Planning non-commit record differs from the retained open payload")
		}
		active = *selected.Planning
		result = planningcontracts.PlanningCallResult{
			Recipient: checkpoint.Original.Caller.PrincipalId, RequestId: checkpoint.Original.PlanningRequestId,
			Outcome: "saveBlocker", Details: []string{*receipt.Blocker}, Record: &active,
			Pending: planningcontracts.CallRouteSaveRetry,
		}
	case brokercontracts.PlanningStoreDispositionCommitted:
		retainedPublicationIdentity, err = brokercontracts.VerifiedPlanningPublication(
			checkpoint.Original, receipt, selected.Planning, read.RetainedPublication,
		)
		if err != nil {
			return fmt.Errorf("committed Planning recovery: %w", err)
		}
		completed = *selected.Planning
		result = planningcontracts.PlanningCallResult{
			Recipient: checkpoint.Original.Caller.PrincipalId, RequestId: checkpoint.Original.PlanningRequestId,
			Outcome: "plan", Details: []string{}, ReturnedPlan: read.RetainedPublication.DeliveredPlan,
			Record: selected.Planning, Pending: planningcontracts.CallRouteSaveRetry,
		}
	default:
		return errors.New("Planning recovery store receipt is unresolved")
	}
	attempt := &planningSaveAttempt{
		lifecycle: lifecycle, admission: admission, ownerContext: ownerContext,
		active: active, activeIdentity: activeIdentity, expected: checkpoint.Original,
		completed: completed, checkpoint: checkpoint, receipt: receipt,
		retainedPublicationIdentity: retainedPublicationIdentity, result: result,
	}
	if err := sendPlanningResult(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Effects: []brokercontracts.StagedEffect{}}); err != nil {
		return err
	}
	// Replace volatile state only after the current checkpoint and its receipt
	// have both been independently matched.
	pending[checkpoint.Original.EffectId] = attempt
	return nil
}

func sameLiveCheckpointOrVerifiedAppend(previous *planningSaveAttempt, current brokercontracts.PlanningSaveCheckpoint, currentContext planningcontracts.RecordedPlanningSaveContext) bool {
	prior := previous.checkpoint
	if prior.CheckpointIdentity == "" || !brokercontracts.SamePlanningSaveExchange(prior.Original, current.Original) ||
		!samePlanningJSON(prior.Queued, previous.ownerContext.Queued) ||
		!samePlanningJSON(current.Queued, currentContext.Queued) ||
		!sameOwnerContextOutsideQueue(previous.ownerContext, currentContext) ||
		!knownPlanningDispatchPrefixMatches(prior.QueuedDispatches, current.QueuedDispatches) {
		return false
	}
	if current.CheckpointIdentity == prior.CheckpointIdentity {
		return prior.OwnerContextBase64 == current.OwnerContextBase64 && samePlanningJSON(prior.Queued, current.Queued)
	}
	return current.PreviousCheckpointIdentity != nil && *current.PreviousCheckpointIdentity != "" &&
		len(current.Queued) > len(prior.Queued) && samePlanningJSON(prior.Queued, current.Queued[:len(prior.Queued)])
}

func sameOwnerContextOutsideQueue(previous, current planningcontracts.RecordedPlanningSaveContext) bool {
	previous.Queued = nil
	current.Queued = nil
	return samePlanningJSON(previous, current)
}

func knownPlanningDispatchPrefixMatches(previous, current []brokercontracts.RecordedQueuedPlanningDispatch) bool {
	if len(previous) > len(current) {
		return false
	}
	return len(previous) == 0 || samePlanningJSON(previous, current[:len(previous)])
}

func validatePlanningRestoreContext(checkpoint brokercontracts.PlanningSaveCheckpoint, observation *brokercontracts.PlanningSaveCheckpointObservation, owner planningcontracts.RecordedPlanningSaveContext) (planningcontracts.RecordedPlanningSaveContext, planningcontracts.TrustedPlanningContinuation, brokercontracts.RequestEvidence, string, brokercontracts.RequestEvidence, error) {
	var emptyContext planningcontracts.RecordedPlanningSaveContext
	var admission planningcontracts.TrustedPlanningContinuation
	var emptyRecord brokercontracts.RequestEvidence
	original := checkpoint.Original
	admitted, ok := owner.Admission.(planningcontracts.TrustedPlanningContinuation)
	if !ok {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore has an unsupported admission variant")
	}
	if original.Exchange.RequestId != planningSaveRequestID || original.EffectId == "" ||
		original.EffectId != original.Exchange.InvocationId || original.Caller.Role != sysengcontracts.CallerRoleEngineer ||
		admitted.InvocationId != original.Exchange.InvocationId || admitted.RequestId != original.PlanningRequestId ||
		admitted.RequestIdentity != original.PlanningRequestId || admitted.AuthenticatedCaller != original.Caller.PrincipalId ||
		!admitted.AdmittedToOwner || admitted.PriorEffects != planningcontracts.PlanningRequestEffectAuthoritySettled ||
		admitted.InvocationAuthority != planningcontracts.PlanningInvocationAuthorityUnused || len(admitted.Corrections) != 0 {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore admission does not match the original save")
	}
	if owner.Order != planningcontracts.PlanningOrderDispositionSaveRetainedCandidate ||
		owner.Work.Route != planningcontracts.CallRouteSaveRetry || owner.Work.Accepted == nil ||
		owner.Work.SaveIntent == nil || owner.Work.SaveIntent.InvocationId != original.EffectId ||
		owner.Work.CandidateForEffect == nil || owner.PriorAccepted == nil || owner.PriorAccepted.Record == nil ||
		owner.PriorIdentity == nil || *owner.PriorIdentity == "" ||
		!samePlanningPin(owner.PriorPin, original.PinnedRevisionKey) ||
		!samePlanningPin(owner.Work.Pin, original.PinnedRevisionKey) ||
		!containsString(owner.Consumed, original.EffectId) {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore context does not identify a retained save")
	}
	active := *owner.PriorAccepted.Record
	activeIdentity, err := brokercontracts.PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, active)
	if err != nil || activeIdentity != *owner.PriorIdentity || owner.PriorAccepted.Recipient != original.Caller.PrincipalId ||
		owner.PriorAccepted.RequestId != original.PlanningRequestId || owner.PriorAccepted.Pending != planningcontracts.CallRouteSaveRetry ||
		active.Closed || active.RequestId != original.PlanningRequestId || active.CallerId != original.Caller.PrincipalId ||
		active.Plan == nil || len(active.Plan.Tasks) == 0 || len(active.UnresolvedSelections) != 0 ||
		!samePlanningJSON(owner.Work.Accepted, &active) || !samePlanningJSON(&owner.Work.SaveIntent.Record, &active) ||
		!samePlanningJSON(owner.Work.CandidateForEffect, &owner.Work.SaveIntent.Candidate) ||
		!samePlanningJSON(&owner.Work.SaveIntent.Candidate, active.Plan) {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore retained inputs do not match the checkpoint")
	}
	live, durable := admitted.Observations.Live, admitted.Observations.Durable
	if live == nil || live.Status != planningcontracts.AcquisitionStatusEstablished || !live.BoundToAdmittedCall || live.Record != nil ||
		durable == nil || durable.Status != planningcontracts.AcquisitionStatusEstablished || !durable.BoundToAdmittedCall ||
		durable.Record == nil || !samePlanningJSON(durable.Record, &active) || durable.AcceptedStateIdentity == nil ||
		*durable.AcceptedStateIdentity != activeIdentity || durable.Pending != planningcontracts.CallRouteSaveRetry ||
		!samePlanningPin(durable.PinnedRevisionKey, original.PinnedRevisionKey) ||
		admitted.RecoveredAccepted == nil || !samePlanningJSON(admitted.RecoveredAccepted.Record, &active) ||
		admitted.RecoveredStateIdentity == nil || *admitted.RecoveredStateIdentity != activeIdentity {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore admission evidence does not match the retained record")
	}
	if len(owner.Queued) > len(checkpoint.Queued) ||
		!samePlanningJSON(owner.Queued, checkpoint.Queued[:len(owner.Queued)]) ||
		!validPlanningCheckpointQueue(checkpoint) {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore retry queue does not match its checkpoint")
	}
	owner.Queued = checkpoint.Queued
	completed := active
	completed.Closed = true
	completed.UnresolvedSelections = []string{}
	candidate := owner.Work.SaveIntent.Candidate
	completed.Plan = &candidate
	payloadIdentity, err := brokercontracts.PlanningSavePayloadIdentity(original.Caller, original.PinnedRevisionKey, completed)
	if err != nil || payloadIdentity != original.PayloadId || observation.VerifiedPayloadIdentity != payloadIdentity {
		return emptyContext, admission, emptyRecord, "", emptyRecord, errors.New("Planning restore candidate does not match the original payload")
	}
	return owner, admitted, active, activeIdentity, completed, nil
}

func planningOwnerContextType(name string) any {
	if name == (planningcontracts.TrustedPlanningContinuation{}).ModelType() {
		return planningcontracts.TrustedPlanningContinuation{}
	}
	return nil
}

func validPlanningCheckpointQueue(checkpoint brokercontracts.PlanningSaveCheckpoint) bool {
	if len(checkpoint.Queued) != len(checkpoint.QueuedDispatches) {
		return false
	}
	seen := make(map[string]struct{}, len(checkpoint.Queued))
	for index, queued := range checkpoint.Queued {
		dispatch := checkpoint.QueuedDispatches[index]
		if queued.InvocationId == "" || queued.InvocationId == checkpoint.Original.EffectId ||
			queued.RequestIdentity != checkpoint.Original.PlanningRequestId ||
			queued.AuthenticatedCaller != checkpoint.Original.Caller.PrincipalId || !queued.BoundToOwner ||
			dispatch.InvocationId != queued.InvocationId || dispatch.Caller != checkpoint.Original.Caller {
			return false
		}
		if _, duplicate := seen[queued.InvocationId]; duplicate {
			return false
		}
		seen[queued.InvocationId] = struct{}{}
		switch request := dispatch.Request.(type) {
		case sysengcontracts.ContinuePlanning:
			if request.RequestId != checkpoint.Original.PlanningRequestId {
				return false
			}
		case *sysengcontracts.ContinuePlanning:
			if request == nil || request.RequestId != checkpoint.Original.PlanningRequestId {
				return false
			}
		default:
			return false
		}
	}
	return true
}
