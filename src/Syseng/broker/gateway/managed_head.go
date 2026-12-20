package gateway

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type currentHeadReader interface {
	ReadInitialHead(context.Context, api.AgentAttempt, FirstUseState, bc.UC01FirstNeedsRead, first.Check) (*bc.ProjectRecordsResult, error)
}

// ReadManagedHead has no creation branch. It resolves the key from the
// protected journal, and reads the exact current project within one fence.
func (m *ManagedFirstUse) ReadManagedHead(ctx context.Context, p *SourcePublication, d bc.WorkflowDispatch) (*bc.ProjectRecordsResult, error) {
	if p == nil || p.authority == nil || !m.configured() {
		return nil, errFirstUse
	}
	a := p.authority
	if !a.matchesFirstInterview(d) || a.used.Load() || !a.firstStarted.CompareAndSwap(false, true) {
		return nil, errFirstUse
	}
	run := firstRun{ManagedFirstUse: m, authority: a, interview: owner.FirstNeedsOrderObservations{Exchange: freshFirstExchange(d.InvocationId), Caller: d.Caller, AdmittedAttemptId: d.Attempt.AttemptId, InterviewFingerprint: *a.attempt.RequestFingerprint}}
	reader, ok := m.Records.(currentHeadReader)
	if !ok {
		return nil, errFirstUse
	}
	return run.readHead(ctx, reader)
}
