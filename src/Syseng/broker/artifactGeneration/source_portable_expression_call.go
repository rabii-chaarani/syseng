package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableCompileCall(evidence brokercontracts.SourceExpression, target *sourcePortableDeclaration, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) (*sourcePortableExpression, error) {
	if target == nil {
		return nil, fmt.Errorf("unavailable qualified definition %s", *evidence.Value)
	}
	if target.output == nil || target.output.typeIdentity != evidence.TypeIdentity || len(evidence.Operands) != len(target.inputs) {
		return nil, fmt.Errorf("source call signature does not match %s", target.evidence.QualifiedName)
	}
	operands, err := sourcePortableCompileCallOperands(evidence.Operands, target, unit, declaration, plan, refs)
	if err != nil {
		return nil, err
	}
	refs[target.evidence.QualifiedName] = target
	return &sourcePortableExpression{form: evidence.Form, typeIdentity: evidence.TypeIdentity, operands: operands, reference: target}, nil
}

func sourcePortableCompileCallOperands(evidence []brokercontracts.SourceExpression, target *sourcePortableDeclaration, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) ([]*sourcePortableExpression, error) {
	operands := make([]*sourcePortableExpression, 0, len(evidence))
	for index, operand := range evidence {
		compiled, err := sourcePortableCompileExpression(operand, unit, declaration, plan, refs)
		if err != nil {
			return nil, err
		}
		if compiled.typeIdentity != target.inputs[index].typeIdentity {
			return nil, fmt.Errorf("source call operand type does not match %s", target.evidence.QualifiedName)
		}
		operands = append(operands, compiled)
	}
	return operands, nil
}
