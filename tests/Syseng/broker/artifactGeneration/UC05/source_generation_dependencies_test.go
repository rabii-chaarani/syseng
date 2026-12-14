package verification_test

import (
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC05SourceGenerationOwnerOmitsTransitivelyBlockedOutput(t *testing.T) {
	a := dependentUC05Unit("A", "B")
	b := dependentUC05Unit("B", "C")
	c := dependentUC05Unit("C", "")
	c.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::Missing"}

	reply, _ := uc05RunValidOwner(t, "blocked-dependency-chain", "Go",
		[]brokercontracts.SourceGenerationUnit{a, b, c, uc05LogicUnit("and")}, nil)
	if !reply.Incomplete || len(reply.AffectedParts) != 3 || len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" {
		t.Fatalf("transitively blocked files escaped assessment: %#v", reply)
	}
}

func dependentUC05Unit(unit, target string) brokercontracts.SourceGenerationUnit {
	name := "SysengModel::Logic::" + unit
	value := "true"
	body := &brokercontracts.SourceExpression{
		Form: brokercontracts.SourceExpressionFormLiteral, Value: &value, TypeIdentity: "ScalarValues::Boolean",
	}
	decl := brokercontracts.SourceDeclaration{
		QualifiedName: name + "::Run" + unit, Kind: "ActionDefinition", Body: body,
		Outputs: modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("result")},
	}
	if target != "" {
		reference := "SysengModel::Logic::" + target + "::Run" + target
		body.Form = brokercontracts.SourceExpressionFormQualifiedReference
		body.Value = &reference
		decl.RequiredDefinitions = modelvalue.List[string]{reference}
	}
	return brokercontracts.SourceGenerationUnit{
		QualifiedName: name, OwningNamespaces: modelvalue.List[string]{"Logic"},
		Declarations: modelvalue.List[brokercontracts.SourceDeclaration]{decl},
	}
}

