package artifactgeneration

import "fmt"

func sourceRustRenderDeclaration(declaration *sourcePortableDeclaration) (sourceRustTemplateDeclaration, error) {
	compiled := sourceRustTemplateDeclaration{Name: declaration.name}
	parameters, err := sourceRustRenderParameters(declaration.inputs)
	if err != nil {
		return sourceRustTemplateDeclaration{}, err
	}
	compiled.Parameters = parameters
	if declaration.output == nil {
		compiled.Body = "unimplemented!()"
		return compiled, nil
	}
	result, ok := sourceRustType(declaration.output.typeIdentity)
	if !ok {
		return sourceRustTemplateDeclaration{}, fmt.Errorf("unsupported result type %s", declaration.output.typeIdentity)
	}
	compiled.Result = result
	if !declaration.bodyReady {
		compiled.Body = "unimplemented!()"
		return compiled, nil
	}
	body, err := sourceRustExpression(declaration.body)
	if err != nil {
		return sourceRustTemplateDeclaration{}, err
	}
	compiled.Body = body
	return compiled, nil
}

func sourceRustRenderParameters(inputs []sourcePortableParameter) ([]sourceRustTemplateParameter, error) {
	parameters := make([]sourceRustTemplateParameter, 0, len(inputs))
	for _, parameter := range inputs {
		parameterType, ok := sourceRustType(parameter.typeIdentity)
		if !ok {
			return nil, fmt.Errorf("unsupported signature type %s", parameter.typeIdentity)
		}
		parameters = append(parameters, sourceRustTemplateParameter{Name: parameter.name, Type: parameterType})
	}
	return parameters, nil
}
