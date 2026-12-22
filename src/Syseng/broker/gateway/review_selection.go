package gateway

import (
	"context"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"strings"
)

// ReviewProviders resolves engineer selections against trusted project readers.
// Each operation gets fresh channels for one request and one receipt.
type ReviewProviders struct {
	Model      func(context.Context, bc.ModelEvidencePort) error
	Repository func(context.Context, bc.RepositoryEvidencePort) error
}

// Bind the model first. Trace links additionally require a repository pin.
// A design read failure can finish without a bound model.
func (p ReviewProviders) selectReview(ctx context.Context, d *bc.WorkflowDispatch) error {
	selection, op, err := reviewTarget(d.Request)
	if err != nil {
		return err
	}
	if strings.TrimSpace(selection.SnapshotKey) == "" || strings.TrimSpace(selection.ModelEntry) == "" {
		return errors.New("empty model selection")
	}
	ex := engineerExchange(d.InvocationId, "model-selection")
	req := &bc.ModelSelectionResolutionCall{Exchange: ex, Caller: d.Caller, SnapshotKey: selection.SnapshotKey, ModelEntry: selection.ModelEntry, Operation: op}
	q := make(chan *bc.ModelSelectionResolutionCall)
	a := make(chan *bc.ModelSelectionResolutionResult)
	r, err := runEngineerProviderOperation(ctx, "resolve review", p.Model, bc.ModelEvidencePort{ResolveSelection: q, ResolvedSelection: a}, q, a, req)
	if err != nil {
		return err
	}
	if err := bindReviewResult(d, req, r); err != nil {
		return err
	}
	if trace, ok := d.Request.(api.TraceCorrespondences); ok {
		return p.selectTrace(ctx, d, trace.Repository)
	}
	return nil
}

// reviewTarget selects the model operation before any provider sees the request.
func reviewTarget(request api.WorkflowCall) (api.ModelSelection, bc.ModelEvidenceOperation, error) {
	switch r := request.(type) {
	case api.ReviewDesign:
		return r.Model, bc.ModelEvidenceOperationInspectDesignReview, nil
	case api.TraceCorrespondences:
		if strings.TrimSpace(r.Selection) == "" || strings.TrimSpace(r.Repository.SnapshotKey) == "" || (r.EndpointKind != bc.EndpointKindActionEndpoint && r.EndpointKind != bc.EndpointKindFunctionEndpoint) {
			return api.ModelSelection{}, "", errors.New("invalid trace endpoint")
		}
		return r.Model, bc.ModelEvidenceOperationResolveTraceAction, nil
	default:
		return api.ModelSelection{}, "", errors.New("unknown review operation")
	}
}

// Only the original exchange can establish a binding. A read failure has no
// canonical alias resolution, so it must identify the exact requested snapshot.
func bindReviewResult(d *bc.WorkflowDispatch, req *bc.ModelSelectionResolutionCall, r *bc.ModelSelectionResolutionResult) error {
	if r == nil || r.Exchange != req.Exchange || r.Blocker != nil || (r.Bound == nil) == (r.ReadFailure == nil) {
		return errors.New("unmatched review selection")
	}
	if r.ReadFailure != nil {
		if req.Operation != bc.ModelEvidenceOperationInspectDesignReview || r.ReadFailure.Scope.ProjectId != d.Caller.ProjectId || r.ReadFailure.Scope.SnapshotId != req.SnapshotKey {
			return errors.New("unbound review read failure")
		}
		d.DesignReviewReadFailure = new(*r.ReadFailure)
		return nil
	}
	if r.Bound.Scope.ProjectId != d.Caller.ProjectId || strings.TrimSpace(r.Bound.Scope.SnapshotId) == "" || strings.TrimSpace(r.Bound.ModelEntry) == "" {
		return errors.New("unresolved review selection")
	}
	d.ModelEvidenceSelection = new(*r.Bound)
	return nil
}
