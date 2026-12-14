//go:build darwin && arm64

package broker_test

import (
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestMCPDispatchSenderMatchesTheNativeWireFrames(t *testing.T) {
	probe := &nativeDispatchProbe{calls: make(chan contracts.AgentDispatch, 2), late: make(chan struct{})}
	caller := fixtureObservedCaller()
	socket := startNativeDispatchProbe(t, "wire-parity", &caller, probe)
	recordings := make(chan *recordedAgentDispatchConn, 2)
	sender := dispatchClientFor(t, socket, recordings)

	for _, item := range []struct {
		id       any
		call     contracts.AgentCall
		request  string
		response string
	}{
		{
			id: int64(9223372036854775807),
			call: contracts.GenerateSource{
				Model:          contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-a"},
				TargetLanguage: "Go",
			},
			request:  `{"channel":"agent.dispatch","payload":{"requestId":9223372036854775807,"tool":"syseng_generate_source","request":{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot-a"},"targetLanguage":"Go"}}}` + "\n",
			response: `{"payload":{"files":[],"returnedFiles":["fixture.go"],"remainingImplementation":[],"affectedParts":[],"unresolvedDependencies":[],"blockers":[],"incomplete":false}}` + "\n",
		},
		{
			id:       "9223372036854775807",
			call:     contracts.GenerateScaffold{Model: contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "snapshot-b"}},
			request:  `{"channel":"agent.dispatch","payload":{"requestId":"9223372036854775807","tool":"syseng_repository_scaffold","request":{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"snapshot-b"}}}}` + "\n",
			response: `{"payload":{"blocker":"model selection blocked"}}` + "\n",
		},
	} {
		if _, err := sender.Send(t.Context(), item.id, item.call); err != nil {
			t.Fatal(err)
		}
		captured := <-recordings
		if captured.request.String() != item.request || captured.response.String() != item.response {
			t.Fatalf("native wire frames differ\nrequest:  %q\nexpected: %q\nreply:    %q\nexpected: %q", captured.request.String(), item.request, captured.response.String(), item.response)
		}
	}
}
