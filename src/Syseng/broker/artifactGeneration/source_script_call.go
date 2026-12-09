package artifactgeneration

import (
	"fmt"
	"strings"
)

func sourceScriptCallExpression(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	target, err := sourceScriptCallTarget(expression)
	if err != nil {
		return "", err
	}
	name, err := sourceScriptCallName(target, unit, caller, importedNames)
	if err != nil {
		return "", err
	}
	arguments, err := sourceScriptArguments(expression.operands, target.inputs, unit, caller, importedNames)
	if err != nil {
		return "", err
	}
	return name + "(" + strings.Join(arguments, ", ") + ")", nil
}

func sourceScriptCallTarget(expression *sourcePortableExpression) (*sourcePortableDeclaration, error) {
	target := expression.reference
	if target == nil || target.output == nil || target.output.typeIdentity != expression.typeIdentity || len(expression.operands) != len(target.inputs) {
		return nil, fmt.Errorf("invalid script call reference")
	}
	return target, nil
}
