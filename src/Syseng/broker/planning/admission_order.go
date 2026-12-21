package planning

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
)

func (a AcceptedInput) inspect(ctx context.Context, proof bc.PlanningAdmissionProof, input GenerateImplementationPlanWorkflowInput) (pc.PlanningCallResult, error) {
	var zero pc.PlanningCallResult
	attempt := input.ObservationSet
	revision := attempt.Revisions[0]
	configuration, err := bc.PlanningInputIdentity(attempt.ConfiguredRules)
	if err != nil {
		return zero, err
	}
	evidence := pc.PlanningWorkflowObservations{
		Revision:      &pc.PlanningRevisionObservation{BoundToAdmittedCall: true, Status: pc.AcquisitionStatusEstablished, RequestedKey: revision.RevisionKey, PinnedKey: &a.Pin, Revision: &revision},
		Configuration: &pc.PlanningRuleConfigurationObservation{BoundToAdmittedCall: true, Status: pc.AcquisitionStatusEstablished, ConfigurationKey: configuration, Rules: attempt.ConfiguredRules},
		Resolution:    &pc.PlanningRuleResolutionObservation{BoundToAdmittedCall: true, Status: pc.AcquisitionStatusEstablished, ConfigurationKey: configuration, PinnedKey: a.Pin, Rules: attempt.ResolvedRules},
	}
	selection := ChooseTrustedPlanningWorkInput{}
	switch call := input.PlanningInput.(type) {
	case pc.StartPlanning:
		selection.Call = pc.TrustedPlanningStart{ModelRevision: call.ModelRevision, ScenarioSelections: call.ScenarioSelections, InvocationId: proof.Exchange.InvocationId, RequestIdentity: proof.RequestIdentity, AuthenticatedCaller: input.CallerId, AdmittedToOwner: true, PriorEffects: pc.PlanningRequestEffectAuthoritySettled, InvocationAuthority: pc.PlanningInvocationAuthorityUnused, Observations: evidence}
	case pc.ContinuePlanning:
		view := pc.ScopedPlanningObservation{Status: pc.AcquisitionStatusEstablished, BoundToAdmittedCall: true, Record: attempt.Record, AcceptedStateIdentity: &a.Identity, Pending: a.Pending, PinnedRevisionKey: &a.Pin}
		evidence.Live = &view
		evidence.Durable = &view
		selection.Accepted = &pc.PlanningCallResult{Recipient: input.CallerId, RequestId: proof.RequestIdentity, Record: attempt.Record, Pending: a.Pending}
		selection.AcceptedIdentity = &a.Identity
		selection.AcceptedPin = &a.Pin
		selection.Call = pc.TrustedPlanningContinuation{RequestId: call.RequestId, Corrections: call.Corrections, InvocationId: proof.Exchange.InvocationId, RequestIdentity: proof.RequestIdentity, AuthenticatedCaller: input.CallerId, AdmittedToOwner: true, PriorEffects: pc.PlanningRequestEffectAuthoritySettled, InvocationAuthority: pc.PlanningInvocationAuthorityUnused, Observations: evidence}
	}
	output, _, err := RunChooseTrustedPlanningWork(ctx, selection, nil)
	if err != nil {
		return zero, err
	}
	work := output.SelectedWork
	if output.Disposition != pc.PlanningOrderDispositionInspectAndBuild || work == nil || work.Proposed == nil || work.Proposed.Record == nil {
		return zero, errors.New("incomplete planning inputs")
	}
	result := *work.Proposed
	if work.SaveIntent != nil {
		result.Record.Plan = &work.SaveIntent.Candidate
		result.Pending = pc.CallRouteSaveRetry
	}
	return result, nil
}
