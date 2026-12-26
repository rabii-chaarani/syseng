package broker

import (
	"context"
	"errors"
	"sync"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	repository "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (p EvidenceProviders) runEvidence(ctx context.Context, d bc.WorkflowDispatch, uc string, owner func(context.Context, bc.WorkflowDispatchPort) error) (api.WorkflowReply, error) {
	lanes := NewConnections()
	peer := lanes.SysengBrokerGatewayEvidence
	run, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	done := make(chan error, 1)
	workers.Go(func() { done <- owner(run, lanes.SysengBrokerCodeEvidenceWork) })
	repo := lanes.SysengBrokerGatewayRepositoryAccess
	request, enriched := d.Request.(api.AssessChangeImpactWithEvidenceCall)
	workers.Go(func() {
		repository.RunWithTraceResolver(run, lanes.SysengBrokerRepositoryAdapterAccess, p.Observe, p.Resolve, p.Graph)
	})
	if enriched {
		if err := p.resolveImpact(run, repo, &d, request); err != nil {
			return nil, err
		}
	}
	var impact impactExchange

	if err := evidenceSend(run, peer.Dispatch, d); err != nil {
		return nil, err
	}
	close(peer.Dispatch)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case err := <-done:
			if err == nil {
				err = errors.New("evidence owner stopped without reply")
			}
			return nil, err
		case stage := <-peer.Staged:
			if stage == nil || len(stage.Effects) != 0 || stage.Reply == nil {
				return nil, errors.New("invalid evidence stage")
			}
			if enriched && !impact.matches(d, request, stage.Reply) {
				return nil, errors.New("unbound UC12 impact reply")
			}
			return stage.Reply, ctx.Err()
		case c := <-peer.RepositoryRequest:
			if c == nil || !impact.accept(d, c) {
				return nil, errors.New("unexpected repository operation")
			}
			if err := forwardRepositoryRead(run, d, uc, c, repo, peer); err != nil {
				return nil, err
			}
		case sel := <-peer.RecordSelection:
			if err := p.loadExamination(run, d, peer, sel); err != nil {
				return nil, err
			}
		case c := <-peer.ModelRequest:
			if err := p.checkDraft(run, d, peer, c); err != nil {
				return nil, err
			}
		case update := <-peer.RecordUpdate:
			if uc != "UC14" || update == nil || update.Caller != d.Caller || update.Examination == nil || update.Examination.Caller != d.Caller || update.Examination.ExaminationId != d.InvocationId || update.Examination.Examined.SnapshotId != p.Scope.SnapshotId || p.Records == nil {
				return nil, errors.New("unbound examination update")
			}
			receipt, err := evidenceExchange(run, p.Records, func(q chan *bc.ProjectRecordUpdate, a chan *bc.StoreReceipt) bc.ProjectRecordsPort {
				return bc.ProjectRecordsPort{Update: q, Commit: a}
			}, update)
			if err != nil {
				return nil, err
			}
			if err := evidenceSend(run, peer.CommitReceipt, receipt); err != nil {
				return nil, err
			}
		}
	}
}

func evidenceSend[T any](ctx context.Context, q chan<- T, v T) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q <- v:
		return nil
	}
}

func evidenceExchange[P, Q, A any](ctx context.Context, serve func(context.Context, P) error, port func(chan Q, chan A) P, request Q) (A, error) {
	var zero A
	if serve == nil {
		return zero, errors.New("missing evidence provider")
	}
	q, a := make(chan Q), make(chan A)
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); _ = serve(run, port(q, a)) }()
	defer func() { cancel(); <-done }()
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-done:
		return zero, errors.New("provider unavailable")
	case q <- request:
	}
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-done:
		return zero, errors.New("provider stopped")
	case v, ok := <-a:
		if !ok {
			return zero, errors.New("closed provider")
		}
		return v, ctx.Err()
	}
}
