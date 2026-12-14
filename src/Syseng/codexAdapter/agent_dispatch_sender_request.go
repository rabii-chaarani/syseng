package codexAdapter

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type agentDispatchFrame struct {
	Channel string               `json:"channel"`
	Payload agentDispatchPayload `json:"payload"`
}

type agentDispatchPayload struct {
	ID      any             `json:"requestId"`
	Tool    string          `json:"tool"`
	Request json.RawMessage `json:"request"`
}

func (sender *AgentDispatchSender) request(id any, call contracts.AgentCall) (agentDispatchFrame, error) {
	var empty agentDispatchFrame
	if !validAgentDispatchID(id) {
		return empty, errors.New("agent dispatch requires a string or int64 request ID")
	}
	tool, raw, err := sender.encode(call)
	if err != nil {
		return empty, err
	}
	if strings.TrimSpace(tool) == "" || !isAgentDispatchObject(raw) {
		return empty, errors.New("agent dispatch has no exact catalog request")
	}
	return agentDispatchFrame{
		Channel: "agent.dispatch",
		Payload: agentDispatchPayload{ID: id, Tool: tool, Request: raw},
	}, nil
}

func isAgentDispatchObject(raw json.RawMessage) bool {
	body := bytes.TrimSpace(raw)
	return len(body) > 0 && body[0] == '{' && jsontext.Value(body).IsValid()
}
