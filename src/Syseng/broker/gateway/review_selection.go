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
	req := bc.ModelSelectionResolutionCall{Exchange: ex, Caller: d.Caller, SnapshotKey: selection.SnapshotKey, ModelEntry: selection.ModelEntry, Operation: op}
	q := make(chan *bc.ModelSelectionResolutionCall)
	a := make(chan *bc.ModelSelectionResolutionResult)
	r, err := runEngineerProviderOperation(ctx, "resolve review", p.Model, bc.ModelEvidencePort{ResolveSelection: q, ResolvedSelection: a}, q, a, new(req))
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
