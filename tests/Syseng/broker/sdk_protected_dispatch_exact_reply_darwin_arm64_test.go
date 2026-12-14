//go:build darwin && arm64

package broker_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestSDKDispatchWiringPreservesExactTypedReply(t *testing.T) {
	probe := &sdkDispatchProbe{calls: make(chan contracts.AgentDispatch, 2), late: make(chan struct{})}
	endpoint := startSDKWiringBroker(t, probe)
	wire := startSDKDispatchWire(t, endpoint, "enabled", true)
	for _, item := range []struct{ id, snapshot, expected string }{
		{
			id: "2", snapshot: "snapshot-a",
			expected: `{"files":[{"path":"wired.go","contents":"package wired\n"}],"replyLanguage":"Go","returnedFiles":["wired.go"],"remainingImplementation":[],"affectedParts":[],"unresolvedDependencies":[],"blockers":[],"incomplete":false}`,
		},
		{
			id: "3", snapshot: "blocked",
			expected: `{"files":[],"returnedFiles":[],"remainingImplementation":[],"affectedParts":[],"unresolvedDependencies":[],"blockers":["controlled model blocker"],"incomplete":true}`,
		},
	} {
		wire.call(t, item.id, strings.Replace(nativeSourceCall, "snapshot-a", item.snapshot, 1))
		checkWiredAttempt(t, readTypedNativeDispatch(t, probe.calls), item.id, item.snapshot)
		reply := wire.readToID(t, item.id)
		var result wiredMCPResult
		if len(reply.Error) != 0 || json.Unmarshal(reply.Result, &result) != nil || result.IsError || len(result.Content) != 1 || result.Content[0].Type != "text" {
			t.Fatalf("protected SDK did not return a typed reply: %#v", reply)
		}
		var want, structured, serialized map[string]any
		if err := json.Unmarshal([]byte(item.expected), &want); err != nil {
			t.Fatal(err)
		}
		if json.Unmarshal(result.Structured, &structured) != nil || json.Unmarshal([]byte(result.Content[0].Text), &serialized) != nil ||
			!reflect.DeepEqual(structured, want) || !reflect.DeepEqual(serialized, want) {
			t.Fatalf("typed reply was changed over the protected route\nexpected %s\nstructured %s\ntext %s",
				item.expected, result.Structured, result.Content[0].Text)
		}
	}
}
