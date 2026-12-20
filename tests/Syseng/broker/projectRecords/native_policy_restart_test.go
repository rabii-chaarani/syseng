package projectRecords_test

import (
	"path/filepath"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	projectRecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC05NativePolicyStartupPreservesTrustedChanges(t *testing.T) {
	for _, test := range []struct {
		name   string
		revoke bool
	}{
		{name: "updated policy survives reconnect"},
		{name: "trusted revoke survives first ordinary startup", revoke: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "project-records.sqlite")
			caller := contracts.AuthenticatedCaller{ProjectId: "project-1", PrincipalId: "agent-1", Role: contracts.CallerRoleAgent}
			original := currentPolicyConfig(caller, "approved-original")
			original.Operation = "syseng_generate_source"
			original.RequiredTool = "syseng_generate_source"
			writer, err := projectRecords.OpenPolicyStore(t.Context(), path)
			if err != nil {
				t.Fatal(err)
			}
			if err := writer.ReplaceCurrentPolicies(t.Context(), []projectRecords.CurrentAttemptPolicyConfig{original}); err != nil {
				t.Fatal(err)
			}
			updated := original
			updated.PolicyRevision = "approved-current"
			updated.StepPermits = false
			if test.revoke {
				err = writer.RevokeCurrentPolicy(t.Context(), caller, original.Operation)
			} else {
				err = writer.UpdateCurrentPolicy(t.Context(), updated)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"native-id-first", "native-id-reconnect"} {
				readRestartedSourcePolicy(t, path, id, original, updated, test.revoke)
			}
		})
	}
}

func readRestartedSourcePolicy(t *testing.T, path, id string, seed, current projectRecords.CurrentAttemptPolicyConfig, revoked bool) {
	t.Helper()
	peer, stop := startProjectRecordsWithPolicies(t, path, []projectRecords.CurrentAttemptPolicyConfig{seed})
	defer stop()
	attempt := contracts.AgentAttempt{Caller: seed.Caller, AttemptId: id, Operation: seed.Operation}
	send(t, peer.Selection, &brokercontracts.RecordSelection{Caller: attempt.Caller, Attempt: &attempt})
	result := receive(t, peer.Records)
	if revoked {
		if result.Policy != nil || result.Blocker == nil {
			t.Errorf("startup %s restored a revoked policy: %+v", id, result.Policy)
		}
		return
	}
	if result.Policy == nil || result.Policy.PolicyRevision != current.PolicyRevision || result.Policy.StepPermits || result.Policy.AttemptId != id {
		t.Errorf("startup %s did not retain the updated policy: %+v", id, result.Policy)
	}
}
