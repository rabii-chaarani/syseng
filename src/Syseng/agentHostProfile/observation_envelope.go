package agentHostProfile

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
)

func decodeObservationEnvelope(frame []byte) (jsonv1.RawMessage, error) {
	if !jsontext.Value(frame).IsValid() {
		return nil, errors.New("host observation broker returned an invalid response frame")
	}
	var fields map[string]jsonv1.RawMessage
	if err := jsonv1.Unmarshal(frame, &fields); err != nil {
		return nil, fmt.Errorf("decode host observation envelope: %w", err)
	}
	if len(fields) != 1 {
		return nil, errors.New("host observation envelope must contain exactly one canonical response member")
	}
	if payload, ok := fields["payload"]; ok {
		return payload, nil
	}
	if rawError, ok := fields["error"]; ok {
		var message *string
		if err := json.Unmarshal(rawError, &message, json.MatchCaseInsensitiveNames(false)); err != nil || message == nil || *message == "" {
			return nil, errors.New("host observation envelope has an invalid refusal")
		}
		return nil, fmt.Errorf("host observation broker refused request: %s", *message)
	}
	return nil, errors.New("host observation envelope has no canonical response member")
}
