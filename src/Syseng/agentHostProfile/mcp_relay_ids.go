package agentHostProfile

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func nativeID(value any) (nativeIDKey, jsonrpc.ID, error) {
	switch id := value.(type) {
	case string:
		sdkID, err := jsonrpc.MakeID(id)
		return nativeIDKey{isString: true, text: id}, sdkID, err
	case json.Number:
		text := string(id)
		integer, err := strconv.ParseInt(text, 10, 64)
		if err != nil || strconv.FormatInt(integer, 10) != text {
			return nativeIDKey{}, jsonrpc.ID{}, errors.New("request ID must be a canonical int64 or string")
		}
		sdkID, err := jsonrpc.MakeID(json.Number(text))
		return nativeIDKey{integer: integer}, sdkID, err
	default:
		return nativeIDKey{}, jsonrpc.ID{}, errors.New("request ID must be an int64 or string")
	}
}

func callToolName(root map[string]any) (string, bool) {
	params, ok := root["params"].(map[string]any)
	if !ok {
		return "", false
	}
	tool, ok := params["name"].(string)
	return tool, ok
}
