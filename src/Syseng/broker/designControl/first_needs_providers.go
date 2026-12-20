package designcontrol

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

func bindFirstSelection(p modelruntime.Providers, ops first.Operations) {
	site, callback := BindSysengUC01InitialScheduleSelectionFirstNeedsScheduleSelectionResolvingSelectionResolveReadPreflightProvider(
		func(ctx context.Context, in SysengUC01InitialScheduleSelectionFirstNeedsScheduleSelectionResolvingSelectionResolveReadPreflightProviderInput) (SysengUC01InitialScheduleSelectionFirstNeedsScheduleSelectionResolvingSelectionResolveReadPreflightProviderOutput, error) {
			var out SysengUC01InitialScheduleSelectionFirstNeedsScheduleSelectionResolvingSelectionResolveReadPreflightProviderOutput
			out.Decision, out.Current, out.OriginalEffectReference = ops.Preflight(ctx, in.Interview)
			return out, nil
		})
	p[site] = callback
}

func bindFirstWriter(p modelruntime.Providers, ops first.Operations) {
	site, callback := BindSysengUC01InitialScheduleOrderOrderFirstNeedsScheduleCompareAndInitializeProvider(
		func(ctx context.Context, in SysengUC01InitialScheduleOrderOrderFirstNeedsScheduleCompareAndInitializeProviderInput) (SysengUC01InitialScheduleOrderOrderFirstNeedsScheduleCompareAndInitializeProviderOutput, error) {
			var out SysengUC01InitialScheduleOrderOrderFirstNeedsScheduleCompareAndInitializeProviderOutput
			effect := bc.StagedEffect{EffectId: in.Proposal.EffectId, Kind: bc.EffectKindUpdateProject, Target: in.Selection.Interview.Caller.ProjectId, FirstNeedsProposal: &in.Proposal}
			out.Result = ops.Create(ctx, in.Selection, effect)
			return out, nil
		})
	p[site] = callback
}

func bindFirstReads(p modelruntime.Providers, ops first.Operations) {
	site, callback := BindSysengUC01InitialScheduleCurrentReadCurrentFirstNeedsScheduleReadProvider(
		func(ctx context.Context, in SysengUC01InitialScheduleCurrentReadCurrentFirstNeedsScheduleReadProviderInput) (SysengUC01InitialScheduleCurrentReadCurrentFirstNeedsScheduleReadProviderOutput, error) {
			var out SysengUC01InitialScheduleCurrentReadCurrentFirstNeedsScheduleReadProviderOutput
			out.Read, out.Observed = ops.Current(ctx, in.Key)
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01InitialScheduleRecoveryFirstNeedsScheduleRecoveryVerifyingRecoveryLookupObserveProvider(
		func(ctx context.Context, in SysengUC01InitialScheduleRecoveryFirstNeedsScheduleRecoveryVerifyingRecoveryLookupObserveProviderInput) (SysengUC01InitialScheduleRecoveryFirstNeedsScheduleRecoveryVerifyingRecoveryLookupObserveProviderOutput, error) {
			var out SysengUC01InitialScheduleRecoveryFirstNeedsScheduleRecoveryVerifyingRecoveryLookupObserveProviderOutput
			out.ResolvedKey, out.ExpectedRead, out.Observed = ops.Recover(ctx, in.Request)
			return out, nil
		})
	p[site] = callback
}
