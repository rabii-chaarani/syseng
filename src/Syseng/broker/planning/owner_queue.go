package planning

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func appendPlanningRetry(ctx context.Context, port brokercontracts.WorkflowDispatchPort, pending map[string]*planningSaveAttempt, submission *brokercontracts.TrustedPlanningRetryRequest) error {
	if submission == nil || !submission.BoundToOwner || submission.InvocationId == "" {
		return errors.New("planning retry submission is not bound to its owner")
	}
	var attempt *planningSaveAttempt
	for _, candidate := range pending {
		if candidate.expected.PlanningRequestId != submission.RequestIdentity ||
			candidate.expected.Caller.PrincipalId != submission.AuthenticatedCaller {
			continue
		}
		if attempt != nil {
			return errors.New("planning retry submission matches multiple pending effects")
		}
		attempt = candidate
	}
	if attempt == nil || submission.InvocationId == attempt.expected.EffectId ||
		submission.RequestIdentity != attempt.expected.PlanningRequestId ||
		submission.AuthenticatedCaller != attempt.expected.Caller.PrincipalId {
		return errors.New("planning retry submission has no matching unresolved owner effect")
	}
	for _, queued := range attempt.ownerContext.Queued {
		if queued.InvocationId == submission.InvocationId {
			if queued == *submission {
				return sendPlanningResult(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Effects: []brokercontracts.StagedEffect{}})
			}
			return errors.New("planning retry invocation conflicts with its retained queue entry")
		}
	}
	if attempt.lifecycle == nil {
		return errors.New("planning owner lifecycle is unavailable for retry admission")
	}
	state := attempt.lifecycle.Snapshot().State
	if state != "awaitingTrustedOutcome" && state != "reconcilingTrustedEffect" {
		return errors.New("planning retry arrived outside the unresolved effect phase")
	}
	oldContext := attempt.ownerContext
	snapshot, err := attempt.lifecycle.SendTrustedPlanningRetryRequest(ctx, *submission)
	if err != nil {
		return err
	}
	if !snapshot.Accepted {
		return errors.New("Planning rejected the retry submission for the unresolved effect")
	}
	if snapshot.State != state {
		return resetAfterUnpersistedPlanningQueue(ctx, attempt, oldContext, errors.New("Planning retry changed the unresolved effect phase"))
	}
	queued, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](snapshot.Slots["queuedRetries"], nil)
	if err != nil {
		return err
	}
	expectedQueue := append(append(modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]{}, oldContext.Queued...), *submission)
	if !samePlanningJSON(queued, expectedQueue) {
		return resetAfterUnpersistedPlanningQueue(ctx, attempt, oldContext, errors.New("Planning retry queue changed beyond the admitted append"))
	}
	updatedContext := oldContext
	updatedContext.Queued = queued
	ownerBytes, err := encodePlanningOwnerContext(updatedContext)
	if err != nil {
		return resetAfterUnpersistedPlanningQueue(ctx, attempt, oldContext, err)
	}
	previousIdentity := attempt.checkpoint.CheckpointIdentity
	updatedCheckpoint := attempt.checkpoint
	updatedCheckpoint.OwnerContextBase64 = base64.StdEncoding.EncodeToString(ownerBytes)
	updatedCheckpoint.Queued = queued
	updatedCheckpoint.PreviousCheckpointIdentity = &previousIdentity
	updatedCheckpoint.CheckpointIdentity = ""
	receipt, err := updatePlanningRecord(ctx, port, &brokercontracts.ProjectRecordUpdate{
		Caller: attempt.expected.Caller, PlanningCheckpoint: &updatedCheckpoint,
	})
	if err != nil {
		return resetAfterUnpersistedPlanningQueue(ctx, attempt, oldContext, err)
	}
	if receipt == nil || !receipt.Committed || receipt.Blocker != nil || receipt.PlanningCheckpointIdentity == nil ||
		*receipt.PlanningCheckpointIdentity == "" || *receipt.PlanningCheckpointIdentity == previousIdentity {
		return resetAfterUnpersistedPlanningQueue(ctx, attempt, oldContext, errors.New("Planning retry checkpoint append was not durably acknowledged"))
	}
	updatedCheckpoint.CheckpointIdentity = *receipt.PlanningCheckpointIdentity
	attempt.ownerContext = updatedContext
	attempt.checkpoint = updatedCheckpoint
	return sendPlanningResult(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Effects: []brokercontracts.StagedEffect{}})
}

func resetAfterUnpersistedPlanningQueue(ctx context.Context, attempt *planningSaveAttempt, lastVerified planningcontracts.RecordedPlanningSaveContext, cause error) error {
	lifecycle, err := restartFencedSaveLifecycle(ctx, lastVerified)
	if err != nil {
		return errors.Join(cause, fmt.Errorf("restore prior Planning queue state: %w", err))
	}
	attempt.lifecycle = lifecycle
	return cause
}
