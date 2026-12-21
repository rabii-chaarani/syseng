package gateway

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// BindCatalogCall is the opt-in BindAgentCall for the compiled MCP catalog.
// Reject malformed typed calls before comparing their canonical fingerprint.
func BindCatalogCall(call contracts.AgentCall) (string, string, error) {
	name, err := observationwire.CatalogOperation(call)
	if err != nil {
		return "", "", err
	}
	body, err := json.Marshal(call)
	if err != nil {
		return "", "", err
	}
	if _, err := observationwire.DecodeCatalogCall(name, body); err != nil {
		return "", "", err
	}
	fingerprint, err := observationwire.CatalogFingerprint(name, call)
	return name, fingerprint, err
}
