package observationwire

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"maps"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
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

func catalogTool[In contracts.AgentCall, Out contracts.WorkflowReply](schema any) CatalogTool {
	// Schemas are static program data, never supplied by a tool caller.
	body, err := json.Marshal(schema)
	if err != nil {
		panic(err)
	}
	var parsed jsonschema.Schema
	if err := json.Unmarshal(body, &parsed); err != nil {
		panic(err)
	}
	resolved, err := parsed.Resolve(nil)
	if err != nil {
		panic(err)
	}
	return CatalogTool{
		Schema:  string(body),
		Accepts: func(reply contracts.WorkflowReply) bool { _, ok := reply.(Out); return ok },
		decode: func(raw json.RawMessage) (contracts.AgentCall, error) {
			var fields any
			if err := json.Unmarshal(raw, &fields); err != nil {
				return nil, err
			}
			if err := resolved.Validate(fields); err != nil {
				return nil, err
			}
			var request In
			if err := json.Unmarshal(raw, &request); err != nil {
				return nil, err
			}
			return request, nil
		},
	}
}
