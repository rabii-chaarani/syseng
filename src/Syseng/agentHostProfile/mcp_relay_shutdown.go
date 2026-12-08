package agentHostProfile

import (
	"context"
	"io"
)

func (p *relayPumps) shutdown(cancel context.CancelFunc, state *relayState, hostInput io.ReadCloser, hostOutput io.WriteCloser, adapterInput io.ReadCloser, adapterOutput io.WriteCloser) {
	cancel()
	closeRelayEndpoints(hostInput, hostOutput, adapterInput, adapterOutput)
	if !p.hostFinished {
		<-p.hostDone
	}
	if !p.adapterClosed {
		<-p.adapterDone
	}
	state.cancelAndWait()
}
