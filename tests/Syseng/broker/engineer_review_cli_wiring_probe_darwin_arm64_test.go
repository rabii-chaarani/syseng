//go:build darwin && arm64

package broker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

type reviewCLIBaselineObservation struct {
	caller  contracts.AuthenticatedCaller
	command contracts.ReviewCommand
}

func TestDarwinEngineerReviewCLIBaselineProbe(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_ENGINEER_REVIEW", "1")
	engineer := contracts.AuthenticatedCaller{PrincipalId: "engineer-17", ProjectId: "project-a", Role: contracts.CallerRoleEngineer}
	wantCommand := contracts.ReadReviewOffer{StageName: "Requirements"}
	wantReceipt := contracts.ReviewReceipt{Outcome: contracts.UC01OutcomeAccepted, Reason: "controlled review receipt"}
	var peerCalls atomic.Int32
	observed := make(chan reviewCLIBaselineObservation, 1)
	handlers := broker.UnixHandlers{}
	handlers.SetEngineerReviewHandler(func(_ context.Context, caller contracts.AuthenticatedCaller, command contracts.ReviewCommand) (contracts.ReviewReceipt, error) {
		peerCalls.Add(1)
		observed <- reviewCLIBaselineObservation{caller: caller, command: command}
		return wantReceipt, nil
	})
	socket, ctx, identities := startUC01IngressSocket(t, handlers)
	args := []string{"review", "offer", "--stage", wantCommand.StageName}
	payload := json.RawMessage(`{"operation":"offer","request":{"stageName":"Requirements"}}`)
	identities <- identityResult{caller: engineer}
	reply := exchangeIPC(t, ctx, socket, ipcEngineerReview, payload)
	if reply.Error != "" {
		t.Fatalf("enabled direct review frame failed: %s", reply.Error)
	}
	var gotReceipt contracts.ReviewReceipt
	if err := json.Unmarshal(reply.Payload, &gotReceipt); err != nil || !reflect.DeepEqual(gotReceipt, wantReceipt) {
		t.Fatalf("direct frame receipt = %#v, err=%v; want %#v", gotReceipt, err, wantReceipt)
	}
	select {
	case got := <-observed:
		if !reflect.DeepEqual(got.caller, engineer) || !reflect.DeepEqual(got.command, wantCommand) {
			t.Fatalf("direct frame peer observation = %#v; want caller %#v command %#v", got, engineer, wantCommand)
		}
	default:
		t.Fatal("enabled direct review frame did not call the typed peer")
	}
	if got := peerCalls.Load(); got != 1 {
		t.Fatalf("direct review typed calls = %d, want 1", got)
	}

	workflowRequests := make(chan contracts.EngineerCall, 1)
	workflowReplies := make(chan contracts.WorkflowReply, 1)
	var output bytes.Buffer
	err := engineercli.Run(ctx, args, contracts.EngineerWorkflowPortPeer{Request: workflowRequests, Reply: workflowReplies}, &output)
	if err == nil || err.Error() != "unsupported engineer command" {
		t.Fatalf("existing engineerCli.Run error = %v, want unsupported engineer command", err)
	}
	if got := peerCalls.Load(); got != 1 || len(workflowRequests) != 0 || len(workflowReplies) != 0 || output.Len() != 0 {
		t.Fatalf("unsupported CLI review produced side effects: typed calls=%d workflow requests=%d replies=%d output=%q", got, len(workflowRequests), len(workflowReplies), output.String())
	}
}
