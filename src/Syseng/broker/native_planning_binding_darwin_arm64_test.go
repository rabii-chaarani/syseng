//go:build darwin && arm64

package broker

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	operationgateway "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	planningowner "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestNativePlanningHostBindsProtectedReadersToSharedOwner(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "revision-v1"}
	outcome := "Plan completes after its prerequisite."
	configured := []bc.ConfiguredPlanningRule{{Content: "Plan requires Shared"}}
	projection := modelPlanningProjection(scope, outcome, configured)
	config := nativePlanningHostConfig(scope, projection)

	selection := make(chan *bc.RecordSelection)
	records := make(chan *bc.ProjectRecordsResult)
	update := make(chan *bc.ProjectRecordUpdate)
	commit := make(chan *bc.StoreReceipt)
	recordsPeer := bc.ProjectRecordsPortPeer{Selection: selection, Records: records, Update: update, Commit: commit}
	dispatch := make(chan bc.WorkflowDispatch)
	staged := make(chan *bc.StagedWorkflowResult)
	owner := &operationgateway.OperationGateway{
		Records:           recordsPeer,
		Plans:             bc.WorkflowDispatchPortPeer{Dispatch: dispatch, Staged: staged},
		SolePlanningOwner: true, PlanningLifetime: t.Context(), PlanningOwner: new(planningowner.Owner),
		BindAgentCall: bindNativeSourceCall,
		ToolAvailable: func(context.Context, string) (bool, error) { return true, nil },
	}
	policy := new(projectrecords.PolicyStore)
	var delivered *PlanningHost
	config.BindPlanningHost = func(_ context.Context, host *PlanningHost) error {
		delivered = host
		return nil
	}

	host, err := bindNativePlanningHost(t.Context(), config, owner, policy)
	if err != nil {
		t.Fatal(err)
	}
	if host == nil || host != delivered || host.owner != owner || host.endpoint.Records != recordsPeer || host.endpoint.Policy != policy ||
		owner.PlanningInputs != policy || owner.PlanningRevision == nil || owner.PlanningRules == nil || !reflect.DeepEqual(owner.Records, recordsPeer) {
		t.Fatalf("native Planning did not bind to the existing protected owner: host=%p delivered=%p owner=%p", host, delivered, owner)
	}

	requested := scope.SnapshotId
	revision, receipt, err := owner.PlanningRevision(t.Context(), bc.PlanningInputReadKey{
		Caller: config.Caller, PlanningRequestId: "request-1", Exchange: bc.EvidenceExchange{InvocationId: "invocation-1", RequestId: "planning-input"},
		Kind: bc.PlanningInputReadKindRequestedRevision, RevisionKey: &requested,
	})
	if err != nil || revision == nil || revision.RevisionKey != scope.SnapshotId || receipt.EstablishedPin == nil || *receipt.EstablishedPin != scope.SnapshotId {
		t.Fatalf("native owner did not bind its protected revision reader: %+v, %+v, %v", revision, receipt, err)
	}
	start := api.StartPlanning{ModelRevision: scope.SnapshotId, ScenarioSelections: []string{"Plan"}}
	operation, fingerprint, err := owner.BindAgentCall(start)
	if err != nil || operation != "syseng_plan_start" || fingerprint == "" {
		t.Fatalf("existing Planning caller binding failed: %q %q %v", operation, fingerprint, err)
	}
	retry := api.ContinuePlanning{RequestId: "existing"}
	for _, call := range []api.AgentCall{&start, retry, &retry} {
		want, hash, err := operationgateway.BindCatalogCall(call)
		if err != nil {
			t.Fatal(err)
		}
		op, fp, err := owner.BindAgentCall(call)
		if err != nil || op != want || fp != hash {
			t.Errorf("%T binding: %q, %v", call, op, err)
		}
		if enabled, err := owner.ToolAvailable(t.Context(), want); err != nil || !enabled {
			t.Errorf("%s unavailable: %v", want, err)
		}
	}
	source := api.GenerateSource{Model: api.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: scope.SnapshotId}, TargetLanguage: "go"}
	sourceOperation, sourceFingerprint, err := owner.BindAgentCall(source)
	if err != nil || sourceOperation != nativeGoSourceTool || sourceFingerprint == "" {
		t.Fatalf("native source call binding changed while Planning was attached: %q %q %v", sourceOperation, sourceFingerprint, err)
	}
}

func TestNativePlanningSourceReusesExclusiveStoreOwner(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_PLAN_START", "1")
	t.Setenv("SYSENG_ENABLE_PLANNING_SAVE_RECEIPTS", "1")
	path := filepath.Join(t.TempDir(), "planning.sqlite")
	release, err := holdPlanningStoreOwner(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	store, err := projectrecords.OpenPolicyStore(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "revision-v1"}
	config := nativePlanningHostConfig(scope, modelPlanningProjection(scope, "Plan completes.", []bc.ConfiguredPlanningRule{{Content: "all"}}))
	config.RecordsPath = path
	ready := false
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	err = runNativeGoSourceServices(ctx, config, nativeGoProviders{}, store, func() error {
		ready = true
		return nil
	})
	if err == nil || ready || !strings.Contains(strings.ToLower(err.Error()), "reserve the local planning owner") {
		t.Fatalf("second native Planning owner reached service readiness: ready=%t, err=%v", ready, err)
	}
}

func modelPlanningProjection(scope bc.EvidenceScope, outcome string, configured []bc.ConfiguredPlanningRule) modeladapter.PlanningEvidenceProjection {
	revision := pc.PlanningRevision{
		RevisionKey: scope.SnapshotId, ScenarioNames: []string{"Plan", "Shared"},
		DeclaredLinks: []bc.PrerequisiteLink{{Dependent: "Plan", Prerequisite: "Shared"}},
		TasksByIdentity: []bc.ImplementationTask{
			{SourceElement: "Plan", ObservableOutcome: &outcome},
			{SourceElement: "Shared", ObservableOutcome: &outcome},
		},
	}
	resolved := make([]bc.ResolvedPlanningRule, len(configured))
	for index, rule := range configured {
		resolved[index] = bc.ResolvedPlanningRule{Content: rule.Content}
	}
	return modeladapter.PlanningEvidenceProjection{
		Scope: scope, Revision: revision,
		RuleBindings: []modeladapter.PlanningRuleBinding{{Configured: configured, Resolved: resolved}},
	}
}

func nativePlanningHostConfig(scope bc.EvidenceScope, evidence modeladapter.PlanningEvidenceProjection) NativeGoSourceConfig {
	caller := api.AuthenticatedCaller{Role: api.CallerRoleAgent, PrincipalId: "agent-1", ProjectId: scope.ProjectId}
	return NativeGoSourceConfig{
		Caller: caller, ProfileID: "profile-1", SessionID: "native-planning-test",
		PlanningEnabled: true, PlanningEvidence: &evidence,
		Policies: []projectrecords.CurrentAttemptPolicyConfig{
			{Caller: caller, Operation: nativeGoSourceTool},
			{Caller: caller, Operation: "syseng_plan_start"},
			{Caller: caller, Operation: "syseng_plan_continue"},
		},
	}
}
