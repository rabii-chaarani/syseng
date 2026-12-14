package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableCompileBooleanOperands(evidence []brokercontracts.SourceExpression, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) ([]*sourcePortableExpression, error) {
	operands := make([]*sourcePortableExpression, 0, len(evidence))
	for _, operand := range evidence {
		compiled, err := sourcePortableCompileExpression(operand, unit, declaration, plan, refs)
		if err != nil {
			return nil, err
		}
		if compiled.typeIdentity != "ScalarValues::Boolean" {
			return nil, fmt.Errorf("Boolean model operator operand has the wrong type")
		}
		operands = append(operands, compiled)
	}
	return operands, nil
}
