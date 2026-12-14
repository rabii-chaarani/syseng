//go:build darwin && arm64

package broker

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeUnixAgentCall(tool, request json.RawMessage,
	decode func(string, json.RawMessage) (contracts.AgentCall, error),
) (contracts.AgentCall, error) {
	var name string
	if err := json.Unmarshal(tool, &name); err != nil || strings.TrimSpace(name) == "" {
		return nil, errors.New("native dispatch tool is missing")
	}
	if body := bytes.TrimSpace(request); len(body) == 0 || body[0] != '{' {
		return nil, errors.New("native dispatch request is not a JSON object")
	}
	call, err := decode(name, request)
	if err != nil {
		return nil, err
	}
	if call == nil {
		return nil, errors.New("native dispatch has no typed call")
	}
	return call, nil
}
