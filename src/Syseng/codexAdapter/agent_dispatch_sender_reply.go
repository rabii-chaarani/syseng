package codexAdapter

import (
	"bufio"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strings"
)

func readAgentDispatchReply(stream io.Reader) (json.RawMessage, error) {
	line, err := bufio.NewReader(stream).ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("read agent dispatch reply frame: %w", err)
	}
	var fields map[string]json.RawMessage
	if !jsontext.Value(line).IsValid() || json.Unmarshal(line, &fields) != nil || len(fields) != 1 {
		return nil, errors.New("invalid agent dispatch reply envelope")
	}
	if failure, ok := fields["error"]; ok {
		return nil, rejectedAgentDispatch(failure)
	}
	payload := fields["payload"]
	if !isAgentDispatchObject(payload) {
		return nil, errors.New("invalid agent dispatch reply payload")
	}
	return payload, nil
}

func rejectedAgentDispatch(failure json.RawMessage) error {
	var message string
	if err := json.Unmarshal(failure, &message); err != nil || strings.TrimSpace(message) == "" {
		return errors.New("invalid agent dispatch refusal")
	}
	return fmt.Errorf("agent dispatch refused: %s", message)
}
