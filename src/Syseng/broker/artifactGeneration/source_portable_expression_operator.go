package artifactgeneration

import (
	"fmt"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableCompileOperator(evidence brokercontracts.SourceExpression, unit *sourcePortableUnit, declaration *sourcePortableDeclaration, plan *sourcePortablePlan, refs map[string]*sourcePortableDeclaration) (*sourcePortableExpression, error) {
	if evidence.Value == nil || evidence.TypeIdentity != "ScalarValues::Boolean" {
		return nil, fmt.Errorf("Boolean model operator is malformed")
	}
	arity, supported := sourcePortableOperatorArity(*evidence.Value)
	if !supported {
		return nil, fmt.Errorf("unsupported Boolean model operator %s", *evidence.Value)
	}
	if len(evidence.Operands) != arity {
		return nil, fmt.Errorf("Boolean model operator has the wrong operand count")
	}
	operands, err := sourcePortableCompileBooleanOperands(evidence.Operands, unit, declaration, plan, refs)
	if err != nil {
		return nil, err
	}
	return &sourcePortableExpression{form: evidence.Form, typeIdentity: evidence.TypeIdentity, value: *evidence.Value, operands: operands}, nil
}
