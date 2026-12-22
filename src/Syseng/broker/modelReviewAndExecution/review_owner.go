package modelreviewandexecution

import (
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RunReviewOwner handles a single admitted standalone review. No decision is recorded.
func RunReviewOwner(ctx context.Context, port bc.WorkflowDispatchPort) error {
	if ctx == nil || port.Dispatch == nil || port.Staged == nil {
		return errors.New("incomplete design review port")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case d, ok := <-port.Dispatch:
		if !ok {
			return errors.New("closed review input")
		}
		facts, err := reviewEvidence(ctx, port, d)
		if err != nil {
			return err
		}
		result, _, err := RunReviewExistingDesignWorkflow(ctx, ReviewExistingDesignWorkflowInput{Selected: facts}, nil)
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case port.Staged <- &bc.StagedWorkflowResult{Reply: api.DesignReviewReply(result)}:
			return nil
		}
	}
}

func reviewEvidence(ctx context.Context, p bc.WorkflowDispatchPort, d bc.WorkflowDispatch) (bc.SelectedModelEvidence, error) {
	var empty bc.SelectedModelEvidence
	req, ok := d.Request.(api.ReviewDesign)
	if !ok || d.Caller.Role != api.CallerRoleEngineer || d.Attempt != nil || d.RepositoryEvidenceScope != nil || d.TraceRepositoryGraph != nil || d.SourceGenerationSelectionReadFailure != nil {
		return empty, errors.New("invalid design review admission")
	}
	for _, v := range []string{d.InvocationId, d.Caller.PrincipalId, d.Caller.ProjectId, req.Model.SnapshotKey, req.Model.ModelEntry} {
		if strings.TrimSpace(v) == "" {
			return empty, errors.New("incomplete design review selection")
		}
	}
	scope := bc.EvidenceScope{ProjectId: d.Caller.ProjectId, SnapshotId: req.Model.SnapshotKey}
	b := d.ModelEvidenceSelection
	if f := d.DesignReviewReadFailure; f != nil {
		if b != nil || f.Scope != scope || strings.TrimSpace(f.Reason) == "" {
			return empty, errors.New("unbound review read failure")
		}
		return bc.SelectedModelEvidence{ReadBlocker: &f.Reason}, nil
	}
	if b == nil || b.Scope != scope || b.ModelEntry != req.Model.ModelEntry || p.ModelRequest == nil || p.ModelEvidence == nil {
		return empty, errors.New("unbound review selection")
	}
	exchange := bc.EvidenceExchange{InvocationId: d.InvocationId, RequestId: rand.Text()}
	sent := exchange
	call := &bc.ModelEvidenceCall{Scope: scope, ModelEntry: req.Model.ModelEntry, Exchange: &sent, Operation: bc.ModelEvidenceOperationInspectDesignReview}
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case p.ModelRequest <- call:
	}
	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case r := <-p.ModelEvidence:
		if r == nil || r.Scope != scope || r.Exchange == nil || *r.Exchange != exchange || r.Blocker != nil || r.DesignReview == nil || r.DesignReview.ModelEntry != req.Model.ModelEntry {
			return empty, errors.New("unmatched design review receipt")
		}
		if !reviewOnly(*r) {
			return empty, errors.New("conflicting design evidence")
		}
		return r.DesignReview.Selected, nil
	}
}

// Require exactly one response variant, including when new variants are added.
func reviewOnly(r bc.ModelEvidenceResult) bool {
	selected := r.DesignReview.Selected
	if selected.ReadBlocker != nil {
		m := selected.Resolved
		if strings.TrimSpace(*selected.ReadBlocker) == "" || len(selected.ExpectedDesign)+len(selected.ExpectedLinks)+len(m.Architecture)+len(m.Interfaces)+len(m.Needs)+len(m.Requirements)+len(m.Constraints)+len(m.EstablishedLinks) != 0 {
			return false
		}
	}
	r.Scope = bc.EvidenceScope{}
	r.Exchange = nil
	r.DesignReview = nil
	if len(r.Features) == 0 {
		r.Features = nil
	}
	return reflect.ValueOf(r).IsZero()
}
