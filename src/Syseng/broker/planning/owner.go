package planning

import (
	"context"
	"errors"
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func RunPlanningOperationOwner(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	return new(Owner).Run(ctx, port)
}

func (o *Owner) Run(ctx context.Context, port brokercontracts.WorkflowDispatchPort) error {
	o.live = make(map[inputKey]AcceptedInput)
	if ctx == nil {
		return errors.New("UC02 planning owner requires a context")
	}
	if port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC02 planning workflow port is incomplete")
	}
	pending := make(map[string]*planningSaveAttempt)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case dispatch, ok := <-port.Dispatch:
			if !ok {
				return nil
			}
			if !brokercontracts.PlanningSaveReceiptsEnabled() {
				if err := handleUnknownContinuation(ctx, port, dispatch); err != nil {
					return fmt.Errorf("UC02 invocation %q: %w", dispatch.InvocationId, err)
				}
				continue
			}
			var err error
			proof, proofErr := receivePlanningAdmission(ctx, port)
			if proofErr != nil {
				err = proofErr
			} else if proof != nil && proof.Exchange.RequestId == "planning-input" {
				err = o.runInput(ctx, port, dispatch, *proof)
			} else if proof != nil {
				var attempt *planningSaveAttempt
				attempt, err = handleReceiptBoundContinuation(ctx, port, dispatch, proof)
				if err == nil {
					pending[attempt.expected.EffectId] = attempt
					err = stagePlanningReply(ctx, port.Staged, planningReply(attempt.result))
				}
			} else {
				err = handleUnknownContinuation(ctx, port, dispatch)
			}
			if err != nil && ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				_ = sendPlanningResult(ctx, port.Staged, nil)
			}
		case outcome, ok := <-port.PlanningOutcome:
			if !ok {
				port.PlanningOutcome = nil
				continue
			}
			if outcome != nil {
				if err := applyPlanningOutcome(ctx, port, pending, outcome); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					if err := sendPlanningResult(ctx, port.Staged, nil); err != nil {
						return err
					}
				}
			}
		case submission, ok := <-port.PlanningRetrySubmission:
			if !ok {
				port.PlanningRetrySubmission = nil
				continue
			}
			if submission != nil {
				if err := appendPlanningRetry(ctx, port, pending, submission); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					_ = sendPlanningResult(ctx, port.Staged, nil)
				}
			}
		case restore, ok := <-port.PlanningRestore:
			if !ok {
				port.PlanningRestore = nil
				continue
			}
			if restore != nil {
				if err := restorePlanningSave(ctx, port, pending, restore); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					_ = sendPlanningResult(ctx, port.Staged, nil)
				}
			}
		}
	}
}
