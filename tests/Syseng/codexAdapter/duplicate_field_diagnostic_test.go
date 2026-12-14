package codexAdapter_test

import (
	"context"
	"encoding/json"
	"testing"

	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestCallGenerateSourceReportsDuplicateBeforeMalformedDuplicateValue(t *testing.T) {
	arguments := json.RawMessage(`{"model":{"modelEntry":"model.sysml","snapshotKey":"snapshot"},"targetLanguage":"Go","targetLanguage":}`)
	dispatches := 0
	_, err := codexadapter.CallGenerateSource(context.Background(), sourceGenerationTool, arguments, &contracts.AgentAttempt{}, true,
		func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error) {
			dispatches++
			return contracts.SourceGenerationReply{}, nil
		})
	if err == nil || err.Error() != `decode syseng_generate_source arguments: duplicate JSON field "targetLanguage"` {
		t.Fatalf("CallGenerateSource() error = %v, want duplicate-field diagnostic before decoding malformed duplicate value", err)
	}
	if dispatches != 0 {
		t.Fatalf("dispatches = %d, want 0", dispatches)
	}
}
