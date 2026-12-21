package designcontrol

import (
	"context"
	"errors"
	"maps"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// NewAuthenticatedEarlySimulation retains one exact target. Intent is
// established at the generated observation site, never by the request.
func NewAuthenticatedEarlySimulationWithProviders(proof *engineeradmission.EarlyIntent, downstream modelruntime.Providers) (*EarlySimulationInvocation, error) {
	if proof == nil {
		return nil, errors.New("early simulation requires protected admission")
	}
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput
			if proof.Observe(ctx, in.Target) {
				explicit, authorized := true, true
				out.Intent = &ports.UC01EarlyIntent{Target: proof.Target(), Requester: ports.UC01ActorEngineer, ExplicitlyRequested: &explicit, AuthenticatedAndAuthorized: &authorized}
			}
			return out, nil
		})
	providers := make(modelruntime.Providers, len(downstream)+1)
	maps.Copy(providers, downstream)
	providers[site] = provider
	target, err := modelvalue.FromGo(proof.Target())
	if err != nil {
		return nil, err
	}
	return NewEarlySimulationInvocation(modelvalue.Slots{"target": target}, providers)
}
