package agentHostProfile

import "github.com/modelcontextprotocol/go-sdk/jsonrpc"

type parsedMCPFrame struct {
	root  map[string]any
	msg   jsonrpc.Message
	hasID bool
	id    jsonrpc.ID
	key   nativeIDKey
}

func parseMCPFrame(frame []byte) (parsedMCPFrame, error) {
	if err := validateFrameText(frame); err != nil {
		return parsedMCPFrame{}, err
	}
	root, err := decodeJSONObject(frame)
	if err != nil {
		return parsedMCPFrame{}, err
	}
	if err := validateMethodField(root); err != nil {
		return parsedMCPFrame{}, err
	}
	id, key, hasID, err := frameID(root)
	if err != nil {
		return parsedMCPFrame{}, err
	}
	message, err := jsonrpc.DecodeMessage(frame)
	if err != nil {
		return parsedMCPFrame{}, err
	}
	if _, isResponse := message.(*jsonrpc.Response); isResponse {
		if err := validateResponseEnvelope(root); err != nil {
			return parsedMCPFrame{}, err
		}
	}
	return parsedMCPFrame{root: root, msg: message, id: id, key: key, hasID: hasID}, nil
}
