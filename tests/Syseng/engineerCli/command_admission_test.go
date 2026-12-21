package engineerCli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	cli "github.com/rabii-chaarani/syseng/src/Syseng/engineerCli"
)

func TestBlankWorkflowIdentityCannotDispatch(t *testing.T) {
	for _, flag := range []string{"VERIFY", "PLAN_START", "EXERCISE", "TRACE", "REVIEW_DESIGN"} {
		t.Setenv("SYSENG_ENABLE_"+flag, "1")
	}
	for _, args := range [][]string{
		{"investigate", "--snapshot-key", "  ", "--model-entry", "m"},
		{"review-design", "--snapshot-key", "k", "--model-entry", "\t"},
		{"exercise", "--model-key", "m", "--scenario-key", "  "},
		{"plan", "start", "--model-revision", "m", "--scenario-selection", "s", "--scenario-selection", " "},
		{"trace", "--snapshot-key", "k", "--model-entry", "m", "--repository-snapshot-key", "r", "--endpoint-kind", "actionEndpoint", "--selection", " "},
		{"verify", "--snapshot-key", "k", "--model-entry", "m", "--repository-snapshot-key", "r", "--case-id", " ", "--behaviour", "b"},
	} {
		t.Run(args[0], func(t *testing.T) {
			requests := make(chan contracts.EngineerCall, 1)
			replies := make(chan contracts.WorkflowReply)
			close(replies)
			var out bytes.Buffer
			err := cli.Run(t.Context(), args, contracts.EngineerWorkflowPortPeer{Request: requests, Reply: replies}, &out)
			if err == nil || len(requests) != 0 || out.Len() != 0 {
				t.Fatalf("invalid workflow dispatched %d calls, output %q err %v", len(requests), out.String(), err)
			}
		})
	}
}

func TestClosedWorkflowTransport(t *testing.T) {
	requests := make(chan contracts.EngineerCall)
	close(requests)
	var output bytes.Buffer
	peer := contracts.EngineerWorkflowPortPeer{Request: requests, Reply: make(chan contracts.WorkflowReply)}
	err := cli.Run(t.Context(), investigateArgs, peer, &output)
	if err == nil || !strings.Contains(err.Error(), "closed") || output.Len() != 0 {
		t.Fatalf("transport: %v, output %q", err, output.String())
	}
}
