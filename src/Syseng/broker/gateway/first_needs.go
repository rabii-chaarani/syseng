package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

func (m *ManagedFirstUse) OpenFirstNeeds(ctx context.Context, p *SourcePublication, d bc.WorkflowDispatch, capture first.Capture) (first.Operations, error) {
	if !capture.Matches(d.InvocationId) || !m.configured() || p == nil || p.authority == nil {
		return nil, errFirstUse
	}
	a := p.authority
	if !a.matchesFirstInterview(d) || ctx.Err() != nil || a.lifetime.Err() != nil || a.used.Load() || !a.firstStarted.CompareAndSwap(false, true) {
		return nil, errFirstUse
	}
	interview := owner.FirstNeedsOrderObservations{Exchange: freshFirstExchange(a.invocationID), Caller: d.Caller, AdmittedAttemptId: a.attempt.AttemptId, InterviewFingerprint: *a.attempt.RequestFingerprint}
	return &firstRun{ManagedFirstUse: m, authority: a, interview: interview}, nil
}
