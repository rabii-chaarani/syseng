package agentHostProfile_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"testing"

	host "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestHostCatalogFingerprint(t *testing.T) {
	for _, tc := range []struct{ tool, canonical string }{
		{"syseng_plan_start", `{"modelRevision":"m","scenarioSelections":["s","s"]}`},
		{"syseng_plan_continue", `{"requestId":"one","corrections":[{"unresolvedSelection":"s","replacementSelection":"s2"}]}`},
		{"syseng_component_structure", `{"model":{"modelEntry":"m","snapshotKey":"r"},"intendedUse":"setup"}`},
		{"syseng_repository_scaffold", `{"model":{"modelEntry":"m","snapshotKey":"r"}}`},
		{"syseng_select_tests", `{"repository":{"snapshotKey":"r"},"changedPaths":["a","a"]}`},
		{"syseng_assess_impact", `{"repository":{"snapshotKey":"r"},"targets":[]}`},
		{"syseng_locate_edit_targets", `{"repository":{"snapshotKey":"r"},"intent":{"requiredRoles":[],"openQuestions":[]}}`},
		{"syseng_examine_codebase", `{"repository":{"snapshotKey":"r"}}`},
		{"syseng_validate_drafts", `{"examinationId":"e","drafts":["one"]}`},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			want := fmt.Sprintf("%x", sha256.Sum256([]byte(tc.tool+"\x00"+tc.canonical)))
			got := capturedPin(t, tc.tool, "  "+tc.canonical+"\n")
			if got == nil || *got != want {
				t.Errorf("fingerprint does not match typed %s", tc.tool)
			}
			if got := capturedPin(t, tc.tool, `{"role":"engineer"}`); got != nil {
				t.Errorf("invalid %s retained fingerprint %s", tc.tool, *got)
			}
		})
	}
}

func capturedPin(t *testing.T, operation, arguments string) *string {
	t.Helper()
	attempts := make(chan contracts.AgentAttempt, 1)
	wire := profileWire(t, "claude-code", func(context.Context) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			var frame struct{ Payload contracts.AgentAttempt }
			if err := json.NewDecoder(server).Decode(&frame); err != nil {
				t.Error(err)
				return
			}
			attempts <- frame.Payload
			_, _ = fmt.Fprintln(server, `{"payload":{"attemptId":"[\"session\",\"1\"]","decision":"blocked","effectOutcomes":[]}}`)
		}()
		return client, nil
	})
	_, err := wire.Observe(t.Context(), host.NativeObservationCapture{
		RequestID: int64(1), Operation: operation, ActualRoute: "mcp", Arguments: json.RawMessage(arguments), RequestFingerprint: new("caller claim"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return (<-attempts).RequestFingerprint
}
