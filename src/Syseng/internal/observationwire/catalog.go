package observationwire

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"maps"
	"reflect"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

var ErrUnknownTool = errors.New("unknown MCP tool")

// CatalogTool ties a declared input schema to its compiled request and reply types.
type CatalogTool struct {
	input   reflect.Type
	Schema  string
	Accepts func(contracts.WorkflowReply) bool
	decode  func(json.RawMessage) (contracts.AgentCall, error)
}

var baseCatalog = sync.OnceValue(newCatalog)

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
		call, err := DecodeNativeDesignCall(raw)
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

// CatalogOperation resolves the compiled request type independently of the
// tool name supplied by the sender.
func CatalogOperation(call contracts.AgentCall) (string, error) {
	typ := reflect.TypeOf(call)
	if typ == nil {
		return "", ErrUnknownTool
	}
	if typ.Kind() == reflect.Pointer {
		if reflect.ValueOf(call).IsNil() {
			return "", ErrUnknownTool
		}
		typ = typ.Elem()
	}
	for operation, tool := range catalog() {
		if typ == tool.input {
			return operation, nil
		}
	}
	return "", ErrUnknownTool
}
