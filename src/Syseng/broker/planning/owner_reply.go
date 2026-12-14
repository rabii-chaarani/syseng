package planning

import (
	"errors"
	"fmt"

	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func readUnknownPlanningReply(snapshot modelruntime.Snapshot, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (contracts.PlanningReply, error) {
	if err := ensureNoPlanningSaveProvider(snapshot.Trace); err != nil {
		return contracts.PlanningReply{}, err
	}
	value := snapshot.Slots["latestReply"]
	if value == nil {
		return contracts.PlanningReply{}, errors.New("UC02 lifecycle returned no planning result")
	}
	result, err := modelvalue.ToGo[planningcontracts.PlanningCallResult](value, nil)
	if err != nil {
		return contracts.PlanningReply{}, fmt.Errorf("read UC02 planning result: %w", err)
	}
	if result.Recipient != caller.PrincipalId || result.RequestId != request.RequestId ||
		result.Outcome != "refused" || result.Pending != planningcontracts.CallRouteRefused ||
		result.Record != nil || result.ReturnedPlan != nil {
		return contracts.PlanningReply{}, errors.New("UC02 unknown continuation did not produce a caller-scoped refusal")
	}
	return contracts.PlanningReply{
		RequestId:    result.RequestId,
		Outcome:      result.Outcome,
		Details:      result.Details,
		ReturnedPlan: result.ReturnedPlan,
	}, nil
}
