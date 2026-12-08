package agentHostProfile

import "io"

func (p *relayPumps) classifyAdapterEnd(err error, state *relayState) error {
	p.adapterClosed = true
	select {
	case hostErr := <-p.hostDone:
		p.hostFinished = true
		if hostErr != io.EOF {
			return hostErr
		}
		if err == io.EOF && !state.hasPending() {
			return nil
		}
	default:
	}
	return adapterEndedEarly(err)
}
