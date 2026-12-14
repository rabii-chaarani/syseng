package agentHostProfile

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

func prepareHostMessage(ctx context.Context, frame []byte, parsed parsedMCPFrame, state *relayState, observe MCPToolCallObserver) (bool, error) {
	request, isRequest := parsed.msg.(*jsonrpc.Request)
	if isRequest {
		err := prepareHostRequest(ctx, request, frame, parsed, state, observe)
		if errors.Is(err, errIgnoreMalformedCancellation) {
			return false, nil
		}
		return true, err
	}
	if _, isResponse := parsed.msg.(*jsonrpc.Response); isResponse {
		return true, nil
	}
	return false, errors.New("unsupported JSON-RPC message")
}
