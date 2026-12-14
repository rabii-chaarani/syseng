package agentHostProfile

import (
	"errors"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func validateFrameText(frame []byte) error {
	if !utf8.Valid(frame) {
		return errors.New("frame is not valid UTF-8")
	}
	if !validUnicodeEscapes(frame) {
		return errors.New("frame contains an invalid Unicode escape")
	}
	return nil
}

func validateMethodField(root map[string]any) error {
	method, exists := root["method"]
	if !exists {
		return nil
	}
	if _, ok := method.(string); !ok {
		return errors.New("JSON-RPC method must be a string")
	}
	return nil
}

func frameID(root map[string]any) (jsonrpc.ID, nativeIDKey, bool, error) {
	value, hasID := root["id"]
	if !hasID {
		return jsonrpc.ID{}, nativeIDKey{}, false, nil
	}
	key, id, err := nativeID(value)
	return id, key, true, err
}
