package planning

import (
	"context"
	"errors"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type RevisionReader func(context.Context, bc.PlanningInputReadKey) (*pc.PlanningRevision, bc.PlanningInputReadReceipt, error)

// AdmitStart runs inside the gateway's exclusive records lane. The revision
// provider is trusted infrastructure, never part of an adapter's request.
func AdmitStart(ctx context.Context, proof bc.PlanningAdmissionProof, start api.StartPlanning, read RevisionReader) (pc.PlanningCallResult, error) {
	var zero pc.PlanningCallResult
	key := bc.PlanningInputReadKey{Caller: proof.Caller, PlanningRequestId: proof.RequestIdentity, Exchange: bc.EvidenceExchange{InvocationId: proof.Exchange.InvocationId, RequestId: "revision"}, Kind: bc.PlanningInputReadKindRequestedRevision, RevisionKey: &start.ModelRevision}
	revision, receipt, err := read(ctx, key)
	if err != nil {
		return zero, err
	}
	if !reflect.DeepEqual(receipt.Read, key) || revision != nil || receipt.Status != bc.PlanningInputReadStatusVerifiedAbsent || receipt.EstablishedPin != nil || receipt.PayloadIdentity != nil {
		return zero, errors.New("revision evidence unavailable")
	}
	lifecycle, err := newUnknownPlanningLifecycle()
	if err != nil {
		return zero, err
	}
	if _, err = lifecycle.Start(ctx); err != nil {
		return zero, err
	}
	snapshot, err := lifecycle.SendStartPlanning(ctx, pc.StartPlanning{CallerId: proof.Caller.PrincipalId, ModelRevision: start.ModelRevision, ScenarioSelections: start.ScenarioSelections, Observations: pc.PlanningAttempt{AllocatedId: proof.RequestIdentity, Pending: pc.CallRouteFresh}})
	if err != nil {
		return zero, err
	}
	return modelvalue.ToGo[pc.PlanningCallResult](snapshot.Slots["latestReply"], nil)
}
