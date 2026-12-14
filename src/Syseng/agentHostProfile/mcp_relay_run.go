package agentHostProfile

import (
	"bufio"
	"context"
	"io"
)

type relayPumps struct {
	hostDone      chan error
	adapterDone   chan error
	hostFinished  bool
	adapterClosed bool
}

func runRelay(ctx context.Context, hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser, observe MCPToolCallObserver) error {
	relayCtx, cancel := context.WithCancel(ctx)
	state := newRelayState()
	pumps := startRelayPumps(relayCtx, hostInput, hostOutput, adapterInput, adapterOutput, state, observe)
	defer pumps.shutdown(cancel, state, hostInput, hostOutput, adapterInput, adapterOutput)
	return pumps.coordinate(ctx, state, adapterOutput)
}

func startRelayPumps(ctx context.Context, hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser, state *relayState, observe MCPToolCallObserver) *relayPumps {
	pumps := &relayPumps{hostDone: make(chan error, 1), adapterDone: make(chan error, 1)}
	go func() {
		pumps.hostDone <- forwardHostFrames(ctx, bufio.NewReader(hostInput), adapterOutput, state, observe)
	}()
	go func() {
		pumps.adapterDone <- forwardAdapterFrames(ctx, bufio.NewReader(adapterInput), hostOutput, state)
	}()
	return pumps
}
