package observationwire

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"maps"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var ErrUnknownTool = errors.New("unknown MCP tool")

// CatalogTool ties a declared input schema to its compiled request and reply types.
type CatalogTool struct {
	Schema  string
	Accepts func(contracts.WorkflowReply) bool
	decode  func(json.RawMessage) (contracts.AgentCall, error)
}

var catalog = sync.OnceValue(newCatalog)

func CatalogTools() map[string]CatalogTool { return maps.Clone(catalog()) }

// DecodeCatalogCall is shared by host capture and MCP ingress. Unknown tools are
// distinct from a known tool whose arguments cannot establish an observation.
func DecodeCatalogCall(name string, raw json.RawMessage) (contracts.AgentCall, error) {
	tool, ok := catalog()[name]
	if !ok {
		return nil, ErrUnknownTool
	}
	if !jsontext.Value(raw).IsValid() {
		return nil, errors.New("invalid JSON tool arguments")
	}
	switch name {
	case DesignOperation:
		call, err := DecodeOpeningDesignCall(raw)
		if err != nil {
			return nil, err
		}
		return call, nil
	case SourceGenerationOperation:
		call, err := DecodeSourceGenerationRequest(name, raw)
		if err != nil {
			return nil, err
		}
		return call, nil
	}
	return tool.decode(raw)
}
