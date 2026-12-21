package designcontrol

import (
	"context"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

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
