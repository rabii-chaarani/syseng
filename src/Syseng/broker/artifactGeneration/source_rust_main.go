package artifactgeneration

import (
	_ "embed"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const sourceRustMainPath = "main.rs"

//go:embed source_rust_main.rstmpl
var sourceRustMainContents string

func isVerifiedRustMain(unit brokercontracts.SourceGenerationUnit) bool {
	if unit.QualifiedName == "" || len(unit.OwningNamespaces) != 0 || len(unit.Declarations) != 1 ||
		len(unit.UnresolvedDependencies)+len(unit.Gaps) != 0 {
		return false
	}
	action := unit.Declarations[0]
	return action.Kind == "ActionDefinition" && action.QualifiedName == unit.QualifiedName+"::main" &&
		len(action.Inputs)+len(action.Outputs) == 0 && action.Body == nil && len(action.RequiredDefinitions) == 0
}

func sourceRustMainFiles() []brokercontracts.SourceFile {
	return []brokercontracts.SourceFile{{Path: sourceRustMainPath, Contents: sourceRustMainContents}}
}
