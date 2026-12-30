//go:build syseng_pilot && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func TestPilotIndependentDesignMessages(t *testing.T) {
	e, _, _, _ := pilotTestEnrollment(t, time.Now())
	var frames [2]struct {
		MessageID string
		Payload   json.RawMessage
	}
	for i, role := range e.Roles {
		raw := pilotProofBody(e, role)
		if json.Unmarshal(raw, &frames[i]) != nil || frames[i].MessageID == "" || len(frames[i].Payload) == 0 {
			t.Fatal("signed role proof contains no actual typed lane message")
		}
		if bytes.Equal(raw, pilotProofBody(e, role)) {
			t.Fatal("repeated message identity")
		}
	}
	var d struct {
		Attempt api.AgentAttempt
		Request json.RawMessage
	}
	var h api.AgentAttempt
	if json.Unmarshal(frames[0].Payload, &d) != nil || json.Unmarshal(frames[1].Payload, &h) != nil || d.Attempt.AttemptId == "" || h.AttemptId != d.Attempt.AttemptId || frames[0].MessageID == frames[1].MessageID {
		t.Fatal("missing distinct dispatch and corroborating observation")
	}
	call, err := observationwire.DecodeNativeDesignCall(d.Request)
	if err != nil || call.ProblemInput == nil || call.ProblemInput.Text == nil || *call.ProblemInput.Text != "Help developers see which code and tests support a graph answer" {
		t.Fatal("wrong interview")
	}
	fp, err := observationwire.NativeDesignFingerprint(call)
	if err != nil || h.RequestFingerprint == nil || fp != *h.RequestFingerprint {
		t.Fatal("host failed to corroborate dispatch")
	}
}
