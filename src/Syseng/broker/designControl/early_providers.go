package designcontrol

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

func bindEarlySimulationAdmission(providers modelruntime.Providers, session *earlySimulationProviderSession) {
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationAdmitExecutionProviderOutput
			if in.Selected.Target != session.target || in.Intent.Target != session.target ||
				in.Intent.Requester != brokercontracts.UC01ActorEngineer || in.Intent.ExplicitlyRequested == nil || !*in.Intent.ExplicitlyRequested ||
				in.Intent.AuthenticatedAndAuthorized == nil || !*in.Intent.AuthenticatedAndAuthorized {
				return out, nil
			}
			agreement := in.AtSelection
			receipt, err := session.exchange(ctx, brokercontracts.EarlySimulationCall{Admission: &brokercontracts.EarlySimulationAdmission{
				Selected: in.Selected, Intent: in.Intent, AtSelection: &agreement,
			}})
			if err != nil {
				return out, err
			}
			out.Admitted = receipt.Admission.Admitted
			return out, nil
		})
	providers[site] = provider
}

func bindEarlySimulationLaunch(providers modelruntime.Providers, session *earlySimulationProviderSession) {
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationLaunchScenarioProviderOutput
			if in.Selected.Target != session.target || in.Admitted != session.target || in.Selected.Scenario == nil ||
				in.Selected.Scenario.ScenarioName != session.target.ScenarioId ||
				in.AtSelection.Verified.Terms.Request.ScenarioName != session.target.ScenarioId {
				return out, nil
			}
			receipt, err := session.exchange(ctx, brokercontracts.EarlySimulationCall{Launch: &brokercontracts.EarlySimulationLaunch{
				Selected: in.Selected, Admitted: in.Admitted,
			}})
			if err != nil {
				return out, err
			}
			launch := receipt.Launch
			if launch == nil || (launch.ObservedStart != nil && launch.ObservedRefusal != nil) {
				return out, nil
			}
			if launch.ObservedStart != nil && launch.ObservedStart.Target == session.target && strings.TrimSpace(launch.ObservedStart.RunId) != "" {
				out.ObservedStart = launch.ObservedStart
			}
			if launch.ObservedRefusal != nil && launch.ObservedRefusal.Target == session.target {
				out.ObservedRefusal = launch.ObservedRefusal
			}
			out.Diagnostic = launch.Diagnostic
			return out, nil
		})
	providers[site] = provider
}

func bindEarlySimulationTerminal(providers modelruntime.Providers, session *earlySimulationProviderSession) {
	site, provider := BindSysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProvider(
		func(ctx context.Context, in SysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProviderInput) (SysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProviderOutput, error) {
			var out SysengUC01EarlySimulationRunRequestedEarlySimulationObserveTerminalProviderOutput
			if in.Run.Target != session.target || strings.TrimSpace(in.Run.RunId) == "" {
				return out, nil
			}
			receipt, err := session.exchange(ctx, brokercontracts.EarlySimulationCall{TerminalLookup: &brokercontracts.EarlySimulationTerminalLookup{Run: in.Run}})
			if err != nil {
				return out, err
			}
			terminal := receipt.TerminalLookup.Terminal
			if terminal != nil && terminal.Run == in.Run {
				out.Terminal = terminal
			}
			return out, nil
		})
	providers[site] = provider
}

func (session *earlySimulationProviderSession) exchange(ctx context.Context, call brokercontracts.EarlySimulationCall) (brokercontracts.EarlySimulationReceipt, error) {
	if call.Admission == nil && call.Launch == nil && call.TerminalLookup == nil ||
		call.Admission != nil && (call.Launch != nil || call.TerminalLookup != nil) ||
		call.Launch != nil && call.TerminalLookup != nil {
		return brokercontracts.EarlySimulationReceipt{}, errors.New("early simulation exchange requires exactly one operation")
	}
	requestID, err := session.nextRequestID()
	if err != nil {
		return brokercontracts.EarlySimulationReceipt{}, err
	}
	call.Exchange = brokercontracts.EvidenceExchange{InvocationId: session.dispatch.InvocationId, RequestId: requestID}
	if call.Exchange.InvocationId == "" || call.Exchange.RequestId == "" {
		return brokercontracts.EarlySimulationReceipt{}, errors.New("early simulation exchange identity is unavailable")
	}
	select {
	case <-ctx.Done():
		return brokercontracts.EarlySimulationReceipt{}, ctx.Err()
	case session.source.Port.EarlySimulationCall <- &call:
	}
	for {
		select {
		case <-ctx.Done():
			return brokercontracts.EarlySimulationReceipt{}, ctx.Err()
		case receipt, ok := <-session.source.Port.EarlySimulationReceipt:
			if !ok {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway closed the early simulation receipt lane")
			}
			if receipt == nil {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway returned an empty early simulation receipt")
			}
			if receipt.Exchange != call.Exchange {
				continue
			}
			if !matchingEarlyReceiptKind(call, *receipt) {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway returned an invalid early simulation receipt")
			}
			return *receipt, nil
		}
	}
}

func (session *earlySimulationProviderSession) nextRequestID() (string, error) {
	for {
		bytes := make([]byte, 16)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		id := hex.EncodeToString(bytes)
		if _, exists := session.usedIDs[id]; exists {
			continue
		}
		session.usedIDs[id] = struct{}{}
		return id, nil
	}
}

func matchingEarlyReceiptKind(call brokercontracts.EarlySimulationCall, receipt brokercontracts.EarlySimulationReceipt) bool {
	if call.Admission != nil {
		return receipt.Admission != nil && receipt.Launch == nil && receipt.TerminalLookup == nil
	}
	if call.Launch != nil {
		return receipt.Admission == nil && receipt.Launch != nil && receipt.TerminalLookup == nil
	}
	return call.TerminalLookup != nil && receipt.Admission == nil && receipt.Launch == nil && receipt.TerminalLookup != nil
}
