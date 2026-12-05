package planning

import (
	"context"
	"errors"
	"fmt"

	planningcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const saveCandidateSite = "SysengUC02Save::SaveAndReturn::saveCandidate"

func newUnknownPlanningLifecycle() (*PlanningRequest, error) {
	// The refusal path must fail closed if it ever reaches the save action.
	site, provider := BindSysengUC02SaveSaveAndReturnSaveCandidateProvider(
		func(ctx context.Context, _ SysengUC02SaveSaveAndReturnSaveCandidateProviderInput) (SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput, error) {
			var output SysengUC02SaveSaveAndReturnSaveCandidateProviderOutput
			if err := ctx.Err(); err != nil {
				return output, err
			}
			return output, errors.New("UC02 save path is unavailable for an unknown continuation")
		},
	)
	return NewPlanningRequest(modelvalue.Slots{}, modelruntime.Providers{site: provider})
}

func runUnknownPlanningLifecycle(ctx context.Context, lifecycle *PlanningRequest, caller contracts.AuthenticatedCaller, request contracts.ContinuePlanning) (modelruntime.Snapshot, error) {
	if _, err := lifecycle.Start(ctx); err != nil {
		return modelruntime.Snapshot{}, fmt.Errorf("start UC02 request lifecycle: %w", err)
	}
	return lifecycle.SendContinuePlanning(ctx, planningcontracts.ContinuePlanning{
		RequestId:    request.RequestId,
		Corrections:  request.Corrections,
		CallerId:     caller.PrincipalId,
		Observations: planningcontracts.PlanningAttempt{},
	})
}

func ensureNoPlanningSaveProvider(trace []modelruntime.Step) error {
	for _, step := range trace {
		if step.Kind == "provider" && step.Name == saveCandidateSite {
			return errors.New("UC02 unknown continuation invoked the save provider")
		}
	}
	return nil
}