func TestUC05SourceGenerationOwnerOmitsGoImportCycle(t *testing.T) {
	logic := uc05LogicUnit("and")
	client := uc05ClientUnit()
	call := client.Declarations[0].QualifiedName
	logic.Declarations[0].Body = &brokercontracts.SourceExpression{
		Form:         brokercontracts.SourceExpressionFormQualifiedReference,
		Value:        &call,
		TypeIdentity: "ScalarValues::Boolean",
		Operands: modelvalue.List[brokercontracts.SourceExpression]{
			uc05Reference("SysengModel::Logic::Gate::left"),
			uc05Reference("SysengModel::Logic::Gate::right"),
		},
	}
	logic.Declarations[0].RequiredDefinitions = modelvalue.List[string]{call}
	support := dependentUC05Unit("Standalone", "")
	reply, _ := uc05RunValidOwner(t, "go-import-cycle", "Go",
		[]brokercontracts.SourceGenerationUnit{logic, client, support}, []string{"Client", "Logic"})
	if !reply.Incomplete || len(reply.AffectedParts) != 2 || len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Standalone.go" {
		t.Fatalf("Go import cycle escaped assessment: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerRetainsVerifiedStubWithMissingDependency(t *testing.T) {
	stub := uc05LogicUnit("and")
	stub.Declarations[0].Body = nil
	stub.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingImplementation"}
	reply, _ := uc05RunValidOwner(t, "stub-with-dependency-gap", "Go", []brokercontracts.SourceGenerationUnit{stub}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || len(reply.RemainingImplementation) != 1 ||
		reply.RemainingImplementation[0] != "Logic/Gate.go" {
		t.Fatalf("source generation lost a verified declaration stub: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerAcceptsStandaloneCalculationDefinition(t *testing.T) {
	unit := uc05LogicUnit("and")
	unit.QualifiedName = "Logic::Ready"
	unit.Declarations[0].QualifiedName = "Logic::Ready"
	unit.Declarations[0].Kind = "CalculationDefinition"
	unit.Declarations[0].Body.Operands = modelvalue.List[brokercontracts.SourceExpression]{
		uc05Reference("Logic::Ready::left"),
		uc05Reference("Logic::Ready::right"),
	}
	reply, _ := uc05RunValidOwner(t, "direct-calculation-definition", "Go", []brokercontracts.SourceGenerationUnit{unit}, nil)
	want := brokercontracts.SourceFile{
		Path:     "Logic/Ready.go",
		Contents: "package logic\n\nfunc Ready(left bool, right bool) bool {\n\treturn left && right\n}\n",
	}
	if len(reply.Files) != 1 || reply.Files[0] != want {
		t.Fatalf("standalone calculation output = %#v, want %#v", reply.Files, want)
	}
}

func TestUC05SourceGenerationOwnerReportsAllBlockedDeclaredDependencies(t *testing.T) {
	a := dependentUC05Unit("A", "")
	b := dependentUC05Unit("B", "")
	c := dependentUC05Unit("C", "")
	b.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingB"}
	c.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingC"}
	a.Declarations[0].RequiredDefinitions = modelvalue.List[string]{c.Declarations[0].QualifiedName, b.Declarations[0].QualifiedName}
	reply, _ := uc05RunValidOwner(t, "blocked-declared-dependencies", "Go",
		[]brokercontracts.SourceGenerationUnit{a, c, b, uc05LogicUnit("and")}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" {
		t.Fatalf("owner ignored a blocked explicit requirement: %#v", reply)
	}
	for _, target := range a.Declarations[0].RequiredDefinitions {
		if !slices.Contains(reply.UnresolvedDependencies, "required declaration is blocked: "+target) {
			t.Fatalf("owner omitted the blocked declaration %s from %#v", target, reply)
		}
	}
}

func TestUC05SourceGenerationOwnerRetainsSupportedDeclarationInMixedUnit(t *testing.T) {
	unit := dependentUC05Unit("Mixed", "")
	unsupported := unit.Declarations[0]
	unsupported.QualifiedName = unit.QualifiedName + "::Unknown"
	unsupported.Inputs = modelvalue.List[brokercontracts.SourceParameter]{{Name: "input", TypeIdentity: "Unresolved::Custom"}}
	unit.Declarations = append(unit.Declarations, unsupported)
	reply, _ := uc05RunValidOwner(t, "mixed-same-file", "Go", []brokercontracts.SourceGenerationUnit{unit}, nil)
	if len(reply.Files) != 1 || !strings.Contains(reply.Files[0].Contents, "func RunMixed() bool") ||
		strings.Contains(reply.Files[0].Contents, "func Unknown") || !slices.Contains(reply.RemainingImplementation, "Logic/Mixed.go") {
		t.Fatalf("owner omitted supported work in a mixed unit: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerKeepsIndependentFunctionWhenSiblingDependencyIsBlocked(t *testing.T) {
	mixed := dependentUC05Unit("Mixed", "Blocked")
	blocked := dependentUC05Unit("Blocked", "")
	blocked.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingImplementation"}
	independent := dependentUC05Unit("Mixed", "").Declarations[0]
	independent.QualifiedName = mixed.QualifiedName + "::Independent"
	mixed.Declarations = append(mixed.Declarations, independent)
	reply, _ := uc05RunValidOwner(t, "mixed-file-blocked-dependency", "Go", []brokercontracts.SourceGenerationUnit{mixed, blocked}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Mixed.go" ||
		!strings.Contains(reply.Files[0].Contents, "func Independent() bool") ||
		strings.Contains(reply.Files[0].Contents, "return RunBlocked()") ||
		!slices.Contains(reply.RemainingImplementation, "Logic/Mixed.go") {
		t.Fatalf("independent work was discarded or still refers to the omitted function: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerReportsDeclaredDependenciesOfAlreadyBlockedPart(t *testing.T) {
	a := dependentUC05Unit("A", "")
	b := dependentUC05Unit("B", "")
	a.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingA"}
	b.UnresolvedDependencies = modelvalue.List[string]{"SysengModel::MissingB"}
	a.Declarations[0].RequiredDefinitions = modelvalue.List[string]{b.Declarations[0].QualifiedName}
	reply, _ := uc05RunValidOwner(t, "already-blocked-declared-dependency", "Go", []brokercontracts.SourceGenerationUnit{a, b}, nil)
	if !slices.Contains(reply.UnresolvedDependencies, "required declaration is blocked: "+b.Declarations[0].QualifiedName) {
		t.Fatalf("declared dependency missing from blocked result: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerDoesNotInheritUnrelatedCalleeFileGap(t *testing.T) {
	target := dependentUC05Unit("Target", "")
	unsupported := target.Declarations[0]
	unsupported.QualifiedName = target.QualifiedName + "::Custom"
	unsupported.Inputs = modelvalue.List[brokercontracts.SourceParameter]{{Name: "input", TypeIdentity: "Unresolved::Custom"}}
	target.Declarations = append(target.Declarations, unsupported)
	consumer := dependentUC05Unit("Consumer", "Target")

	reply, _ := uc05RunValidOwner(t, "complete-callee-in-mixed-file", "Go", []brokercontracts.SourceGenerationUnit{consumer, target}, nil)
	if len(reply.Files) != 2 || reply.Files[0].Path != "Logic/Consumer.go" ||
		!strings.Contains(reply.Files[0].Contents, "return RunTarget()") ||
		!slices.Equal(reply.RemainingImplementation, []string{"Logic/Target.go"}) {
		t.Fatalf("owner propagated unrelated work across declarations: %#v", reply)
	}
}
