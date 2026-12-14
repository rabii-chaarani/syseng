package modeladapter

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (a *Adapter) sourceGenerationEntry(call contracts.ModelEvidenceCall) (string, string, *contracts.ModelEvidenceResult) {
	if !sourceGenerationExchangeComplete(call.Exchange) {
		result := blocked(call.Scope, "model source generation exchange is incomplete")
		return "", "", &result
	}
	root, err := a.snapshotRoot()
	if err != nil {
		result := blocked(call.Scope, err.Error())
		return "", "", &result
	}
	entry, err := exerciseModelEntry(root, call.ModelEntry)
	if err != nil {
		result := blocked(call.Scope, err.Error())
		return "", "", &result
	}
	if entry != call.ModelEntry {
		result := blocked(call.Scope, "model source generation entry is not canonical")
		return "", "", &result
	}
	return root, entry, nil
}

func sourceGenerationExchangeComplete(exchange *contracts.EvidenceExchange) bool {
	return exchange != nil && strings.TrimSpace(exchange.InvocationId) != "" && strings.TrimSpace(exchange.RequestId) != ""
}
