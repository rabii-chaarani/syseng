//go:build darwin && arm64

package broker

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (session UnixAgentDispatchSession) decode(payload json.RawMessage, caller contracts.AuthenticatedCaller,
	decode func(string, json.RawMessage) (contracts.AgentCall, error),
	bind func(contracts.AgentCall) (string, string, error),
) (contracts.AgentDispatch, error) {
	var empty contracts.AgentDispatch
	if !utf8.Valid(payload) {
		return empty, errors.New("invalid agent dispatch encoding")
	}
	fields, err := decodeExactUnixObject(payload, "requestId", "tool", "request")
	if err != nil {
		return empty, err
	}
	id, err := scopedUnixAgentRequestID(session.SessionID, bytes.TrimSpace(fields["requestId"]))
	if err != nil {
		return empty, err
	}
	call, err := decodeUnixAgentCall(fields["tool"], fields["request"], decode)
	if err != nil {
		return empty, err
	}
	operation, fingerprint, err := bind(call)
	if err != nil || strings.TrimSpace(operation) == "" || strings.TrimSpace(fingerprint) == "" {
		return empty, errors.New("typed request has no catalog binding")
	}
	return contracts.AgentDispatch{Request: call, Attempt: contracts.AgentAttempt{
		Caller: caller, AttemptId: id, ProfileId: session.ProfileID, ActualRoute: session.Route,
		Operation: operation, RequestFingerprint: &fingerprint,
	}}, nil
}
