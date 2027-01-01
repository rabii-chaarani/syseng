package broker_test

import (
	"context"
	"encoding/json"
	"testing"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type planningFixture struct {
	store  *records.PolicyStore
	final  dc.StandaloneFinal
	author api.AgentAttempt
}

func planningReader(t *testing.T, f *planningFixture) *dc.WorkspaceReader {
	data, err := json.Marshal(f.final.Qualification)
	if err != nil {
		t.Fatal(err)
	}
	return &dc.WorkspaceReader{Author: f.author.Caller, Profile: f.author.ProfileId, DesignID: f.final.Qualification.Design, Records: f.store, Qualification: data}
}

func enrollPlanningFixture(t *testing.T, f *planningFixture) {
	for _, k := range []string{"SYSENG_ENABLE_STANDALONE_DESIGN", "SYSENG_ENABLE_NATIVE_DESIGN"} {
		t.Setenv(k, "1")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "")
	a := api.AgentAttempt{Caller: api.AuthenticatedCaller{Role: api.CallerRoleAgent, ProjectId: "A", PrincipalId: "codex-pilot"}, ProfileId: "installed-codex", Operation: "syseng_design", AttemptId: "final"}
	config := records.CurrentAttemptPolicyConfig{Caller: a.Caller, Operation: a.Operation, Workflow: "NativeDesign", PolicyRevision: "p1", Step: "Design", RequiredTool: a.Operation, RequiredStep: "Design", StepPermits: true}
	if err := f.store.InitializeCurrentPolicies(t.Context(), []records.CurrentAttemptPolicyConfig{config}); err != nil {
		t.Fatal(err)
	}
	f.author = a
	var g gateway.OperationGateway
	effect := func(use func(context.Context) error) error {
		return g.StandaloneReviewEffect(t.Context(), f.store, a, "p1", use)
	}
	f.persistStages(t, effect)
	f.final.Save = func(previous, next st.Checkpoint) error {
		return effect(func(ctx context.Context) error {
			return f.store.TransitionStandalone(ctx, a, f.final.Qualification.Design, f.final.History, previous, next)
		})
	}
}
