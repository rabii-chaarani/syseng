package broker

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/draftcontext"
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (p EvidenceProviders) loadExamination(ctx context.Context, d bc.WorkflowDispatch, peer bc.WorkflowDispatchPortPeer, s *bc.RecordSelection) error {
	req, ok := d.Request.(api.ValidateDrafts)
	if !ok || s == nil || s.Caller != d.Caller || s.ExaminationId == nil || *s.ExaminationId != req.ExaminationId {
		return errors.New("unbound examination lookup")
	}
	result, err := evidenceExchange(ctx, p.Records, func(q chan *bc.RecordSelection, a chan *bc.ProjectRecordsResult) bc.ProjectRecordsPort {
		return bc.ProjectRecordsPort{Selection: q, Records: a}
	}, &bc.RecordSelection{Caller: d.Caller, ExaminationId: &req.ExaminationId})
	if err != nil {
		return err
	}
	return evidenceSend(ctx, peer.ProjectRecords, result)
}

func (p EvidenceProviders) checkDraft(ctx context.Context, d bc.WorkflowDispatch, peer bc.WorkflowDispatchPortPeer, c *bc.ModelEvidenceCall) error {
	_, ok := d.Request.(api.ValidateDrafts)
	if !ok || c == nil || c.Scope != p.Scope || c.ModelEntry != p.Entry || c.Operation != bc.ModelEvidenceOperationValidate || len(c.Draft) != 1 {
		return errors.New("unbound draft validation")
	}
	ex := bc.EvidenceExchange{InvocationId: d.InvocationId, RequestId: rand.Text()}
	c.Exchange = new(ex)
	req := bc.ModelEvidenceCall{Scope: p.Scope, ModelEntry: p.Entry, Operation: c.Operation, Draft: slices.Clone(c.Draft), Exchange: new(ex)}
	result, err := evidenceExchange(draftcontext.WithSubmission(ctx), p.Model, func(q chan bc.ModelEvidenceCall, a chan bc.ModelEvidenceResult) bc.ModelEvidencePort {
		return bc.ModelEvidencePort{Request: q, Result: a}
	}, req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return evidenceSend(ctx, peer.ModelEvidence, (*bc.ModelEvidenceResult)(nil))
	}
	if result.Exchange == nil || *result.Exchange != ex || result.Scope != p.Scope {
		return errors.New("unmatched validation result")
	}
	return evidenceSend(ctx, peer.ModelEvidence, &result)
}
