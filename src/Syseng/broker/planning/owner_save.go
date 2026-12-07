package planning

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	sysengcontracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const (
	planningAdmissionRequestID  = "admission"
	planningSaveRequestID       = "save"
	planningOwnerContextVersion = "syseng-planning-save-context-v1"
)

type planningSaveAttempt struct {
	lifecycle                   *PlanningRequest
	admission                   planningcontracts.TrustedPlanningContinuation
	ownerContext                planningcontracts.RecordedPlanningSaveContext
	active                      brokercontracts.RequestEvidence
	activeIdentity              string
	expected                    brokercontracts.PlanningSaveExchange
	completed                   brokercontracts.RequestEvidence
	checkpoint                  brokercontracts.PlanningSaveCheckpoint
	receipt                     *brokercontracts.StoreReceipt
	retainedPublicationIdentity string
	result                      planningcontracts.PlanningCallResult
}

func receivePlanningAdmission(ctx context.Context, port brokercontracts.WorkflowDispatchPort) (*brokercontracts.PlanningAdmissionProof, error) {
	if port.PlanningAdmission == nil {
		return nil, errors.New("planning admission port is unavailable")
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case proof, ok := <-port.PlanningAdmission:
		if !ok {
			return nil, errors.New("planning admission port is closed")
		}
		return proof, nil
	}
}

