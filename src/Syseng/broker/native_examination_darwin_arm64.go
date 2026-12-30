package broker

import (
	"context"
	"encoding/json"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	model "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	wire "github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (routes nativeGoSourceRoutes) examinationDispatcher(ctx context.Context, cfg NativeGoSourceConfig) (CatalogDispatch, error) {
	index := cfg.Examination
	provider := routes.providers
	if err := index.Verify(ctx, provider.reader); err != nil {
		return nil, err
	}
	owner := routes.attempts.owner
	endpoint := CatalogEndpoint{Enabled: true, Profile: cfg.ProfileID, Policy: routes.policy, Records: owner.Records, ToolAvailable: owner.ToolAvailable}
	p := EvidenceProviders{Scope: index.Scope, Entry: index.Entry, Observe: index.Observer(provider.reader)}
	p.Model = func(ctx context.Context, port bc.ModelEvidencePort) error {
		if index.Standalone {
			a := model.Adapter{Scope: index.Scope, SnapshotRoot: provider.scratchParent, SysML: provider.sysml}
			return a.RunStandaloneDraft(ctx, port)
		}
		input, err := provider.reader.MaterializeModelInput(ctx, index.Scope, index.Entry, provider.scratchParent)
		if err != nil {
			return err
		}
		a := model.Adapter{Scope: input.Scope, SnapshotRoot: input.SnapshotRoot, SysML: provider.sysml}
		return errors.Join(a.Run(ctx, port), input.Close())
	}
	return endpoint.evidenceDispatcher(p, owner)
}

func (routes nativeGoSourceRoutes) runExamination(ctx context.Context, call api.AgentDispatch, observed api.AgentAttempt, writer *nativeSourceWriter) (api.AttemptReport, error) {
	var report api.AttemptReport
	if !wire.NativeExaminationEnabled() || routes.examine == nil {
		return report, errors.New("examination unavailable")
	}
	attempts := make(chan api.AgentAttempt, 1)
	attempts <- observed
	close(attempts)
	reports := make(chan api.AttemptReport, 1)
	err := routes.examine(ctx, api.HostObservationPort{Observed: attempts, Report: reports}, call, func(fence context.Context, reply api.WorkflowReply) error {
		if !wire.NativeExaminationEnabled() || !wire.CatalogTools()[call.Attempt.Operation].Accepts(reply) {
			return errors.New("unmatched examination result")
		}
		payload, err := json.Marshal(reply)
		if err != nil {
			return err
		}
		return writer.write(fence, payload)
	})
	select {
	case report = <-reports:
	default:
		return report, errors.Join(err, errors.New("missing examination report"))
	}
	return report, err
}
