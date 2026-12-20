//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeCodexObservation(payload json.RawMessage) (contracts.AgentAttempt, error) {
	var attempt contracts.AgentAttempt
	if !utf8.Valid(payload) {
		return attempt, errors.New("invalid Codex observation encoding")
	}
	fields := []string{"attemptId", "profileId", "operation", "actualRoute"}
	if _, err := decodeExactUnixObject(payload, fields...); err != nil {
		if _, err := decodeExactUnixObject(payload, append(fields, "requestFingerprint")...); err != nil {
			return attempt, errors.New("invalid Codex observation object")
		}
	}
	if err := json.Unmarshal(payload, &attempt); err != nil {
		return attempt, err
	}
	if strings.TrimSpace(attempt.AttemptId) == "" || strings.TrimSpace(attempt.ProfileId) == "" ||
		strings.TrimSpace(attempt.Operation) == "" || strings.TrimSpace(attempt.ActualRoute) == "" {
		return attempt, errors.New("Codex observation is incomplete")
	}
	return attempt, nil
}
