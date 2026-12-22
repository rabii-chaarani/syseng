package gateway

import (
	"context"
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"strings"
)

type ReviewProviders struct {
	Model      func(context.Context, bc.ModelEvidencePort) error
	Repository func(context.Context, bc.RepositoryEvidencePort) error
}

func (p ReviewProviders) selectReview(ctx context.Context, d *bc.WorkflowDispatch) error {
	var selection api.ModelSelection
	op := bc.ModelEvidenceOperationInspectDesignReview
	switch r := d.Request.(type) {
	case api.ReviewDesign:
		selection = r.Model
	case api.TraceCorrespondences:
		if strings.TrimSpace(r.Selection) == "" || strings.TrimSpace(r.Repository.SnapshotKey) == "" || r.EndpointKind != bc.EndpointKindActionEndpoint && r.EndpointKind != bc.EndpointKindFunctionEndpoint {
			return errors.New("invalid trace endpoint")
		}
		selection = r.Model
		op = bc.ModelEvidenceOperationResolveTraceAction
	default:
		return errors.New("unknown review operation")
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
	if r == nil || r.Exchange != ex || r.Blocker != nil || (r.Bound == nil) == (r.ReadFailure == nil) {
		return errors.New("unmatched review selection")
	}
	if r.ReadFailure != nil {
		if op != bc.ModelEvidenceOperationInspectDesignReview || r.ReadFailure.Scope.ProjectId != d.Caller.ProjectId || r.ReadFailure.Scope.SnapshotId != selection.SnapshotKey {
			return errors.New("unbound review read failure")
		}
		d.DesignReviewReadFailure = new(*r.ReadFailure)
		return nil
	}
	if r.Bound.Scope.ProjectId != d.Caller.ProjectId || strings.TrimSpace(r.Bound.Scope.SnapshotId) == "" || strings.TrimSpace(r.Bound.ModelEntry) == "" {
		return errors.New("unresolved review selection")
	}
	d.ModelEvidenceSelection = new(*r.Bound)
	if trace, ok := d.Request.(api.TraceCorrespondences); ok {
		return p.selectTrace(ctx, d, trace.Repository)
	}
	return nil
}
