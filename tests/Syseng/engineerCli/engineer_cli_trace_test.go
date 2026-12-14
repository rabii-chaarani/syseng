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

func traceArgs(endpointKind, selection string) []string {
	return []string{
		"trace", "--snapshot-key", "model-42", "--model-entry", "SysengModel",
		"--repository-snapshot-key", "repo-9", "--endpoint-kind", endpointKind, "--selection", selection,
	}
}

func TestRunTraceDispatchesTypedRequestAndRendersReplies(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	selection := "SysengModel::MissingAction"
	outsideScope := "outside approved scope"
	cases := []struct {
		name      string
		reply     contracts.WorkflowReply
		wantReply contracts.CorrespondenceReply
	}{
		{
			name:      "available correspondences",
			reply:     &contracts.CorrespondenceReply{Counterparts: []string{"SysengModel::ActionA", "SysengModel::ActionB"}},
			wantReply: contracts.CorrespondenceReply{Counterparts: []string{"SysengModel::ActionA", "SysengModel::ActionB"}},
		},
		{
			name:      "unresolved selection clarification",
			reply:     contracts.CorrespondenceReply{ClarificationFor: &selection},
			wantReply: contracts.CorrespondenceReply{ClarificationFor: &selection},
		},
		{
			name:      "missing correspondence",
			reply:     contracts.CorrespondenceReply{TraceGapFor: &selection, OutsideScopeFor: &outsideScope},
			wantReply: contracts.CorrespondenceReply{TraceGapFor: &selection, OutsideScopeFor: &outsideScope},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- tc.reply
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
			var output bytes.Buffer

			if err := engineercli.Run(context.Background(), traceArgs("actionEndpoint", selection), peer, &output); err != nil {
				t.Fatalf("Run returned error: %v", err)
			}
			var dispatched contracts.EngineerCall
			select {
			case dispatched = <-requests:
			default:
				t.Fatal("Run returned without dispatching the trace request")
			}
			request, ok := dispatched.(contracts.TraceCorrespondences)
			if !ok {
				t.Fatalf("dispatched request = %T, want contracts.TraceCorrespondences", dispatched)
			}
			if request.Model != (contracts.ModelSelection{SnapshotKey: "model-42", ModelEntry: "SysengModel"}) {
				t.Fatalf("request model = %#v", request.Model)
			}
			if request.Repository != (contracts.SnapshotSelection{SnapshotKey: "repo-9"}) {
				t.Fatalf("request repository = %#v", request.Repository)
			}
			if got := string(request.EndpointKind); got != "actionEndpoint" {
				t.Fatalf("request endpoint kind = %q", got)
			}
			if request.Selection != selection {
				t.Fatalf("request selection = %q, want %q", request.Selection, selection)
			}
			wantJSON, err := json.Marshal(tc.wantReply)
			if err != nil {
				t.Fatal(err)
			}
			if output.String() != string(wantJSON)+"\n" {
				t.Fatalf("rendered reply = %q, want %s", output.String(), wantJSON)
			}
		})
	}
}

func TestRunTraceIsDisabledByDefault(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_TRACE", "")
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.CorrespondenceReply{}
	requests := make(chan contracts.EngineerCall, 1)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

	err := engineercli.Run(context.Background(), traceArgs("actionEndpoint", "SysengModel::Action"), peer, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "trace command is disabled") {
		t.Fatalf("Run error = %v, want disabled trace command", err)
	}
	select {
	case request := <-requests:
		t.Fatalf("disabled trace command dispatched %#v", request)
	default:
	}
}

func TestRunTraceValidatesRequiredInputsAndEndpointKind(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing repository snapshot",
			args:    []string{"trace", "--snapshot-key", "model-42", "--model-entry", "SysengModel", "--endpoint-kind", "actionEndpoint", "--selection", "SysengModel::Action"},
			wantErr: "trace requires",
		},
		{
			name:    "empty selection",
			args:    traceArgs("actionEndpoint", ""),
			wantErr: "trace requires",
		},
		{
			name:    "noncanonical endpoint kind",
			args:    traceArgs("ActionEndpoint", "SysengModel::Action"),
			wantErr: "endpoint-kind",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- contracts.CorrespondenceReply{}
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

			err := engineercli.Run(context.Background(), tc.args, peer, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
			select {
			case request := <-requests:
				t.Fatalf("invalid trace command dispatched %#v", request)
			default:
			}
		})
	}
}

func TestRunTraceRejectsInvalidReplies(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	cases := []struct {
		name    string
		reply   contracts.WorkflowReply
		closed  bool
		wantErr string
	}{
		{name: "wrong type", reply: contracts.InvestigationReply{}, wantErr: "unexpected engineer workflow reply type"},
		{name: "nil typed reply", reply: (*contracts.CorrespondenceReply)(nil), wantErr: "nil correspondence reply"},
		{name: "closed channel", closed: true, wantErr: "engineer workflow reply channel is closed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			replies := make(chan contracts.WorkflowReply, 1)
			if tc.closed {
				close(replies)
			} else {
				replies <- tc.reply
			}
			requests := make(chan contracts.EngineerCall, 1)
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

			err := engineercli.Run(context.Background(), traceArgs("functionEndpoint", "SysengModel::Function"), peer, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Run error = %v, want %q", err, tc.wantErr)
			}
			select {
			case <-requests:
			default:
				t.Fatal("Run returned without dispatching before reply validation")
			}
		})
	}
}

func TestRunTraceHonorsCancellationWhileWaiting(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	requests := make(chan contracts.EngineerCall)
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: make(chan contracts.WorkflowReply)}
	done := make(chan error, 1)
	go func() {
		done <- engineercli.Run(ctx, traceArgs("actionEndpoint", "SysengModel::Action"), peer, io.Discard)
	}()

	select {
	case <-requests:
	case err := <-done:
		t.Fatalf("Run exited before dispatching: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not dispatch the trace request before cancellation")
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
