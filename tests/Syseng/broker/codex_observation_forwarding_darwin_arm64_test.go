//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestCodexObservationNativeTypedForwarding(t *testing.T) {
	attempts := make(chan contracts.AgentAttempt, 16)
	canceled := make(chan struct{})
	late := make(chan struct{})
	handler := broker.NewCodexObservationHandler(func(ctx context.Context, port contracts.HostObservationPort) error {
		attempt := <-port.Observed
		attempts <- attempt
		report := contracts.AttemptReport{
			AttemptId: attempt.AttemptId, Decision: "blocked",
			EffectOutcomes: modelvalue.List[string]{"first", "second", "first"},
		}
		switch attempt.Operation {
		case "hold":
			<-ctx.Done()
			// The canceled attempt's own buffered report route must retire in isolation.
			select {
			case port.Report <- report:
				close(late)
			default:
				return errors.New("the late report did not have its own bounded route")
			}
			close(canceled)
		case "wrong":
			report.AttemptId = "different-attempt"
			port.Report <- report
		default:
			port.Report <- report
		}
		return nil
	})
	socket := startCodexObservationSocket(t, broker.UnixHandlers{HostObservation: handler})

	for _, test := range []struct {
		name       string
		authorized bool
		raw        json.RawMessage
	}{
		{"unregistered same UID", false, nativeCodexObservation("unbound", "inspect")},
		{"payload caller claim", true, json.RawMessage(`{"attemptId":"forged","profileId":"codex-fixture","operation":"inspect","actualRoute":"shell","caller":{"principalId":"forged","role":"agent"}}`)},
		{"duplicate route", true, json.RawMessage(`{"attemptId":"duplicate","profileId":"codex-fixture","operation":"inspect","actualRoute":"shell","actualRoute":"mcp"}`)},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := socket.startPeer(t, test.authorized, test.raw).reply(t)
			if result.Error == "" || len(result.Payload) != 0 {
				t.Fatalf("untrusted envelope received an observation reply: %+v", result)
			}
			select {
			case attempt := <-attempts:
				t.Fatalf("untrusted envelope dispatched a typed observation: %+v", attempt)
			default:
			}
		})
	}

	held := socket.startPeer(t, true, nativeCodexObservation("same-attempt-id", "hold"))
	assertNativeCodexObservation(t, attempts, "same-attempt-id", "hold")
	overlap := socket.startPeer(t, true, nativeCodexObservation("same-attempt-id", "inspect"))
	assertNativeCodexObservation(t, attempts, "same-attempt-id", "inspect")
	assertNativeCodexReport(t, overlap.reply(t), "same-attempt-id")

	if err := held.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = held.cmd.Wait()
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("the disconnected native observer did not cancel its own peer")
	}
	select {
	case <-late:
	case <-time.After(time.Second):
		t.Fatal("the canceled peer did not exercise its late report")
	}

	wrong := socket.startPeer(t, true, nativeCodexObservation("wrong-id", "wrong"))
	assertNativeCodexObservation(t, attempts, "wrong-id", "wrong")
	if reply := wrong.reply(t); reply.Error == "" || len(reply.Payload) != 0 {
		t.Fatalf("wrong peer response identity was released: %+v", reply)
	}

	fresh := socket.startPeer(t, true, nativeCodexObservation("next-id", "plan"))
	assertNativeCodexObservation(t, attempts, "next-id", "plan")
	assertNativeCodexReport(t, fresh.reply(t), "next-id")
}

func nativeCodexObservation(attempt, operation string) json.RawMessage {
	data, err := json.Marshal(map[string]string{
		"attemptId": attempt, "profileId": "codex-fixture", "operation": operation, "actualRoute": "shell",
	})
	if err != nil {
		panic(err)
	}
	return data
}

func assertNativeCodexObservation(t *testing.T, attempts <-chan contracts.AgentAttempt, id, operation string) {
	t.Helper()
	select {
	case got := <-attempts:
		want := contracts.AgentAttempt{
			Caller: fixtureObservedCaller(), AttemptId: id, ProfileId: "codex-fixture", Operation: operation, ActualRoute: "shell",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("typed observation = %+v, want %+v", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("authorized native process produced no typed observation")
	}
}

func assertNativeCodexReport(t *testing.T, response ipcReply, id string) {
	t.Helper()
	var report contracts.AttemptReport
	err := json.Unmarshal(response.Payload, &report)
	want := contracts.AttemptReport{AttemptId: id, Decision: "blocked", EffectOutcomes: modelvalue.List[string]{"first", "second", "first"}}
	if response.Error != "" || err != nil || !reflect.DeepEqual(report, want) {
		t.Fatalf("native response = %+v, typed report %+v, decode error %v, want %+v", response, report, err, want)
	}
}
