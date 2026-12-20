package broker

import (
	"context"
	"crypto/rand"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (m *managedInstallation) admit(ctx context.Context, d api.AgentDispatch) (*gateway.SourcePublication, bc.WorkflowDispatch, error) {
	var dispatch bc.WorkflowDispatch
	op, fp, err := managedFingerprint(d.Request)
	if err != nil || d.Attempt.Caller != m.spec.Caller || d.Attempt.ProfileId != m.spec.Profile || d.Attempt.ActualRoute != op {
		return nil, dispatch, first.ErrUnverified
	}
	id := rand.Text()
	observed, err := m.controller.Observe(ctx, id, d.Attempt.AttemptId, fp)
	if err != nil {
		return nil, dispatch, err
	}
	admitted, _, err := m.gate.AdmitDesignPublication(ctx, observed, d, id)
	if err != nil || admitted == nil {
		return nil, dispatch, first.ErrUnverified
	}
	dispatch = bc.WorkflowDispatch{InvocationId: id, Caller: d.Attempt.Caller, Attempt: &d.Attempt, Request: d.Request.(api.DesignCall)}
	return admitted, dispatch, nil
}
