//go:build darwin && arm64 && cgo

package broker

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestStandaloneFinalEnrolledRun(t *testing.T) {
	sysml := os.Getenv("SYSML")
	if sysml == "" {
		t.Skip("requires configured OpenSysML")
	}
	for _, k := range []string{"SYSENG_ENABLE_STANDALONE_DESIGN", "SYSENG_ENABLE_NATIVE_DESIGN", "SYSENG_ENABLE_MACOS_WORKER", "SYSENG_ENABLE_WORKSPACE"} {
		t.Setenv(k, "1")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "")
	ctx, dir := t.Context(), t.TempDir()
	store, err := pr.OpenPolicyStore(ctx, filepath.Join(dir, "final.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a := api.AgentAttempt{Caller: api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "codex-pilot", Role: api.CallerRoleAgent}, Operation: "syseng_design", ProfileId: "installed-codex", AttemptId: "final"}
	if err := store.InitializeCurrentPolicies(ctx, []pr.CurrentAttemptPolicyConfig{{Caller: a.Caller, Operation: a.Operation, Workflow: "NativeDesign", PolicyRevision: "p1", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}}); err != nil {
		t.Fatal(err)
	}
	var g gateway.OperationGateway
	effect := func(use func(context.Context) error) error { return g.StandaloneReviewEffect(ctx, store, a, "p1", use) }
	engineer := api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}
	selectPoints := func(points []string) string {
		current, err := store.ReadWorkspaceSelection(ctx, engineer)
		if err != nil {
			t.Fatal(err)
		}
		saved, err := store.SaveWorkspaceSelection(ctx, engineer, api.ReplaceApprovalPoints{ExpectedRevision: current.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: points}})
		if err != nil {
			t.Fatal(err)
		}
		return saved.PolicyRevision
	}
	policy := selectPoints([]string{})
	q := st.Qualification{Design: "design", Rules: `package SysengRules {
 constraint def hasName { in candidate : SysML::PartUsage; candidate.name != "" }
}
package Queries {
 private import DocumentQueries::*;
 private import KerML::Element;
 calc def Parts :> Query {
  in root : Element;
  Project(source = WhereType(source = Descendants(source = root), type = "PartUsage", exact = true), properties = ("name","qualifiedName"))
 }
 calc def Components :> Query {
  in root : Element;
  Project(source = WhereType(source = Descendants(source = root), type = "PartDefinition", exact = true), properties = ("name","qualifiedName"))
 }
}
`, Queries: []string{"Queries::Parts root=Design", "Queries::Components root=Design"}, ExpectedTrace: `✓ package SysengRules
✓ package Queries
✓ package Step0
✓ package Step1
✓ package Step2
✓ package Step3
✓ package Step4
✓ package Step5
✓ package Step6
✓ package Step7
✓ package Step8
✓ package Design
✓ Query Queries::Parts returned 1 row
  Columns: name, qualifiedName
  Row 1: Design::c
    name = "c"
    qualifiedName = "Design::c"
✓ Query Queries::Components returned 1 row
  Columns: name, qualifiedName
  Row 1: Design::Component
    name = "Component"
    qualifiedName = "Design::Component"
`}
	q.ArchitectureAssessment = &st.Assessment{Query: q.Queries[0], Verdict: "pass"}
	q.SimplicityAssessment = &st.Assessment{Query: q.Queries[1], Verdict: "pass"}
	var inputs []string
	parts := []api.UC01ModelPart{api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartNeedsAndUseCases, api.UC01ModelPartRequirements, api.UC01ModelPartVerificationCases, api.UC01ModelPartBehaviour, api.UC01ModelPartBehaviour, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartVerificationCases}
	for i, part := range parts {
		file := bc.SourceFile{Path: fmt.Sprintf("Stage%d.sysml", i), Contents: fmt.Sprintf("package Step%d { }", i)}
		if i == 9 {
			file.Contents = "package Design { part def Component; part c : Component; }"
		}
		if i == 10 {
			file.Contents = "package Driver { action def Run { out attribute answer : ScalarValues::Integer; first start; then action setAnswer { assign answer := 42; } then done; } }"
			q.Scenarios = []st.Scenario{{Name: "Driver::Run", Schedule: "declared", Inputs: file.Contents, Expected: map[string]string{"answer": "42"}}}
		}
		r := st.Revision{ID: fmt.Sprintf("rev%d", i), Stage: st.WorkspacePoints()[i], PolicyRevision: policy, Parent: q.Revision, Inputs: inputs, Files: []bc.SourceFile{file}}
		data, err := json.Marshal([]any{q.Design, r.Stage, inputs, r.Files})
		if err != nil {
			t.Fatal(err)
		}
		r.Fingerprint = fmt.Sprintf("%x", sha256.Sum256(data))
		for _, status := range []string{"validating", "pending", "approved"} {
			r.Status = status
			if status == "pending" {
				r.Offer = fmt.Sprintf("offer%d", i)
			}
			if status == "approved" {
				r.Reviewer = "automatic"
			}
			if err := effect(func(c context.Context) error {
				return store.SaveStandalone(c, a, q.Design, api.UC01CapturedNeeds{}, q.Revision, r)
			}); err != nil {
				t.Fatal(r.Stage, status, err)
			}
			q.Revision = r.ID
		}
		q.Files = append(q.Files, st.Artifact{Path: file.Path, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))), Parts: []api.UC01ModelPart{part}})
		inputs = append(inputs, r.ID)
		q.Fingerprint = r.Fingerprint
	}
	data, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	run := func() st.Checkpoint {
		t.Helper()
		checkpoint, _, err := continueStandaloneFinal(ctx, a, store, effect, data, q.Design, sysml, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		return checkpoint
	}
	first := run()
	if first.Phase != "complete" || first.FinalOrigin != api.DecisionRouteAutomatic || !first.Matches(q.Scenarios) {
		t.Fatal("incomplete autonomous run")
	}
	reader := dc.WorkspaceReader{Records: store, Author: a.Caller, Profile: a.ProfileId, DesignID: q.Design, Qualification: data,
		Enrolled: func(_ context.Context, who api.AuthenticatedCaller) bool { return who == engineer },
		Resolve: func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) {
			return []json.RawMessage{json.RawMessage(`{}`)}, nil
		},
	}
	checkRead := func(outcome api.UC01Outcome, count int) {
		t.Helper()
		view, err := reader.Read(ctx, engineer, api.ReadWorkspace{DesignId: q.Design})
		if err != nil || view.Outcome != outcome || len(view.History) != count || view.StageName == nil || *view.StageName != "Final validation" {
			t.Fatalf("workspace after reassessment: %v %v %v %v", view.Outcome, len(view.History), view.Findings, err)
		}
	}
	checkRead(api.UC01OutcomeComplete, 13)
	selectPoints([]string{"Implementation"})
	if run().Key != first.Key {
		t.Fatal("unrelated selection replayed an accepted run")
	}
	checkRead(api.UC01OutcomeComplete, 13)
	selectPoints([]string{"Final validation"})
	checkRead(api.UC01OutcomeQuestion, 12)
	pending := run()
	if pending.Phase != "presented" || pending.AgreementKey != first.AgreementKey {
		t.Fatal("did not preserve scenario agreement and reopen acceptance")
	}
	checkRead(api.UC01OutcomeQuestion, 12)
	selectPoints([]string{"Scenario agreement"})
	checkRead(api.UC01OutcomeQuestion, 11)
	if run().Key != "" {
		t.Fatal("automatic agreement reused for selected human review")
	}
}
