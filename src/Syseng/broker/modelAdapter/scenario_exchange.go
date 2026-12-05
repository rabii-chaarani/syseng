package modeladapter

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validEvidenceExchange(exchange contracts.EvidenceExchange) bool {
	return strings.TrimSpace(exchange.InvocationId) != "" && strings.TrimSpace(exchange.RequestId) != ""
}

func sameResolvedScenarioModel(selection resolvedScenarioModel, call *contracts.ScenarioModelResolutionCall, entry string, scope contracts.EvidenceScope) bool {
	return call != nil && selection.exchange == call.Exchange && selection.caller.PrincipalId == call.Caller.PrincipalId && selection.caller.ProjectId == call.Caller.ProjectId && selection.caller.Role == call.Caller.Role && selection.scope == scope && selection.modelKey == call.ModelKey && selection.modelEntry == entry
}
