package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// DraftOperation is bound by the Design owner. Records evaluates a fresh
// one-use Gateway check inside each transaction, including reconciliation.
type DraftOperation struct {
	Enabled bool
	Apply   func(context.Context, api.AgentAttempt, func() first.Check) (*bc.UC01WorkingDraftSource, error)
}

func (g *OperationGateway) HandleDraft(ctx context.Context, host api.HostObservationPort, d api.AgentDispatch, op DraftOperation) (*bc.UC01WorkingDraftSource, error) {
	if !op.Enabled || op.Apply == nil {
		return nil, errors.New("governed design disabled")
	}
	var src *bc.UC01WorkingDraftSource
	err := g.runDesignEffect(ctx, host, d, func(a api.AgentAttempt, check func() first.Check) (string, error) {
		var err error
		src, err = op.Apply(ctx, a, check)
		if errors.Is(err, designwork.ErrDraftCommittedUnread) {
			return sourceEffectProduced, err
		}
		if errors.Is(err, designwork.ErrDraftPermissionDenied) {
			return "independent denial", err
		}
		if err != nil {
			return "", err
		}
		if src == nil {
			return "", errors.New("missing committed source")
		}
		return sourceEffectProduced, nil
	})
	if err != nil {
		return nil, err
	}
	return src, nil
}

func (g *OperationGateway) runDesignEffect(ctx context.Context, host api.HostObservationPort, d api.AgentDispatch, apply func(api.AgentAttempt, func() first.Check) (string, error)) error {
	_, design := d.Request.(api.DesignCall)
	if ctx == nil || g == nil || host.Report == nil || host.Observed == nil || !design || d.Attempt.Operation != "syseng_design" {
		return errors.New("governed design operation unavailable")
	}
	observed, ok, err := receiveAttempt(ctx, host.Observed)
	if err != nil || !ok {
		return errors.New("no observed design attempt")
	}
	a, report, err := g.admitAttempt(ctx, observed, d)
	if err != nil {
		return err
	}

	if a != nil {
		run := firstRun{authority: a}
		var outcome string
		outcome, err = apply(copiedAttempt(a.attempt), func() first.Check { return first.Policy(run.checkPolicy) })
		if outcome != "" {
			report.EffectOutcomes = append(report.EffectOutcomes, outcome)
		}
	}
	if a == nil && err == nil {
		err = errors.New("governed design operation denied")
	}
	if err = errors.Join(err, sendAttemptReport(ctx, host.Report, report)); err != nil {
		return err
	}
	return nil
}
