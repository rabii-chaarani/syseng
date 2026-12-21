package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ProtectedEffect is bound by the trusted workflow owner, never by the caller.
// Edits carry a stable EditID across retries. Reconcile returns true only when
// authoritative evidence for the earlier attempt confirms a fresh edit is safe.
// Apply returns nil only on confirmed completion.
type ProtectedEffect struct {
	planning  bool
	Attempt   contracts.AgentAttempt
	EditID    string
	Permit    func(context.Context) bool
	Apply     func(context.Context) error
	Reconcile func(context.Context, contracts.AgentAttempt, string) (bool, error)
}

// HandleProtectedAttempt checks each actual effect under the same authoritative
// policy fence as source publication. Callbacks must finish within the fence.
func (g *OperationGateway) HandleProtectedAttempt(ctx context.Context, host contracts.HostObservationPort, dispatch contracts.AgentDispatch, policy CurrentSourcePolicy, effects []ProtectedEffect) error {
	return g.RunProtectedAttempt(ctx, host, dispatch, policy, effects, nil)
}

// RunProtectedAttempt permits reply projection only after every proposed
// effect succeeded. Report all ordered outcomes outside the policy fence.
func (g *OperationGateway) RunProtectedAttempt(ctx context.Context, host contracts.HostObservationPort, dispatch contracts.AgentDispatch, policy CurrentSourcePolicy, effects []ProtectedEffect, publish func(context.Context) error) error {
	if ctx == nil || g == nil || host.Report == nil {
		return errors.New("protected attempt requires context, gateway and report port")
	}
	observed, ok, err := receiveAttempt(ctx, host.Observed)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("host observation is unavailable")
	}
	authority, report, err := g.admitAttempt(ctx, observed, dispatch)
	if err != nil {
		return err
	}
	complete := authority != nil && len(effects) > 0
	if authority != nil {
		for _, effect := range effects {
			var outcome string
			outcome, err = authority.perform(ctx, policy, effect)
			complete = complete && outcome == sourceEffectProduced
			if outcome != "" {
				report.EffectOutcomes = append(report.EffectOutcomes, outcome)
			}
			if err != nil {
				break
			}
		}
	}
	if err == nil && complete && publish != nil {
		var outcome string
		outcome, err = authority.perform(ctx, policy, ProtectedEffect{
			Attempt: dispatch.Attempt, Permit: func(context.Context) bool { return true }, Apply: publish,
		})
		if outcome != "" {
			report.EffectOutcomes = append(report.EffectOutcomes, outcome)
		}
		if err == nil && outcome != sourceEffectProduced {
			err = errors.New("catalog reply publication denied")
		}
	}
	return errors.Join(err, sendAttemptReport(ctx, host.Report, report))
}

func (a *sourcePublicationAuthority) perform(ctx context.Context, policy CurrentSourcePolicy, e ProtectedEffect) (string, error) {
	if policy == nil || !sameAttempt(a.attempt, e.Attempt) {
		return "stale pass", nil
	}
	if store, ok := policy.(planningPolicyStore); ok && e.planning {
		return a.performPlanning(ctx, store, e)
	}
	return a.withCurrentPolicy(ctx, policy, func(fence context.Context, current bc.StoredAttemptPolicy) (string, error) {
		outcome, err := a.checkCurrentPublication(fence, current)
		if err != nil || outcome != sourceEffectProduced {
			return outcome, err
		}
		if err := errors.Join(ctx.Err(), fence.Err()); err != nil {
			return "", err
		}
		if e.Apply == nil || e.Permit == nil || !e.Permit(fence) {
			return "independent denial", nil
		}
		if e.EditID != "" {
			if !completeBinding(e.EditID) {
				return "independent denial", nil
			}
			return a.applyEdit(fence, e)
		}
		return a.apply(fence, e)
	})
}

func (a *sourcePublicationAuthority) apply(ctx context.Context, e ProtectedEffect) (string, error) {
	if err := errors.Join(ctx.Err(), a.lifetime.Err()); err != nil {
		return "", err
	}
	if err := e.Apply(ctx); err != nil {
		return "", err
	}
	return sourceEffectProduced, nil
}
