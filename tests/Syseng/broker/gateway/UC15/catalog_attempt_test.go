package verification_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC15CatalogAttempt(t *testing.T) {
	const operation = "syseng_validate_drafts"
	fp := fmt.Sprintf("%x", sha256.Sum256([]byte(operation+"\x00"+`{"examinationId":"exam-1","drafts":["model/system_model.sysml"]}`)))
	for _, profile := range []string{"codex-desktop", "codex-cli", "claude-code"} {
		t.Run(profile, func(t *testing.T) {
			source := agentAttempt(profile+"-call", operation)
			source.ProfileId, source.Operation, source.RequestFingerprint = profile, operation, &fp
			p := storedPolicy(source, true)
			p.RequiredTool = operation
			for _, valid := range []bool{true, false} {
				owner, host, reports, reads := ownerFor(t, source, &bc.ProjectRecordsResult{Policy: &p}, true)
				owner.BindAgentCall = gateway.BindCatalogCall
				owner.ToolAvailable = func(_ context.Context, tool string) (bool, error) { return tool == operation, nil }
				dispatch := agentDispatch(source)
				if !valid {
					dispatch.Request = contracts.ValidateDrafts{ExaminationId: "another", Drafts: draftRequest().Drafts}
				}
				if err := owner.HandleAttempt(t.Context(), host, dispatch, nil); err != nil {
					t.Fatal(err)
				}
				if report := <-reports; (report.Decision == "passed") != valid || (len(reads) == 1) != valid || report.AttemptId != source.AttemptId {
					t.Fatalf("valid=%t: %+v, %d policy reads", valid, report, len(reads))
				}
			}
		})
	}
}
