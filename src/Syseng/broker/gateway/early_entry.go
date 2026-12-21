package gateway

import (
	"context"
	"errors"
	"reflect"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ScenarioAgreementGuard keeps its authority stable until use returns.
// The owner guard must be independent of the managed Records connection.
type ScenarioAgreementGuard func(context.Context, api.AuthenticatedCaller, bc.UC01EarlyTarget, func(*bc.UC01ScenarioAgreementRecord) error) error

// GuardEarlyLaunch takes the Design Control guard before the Records
// transaction, so neither authority can be retired between check and entry.
func GuardEarlyLaunch(owner, records ScenarioAgreementGuard) EarlySimulationLaunchFence {
	return func(ctx context.Context, d bc.WorkflowDispatch, target bc.UC01EarlyTarget, expected bc.UC01AcceptedEarlyScenario, use func(context.Context, *bc.UC01ScenarioAgreementRecord) error) error {
		unavailable := errors.New("early launch requires live owner and Records agreement")
		if owner == nil || records == nil || use == nil || d.Caller.Role != api.CallerRoleEngineer || d.InvocationId == "" {
			return unavailable
		}
		check := func(r *bc.UC01ScenarioAgreementRecord) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if r == nil {
				return unavailable
			}
			if r.RetiredBy != nil || !reflect.DeepEqual(r.Accepted, &expected) {
				return &EarlySimulationLaunchDenied{Reason: "the reviewed early scenario is no longer current"}
			}
			return nil
		}
		return owner(ctx, d.Caller, target, func(o *bc.UC01ScenarioAgreementRecord) error {
			if err := check(o); err != nil {
				return err
			}
			return records(ctx, d.Caller, target, func(r *bc.UC01ScenarioAgreementRecord) error {
				if err := check(r); err != nil {
					return err
				}
				return use(ctx, r)
			})
		})
	}
}
