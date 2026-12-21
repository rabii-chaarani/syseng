package broker_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pc "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestProtectedPlanningReaders(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "revision-v1"}
	outcome := "Plan completes after its prerequisite."
	revision := pc.PlanningRevision{
		RevisionKey:   scope.SnapshotId,
		ScenarioNames: []string{"Plan", "Shared"},
		DeclaredLinks: []bc.PrerequisiteLink{{Dependent: "Plan", Prerequisite: "Shared"}},
		TasksByIdentity: []bc.ImplementationTask{
			{SourceElement: "Plan", ObservableOutcome: &outcome},
			{SourceElement: "Shared", ObservableOutcome: &outcome},
		},
	}
	configured := []bc.ConfiguredPlanningRule{{Content: "Plan requires Shared"}}
	resolved := []bc.ResolvedPlanningRule{{
		Content:           configured[0].Content,
		PrerequisiteLinks: []bc.PrerequisiteLink{{Dependent: "Plan", Prerequisite: "Shared"}},
	}}
	projection := modeladapter.PlanningEvidenceProjection{
		Scope:              scope,
		Revision:           revision,
		AbsentRevisionKeys: []string{"known-absent"},
		RuleBindings: []modeladapter.PlanningRuleBinding{{
			Configured: configured,
			Resolved:   resolved,
		}},
	}
	revisionReader, ruleReader, err := (modeladapter.Adapter{Scope: scope}).PlanningReaders(projection)
	if err != nil {
		t.Fatal(err)
	}

	caller := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer-1", ProjectId: scope.ProjectId}
	requested := scope.SnapshotId
	key := bc.PlanningInputReadKey{
		Caller: caller, PlanningRequestId: "request-1", Exchange: bc.EvidenceExchange{InvocationId: "invocation-1", RequestId: "planning-input"},
		Kind: bc.PlanningInputReadKindRequestedRevision, RevisionKey: &requested,
	}
	wantKey := key
	wantRevisionKey := requested
	wantKey.RevisionKey = &wantRevisionKey
	projection.Revision.ScenarioNames[0] = "changed after binding"
	got, receipt, err := revisionReader(context.Background(), key)
	if err != nil || got == nil || got.RevisionKey != requested || !slices.Equal(got.ScenarioNames, []string{"Plan", "Shared"}) {
		t.Fatalf("revision read did not retain its protected copy: %+v, %v", got, err)
	}
	identity, err := bc.PlanningInputIdentity(got)
	if err != nil || !reflect.DeepEqual(receipt.Read, wantKey) || receipt.Status != bc.PlanningInputReadStatusObserved || receipt.EstablishedPin == nil || *receipt.EstablishedPin != scope.SnapshotId || receipt.PayloadIdentity == nil || *receipt.PayloadIdentity != identity {
		t.Fatalf("revision receipt does not bind the exact projection: %+v, %v", receipt, err)
	}
	requested = "caller-mutated-key"
	if receipt.Read.RevisionKey == nil || *receipt.Read.RevisionKey != scope.SnapshotId {
		t.Fatalf("caller mutation changed the retained revision receipt: %+v", receipt.Read)
	}
	got.ScenarioNames[0] = "caller-mutated-result"
	requested = scope.SnapshotId
	key.RevisionKey = &requested
	secondRead, _, err := revisionReader(context.Background(), key)
	if err != nil || secondRead == nil || !slices.Equal(secondRead.ScenarioNames, []string{"Plan", "Shared"}) {
		t.Fatalf("caller mutation changed a later revision read: %+v, %v", secondRead, err)
	}

	missing := "known-absent"
	key.RevisionKey = &missing
	wantAbsentKey := key
	wantAbsentRevision := missing
	wantAbsentKey.RevisionKey = &wantAbsentRevision
	absent, absentReceipt, err := revisionReader(context.Background(), key)
	if err != nil || absent != nil || absentReceipt.Status != bc.PlanningInputReadStatusVerifiedAbsent || !reflect.DeepEqual(absentReceipt.Read, wantAbsentKey) || absentReceipt.EstablishedPin != nil || absentReceipt.PayloadIdentity != nil {
		t.Fatalf("authoritative absence was not distinguished: %+v, %+v, %v", absent, absentReceipt, err)
	}
	key.PinnedRevisionKey = &requested
	if _, _, err := revisionReader(t.Context(), key); err == nil {
		t.Error("accepted absence for a different pin")
	}
	key.PinnedRevisionKey = &missing
	if _, r, err := revisionReader(t.Context(), key); err != nil || r.Status != bc.PlanningInputReadStatusVerifiedAbsent {
		t.Errorf("lost verified absence for exact pin: %+v %v", r, err)
	}
	key.PinnedRevisionKey = nil
	unlisted := "not-enrolled"
	key.RevisionKey = &unlisted
	if _, _, err := revisionReader(context.Background(), key); err == nil {
		t.Fatal("unlisted missing revision was treated as authoritative absence")
	}
	wrongPin := "other-pinned-revision"
	key.RevisionKey = &requested
	key.PinnedRevisionKey = &wrongPin
	if _, _, err := revisionReader(context.Background(), key); err == nil {
		t.Fatal("a conflicting pin was accepted for the same requested revision")
	}

	configurationIdentity, err := bc.PlanningInputIdentity(configured)
	if err != nil {
		t.Fatal(err)
	}
	pinned := scope.SnapshotId
	ruleKey := bc.PlanningInputReadKey{
		Caller: caller, PlanningRequestId: "request-1", Exchange: bc.EvidenceExchange{InvocationId: "invocation-1", RequestId: "resolved-rules"},
		Kind: bc.PlanningInputReadKindResolvedRules, PinnedRevisionKey: &pinned, ConfigurationIdentity: &configurationIdentity,
	}
	wantRuleKey := ruleKey
	wantPinned := pinned
	wantConfiguration := configurationIdentity
	wantRuleKey.PinnedRevisionKey = &wantPinned
	wantRuleKey.ConfigurationIdentity = &wantConfiguration
	resolution, ruleReceipt, err := ruleReader(context.Background(), ruleKey, configured)
	if err != nil || !resolution.BoundToAdmittedCall || resolution.PinnedKey != pinned || resolution.ConfigurationKey != configurationIdentity || !reflect.DeepEqual([]bc.ResolvedPlanningRule(resolution.Rules), resolved) {
		t.Fatalf("resolved-rule read did not return its protected binding: %+v, %v", resolution, err)
	}
	resolutionIdentity, err := bc.PlanningInputIdentity(resolution)
	if err != nil || !reflect.DeepEqual(ruleReceipt.Read, wantRuleKey) || ruleReceipt.Status != bc.PlanningInputReadStatusObserved || ruleReceipt.EstablishedPin == nil || *ruleReceipt.EstablishedPin != pinned || ruleReceipt.EstablishedConfiguration == nil || *ruleReceipt.EstablishedConfiguration != configurationIdentity || ruleReceipt.PayloadIdentity == nil || *ruleReceipt.PayloadIdentity != resolutionIdentity {
		t.Fatalf("rule receipt does not bind the exact resolution: %+v, %v", ruleReceipt, err)
	}
	originalConfiguration := configurationIdentity
	configurationIdentity = "caller-mutated-configuration"
	if ruleReceipt.Read.ConfigurationIdentity == nil || *ruleReceipt.Read.ConfigurationIdentity != *wantRuleKey.ConfigurationIdentity {
		t.Fatalf("caller mutation changed the retained rule receipt: %+v", ruleReceipt.Read)
	}
	configurationIdentity = originalConfiguration
	if _, _, err := ruleReader(context.Background(), ruleKey, []bc.ConfiguredPlanningRule{{Content: "changed"}}); err == nil {
		t.Fatal("different configured rules matched an existing resolution binding")
	}
	if _, _, err := ruleReader(context.Background(), ruleKey, nil); err == nil {
		t.Fatal("an empty configuration was treated as resolved-rule evidence")
	}
}

func TestProtectedPlanningReadersRejectConflictingAbsence(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "project-a", SnapshotId: "revision-v1"}
	_, _, err := (modeladapter.Adapter{Scope: scope}).PlanningReaders(modeladapter.PlanningEvidenceProjection{
		Scope:              scope,
		Revision:           pc.PlanningRevision{RevisionKey: scope.SnapshotId},
		AbsentRevisionKeys: []string{scope.SnapshotId},
	})
	if err == nil {
		t.Fatal("the same scoped revision was both present and authoritatively absent")
	}
	otherScope := bc.EvidenceScope{ProjectId: "project-b", SnapshotId: scope.SnapshotId}
	_, _, err = (modeladapter.Adapter{Scope: otherScope}).PlanningReaders(modeladapter.PlanningEvidenceProjection{
		Scope:    scope,
		Revision: pc.PlanningRevision{RevisionKey: scope.SnapshotId},
	})
	if err == nil {
		t.Fatal("a planning projection crossed its authenticated project scope")
	}
}
