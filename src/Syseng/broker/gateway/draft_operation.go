package gateway

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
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
	_, design := d.Request.(api.DesignCall)
	if !op.Enabled || op.Apply == nil || ctx == nil || g == nil || host.Report == nil || host.Observed == nil || !design || d.Attempt.Operation != "syseng_design" {
		return nil, errors.New("governed design operation unavailable")
	}
	observed, ok, err := receiveAttempt(ctx, host.Observed)
	if err != nil || !ok {
		return nil, errors.New("no observed design attempt")
	}
	a, report, err := g.admitAttempt(ctx, observed, d)
	if err != nil {
		return nil, err
	}
	var src *bc.UC01WorkingDraftSource
	if a != nil {
		run := firstRun{authority: a}
		src, err = op.Apply(ctx, copiedAttempt(a.attempt), func() first.Check { return first.Policy(run.checkPolicy) })
		outcome := "independent denial"
		if src != nil && err == nil {
			outcome = sourceEffectProduced
		}
		report.EffectOutcomes = append(report.EffectOutcomes, outcome)
	}
	if src == nil && err == nil {
		err = errors.New("governed design operation denied")
	}
	if err = errors.Join(err, sendAttemptReport(ctx, host.Report, report)); err != nil {
		return nil, err
	}
	return src, nil
}
