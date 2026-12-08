//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const dispatchRoleProbeObservation = "SYSENG_DISPATCH_ROLE_PROBE_OBSERVATION"
const dispatchRoleProbeDispatch = "SYSENG_DISPATCH_ROLE_PROBE_DISPATCH"

func TestNativeDispatchRefusesRegisteredObserverWithSameLogicalCaller(t *testing.T) {
	caller := fixtureObservedCaller()
	probe := &nativeDispatchProbe{calls: make(chan contracts.AgentDispatch, 1), late: make(chan struct{})}
	dispatch := startNativeDispatchProbe(t, "only-the-adapter", &caller, probe)
	observer := startCodexObservationSocket(t, broker.UnixHandlers{
		HostObservation: broker.NewCodexObservationHandler(func(_ context.Context, port contracts.HostObservationPort) error {
			attempt := <-port.Observed
			if attempt.Caller != caller {
				return errors.New("observation identity differs from the shared logical agent")
			}
			port.Report <- contracts.AttemptReport{AttemptId: attempt.AttemptId, Decision: "controlled observation accepted"}
			return nil
		}),
	})

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestNativeDispatchObserverRoleProbeChild$")
	child.Env = append(os.Environ(), dispatchRoleProbeObservation+"="+observer.path, dispatchRoleProbeDispatch+"="+dispatch)
	var output bytes.Buffer
	child.Stdout, child.Stderr = &output, &output
	gate, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	observer.allowed.Store(child.Process.Pid, caller)
	defer observer.allowed.Delete(child.Process.Pid)
	if err := gate.Close(); err != nil {
		t.Error(err)
		cancel()
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("same-UID observer probe failed: %v\n%s", err, output.String())
	}
	if probe.decodes.Load() != 0 || len(probe.calls) != 0 {
		t.Fatal("a registered observer was allowed to use the separately enrolled dispatch role")
	}
}

func TestNativeDispatchObserverRoleProbeChild(t *testing.T) {
	observer, dispatch := os.Getenv(dispatchRoleProbeObservation), os.Getenv(dispatchRoleProbeDispatch)
	if observer == "" || dispatch == "" {
		return
	}
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
	conn := dialNativeDispatch(t, observer)
	req := ipcRequest{Channel: ipcHostObservation, Payload: nativeCodexObservation("same-logical-caller", "inspect")}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		t.Fatal(err)
	}
	observed := readNativeDispatch(t, conn)
	var report contracts.AttemptReport
	if observed.Error != "" || json.Unmarshal(observed.Payload, &report) != nil || report.Decision != "controlled observation accepted" {
		t.Fatalf("the probe process was not authenticated as the expected observer: %+v", observed)
	}

	blocked := readNativeDispatch(t, dialNativeDispatch(t, dispatch))
	if blocked.Error == "" || len(blocked.Payload) > 0 {
		t.Fatalf("observer received dispatch access before writing: %+v", blocked)
	}
}
