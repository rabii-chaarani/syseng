package artifactgeneration

import "fmt"

func sourceScriptArguments(operands []*sourcePortableExpression, inputs []sourcePortableParameter, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) ([]string, error) {
	arguments := make([]string, 0, len(operands))
	for index, operand := range operands {
		if operand.typeIdentity != inputs[index].typeIdentity {
			return nil, fmt.Errorf("script call argument type does not match %s", inputs[index].name)
		}
		value, err := sourceScriptExpression(operand, unit, caller, importedNames)
		if err != nil {
			return nil, err
		}
		arguments = append(arguments, value)
	}
	return arguments, nil
}
