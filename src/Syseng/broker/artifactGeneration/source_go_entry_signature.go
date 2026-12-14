package artifactgeneration

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func supportedGoEntrySignature(declaration *sourceGoDeclaration) bool {
	switch {
	case declaration.name == "init":
	case declaration.name == "main" && declaration.unit.packageName == "main":
	default:
		return true
	}
	return len(declaration.evidence.Inputs) == 0 && len(declaration.evidence.Outputs) == 0
}

func requiredGoScalar(parameter brokercontracts.SourceParameter) bool {
	return parameter.Lower == 1 && parameter.Upper != nil && *parameter.Upper == 1
}