func handleReceiptBoundContinuation(ctx context.Context, port brokercontracts.WorkflowDispatchPort, dispatch brokercontracts.WorkflowDispatch, proof *brokercontracts.PlanningAdmissionProof) (*planningSaveAttempt, error) {
	request, err := readUnknownContinuationRequest(dispatch)
	if err != nil {
		return nil, err
	}
	if len(request.Corrections) != 0 || proof.Exchange.InvocationId != dispatch.InvocationId ||
		proof.Exchange.RequestId != planningAdmissionRequestID || proof.Caller != dispatch.Caller ||
		proof.RequestIdentity != request.RequestId || proof.OwnerIdentity == "" {
		return nil, errors.New("planning admission proof does not match the authenticated continuation")
	}
	if port.RecordSelection == nil || port.ProjectRecords == nil {
		return nil, errors.New("planning record selection ports are unavailable")
	}
	requestID := request.RequestId
	if err := sendPlanningChannel(ctx, port.RecordSelection, &brokercontracts.RecordSelection{Caller: dispatch.Caller, RequestId: &requestID}); err != nil {
		return nil, err
	}
	selected, err := receivePlanningChannel(ctx, port.ProjectRecords)
	if err != nil {
		return nil, err
	}
	if selected == nil || selected.Blocker != nil || selected.Planning == nil || selected.Planning.Closed ||
		selected.Planning.RequestId != request.RequestId || selected.Planning.CallerId != dispatch.Caller.PrincipalId ||
		selected.Planning.Plan == nil || len(selected.Planning.Plan.Tasks) == 0 || len(selected.Planning.UnresolvedSelections) != 0 {
		return nil, errors.New("the authenticated request has no available retained save")
	}
	active := *selected.Planning
	pin, err := planningReadPin(selected.PlanningRead, dispatch.Caller, dispatch.InvocationId, request.RequestId, active)
	if err != nil {
		return nil, err
	}
	activeIdentity, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, pin, active)
	if err != nil || activeIdentity != proof.OwnerIdentity {
		return nil, errors.New("planning admission does not identify the retained request")
	}
	queued, queuedDispatches, err := priorAppliedPlanningQueueRemainder(selected, dispatch, request, pin, activeIdentity)
	if err != nil {
		return nil, err
	}

	admission := trustedContinuation(dispatch, request, proof, active, activeIdentity, pin)
	lifecycle, err := newUnknownPlanningLifecycle()
	if err != nil {
		return nil, fmt.Errorf("create trusted UC02 lifecycle: %w", err)
	}
	if _, err := lifecycle.Start(ctx); err != nil {
		return nil, fmt.Errorf("start trusted UC02 lifecycle: %w", err)
	}
	snapshot, err := lifecycle.SendTrustedPlanningContinuation(ctx, admission)
	if err != nil {
		return nil, fmt.Errorf("select trusted UC02 save work: %w", err)
	}
	for _, submission := range queued {
		snapshot, err = lifecycle.SendTrustedPlanningRetryRequest(ctx, submission)
		if err != nil {
			return nil, fmt.Errorf("restore authorized UC02 retry queue: %w", err)
		}
		if !snapshot.Accepted || snapshot.State != "awaitingTrustedOutcome" {
			return nil, errors.New("Planning rejected its authorized retry queue remainder")
		}
	}
	ownerContext, err := recordedSaveContext(snapshot, admission, active, activeIdentity, queued)
	if err != nil {
		return nil, err
	}
	completed := active
	completed.Closed = true
	completed.UnresolvedSelections = []string{}
	payloadID, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, pin, completed)
	if err != nil {
		return nil, err
	}
	expected := brokercontracts.PlanningSaveExchange{
		Exchange:          brokercontracts.EvidenceExchange{InvocationId: dispatch.InvocationId, RequestId: planningSaveRequestID},
		Caller:            dispatch.Caller,
		EffectId:          dispatch.InvocationId,
		PlanningRequestId: request.RequestId,
		PayloadId:         payloadID,
		PinnedRevisionKey: pin,
	}
	ownerBytes, err := encodePlanningOwnerContext(ownerContext)
	if err != nil {
		return nil, err
	}
	checkpoint := brokercontracts.PlanningSaveCheckpoint{
		Original:           expected,
		OwnerContextBase64: base64.StdEncoding.EncodeToString(ownerBytes),
		Queued:             queued,
		QueuedDispatches:   queuedDispatches,
	}
	checkpoint.CheckpointIdentity, err = brokercontracts.PlanningCheckpointIdentity(checkpoint)
	if err != nil {
		return nil, err
	}
	attempt := &planningSaveAttempt{
		lifecycle: lifecycle, admission: admission, ownerContext: ownerContext,
		active: active, activeIdentity: activeIdentity, expected: expected,
		completed: completed, checkpoint: checkpoint,
	}
	providerCalls := 0
	site, provider := BindSysengUC02SaveSaveAndReturnSaveCandidateProvider(
		func(callCtx context.Context, input SysengUC02SaveSaveAndReturnSaveCandidateProviderInput) (SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput, error) {
			providerCalls++
			if providerCalls != 1 {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, errors.New("UC02 issued more than one save for the admitted effect")
			}
			if err := validateTrustedSaveCandidate(dispatch.Caller, attempt, input); err != nil {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, err
			}
			checkpointReceipt, err := updatePlanningRecord(callCtx, port, &brokercontracts.ProjectRecordUpdate{
				Caller: dispatch.Caller, PlanningCheckpoint: &attempt.checkpoint,
			})
			if err != nil {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, err
			}
			if checkpointReceipt == nil || !checkpointReceipt.Committed || checkpointReceipt.Blocker != nil ||
				checkpointReceipt.PlanningCheckpointIdentity == nil || *checkpointReceipt.PlanningCheckpointIdentity != attempt.checkpoint.CheckpointIdentity {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, errors.New("planning save checkpoint was not durably acknowledged")
			}
			receipt, err := updatePlanningRecord(callCtx, port, &brokercontracts.ProjectRecordUpdate{
				Caller: dispatch.Caller, Planning: &input.CompletedRecord, PlanningSave: &attempt.expected,
			})
			if err != nil {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, err
			}
			if _, err := brokercontracts.VerifiedPlanningStoreOutcome(attempt.expected, receipt); err != nil {
				return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{}, err
			}
			attempt.receipt = receipt
			return SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput{Stored: *receipt}, nil
		},
	)
	workflowResult, _, err := RunGenerateImplementationPlanWorkflow(ctx, GenerateImplementationPlanWorkflowInput{
		PlanningInput: planningcontracts.ContinuePlanning{
			RequestId: request.RequestId, Corrections: request.Corrections,
			CallerId: dispatch.Caller.PrincipalId,
		},
		CallerId: dispatch.Caller.PrincipalId,
		ObservationSet: planningcontracts.PlanningAttempt{
			Record: &active, Pending: planningcontracts.CallRouteSaveRetry,
			Revisions:       []planningcontracts.PlanningRevision{},
			ConfiguredRules: []brokercontracts.ConfiguredPlanningRule{},
			ResolvedRules:   []brokercontracts.ResolvedPlanningRule{},
		},
	}, modelruntime.Providers{site: provider})
	if err != nil {
		return nil, fmt.Errorf("execute generated UC02 save workflow: %w", err)
	}
	if providerCalls != 1 || attempt.receipt == nil {
		return nil, errors.New("generated UC02 save workflow did not execute exactly one governed write")
	}
	if err := validatePlanningSaveReply(attempt, workflowResult.Result); err != nil {
		return nil, err
	}
	attempt.result = workflowResult.Result
	return attempt, nil
}

