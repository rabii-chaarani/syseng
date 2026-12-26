//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"io"
)

func (handlers UnixHandlers) superviseRequest(channel string) bool {
	return handlers.dedicatedAgentDispatch || channel == "engineer.workflow" || (handlers.dedicatedNeedsReview != nil && channel == "engineer.review") || channel == "host.observation"
}

func (handlers UnixHandlers) readUnixRequest(stream io.Reader) (unixRequest, error) {
	decoder := json.NewDecoder(stream)
	if handlers.dedicatedAgentDispatch {
		return readExactUnixAgentRequest(decoder)
	}
	decoder.DisallowUnknownFields()
	var request unixRequest
	err := decoder.Decode(&request)
	return request, err
}

func readExactUnixAgentRequest(decoder *json.Decoder) (unixRequest, error) {
	var request unixRequest
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return request, err
	}
	if _, err := decodeExactUnixObject(raw, "channel", "payload"); err != nil {
		return request, err
	}
	err := json.Unmarshal(raw, &request)
	return request, err
}
