package modeladapter

import (
	"fmt"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func declarationOnlyIncompatibility(projector *sourceGenerationProjector, model *scenarioAPIModel, definition apiElement, exists bool, unit *contracts.SourceGenerationUnit) string {
	name := unit.QualifiedName
	if !exists {
		return fmt.Sprintf("OpenSysML declaration evidence is unavailable for %s", name)
	}
	if definition.Type == "ActionDefinition" {
		return fmt.Sprintf("ActionDefinition is imperative and cannot be emitted as a declaration-only contract: %s", name)
	}
	if definition.Type != "CalculationDefinition" {
		return fmt.Sprintf("unit kind is not a supported declaration definition: %s (%s)", name, definition.Type)
	}
	if definition.IsAbstract == nil {
		return fmt.Sprintf("OpenSysML omitted explicit abstraction evidence for %s", name)
	}
	if !*definition.IsAbstract {
		return fmt.Sprintf("unit is not explicitly abstract: %s", name)
	}
	if definition.Body != nil || hasProjectedBody(unit) || hasExecutableModelEvidence(projector, model, definition) {
		return fmt.Sprintf("unit contains unprojected executable or behavior-bearing evidence: %s", name)
	}
	return ""
}
