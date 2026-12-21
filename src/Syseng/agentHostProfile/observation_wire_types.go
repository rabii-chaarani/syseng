package agentHostProfile

import (
	"encoding/json"
)

// NativeObservationCapture records the call and typed request ID seen by the host.
type NativeObservationCapture struct {
	RequestID          any
	Operation          string
	ActualRoute        string
	RequestFingerprint *string
	Arguments          json.RawMessage
}

// ObservationWire binds captured calls to one trusted host profile and session.
type ObservationWire struct {
	sender    ObservationSender
	profileID string
	sessionID string
	outage    *outageBinding
}
