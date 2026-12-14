package codexAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// AgentDispatchSender translates a typed adapter call to one protected broker
// connection. Its connector and catalog codecs are supplied by trusted startup.
type AgentDispatchSender struct {
	connect func(context.Context) (net.Conn, error)
	encode  func(contracts.AgentCall) (string, json.RawMessage, error)
	decode  func(contracts.AgentCall, json.RawMessage) (contracts.WorkflowReply, error)
}

func NewAgentDispatchSender(connect func(context.Context) (net.Conn, error),
	encode func(contracts.AgentCall) (string, json.RawMessage, error),
	decode func(contracts.AgentCall, json.RawMessage) (contracts.WorkflowReply, error),
) (*AgentDispatchSender, error) {
	if connect == nil || encode == nil || decode == nil {
		return nil, errors.New("agent dispatch requires a protected connector and catalog codecs")
	}
	return &AgentDispatchSender{connect: connect, encode: encode, decode: decode}, nil
}

func validAgentDispatchID(id any) bool {
	switch value := id.(type) {
	case int64:
		return true
	case string:
		return utf8.ValidString(value)
	default:
		return false
	}
}
