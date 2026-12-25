package broker

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (n *nativeNeeds) submit(ctx context.Context, p *gateway.SourcePublication, call api.DesignCall, report api.AttemptReport, writer *nativeSourceWriter) (api.AttemptReport, error) {
	if !n.mu.TryLock() {
		return report, errNeedsUnavailable
	}
	defer n.mu.Unlock()
	if n.spent || !n.live(ctx) {
		return report, errNeedsUnavailable
	}
	m := n.installation
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil {
		return report, err
	}
	if _, err = m.controller.Observe(ctx, writer.invocationID, report.AttemptId, fp); err != nil {
		return report, errNeedsUnavailable
	}
	base := m.spec.State.Base
	input, err := m.reader.MaterializeModelInput(ctx, base.Scope, base.ModelEntry, n.scratch)
	if err != nil {
		return report, errNeedsUnavailable
	}
	write, report, err := n.apply(ctx, p, call, report, writer, adapter.Adapter{
		Scope: input.Scope, SysML: n.sysml, SnapshotRoot: input.SnapshotRoot,
	})
	n.spent = write != bc.UC01DraftWriteDispositionNoAttempt
	if write == bc.UC01DraftWriteDispositionCommitted {
		writer.editCommitted = true
		report.EffectOutcomes = append([]string{"effect produced"}, report.EffectOutcomes...)
	}
	return report, errors.Join(err, input.Close())
}

func (n *nativeNeeds) apply(ctx context.Context, p *gateway.SourcePublication, call api.DesignCall, report api.AttemptReport, writer *nativeSourceWriter, model adapter.Adapter) (bc.UC01DraftWriteDisposition, api.AttemptReport, error) {
	m := n.installation
	design := dc.GovernedDesign{Enabled: true, Records: needsWriter{n.records, n}, Open: model.DraftSession(n.inventory)}

	publish := func(staged *bc.StagedWorkflowResult) error {
		if !n.live(ctx) {
			return errNeedsUnavailable
		}
		next, err := publishNativeDesign(ctx, p, report, staged, m.store, writer)
		report = next
		return err
	}
	write, err := p.SubmitInitialNeeds(ctx, m.profile(), call, design, n.handoff(ctx), publish)
	return write, report, err
}
