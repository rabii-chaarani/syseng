package verification_test

import (
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modelvalue "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestUC05SourceGenerationOwnerDoesNotEmitShadowedGoCall(t *testing.T) {
	caller := dependentUC05Unit("B", "A")
	caller.Declarations[0].Inputs = modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("RunA")}
	reply, _ := uc05RunValidOwner(t, "go-qualified-name-shadowing", "Go",
		[]brokercontracts.SourceGenerationUnit{dependentUC05Unit("A", ""), caller}, nil)
	if !slices.Contains(reply.RemainingImplementation, "Logic/B.go") {
		t.Fatalf("owner treated a shadowed call as implemented: %#v", reply)
	}
	for _, file := range reply.Files {
		if file.Path == "Logic/B.go" && strings.Contains(file.Contents, "return RunA()") {
			t.Fatal("owner emitted a call to a shadowing Go parameter")
		}
	}
}

func TestUC05SourceGenerationOwnerOmitsInvalidGoInitializer(t *testing.T) {
	initializer := dependentUC05Unit("Initializer", "")
	initializer.Declarations[0].QualifiedName = "SysengModel::Logic::Initializer::init"
	reply, _ := uc05RunValidOwner(t, "invalid-go-init-signature", "Go",
		[]brokercontracts.SourceGenerationUnit{initializer, uc05LogicUnit("and")}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || !reply.Incomplete {
		t.Fatalf("owner emitted an invalid Go init signature: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerPrefersExactQualifiedDeclaration(t *testing.T) {
	unit := dependentUC05Unit("Unit", "")
	definition := unit.Declarations[0]
	definition.QualifiedName = unit.QualifiedName + "::Enabled"
	caller := definition
	caller.QualifiedName = unit.QualifiedName + "::Evaluate"
	caller.Inputs = modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("Enabled")}
	target := definition.QualifiedName
	caller.Body = &brokercontracts.SourceExpression{
		Form: brokercontracts.SourceExpressionFormQualifiedReference, TypeIdentity: "ScalarValues::Boolean", Value: &target,
	}
	caller.RequiredDefinitions = modelvalue.List[string]{target}
	unit.Declarations = modelvalue.List[brokercontracts.SourceDeclaration]{definition, caller}
	reply, _ := uc05RunValidOwner(t, "exact-qualified-declaration", "Go", []brokercontracts.SourceGenerationUnit{unit}, nil)
	if !slices.Contains(reply.RemainingImplementation, "Logic/Unit.go") || len(reply.Files) != 1 {
		t.Fatalf("exact qualified call was treated as a local parameter: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerRejectsShadowedPredeclaredName(t *testing.T) {
	unit := dependentUC05Unit("Boolean", "")
	unit.Declarations[0].Inputs = modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("true")}
	reply, _ := uc05RunValidOwner(t, "shadowed-go-literal", "Go",
		[]brokercontracts.SourceGenerationUnit{unit, uc05LogicUnit("and")}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || !reply.Incomplete {
		t.Fatalf("owner emitted Boolean code with a shadowed literal: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerUsesOrdinaryGoFileNames(t *testing.T) {
	reply, _ := uc05RunValidOwner(t, "portable-go-filenames", "Go", []brokercontracts.SourceGenerationUnit{
		dependentUC05Unit("Gate_test", ""), dependentUC05Unit("_Hidden", ""), dependentUC05Unit("Other_linux", ""), dependentUC05Unit("CON", ""),
	}, nil)
	want := []string{"Logic/Gate_test_generated.go", "Logic/Other_linux_generated.go", "Logic/generated_CON.go", "Logic/generated_Hidden.go"}
	if !slices.Equal(reply.ReturnedFiles, want) {
		t.Fatalf("source paths = %q, want %q", reply.ReturnedFiles, want)
	}
}

func TestUC05SourceGenerationOwnerDoesNotConflictWithSiblingGoDeclaration(t *testing.T) {
	sibling := dependentUC05Unit("Sibling", "")
	sibling.QualifiedName = "SysengModel::Client::Sibling"
	sibling.OwningNamespaces = modelvalue.List[string]{"Client"}
	sibling.Declarations[0].QualifiedName = sibling.QualifiedName + "::logic"
	reply, _ := uc05RunValidOwner(t, "same-package-import-shadow", "Go",
		[]brokercontracts.SourceGenerationUnit{sibling, uc05LogicUnit("and"), uc05ClientUnit()}, []string{"Client", "Logic"})
	if !slices.Contains(reply.RemainingImplementation, "Client/Use.go") || len(reply.Files) != 3 {
		t.Fatalf("owner did not preserve a stub when a sibling shadows the package import: %#v", reply)
	}
	for _, file := range reply.Files {
		if file.Path == "Client/Use.go" && strings.Contains(file.Contents, "import ") {
			t.Fatal("owner emitted an import that conflicts with the sibling declaration")
		}
	}
}

func TestUC05SourceGenerationOwnerOmitsNonportablePackageLocations(t *testing.T) {
	units := []brokercontracts.SourceGenerationUnit{uc05LogicUnit("and")}
	for _, namespace := range []string{"Métrica", "vendor", "_Ignored", "CON", "Documentation", "Range"} {
		unit := dependentUC05Unit("Separate", "")
		unit.QualifiedName = namespace + "::Separate"
		unit.OwningNamespaces = modelvalue.List[string]{namespace}
		unit.Declarations[0].QualifiedName = unit.QualifiedName + "::RunSeparate"
		units = append(units, unit)
	}
	reply, _ := uc05RunValidOwner(t, "nonportable-go-directories", "Go", units, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || len(reply.AffectedParts) != 6 || !reply.Incomplete {
		t.Fatalf("Go generation did not isolate nonportable package locations: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerOmitsCaseAliasedDirectories(t *testing.T) {
	upper := dependentUC05Unit("One", "")
	upper.QualifiedName = "SysengModel::Foo::Nested::One"
	upper.OwningNamespaces = modelvalue.List[string]{"Foo", "Nested"}
	upper.Declarations[0].QualifiedName = upper.QualifiedName + "::RunOne"
	lower := dependentUC05Unit("Two", "")
	lower.QualifiedName = "SysengModel::foo::Other::Two"
	lower.OwningNamespaces = modelvalue.List[string]{"foo", "Other"}
	lower.Declarations[0].QualifiedName = lower.QualifiedName + "::RunTwo"
	reply, _ := uc05RunValidOwner(t, "case-aliased-go-directories", "Go",
		[]brokercontracts.SourceGenerationUnit{upper, lower, uc05LogicUnit("and")}, nil)
	if len(reply.Files) != 1 || reply.Files[0].Path != "Logic/Gate.go" || len(reply.AffectedParts) != 2 || !reply.Incomplete {
		t.Fatalf("owner emitted paths under case-aliased package directories: %#v", reply)
	}
}

func TestUC05SourceGenerationOwnerDoesNotResolveUnavailableDeclarationAsParameter(t *testing.T) {
	unit := dependentUC05Unit("Unit", "")
	missing := unit.Declarations[0]
	missing.QualifiedName = unit.QualifiedName + "::Enabled"
	missing.Inputs = modelvalue.List[brokercontracts.SourceParameter]{{Name: "input", TypeIdentity: "Model::Unsupported"}}
	caller := unit.Declarations[0]
	caller.QualifiedName = unit.QualifiedName + "::Evaluate"
	caller.Inputs = modelvalue.List[brokercontracts.SourceParameter]{uc05BooleanParameter("Enabled")}
	target := missing.QualifiedName
	caller.Body = &brokercontracts.SourceExpression{
		Form: brokercontracts.SourceExpressionFormQualifiedReference, TypeIdentity: "ScalarValues::Boolean", Value: &target,
	}
	unit.Declarations = modelvalue.List[brokercontracts.SourceDeclaration]{missing, caller}
	reply, _ := uc05RunValidOwner(t, "unsupported-qualified-not-alias", "Go", []brokercontracts.SourceGenerationUnit{unit}, nil)
	if len(reply.Files) != 1 || strings.Contains(reply.Files[0].Contents, "return Enabled") ||
		!slices.Contains(reply.RemainingImplementation, "Logic/Unit.go") {
		t.Fatalf("owner gave an unavailable declaration the meaning of a local parameter: %#v", reply)
	}
}
