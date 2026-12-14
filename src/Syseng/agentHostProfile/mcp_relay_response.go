package agentHostProfile

import (
	"encoding/json"
	"errors"
	"strconv"
)

func validateResponseEnvelope(root map[string]any) error {
	_, hasResult := root["result"]
	errorValue, hasError := root["error"]
	if hasResult == hasError {
		return errors.New("JSON-RPC response must contain exactly one result or error")
	}
	if hasResult {
		if _, ok := root["result"].(map[string]any); !ok {
			return errors.New("JSON-RPC response result must be an object")
		}
		return nil
	}
	errorObject, ok := errorValue.(map[string]any)
	if !ok {
		return errors.New("JSON-RPC response error must be an object")
	}
	code, ok := errorObject["code"].(json.Number)
	if !ok {
		return errors.New("JSON-RPC response error code must be an integer")
	}
	integer, err := strconv.ParseInt(string(code), 10, 64)
	if err != nil || strconv.FormatInt(integer, 10) != string(code) {
		return errors.New("JSON-RPC response error code must be an integer")
	}
	if _, ok := errorObject["message"].(string); !ok {
		return errors.New("JSON-RPC response error message must be a string")
	}
	return nil
}
