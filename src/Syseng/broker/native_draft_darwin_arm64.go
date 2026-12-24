package broker

import (
	"context"
	"encoding/json"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes nativeGoSourceRoutes) runNativeInvocation(ctx context.Context, call api.AgentDispatch,
	observed api.AgentAttempt, invocationID string, writer *nativeSourceWriter) (api.AttemptReport, error) {
	if _, ok := call.Request.(api.DesignCall); ok {
		return routes.runDesignInvocation(ctx, call, observed, invocationID, writer)
	}
	return routes.runInvocation(ctx, call, observed, invocationID, writer)
}

func (routes nativeGoSourceRoutes) runNativeDraft(ctx context.Context, p *gateway.SourcePublication, call api.DesignCall, report api.AttemptReport, writer *nativeSourceWriter) (api.AttemptReport, error) {
	var records dc.DraftRecords
	reason := "missing protected draft authority"
	if w := routes.draftWriter; w != nil {
		records = *w
		reason = "draft preparation unavailable"
	}
	staged, write, err := p.SettleNativeDraft(ctx, call, routes.policy, records)
	if write == bc.UC01DraftWriteDispositionCommitted {
		report.EffectOutcomes = append(report.EffectOutcomes, "effect produced")
	}
	if err != nil {
		return report, err
	}
	_ = json.NewEncoder(os.Stderr).Encode(map[string]string{"sysengNativeDraft": reason, "attemptId": report.AttemptId, "write": string(write)})
	return publishNativeDesign(ctx, p, report, staged, routes.policy, writer)
}
