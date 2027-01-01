package projectRecords

import (
	"os"
	"path/filepath"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceEnrollmentDoesNotProvisionOrImpersonate(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "project.sqlite")
	agent := api.AuthenticatedCaller{ProjectId: "p", PrincipalId: "author", Role: api.CallerRoleAgent}
	engineer := api.AuthenticatedCaller{ProjectId: "p", PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}
	policy := CurrentAttemptPolicyConfig{Caller: agent, Operation: "syseng_design", RequiredTool: "syseng_design", Workflow: "NativeDesign", Step: "Design", RequiredStep: "Design", PolicyRevision: "r1", StepPermits: true}
	policies := []CurrentAttemptPolicyConfig{policy}
	deny := func() {
		t.Helper()
		if s, err := OpenWorkspaceRecords(ctx, path, policies); err == nil {
			s.Close()
			t.Fatal("opened missing or revoked enrollment")
		}
	}
	deny()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("created missing project: %v", err)
	}
	source, err := OpenPolicyStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	deny()
	if err := source.InitializeCurrentPolicies(ctx, policies); err != nil {
		t.Fatal(err)
	}
	view, err := OpenWorkspaceRecords(ctx, path, policies)
	if err != nil {
		t.Fatal(err)
	}
	defer view.Close()
	if view.live || len(view.authorized) != 0 {
		t.Fatal("workspace assumed agent authority")
	}
	initial, err := view.ReadWorkspaceSelection(ctx, engineer)
	if err != nil {
		t.Fatal(err)
	}
	policies[0].PolicyRevision = "r2"
	if !view.WorkspacePermitted(ctx) {
		t.Fatal("caller mutated session scope")
	}
	policy.StepPermits = false
	if err := source.UpdateCurrentPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	if view.WorkspacePermitted(ctx) {
		t.Fatal("ignored revocation")
	}
	if _, err := view.SaveWorkspaceSelection(ctx, engineer, api.ReplaceApprovalPoints{ExpectedRevision: initial.PolicyRevision, Selection: initial.Selection}); err == nil {
		t.Fatal("saved after revocation")
	}
	after, err := source.ReadWorkspaceSelection(ctx, engineer)
	if err != nil || initial.PolicyRevision != after.PolicyRevision {
		t.Fatal("changed settings during browsing")
	}
	deny()
}
