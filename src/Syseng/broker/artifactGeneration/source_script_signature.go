package artifactgeneration

import (
	"fmt"
	"strings"
)

func sourceScriptSignature(declaration *sourcePortableDeclaration) (sourceScriptFunction, error) {
	if !sourceScriptIdentifier(declaration.name) {
		return sourceScriptFunction{}, fmt.Errorf("unsupported script declaration name %q", declaration.name)
	}
	parameters := make([]string, 0, len(declaration.inputs))
	for _, input := range declaration.inputs {
		typeName, ok := sourceScriptType(input.typeIdentity)
		if !sourceScriptIdentifier(input.name) || !ok {
			return sourceScriptFunction{}, fmt.Errorf("unsupported script parameter in %s", declaration.evidence.QualifiedName)
		}
		parameters = append(parameters, input.name+": "+typeName)
	}
	result := "void"
	if declaration.output != nil {
		var ok bool
		result, ok = sourceScriptType(declaration.output.typeIdentity)
		if !ok {
			return sourceScriptFunction{}, fmt.Errorf("unsupported script result type %q in %s", declaration.output.typeIdentity, declaration.evidence.QualifiedName)
		}
	}
	return sourceScriptFunction{Name: declaration.name, Parameters: strings.Join(parameters, ", "), Result: result}, nil
}