func trustedContinuation(dispatch brokercontracts.WorkflowDispatch, request sysengcontracts.ContinuePlanning, proof *brokercontracts.PlanningAdmissionProof, active brokercontracts.RequestEvidence, activeIdentity string, pin *string) planningcontracts.TrustedPlanningContinuation {
	open := false
	accepted := planningcontracts.PlanningCallResult{
		Recipient: dispatch.Caller.PrincipalId, RequestId: request.RequestId, Outcome: "plan",
		Details: []string{}, Record: &active, Pending: planningcontracts.CallRouteSaveRetry,
	}
	live := &planningcontracts.ScopedPlanningObservation{
		Status: planningcontracts.AcquisitionStatusEstablished, BoundToAdmittedCall: true,
		AcceptedClosureEstablished: &open, Pending: planningcontracts.CallRouteFresh,
	}
	durable := &planningcontracts.ScopedPlanningObservation{
		Status: planningcontracts.AcquisitionStatusEstablished, BoundToAdmittedCall: true,
		AcceptedClosureEstablished: &open, Record: &active, AcceptedStateIdentity: &activeIdentity,
		Pending: planningcontracts.CallRouteSaveRetry, PinnedRevisionKey: pin,
	}
	return planningcontracts.TrustedPlanningContinuation{
		RequestId: request.RequestId, Corrections: request.Corrections,
		InvocationId: dispatch.InvocationId, RequestIdentity: proof.RequestIdentity,
		AuthenticatedCaller: dispatch.Caller.PrincipalId, AdmittedToOwner: true,
		PriorEffects:        planningcontracts.PlanningRequestEffectAuthoritySettled,
		InvocationAuthority: planningcontracts.PlanningInvocationAuthorityUnused,
		Observations:        planningcontracts.PlanningWorkflowObservations{Live: live, Durable: durable},
		RecoveredAccepted:   &accepted, RecoveredStateIdentity: &activeIdentity,
	}
}

func planningReadPin(read *brokercontracts.PlanningInputReadReceipt, caller sysengcontracts.AuthenticatedCaller, invocationID, requestID string, active brokercontracts.RequestEvidence) (*string, error) {
	if read == nil {
		return nil, errors.New("Planning continuation has no scoped durable accepted read")
	}
	expected := brokercontracts.PlanningInputReadKey{
		Exchange: brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: "owner-record"},
		Caller:   caller, PlanningRequestId: requestID,
		Kind: brokercontracts.PlanningInputReadKindDurableAcceptedRequest,
	}
	if read.Read != expected || read.Status != brokercontracts.PlanningInputReadStatusObserved ||
		read.AcceptedPhase != brokercontracts.AcceptedPlanningReadPhaseAwaitingSave ||
		read.PayloadIdentity == nil || read.AcceptedStateIdentity == nil ||
		(read.EstablishedPin != nil && *read.EstablishedPin == "") || read.EstablishedConfiguration != nil {
		return nil, errors.New("Planning durable accepted read is not scoped to the admitted save")
	}
	identity, err := brokercontracts.PlanningSavePayloadIdentity(caller, read.EstablishedPin, active)
	if err != nil || *read.PayloadIdentity != identity || *read.AcceptedStateIdentity != identity {
		return nil, errors.New("Planning durable accepted read does not match the retained record and pin")
	}
	return read.EstablishedPin, nil
}

