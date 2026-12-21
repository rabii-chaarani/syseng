//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestNativePlanningBindingIsDisabledAndCannotComeFromJSON(t *testing.T) {
	config := broker.NativeGoSourceConfig{}
	if config.PlanningEnabled || config.PlanningEvidence != nil {
		t.Fatal("native Planning source host should start disabled")
	}
	config.PlanningEnabled = true
	config.PlanningEvidence = &modeladapter.PlanningEvidenceProjection{
		Scope:    bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "revision-v1"},
		Revision: pc.PlanningRevision{RevisionKey: "revision-v1"},
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	var decoded broker.NativeGoSourceConfig
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.PlanningEnabled || decoded.PlanningEvidence != nil {
		t.Fatal("untrusted JSON supplied protected Planning source evidence")
	}
}

func TestNativePlanningBindingFailsClosedWithoutEvidence(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	config := nativePlanningSourceTestConfig(t)
	config.PlanningEnabled = true
	config.Policies = append(config.Policies,
		records.CurrentAttemptPolicyConfig{Caller: config.Caller, Operation: "syseng_plan_start"},
		records.CurrentAttemptPolicyConfig{Caller: config.Caller, Operation: "syseng_plan_continue"},
	)
	err := broker.RunNativeGoSourceBroker(context.Background(), config, func() error {
		t.Fatal("native source readiness was announced without Planning evidence")
		return nil
	})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "planning evidence") {
		t.Fatalf("native source host did not reject missing protected Planning evidence: %v", err)
	}
}

func nativePlanningSourceTestConfig(t *testing.T) broker.NativeGoSourceConfig {
	t.Helper()
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return broker.NativeGoSourceConfig{
		Enabled:   true,
		Caller:    api.AuthenticatedCaller{Role: api.CallerRoleAgent, PrincipalId: "agent-1", ProjectId: "project-a"},
		ProfileID: "profile-1", SessionID: "native-planning-test", InvocationTimeout: time.Second,
		ObservationSocket: filepath.Join(root, "observation.sock"), DispatchSocket: filepath.Join(root, "dispatch.sock"),
		RecordsPath: filepath.Join(root, "records.sqlite"), ScratchParent: root,
		GitExecutable: executable, SysMLExecutable: executable,
		HostPID: 101, AdapterPID: 102,
		GoModule: repositoryadapter.GoModuleTool{Executable: filepath.Join(runtime.GOROOT(), "bin", "go"), ScratchRoot: root},
	}
}
