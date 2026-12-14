package engineerCli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestRunReviewDesignIsDisabledByDefault(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_DESIGN", "")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.DesignReviewReply{}
	peer := contracts.EngineerWorkflowPortPeer{
		Request: requests,
		Reply:   replies,
	}
	err := engineercli.Run(context.Background(), []string{
		"review-design", "--snapshot-key", "model-A", "--model-entry", "SysengModel",
	}, peer, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("Run error = %v, want default-off review-design error", err)
	}
	if len(requests) != 0 {
		t.Fatalf("workflow dispatches = %d, want 0", len(requests))
	}
}

func TestRunReviewDesignDispatchesTypedRequestAndRendersReply(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_DESIGN", "1")
	wantReply := contracts.DesignReviewReply{
		MissingDesign: []string{"Monitor"},
		MissingLinks:  []string{"Port-to-R2"},
	}
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- wantReply
	requests := make(chan contracts.EngineerCall, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
	var output bytes.Buffer
	args := []string{
		"review-design", "--snapshot-key", "model-A", "--model-entry", "SysengModel",
	}

	if err := engineercli.Run(context.Background(), args, peer, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	var dispatched contracts.EngineerCall
	select {
	case dispatched = <-requests:
	default:
		t.Fatal("Run returned without dispatching the review request")
	}
	request, ok := dispatched.(contracts.ReviewDesign)
	if !ok {
		t.Fatalf("dispatched request = %T, want contracts.ReviewDesign", dispatched)
	}
	if request.Model != (contracts.ModelSelection{SnapshotKey: "model-A", ModelEntry: "SysengModel"}) {
		t.Fatalf("request model = %#v", request.Model)
	}
	wantJSON, err := json.Marshal(wantReply)
	if err != nil {
		t.Fatal(err)
	}
	if output.String() != string(wantJSON)+"\n" {
		t.Fatalf("rendered reply = %q, want %s", output.String(), wantJSON)
	}
}

func TestRunReviewDesignValidatesModelBeforeDispatch(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_DESIGN", "1")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.DesignReviewReply{}
	peer := contracts.EngineerWorkflowPortPeer{
		Request: requests,
		Reply:   replies,
	}
	err := engineercli.Run(context.Background(), []string{
		"review-design", "--snapshot-key", "model-A",
	}, peer, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "review-design requires --snapshot-key and --model-entry") {
		t.Fatalf("Run error = %v, want required model input error", err)
	}
	if len(requests) != 0 {
		t.Fatalf("workflow dispatches = %d, want 0", len(requests))
	}
}

func TestRunReviewDesignRejectsInvalidReplies(t *testing.T) {
	cases := []struct {
		name    string
		reply   contracts.WorkflowReply
		closed  bool
		wantErr string
	}{
		{name: "wrong type", reply: contracts.InvestigationReply{}, wantErr: "unexpected engineer workflow reply type"},
		{name: "nil typed reply", reply: (*contracts.DesignReviewReply)(nil), wantErr: "nil design review reply"},
		{name: "closed channel", closed: true, wantErr: "engineer workflow reply channel is closed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SYSENG_ENABLE_REVIEW_DESIGN", "1")
			replies := make(chan contracts.WorkflowReply, 1)
			if tc.closed {
				close(replies)
			} else {
				replies <- tc.reply
			}
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
			err := engineercli.Run(context.Background(), []string{
				"review-design", "--snapshot-key", "model-A", "--model-entry", "SysengModel",
			}, peer, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestRunReviewDesignHonorsCancellationWhileWaiting(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_DESIGN", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan contracts.EngineerCall)
	peer := contracts.EngineerWorkflowPortPeer{
		Request: requests,
		Reply:   make(chan contracts.WorkflowReply),
	}
	done := make(chan error, 1)
	go func() {
		done <- engineercli.Run(ctx, []string{
			"review-design", "--snapshot-key", "model-A", "--model-entry", "SysengModel",
		}, peer, io.Discard)
	}()

	select {
	case <-requests:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not dispatch before cancellation")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run error = %v, want context cancellation", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}
}
