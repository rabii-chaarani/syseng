package engineerCli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	modelcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	engineercli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func verifyArgs(requestedBuild *string) []string {
	args := []string{
		"verify", "--snapshot-key", "model-snapshot-17", "--model-entry", "model/system_model.sysml",
		"--repository-snapshot-key", "repository-snapshot-8", "--behaviour", "SysengUC10Workflow::verifyLinked",
		"--case-id", "VC-UC10-02",
	}
	if requestedBuild != nil {
		args = append(args, "--requested-build", *requestedBuild)
	}
	return args
}

func TestRunVerifyLinkedDispatchesTypedRequestAndRendersPeerReply(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_VERIFY", "1")
	revision, actualBuild, cause, requestedBuild := "model-revision-23", "build-run-91", "missing execution evidence", "build-request-90"
	cases := []struct {
		name           string
		requestedBuild *string
		wantRequested  *string
		reply          contracts.LinkedVerificationReply
	}{
		{
			name:           "conclusive reply keeps actual provenance",
			requestedBuild: &requestedBuild,
			wantRequested:  &requestedBuild,
			reply: contracts.LinkedVerificationReply{
				Verdict: modelcontracts.VerificationVerdictPassed, Observations: []string{"check ran", "output matched"},
				ModelRevision: &revision, TestedBuild: &actualBuild,
			},
		},
		{
			name: "inconclusive reply keeps available observations",
			reply: contracts.LinkedVerificationReply{
				Verdict: modelcontracts.VerificationVerdictInconclusive, Observations: []string{"resolve case", "launch unavailable"},
				Cause: &cause, ModelRevision: &revision,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan contracts.EngineerCall, 1)
			replies := make(chan contracts.WorkflowReply, 1)
			replies <- tc.reply
			peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}
			var output bytes.Buffer

			if err := engineercli.Run(context.Background(), verifyArgs(tc.requestedBuild), peer, &output); err != nil {
				t.Fatalf("Run returned error: %v", err)
			}
			var dispatched contracts.EngineerCall
			select {
			case dispatched = <-requests:
			default:
				t.Fatal("Run returned without dispatching the verification request")
			}
			request, ok := dispatched.(contracts.VerifyLinkedBehaviour)
			if !ok {
				t.Fatalf("dispatched request = %T, want contracts.VerifyLinkedBehaviour", dispatched)
			}
			if request.Model != (contracts.ModelSelection{SnapshotKey: "model-snapshot-17", ModelEntry: "model/system_model.sysml"}) {
				t.Fatalf("request model = %#v", request.Model)
			}
			if request.Repository != (contracts.SnapshotSelection{SnapshotKey: "repository-snapshot-8"}) {
				t.Fatalf("request repository = %#v", request.Repository)
			}
			if request.Behaviour != "SysengUC10Workflow::verifyLinked" || request.CaseId != "VC-UC10-02" {
				t.Fatalf("request behaviour and case = (%q, %q)", request.Behaviour, request.CaseId)
			}
			if (request.RequestedBuild == nil) != (tc.wantRequested == nil) || request.RequestedBuild != nil && *request.RequestedBuild != *tc.wantRequested {
				t.Fatalf("request requested build = %#v, want %#v", request.RequestedBuild, tc.wantRequested)
			}
			wantJSON, err := json.Marshal(tc.reply)
			if err != nil {
				t.Fatal(err)
			}
			if output.String() != string(wantJSON)+"\n" {
				t.Fatalf("rendered reply = %q, want %s", output.String(), wantJSON)
			}
		})
	}
}

func TestRunVerifyLinkedIsDisabledByDefault(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_VERIFY", "")
	requests := make(chan contracts.EngineerCall, 1)
	replies := make(chan contracts.WorkflowReply, 1)
	replies <- contracts.LinkedVerificationReply{}
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}

	err := engineercli.Run(context.Background(), verifyArgs(nil), peer, &bytes.Buffer{})
	if err == nil || err.Error() != "verify command is disabled" {
		t.Fatalf("Run error = %v, want disabled verify command", err)
	}
	select {
	case request := <-requests:
		t.Fatalf("disabled verify command dispatched %#v", request)
	default:
	}
}
