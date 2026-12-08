//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestCodexObservationLateSameIDReportCannotCrossIntoAPendingCall(t *testing.T) {
	const id = "shared-observed-id"
	const fingerprint = "typed-payload-fingerprint"
	started := make(chan contracts.AgentAttempt, 2)
	lateAttempted := make(chan struct{})
	allowPendingReply := make(chan struct{})
	want := contracts.AttemptReport{
		AttemptId: id, Decision: "blocked: required tool unavailable",
		EffectOutcomes: modelvalue.List[string]{"first", "second", "first"},
	}
	handler := broker.NewCodexObservationHandler(func(ctx context.Context, port contracts.HostObservationPort) error {
		attempt := <-port.Observed
		started <- attempt
		if attempt.Operation == "cancel-first" {
			<-ctx.Done()
			port.Report <- contracts.AttemptReport{AttemptId: id, Decision: "late canceled report"}
			close(lateAttempted)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-allowPendingReply:
			port.Report <- want
			return nil
		}
	})
	socket := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: handler})
	canceled := socket.startPeer(t, true, nativeCodexObservation(id, "cancel-first"))
	receiveCodexObservationAttempt(t, started)
	pending := socket.startPeer(t, true, json.RawMessage(`{"attemptId":"shared-observed-id","profileId":"codex-fixture","operation":"pending-second","actualRoute":"shell","requestFingerprint":"typed-payload-fingerprint"}`))
	request := receiveCodexObservationAttempt(t, started)
	if request.AttemptId != id || request.Caller != fixtureObservedCaller() ||
		request.RequestFingerprint == nil || *request.RequestFingerprint != fingerprint {
		t.Fatalf("typed observation lost its optional fingerprint or bound identity: %+v", request)
	}
	if err := canceled.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = canceled.cmd.Wait()
	select {
	case <-lateAttempted:
	case <-time.After(3 * time.Second):
		t.Fatal("the disconnected peer did not attempt its late report while the second call was pending")
	}
	close(allowPendingReply)
	reply := pending.reply(t)
	var report contracts.AttemptReport
	if err := json.Unmarshal(reply.Payload, &report); err != nil || reply.Error != "" || !reflect.DeepEqual(report, want) {
		t.Fatalf("pending caller received the wrong report: %+v, %v, want %+v", reply, err, want)
	}
}

func receiveCodexObservationAttempt(t *testing.T, attempts <-chan contracts.AgentAttempt) contracts.AgentAttempt {
	t.Helper()
	select {
	case attempt := <-attempts:
		return attempt
	case <-time.After(3 * time.Second):
		t.Fatal("no typed Codex observation reached the controlled peer")
		return contracts.AgentAttempt{}
	}
}

func TestDedicatedCodexObservationSocketRefusesAnUnknownPeerBeforeReading(t *testing.T) {
	reached := make(chan struct{}, 1)
	socket := startCodexObservationSocket(t, broker.UnixHandlers{
		HostObservation: func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
			reached <- struct{}{}
			return json.RawMessage(`{}`), nil
		},
	})
	conn, err := net.DialTimeout("unix", socket.path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var reply ipcReply
	if err := json.NewDecoder(conn).Decode(&reply); err != nil || reply.Error != "peer identity unavailable" || len(reply.Payload) != 0 {
		t.Fatalf("same-UID unregistered peer was not refused before writing: %+v, %v", reply, err)
	}
	select {
	case <-reached:
		t.Fatal("unregistered native connection reached the handler")
	default:
	}
}
