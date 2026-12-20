package broker_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLinkedCheckProcess(t *testing.T) {
	if os.Getenv("SYSENG_TEST_LINKED_CHILD") == "1" {
		os.Exit(0)
	}
	var calls atomic.Int32
	c, request := processRegistration(t, &calls)
	handle := broker.NewLinkedCheckHandler(true, c)
	payload, _ := json.Marshal(request)
	var group sync.WaitGroup
	var processes sync.Map
	for range 2 {
		group.Go(func() {
			ctx, stop := context.WithTimeout(t.Context(), 8*time.Second)
			defer stop()
			verified, retire := engineeradmission.WithVerifiedIngress(ctx, c.Caller, payload)
			defer retire()
			data, err := handle(verified, c.Caller, payload)
			checkProcessEvidence(t, &processes, data, err)
		})
	}
	group.Wait()
	if calls.Load() != 2 {
		t.Fatalf("launched %d checks", calls.Load())
	}
}

func processRegistration(t *testing.T, calls *atomic.Int32) (gateway.LinkedCheck, api.VerifyLinkedBehaviour) {
	c, request := registeredCheck()
	c.Execute = func(ctx context.Context, target bc.VerificationTarget) bc.RunnerObservation {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLinkedCheckProcess$")
		cmd.Env = append(os.Environ(), "SYSENG_TEST_LINKED_CHILD=1")
		if err := cmd.Run(); err != nil {
			t.Error(err)
			return bc.RunnerObservation{LaunchCause: new("failed")}
		}
		calls.Add(1)
		return bc.RunnerObservation{Ended: &bc.EndedExecution{Termination: "exit 0", ActualBuild: new("build"), Observations: []string{strconv.Itoa(cmd.Process.Pid)}}}
	}
	var seen sync.Map
	c.Authorize = func(_ context.Context, id string, _ bc.VerificationTarget) bool {
		_, dup := seen.LoadOrStore(id, true)
		return id != "" && !dup
	}
	return c, request
}

func checkProcessEvidence(t *testing.T, processes *sync.Map, data json.RawMessage, err error) {
	t.Helper()
	var result api.LinkedVerificationReply
	if err != nil || json.Unmarshal(data, &result) != nil || result.Verdict != "passed" || len(result.Observations) != 1 {
		t.Errorf("result %s %v", data, err)
		return
	}
	if _, dup := processes.LoadOrStore(result.Observations[0], true); dup {
		t.Error("reused process evidence")
	}

}