func priorAppliedPlanningQueueRemainder(selected *brokercontracts.ProjectRecordsResult, dispatch brokercontracts.WorkflowDispatch, request sysengcontracts.ContinuePlanning, pin *string, activeIdentity string) (modelvalue.List[brokercontracts.TrustedPlanningRetryRequest], modelvalue.List[brokercontracts.RecordedQueuedPlanningDispatch], error) {
	emptyQueue := modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]{}
	emptyDispatches := modelvalue.List[brokercontracts.RecordedQueuedPlanningDispatch]{}
	if selected == nil || selected.PlanningSaveRead == nil || selected.PlanningSaveRead.CurrentCheckpoint == nil {
		return emptyQueue, emptyDispatches, nil
	}
	read := selected.PlanningSaveRead
	checkpoint := read.CurrentCheckpoint
	if len(checkpoint.Queued) == 0 {
		return emptyQueue, emptyDispatches, nil
	}
	if read.OriginalReceipt == nil || read.OwnerApplication == nil {
		return emptyQueue, emptyDispatches, errors.New("queued Planning call has no verified prior application")
	}
	if checkpoint.Original.Caller != dispatch.Caller || checkpoint.Original.PlanningRequestId != request.RequestId ||
		!brokercontracts.SamePlanningSaveExchange(read.Query.Original, checkpoint.Original) {
		return emptyQueue, emptyDispatches, errors.New("prior Planning save hint does not match the authenticated request")
	}
	checkpointIdentity, err := brokercontracts.PlanningCheckpointIdentity(*checkpoint)
	if err != nil || checkpointIdentity == "" || checkpointIdentity != checkpoint.CheckpointIdentity {
		return emptyQueue, emptyDispatches, errors.New("prior Planning queue checkpoint identity is invalid")
	}
	previousDisposition, err := brokercontracts.VerifiedPlanningStoreOutcome(checkpoint.Original, read.OriginalReceipt)
	if err != nil || previousDisposition != brokercontracts.PlanningStoreDispositionNotCommitted {
		return emptyQueue, emptyDispatches, errors.New("prior Planning queue has no confirmed non-commit")
	}
	application := *read.OwnerApplication
	queueIdentity, err := brokercontracts.PlanningQueueDispositionIdentity(application)
	if err != nil || !brokercontracts.SamePlanningSaveExchange(application.Original, checkpoint.Original) ||
		application.StoreReceiptId != read.OriginalReceipt.PlanningResult.ReceiptId ||
		application.CheckpointIdentity != checkpointIdentity || application.AcceptedStateIdentity != activeIdentity ||
		application.QueueDispositionIdentity == "" || queueIdentity != application.QueueDispositionIdentity ||
		!brokercontracts.PlanningQueueMatchesApplication(*checkpoint, application, previousDisposition) ||
		!validPlanningCheckpointQueue(*checkpoint) || !samePlanningPin(checkpoint.Original.PinnedRevisionKey, pin) {
		return emptyQueue, emptyDispatches, errors.New("prior Planning queue application is not independently established")
	}
	completed := *selected.Planning
	completed.Closed = true
	identity, err := brokercontracts.PlanningSavePayloadIdentity(dispatch.Caller, pin, completed)
	if err != nil || identity != checkpoint.Original.PayloadId {
		return emptyQueue, emptyDispatches, errors.New("prior Planning queue does not match the retained open candidate")
	}
	head := checkpoint.Queued[0]
	headDispatch := checkpoint.QueuedDispatches[0]
	if head.InvocationId != dispatch.InvocationId || head.RequestIdentity != request.RequestId ||
		head.AuthenticatedCaller != dispatch.Caller.PrincipalId || !head.BoundToOwner ||
		headDispatch.InvocationId != dispatch.InvocationId || headDispatch.Caller != dispatch.Caller ||
		!samePlanningContinueBody(headDispatch.Request, dispatch.Request) {
		return emptyQueue, emptyDispatches, errors.New("admitted Planning continuation is not the original durable queue head")
	}
	return append(modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]{}, checkpoint.Queued[1:]...),
		append(modelvalue.List[brokercontracts.RecordedQueuedPlanningDispatch]{}, checkpoint.QueuedDispatches[1:]...), nil
}

