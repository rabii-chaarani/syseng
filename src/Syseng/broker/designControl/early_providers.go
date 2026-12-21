package designcontrol

import (
	"context"
	"errors"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

// EarlySimulationProviderSource supplies the owner’s current design read and
// the typed Operation Gateway lane for one authenticated early simulation.
// SelectCurrent must resolve the selection from current owner and Records
// authority; request fields alone cannot establish agreement.
type EarlySimulationProviderSource struct {
	SelectCurrent func(context.Context, contracts.AuthenticatedCaller, brokercontracts.UC01EarlyTarget) (*brokercontracts.UC01EarlySelection, *brokercontracts.UC01AcceptedEarlyScenario, error)
	Port          brokercontracts.WorkflowDispatchPort
}

type earlySimulationProviderSession struct {
	proof    *engineeradmission.EarlyIntent
	dispatch brokercontracts.WorkflowDispatch
	target   brokercontracts.UC01EarlyTarget
	source   EarlySimulationProviderSource
	usedIDs  map[string]struct{}
}

// NewAuthenticatedEarlySimulationWithSource binds the generated workflow to
// current scenario authority and correlated gateway exchanges. It never
// manufactures a launch or terminal result; those arrive only on the typed
// gateway receipt lane.
func NewAuthenticatedEarlySimulation(proof *engineeradmission.EarlyIntent, source EarlySimulationProviderSource) (*EarlySimulationInvocation, error) {
	if proof == nil {
		return nil, errors.New("early simulation requires protected admission")
	}
	dispatch := proof.Dispatch()
	if strings.TrimSpace(dispatch.InvocationId) == "" || source.SelectCurrent == nil ||
		source.Port.EarlySimulationCall == nil || source.Port.EarlySimulationReceipt == nil {
		return nil, errors.New("early simulation requires current agreement and typed gateway providers")
	}
	session := earlySimulationProviderSession{proof: proof, dispatch: dispatch, target: proof.Target(), source: source, usedIDs: make(map[string]struct{})}
	providers := modelruntime.Providers{}
	bindEarlySimulationIntent(providers, proof)
	bindEarlyScenarioSelection(providers, &session)
	bindEarlySimulationAdmission(providers, &session)
	bindEarlySimulationLaunch(providers, &session)
	bindEarlySimulationTerminal(providers, &session)
	target, err := modelvalue.FromGo(session.target)
	if err != nil {
		return nil, err
	}
	return NewEarlySimulationInvocation(modelvalue.Slots{"target": target}, providers)
}

func bindEarlySimulationIntent(providers modelruntime.Providers, proof *engineeradmission.EarlyIntent) {
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationObserveIntentProviderOutput
			if proof.Observe(ctx, in.Target) {
				explicit, authorized := true, true
				out.Intent = &brokercontracts.UC01EarlyIntent{Target: proof.Target(), Requester: brokercontracts.UC01ActorEngineer, ExplicitlyRequested: &explicit, AuthenticatedAndAuthorized: &authorized}
			}
			return out, nil
		})
	providers[site] = provider
}

func bindEarlyScenarioSelection(providers modelruntime.Providers, session *earlySimulationProviderSession) {
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationSelectScenarioProviderOutput
			if in.Target != session.target {
				return out, nil
			}
			selected, agreement, err := session.source.SelectCurrent(ctx, session.dispatch.Caller, in.Target)
			out.Selected, out.AtSelection = selected, agreement
			return out, err
		})
	providers[site] = provider
}
