package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/designwork"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// BindDesignDraft is deliberately separate from the opening interview.
// It binds all submitted files and answers to the observed attempt.
func BindDesignDraft(call api.AgentCall) (string, string, error) {
	design, ok := call.(api.DesignCall)
	if !ok || design.Draft == nil || design.Simulation != nil || len(design.Draft.Files) == 0 || !completeBinding(design.Draft.StageName, design.Draft.BaseRevision) {
		return "", "", errors.New("invalid design proposal")
	}
	fp, err := observationwire.CatalogFingerprint(observationwire.DesignOperation, design)
	return observationwire.DesignOperation, fp, err
}

// SubmitDesign returns private owner state. Only the protected engineer
// handler may present an offer. The host receives an attempt report.
func (g *OperationGateway) SubmitDesign(ctx context.Context, host api.HostObservationPort, d api.AgentDispatch, design dc.GovernedDesign) (owner.UC01StageReview, dc.ReviewTransaction, error) {
	var stage owner.UC01StageReview
	var review dc.ReviewTransaction
	call, ok := d.Request.(api.DesignCall)
	if !design.Enabled || !ok {
		return stage, nil, errors.New("governed design disabled or invalid")
	}
	data, err := json.Marshal(call)
	if err != nil {
		return stage, nil, err
	}
	var frozen api.DesignCall
	if err = json.Unmarshal(data, &frozen); err != nil {
		return stage, nil, err
	}
	d.Request = frozen
	err = g.runDesignEffect(ctx, host, d, func(a api.AgentAttempt, check func() first.Check) (string, error) {
		op, fp, err := BindDesignDraft(frozen)
		if err != nil || a.RequestFingerprint == nil || op != a.Operation || fp != *a.RequestFingerprint {
			return "", errors.New("unbound design proposal")
		}
		design.Admission = nil
		if os.Getenv("SYSENG_ENABLE_GOVERNED_DRAFT") == "1" {
			design.Admission = draftAdmission(ctx, a, rand.Text())
		}
		var disposition bc.UC01DraftWriteDisposition
		stage, review, disposition, err = design.SubmitWithDisposition(ctx, a, frozen, check)
		if disposition == bc.UC01DraftWriteDispositionCommitted {
			return sourceEffectProduced, err
		}
		if errors.Is(err, designwork.ErrDraftPermissionDenied) {
			return "independent denial", err
		}
		return "", err
	})
	if err != nil {
		return owner.UC01StageReview{}, nil, err
	}
	return stage, review, nil
}

func draftAdmission(ctx context.Context, a api.AgentAttempt, invocation string) *designwork.DraftAdmission {
	forwarded := false
	return &designwork.DraftAdmission{Invocation: invocation, Forward: func(s bc.StagedEffect, u bc.ProjectRecordUpdate) (*bc.UC01DraftWriteKey, error) {
		b := s.DraftUpdate
		if forwarded || ctx.Err() != nil || b == nil || b.Preparation.InvocationId != invocation || b.RuleEvidence.AgentAttemptId != a.AttemptId ||
			s.Kind != bc.EffectKindUpdateProject || s.Target != a.Caller.ProjectId || s.EffectId == "" || u.Caller != a.Caller || u.DraftWrite != nil || u.WorkingDraftSourceCommit == nil || u.WorkingDraftSourceCommit.Source.Revision != b.Successor {
			return nil, errors.New("unbound draft effect")
		}
		forwarded = true
		return &bc.UC01DraftWriteKey{EffectId: s.EffectId, Exchange: freshFirstExchange(invocation)}, nil
	}}
}