func samePlanningContinueBody(stored, supplied any) bool {
	original, originalOK := planningContinuationValue(stored)
	request, requestOK := planningContinuationValue(supplied)
	return originalOK && requestOK && samePlanningJSON(original, request)
}

func planningContinuationValue(value any) (sysengcontracts.ContinuePlanning, bool) {
	switch request := value.(type) {
	case sysengcontracts.ContinuePlanning:
		return request, true
	case *sysengcontracts.ContinuePlanning:
		if request != nil {
			return *request, true
		}
	}
	return sysengcontracts.ContinuePlanning{}, false
}

func recordedSaveContext(snapshot modelruntime.Snapshot, admission planningcontracts.TrustedPlanningContinuation, active brokercontracts.RequestEvidence, identity string, expectedQueue modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]) (planningcontracts.RecordedPlanningSaveContext, error) {
	var context planningcontracts.RecordedPlanningSaveContext
	work, err := modelvalue.ToGo[planningcontracts.TrustedPlanningWorkSelection](snapshot.Slots["selectedWork"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 save selection: %w", err)
	}
	order, err := modelvalue.ToGo[planningcontracts.PlanningOrderDisposition](snapshot.Slots["trustedOrder"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 save order: %w", err)
	}
	accepted, err := modelvalue.ToGo[planningcontracts.PlanningCallResult](snapshot.Slots["lastAccepted"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 accepted request: %w", err)
	}
	acceptedIdentity, err := modelvalue.ToGo[string](snapshot.Slots["acceptedIdentity"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 accepted identity: %w", err)
	}
	priorPin, err := modelvalue.ToGo[*string](snapshot.Slots["acceptedPin"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 accepted pin: %w", err)
	}
	consumed, err := modelvalue.ToGo[modelvalue.List[string]](snapshot.Slots["consumedInvocations"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 invocation history: %w", err)
	}
	queued, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](snapshot.Slots["queuedRetries"], nil)
	if err != nil {
		return context, fmt.Errorf("read trusted UC02 retry queue: %w", err)
	}
	if order != planningcontracts.PlanningOrderDispositionSaveRetainedCandidate || work.Route != planningcontracts.CallRouteSaveRetry ||
		work.Accepted == nil || work.SaveIntent == nil || work.SaveIntent.InvocationId != admission.InvocationId ||
		work.SaveIntent.Record.RequestId != active.RequestId || work.SaveIntent.Record.CallerId != active.CallerId ||
		work.CandidateForEffect == nil || !samePlanningJSON(work.Accepted, &active) ||
		!samePlanningJSON(&work.SaveIntent.Record, &active) || !samePlanningJSON(work.CandidateForEffect, active.Plan) ||
		accepted.Record == nil || !samePlanningJSON(accepted.Record, &active) || acceptedIdentity != identity ||
		!samePlanningPin(priorPin, work.Pin) || !containsString(consumed, admission.InvocationId) ||
		!samePlanningJSON(queued, expectedQueue) {
		return context, errors.New("trusted UC02 save context does not match the admitted retained request")
	}
	context = planningcontracts.RecordedPlanningSaveContext{
		Admission: admission, Work: work, Order: order, PriorAccepted: &accepted,
		PriorIdentity: &acceptedIdentity, PriorPin: priorPin,
		Consumed: consumed, Queued: queued,
	}
	return context, nil
}

func encodePlanningOwnerContext(owner planningcontracts.RecordedPlanningSaveContext) ([]byte, error) {
	value, err := modelvalue.FromGo(owner)
	if err != nil {
		return nil, err
	}
	record, ok := value.(modelvalue.Record)
	if !ok {
		return nil, errors.New("Planning owner context is not a typed model record")
	}
	encoded, err := json.Marshal(struct {
		Version string            `json:"version"`
		Context modelvalue.Record `json:"context"`
	}{Version: planningOwnerContextVersion, Context: record})
	if err != nil {
		return nil, err
	}
	if !json.Valid(encoded) {
		return nil, errors.New("Planning owner context is not valid JSON")
	}
	return encoded, nil
}

func validateTrustedSaveCandidate(caller sysengcontracts.AuthenticatedCaller, attempt *planningSaveAttempt, input SysengUC02SaveSaveAndReturnSaveCandidateProviderInput) error {
	modeledActive := attempt.active
	modeledActive.Plan = nil
	modeledActive.Closed = false
	modeledActive.UnresolvedSelections = []string{}
	completed := attempt.active
	completed.Closed = true
	completed.UnresolvedSelections = []string{}
	if !samePlanningJSON(&modeledActive, &input.ActiveRecord) ||
		!samePlanningJSON(attempt.active.Plan, &input.ToSave) || !samePlanningJSON(&completed, &input.CompletedRecord) {
		return errors.New("generated UC02 save changed its retained request or ordered candidate")
	}
	payloadID, err := brokercontracts.PlanningSavePayloadIdentity(caller, attempt.expected.PinnedRevisionKey, input.CompletedRecord)
	if err != nil || payloadID != attempt.expected.PayloadId {
		return errors.New("generated UC02 save payload does not match the admitted effect")
	}
	return nil
}

func validatePlanningSaveReply(attempt *planningSaveAttempt, result planningcontracts.PlanningCallResult) error {
	if attempt.receipt == nil || result.Recipient != attempt.expected.Caller.PrincipalId ||
		result.RequestId != attempt.expected.PlanningRequestId || result.Record == nil ||
		!samePlanningJSON(result.Record.Plan, attempt.active.Plan) {
		return errors.New("generated UC02 save reply does not match the admitted request")
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(attempt.expected, attempt.receipt)
	if err != nil {
		return err
	}
	switch disposition {
	case brokercontracts.PlanningStoreDispositionCommitted:
		if result.Outcome != "plan" || !result.Record.Closed || result.ReturnedPlan == nil ||
			!samePlanningJSON(result.ReturnedPlan, attempt.active.Plan) {
			return errors.New("committed UC02 save did not return the exact ordered plan")
		}
	case brokercontracts.PlanningStoreDispositionNotCommitted:
		if result.Outcome != "saveBlocker" || result.Record.Closed || result.ReturnedPlan != nil ||
			attempt.receipt.Blocker == nil || len(result.Details) != 1 || result.Details[0] != *attempt.receipt.Blocker ||
			result.Pending != planningcontracts.CallRouteSaveRetry {
			return errors.New("failed UC02 save did not retain the candidate and original blocker")
		}
	default:
		return errors.New("UC02 save outcome remains unresolved")
	}
	return nil
}

func applyPlanningOutcome(ctx context.Context, port brokercontracts.WorkflowDispatchPort, pending map[string]*planningSaveAttempt, proof *brokercontracts.PlanningSettlementProof) (err error) {
	attempt := pending[proof.Saved.EffectId]
	if attempt == nil {
		return errors.New("planning outcome has no retained owner context")
	}
	evidence, acceptedIdentity, err := planningSettlementEvidence(attempt, proof)
	if err != nil {
		return err
	}
	persisted := false
	defer func() {
		if err != nil && !persisted {
			// The tentative model state is never used to authorize later work.
			restored, restoreErr := restartFencedSaveLifecycle(ctx, attempt.ownerContext)
			if restoreErr != nil {
				delete(pending, attempt.expected.EffectId)
				return
			}
			attempt.lifecycle = restored
		}
	}()
	snapshot, err := attempt.lifecycle.SendTrustedPlanningOutcomeObserved(ctx, planningcontracts.TrustedPlanningOutcomeObserved{
		InvocationId:          attempt.expected.Exchange.InvocationId,
		AcceptedStateIdentity: &acceptedIdentity,
		Evidence:              evidence,
	})
	if err != nil {
		return err
	}
	settlement, err := modelvalue.ToGo[planningcontracts.PlanningSettlement](snapshot.Slots["trustedSettlement"], nil)
	if err != nil {
		return err
	}
	expectedSettlement := planningcontracts.PlanningSettlementAcceptOpen
	if evidence.Observation == planningcontracts.PlanningEffectObservationSavedAndReturnedConfirmed {
		expectedSettlement = planningcontracts.PlanningSettlementAcceptClosed
	}
	accepted, err := modelvalue.ToGo[planningcontracts.PlanningCallResult](snapshot.Slots["lastAccepted"], nil)
	if err != nil || settlement != expectedSettlement || evidence.Reply == nil || !samePlanningJSON(&accepted, evidence.Reply) {
		return errors.New("Planning did not apply the verified save outcome to its accepted state")
	}
	queued, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedPlanningRetryRequest]](snapshot.Slots["queuedRetries"], nil)
	if err != nil {
		return err
	}
	refusals, err := modelvalue.ToGo[modelvalue.List[brokercontracts.TrustedQueuedPlanningRefusal]](snapshot.Slots["queuedRefusals"], nil)
	if err != nil {
		return err
	}
	application := brokercontracts.PlanningSaveApplicationReceipt{
		Original: attempt.expected, StoreReceiptId: attempt.receipt.PlanningResult.ReceiptId,
		CheckpointIdentity: attempt.checkpoint.CheckpointIdentity, AcceptedStateIdentity: acceptedIdentity,
		PendingRetries: queued, RefusedRetries: refusals,
	}
	application.QueueDispositionIdentity, err = brokercontracts.PlanningQueueDispositionIdentity(application)
	if err != nil {
		return err
	}
	ack, err := updatePlanningRecord(ctx, port, &brokercontracts.ProjectRecordUpdate{
		Caller: attempt.expected.Caller, PlanningApplication: &application,
	})
	if err != nil {
		return err
	}
	if ack == nil || !ack.Committed || ack.Blocker != nil || ack.PlanningCheckpointIdentity == nil ||
		*ack.PlanningCheckpointIdentity != attempt.checkpoint.CheckpointIdentity {
		return errors.New("Planning application was not durably acknowledged")
	}
	persisted = true
	delete(pending, attempt.expected.EffectId)
	if err := sendPlanningResult(ctx, port.Staged, &brokercontracts.StagedWorkflowResult{Effects: []brokercontracts.StagedEffect{}}); err != nil {
		return err
	}
	return nil
}

func restartFencedSaveLifecycle(ctx context.Context, owner planningcontracts.RecordedPlanningSaveContext) (*PlanningRequest, error) {
	lifecycle, err := newUnknownPlanningLifecycle()
	if err != nil {
		return nil, err
	}
	if _, err := lifecycle.Start(ctx); err != nil {
		return nil, err
	}
	snapshot, err := lifecycle.SendRestoreFencedPlanningSave(ctx, planningcontracts.RestoreFencedPlanningSave{
		Context: owner, VerifiedOriginalEffect: true,
	})
	if err != nil {
		return nil, err
	}
	if !snapshot.Accepted || snapshot.State != "reconcilingTrustedEffect" {
		return nil, errors.New("Planning did not reconstruct the fenced save")
	}
	return lifecycle, nil
}

func planningSettlementEvidence(attempt *planningSaveAttempt, proof *brokercontracts.PlanningSettlementProof) (planningcontracts.TrustedPlanningSettlementEvidence, string, error) {
	var evidence planningcontracts.TrustedPlanningSettlementEvidence
	if proof == nil || !brokercontracts.SamePlanningSaveExchange(attempt.expected, proof.Saved) || attempt.receipt == nil {
		return evidence, "", errors.New("planning settlement does not match the original save")
	}
	disposition, err := brokercontracts.VerifiedPlanningStoreOutcome(attempt.expected, attempt.receipt)
	if err != nil {
		return evidence, "", err
	}
	result := attempt.receipt.PlanningResult
	callResult := attempt.result
	evidence.BoundToAdmittedInvocation = true
	evidence.Reply = &callResult
	switch disposition {
	case brokercontracts.PlanningStoreDispositionCommitted:
		returnedRecord := attempt.completed
		returnedRecord.Plan = callResult.ReturnedPlan
		identity, err := brokercontracts.VerifiedPlanningPublication(
			attempt.expected, attempt.receipt, &returnedRecord, proof.Publication,
		)
		if err != nil || proof.Diagnostic != nil {
			return evidence, "", errors.New("planning outcome publication is not independently verified")
		}
		if attempt.retainedPublicationIdentity != "" && attempt.retainedPublicationIdentity != identity {
			return evidence, "", errors.New("planning outcome differs from the retained publication evidence")
		}
		evidence.Observation = planningcontracts.PlanningEffectObservationSavedAndReturnedConfirmed
		return evidence, attempt.expected.PayloadId, nil
	case brokercontracts.PlanningStoreDispositionNotCommitted:
		diagnostic := proof.Diagnostic
		if proof.Publication != nil || diagnostic == nil || attempt.receipt.Blocker == nil ||
			diagnostic.ReceiptId != result.ReceiptId || diagnostic.OriginalDetail != *attempt.receipt.Blocker ||
			result.DiagnosticBytesBase64 == nil || diagnostic.OriginalBytesBase64 != *result.DiagnosticBytesBase64 ||
			!diagnostic.ValidOriginalUTF8 || !diagnostic.HasReportableContent ||
			callResult.Outcome != "saveBlocker" || len(callResult.Details) != 1 || callResult.Details[0] != *attempt.receipt.Blocker {
			return evidence, "", errors.New("planning failure proof does not preserve the original store diagnostic")
		}
		evidence.Observation = planningcontracts.PlanningEffectObservationFailedSaveConfirmed
		evidence.ReportableBlocker = &planningcontracts.ReportableSaveBlocker{
			OriginalText: diagnostic.OriginalDetail, BoundToReviewedReceipt: true,
		}
		return evidence, attempt.activeIdentity, nil
	default:
		return evidence, "", errors.New("planning save outcome is unresolved")
	}
}

func updatePlanningRecord(ctx context.Context, port brokercontracts.WorkflowDispatchPort, update *brokercontracts.ProjectRecordUpdate) (*brokercontracts.StoreReceipt, error) {
	if port.RecordUpdate == nil || port.CommitReceipt == nil {
		return nil, errors.New("planning record update ports are unavailable")
	}
	if err := sendPlanningChannel(ctx, port.RecordUpdate, update); err != nil {
		return nil, err
	}
	return receivePlanningChannel(ctx, port.CommitReceipt)
}

func sendPlanningChannel[T any](ctx context.Context, port chan<- T, value T) (err error) {
	if port == nil {
		return errors.New("planning channel is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			err = errors.New("planning channel is closed")
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- value:
		return nil
	}
}

func receivePlanningChannel[T any](ctx context.Context, port <-chan T) (T, error) {
	var zero T
	if port == nil {
		return zero, errors.New("planning channel is unavailable")
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case value, ok := <-port:
		if !ok {
			return zero, errors.New("planning channel is closed")
		}
		return value, nil
	}
}

func samePlanningJSON(left, right any) bool {
	leftBytes, err := json.Marshal(left)
	if err != nil {
		return false
	}
	rightBytes, err := json.Marshal(right)
	return err == nil && bytes.Equal(leftBytes, rightBytes)
}

func samePlanningPin(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func planningReply(result planningcontracts.PlanningCallResult) sysengcontracts.PlanningReply {
	return sysengcontracts.PlanningReply{
		RequestId: result.RequestId, Outcome: result.Outcome,
		Details: result.Details, ReturnedPlan: result.ReturnedPlan,
	}
}
