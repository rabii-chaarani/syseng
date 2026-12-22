package modeladapter_test

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	identity "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"slices"
	"testing"
)

func TestMilestone5ReviewProjection(t *testing.T) {
	root := writeEvidenceFixture(t, map[string]string{
		"model/system.sysml": `package System {
 part def Controller;
 port def Commands;
 concern Safety;
 requirement Safe;
 constraint Limit;
 dependency from Controller to Safe;
 dependency from Commands to External::Reachable;
 }`,
		"model/other.sysml": `package External { requirement Reachable; requirement Hidden; part def Unrelated; }`,
	})
	scope := bc.EvidenceScope{ProjectId: "plant", SnapshotId: "v1"}
	call := bc.ModelEvidenceCall{Scope: scope, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, ModelEntry: "model/system.sysml", Operation: bc.ModelEvidenceOperationInspectDesignReview}
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
	if r := runEvidenceCall(t, root, scope, call); r.DesignReview != nil || r.Blocker == nil {
		t.Fatal("disabled review returned evidence")
	}
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	result := runEvidenceCall(t, root, scope, call)
	if result.Blocker != nil {
		t.Fatal(*result.Blocker)
	}
	if result.DesignReview == nil || result.DesignReview.ModelEntry != call.ModelEntry || result.Exchange == nil || *result.Exchange != *call.Exchange {
		t.Fatal("missing receipt")
	}
	m := result.DesignReview.Selected.Resolved
	if !slices.Equal(m.Architecture, []string{"System::Controller"}) || !slices.Equal(m.Interfaces, []string{"System::Commands"}) || !slices.Equal(m.Needs, []string{"System::Safety"}) || !slices.Equal(m.Constraints, []string{"System::Limit"}) || !slices.Equal(m.Requirements, []string{"External::Reachable", "System::Safe"}) || !slices.Equal(m.EstablishedLinks, []string{"System::Commands -> External::Reachable", "System::Controller -> System::Safe"}) {
		t.Fatalf("wrong review scope %+v", m)
	}
}

func TestMilestone5ReviewExpectations(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	for _, duplicate := range []bool{false, true} {
		decl := `metadata SysengUC07ReviewEvidenceInterface::ReviewExpectations { :>> expectedDesign = ("System::Controller","System::Missing"); :>> expectedLinks = (); }`
		if duplicate {
			decl += decl
		}
		root := writeEvidenceFixture(t, map[string]string{
			"model/system.sysml": "package System {" + decl + " part Controller; requirement Safe; satisfy Safe by Controller; }",
			"model/meta.sysml":   `package SysengUC07ReviewEvidenceInterface { private import ScalarValues::*; metadata def ReviewExpectations { attribute expectedDesign : String[*] ordered; attribute expectedLinks : String[*] ordered; } }`,
		})
		scope := bc.EvidenceScope{ProjectId: "plant", SnapshotId: "v1"}
		r := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, ModelEntry: "model/system.sysml", Operation: bc.ModelEvidenceOperationInspectDesignReview})
		if duplicate {
			if r.Blocker == nil || r.DesignReview != nil {
				t.Fatal("duplicate accepted")
			}
			continue
		}
		if r.Blocker != nil {
			t.Fatal(*r.Blocker)
		}
		if r.DesignReview == nil || !slices.Equal(r.DesignReview.Selected.ExpectedDesign, []string{"System::Controller", "System::Missing"}) || !slices.Equal(r.DesignReview.Selected.Resolved.EstablishedLinks, []string{"System::Controller -> System::Safe"}) {
			t.Fatalf("missing review facts %+v", r.DesignReview)
		}
	}
}

func TestMilestone5ReviewSelection(t *testing.T) {
	scope := bc.EvidenceScope{ProjectId: "p", SnapshotId: "s"}
	a := modeladapter.Adapter{Scope: scope, SnapshotRoot: modelSelectionSnapshot(t)}
	c := modelSelectionCall(scope, identity.CallerRoleEngineer)
	c.ModelEntry = "model/system_model.sysml"
	c.Operation = bc.ModelEvidenceOperationInspectDesignReview
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
	assertSelectionBlocked(t, resolveModelSelection(t, a, c), c.Exchange)
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	if r := resolveModelSelection(t, a, c); r.Bound == nil || r.Bound.Scope != scope || r.Bound.ModelEntry != c.ModelEntry {
		t.Fatal(r)
	}
	c.Caller.Role = identity.CallerRoleAgent
	assertSelectionBlocked(t, resolveModelSelection(t, a, c), c.Exchange)
}

func TestMilestone5ReviewAssembly(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	root := writeEvidenceFixture(t, map[string]string{
		"model/entry.sysml":    "package Entry { public import Design; public import Criteria; private import Hidden; }",
		"model/packages.sysml": "package Design { part def Pump; port def Flow; dependency from Pump to Criteria::Safe; } package Criteria { requirement Safe; } package Other { part def Extra; } package Hidden { port def PrivatePort; }",
	})
	scope := bc.EvidenceScope{ProjectId: "plant", SnapshotId: "v1"}
	r := runEvidenceCall(t, root, scope, bc.ModelEvidenceCall{Scope: scope, Exchange: &bc.EvidenceExchange{InvocationId: "i", RequestId: "r"}, ModelEntry: "model/entry.sysml", Operation: bc.ModelEvidenceOperationInspectDesignReview})
	if r.DesignReview == nil {
		t.Fatal(r.Blocker)
	}
	m := r.DesignReview.Selected.Resolved
	if !slices.Equal(m.Architecture, []string{"Design::Pump"}) || !slices.Equal(m.Interfaces, []string{"Design::Flow"}) || !slices.Equal(m.Requirements, []string{"Criteria::Safe"}) || !slices.Equal(m.EstablishedLinks, []string{"Design::Pump -> Criteria::Safe"}) {
		t.Fatalf("assembly: %+v", m)
	}
}
