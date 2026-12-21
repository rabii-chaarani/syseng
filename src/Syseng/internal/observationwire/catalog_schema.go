package observationwire

import (
	"encoding/json"
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func compileToolSchema(schema any) (string, *jsonschema.Resolved) {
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
	return string(body), resolved
}

func catalogTool[In contracts.AgentCall, Out contracts.WorkflowReply](schema any) CatalogTool {
	encoded, resolved := compileToolSchema(schema)
	return CatalogTool{
		input:   reflect.TypeFor[In](),
		Schema:  encoded,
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
