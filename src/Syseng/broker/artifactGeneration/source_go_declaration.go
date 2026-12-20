package artifactgeneration

import (
	"fmt"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoIndexDeclaration(plan *sourceGoPlan, unit *sourceGoUnit, evidence brokercontracts.SourceDeclaration, names map[string]*sourceGoDeclaration) error {
	name, ok := sourceGoDeclarationName(unit.evidence.QualifiedName, evidence.QualifiedName)
	if !ok {
		return fmt.Errorf("ambiguous Go declaration %q in %s", evidence.QualifiedName, unit.evidence.QualifiedName)
	}
	if _, exists := plan.symbols[evidence.QualifiedName]; exists {
		return fmt.Errorf("duplicate Go declaration %q", evidence.QualifiedName)
	}
	// An unavailable exact declaration still takes precedence over local aliases.
	plan.symbols[evidence.QualifiedName] = nil
	declaration := &sourceGoDeclaration{evidence: evidence, unit: unit, name: name}
	if !sourceGoSignature(declaration) {
		unit.complete = false
		unit.missing = append(unit.missing, "unsupported Go signature: "+evidence.QualifiedName)
		return nil
	}
	sourceGoRecordPackageSymbol(unit, declaration, names)
	unit.declarations = append(unit.declarations, declaration)
	plan.symbols[evidence.QualifiedName] = declaration
	return nil
}
