package engineerCli_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

var investigateArgs = []string{"investigate", "--snapshot-key", "snapshot-42", "--model-entry", "SysengModel", "--selection", "checkout"}

func TestRunRendersPointerInvestigationReply(t *testing.T) {
	clarification := "need a narrower selection"
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- &contracts.InvestigationReply{Clarification: &clarification}
	peer := contracts.EngineerWorkflowPortPeer{
		Request: make(chan contracts.EngineerCall, 1),
		Reply:   replies,
	}
	var output bytes.Buffer

	if err := engineercli.Run(context.Background(), investigateArgs, peer, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !strings.Contains(output.String(), clarification) {
		t.Fatalf("rendered reply %q does not contain %q", output.String(), clarification)
	}
}

func TestRunRejectsNilPointerInvestigationReply(t *testing.T) {
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- (*contracts.InvestigationReply)(nil)
	peer := contracts.EngineerWorkflowPortPeer{
		Request: make(chan contracts.EngineerCall, 1),
		Reply:   replies,
	}

	err := engineercli.Run(context.Background(), investigateArgs, peer, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "nil investigation reply") {
		t.Fatalf("Run error = %v, want typed nil investigation reply error", err)
	}
}

func TestRunHonorsCancellationBeforeDispatchAndWhileWaiting(t *testing.T) {
	t.Run("before dispatch", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		requests := make(chan contracts.EngineerCall, 1)
		peer := contracts.EngineerWorkflowPortPeer{
			Request: requests,
			Reply:   make(chan contracts.WorkflowReply, 1),
		}

		err := engineercli.Run(ctx, investigateArgs, peer, io.Discard)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context.Canceled", err)
		}
		if len(requests) != 0 {
			t.Fatalf("workflow dispatches = %d, want 0", len(requests))
		}
	})

	t.Run("while waiting for reply", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		requests := make(chan contracts.EngineerCall)
		peer := contracts.EngineerWorkflowPortPeer{
			Request: requests,
			Reply:   make(chan contracts.WorkflowReply),
		}
		done := make(chan error, 1)
		go func() { done <- engineercli.Run(ctx, investigateArgs, peer, io.Discard) }()

		select {
		case <-requests:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not dispatch before cancellation")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Run error = %v, want context.Canceled", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return after cancellation")
		}
	})
}
