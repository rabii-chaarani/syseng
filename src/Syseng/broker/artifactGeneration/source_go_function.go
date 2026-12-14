package artifactgeneration

import (
	"bytes"
	"go/format"
	"go/token"
	"strings"
)

type sourceGoTemplateDeclaration struct {
	Name       string
	Parameters string
	Result     string
	Return     string
}

func sourceGoTemplateDeclarations(unit *sourceGoUnit) ([]sourceGoTemplateDeclaration, error) {
	model := make([]sourceGoTemplateDeclaration, 0, len(unit.declarations))
	for _, declaration := range unit.declarations {
		d, err := sourceGoTemplateFunction(declaration)
		if err != nil {
			return nil, err
		}
		model = append(model, d)
	}
	return model, nil
}

func sourceGoTemplateFunction(declaration *sourceGoDeclaration) (sourceGoTemplateDeclaration, error) {
	parameters := make([]string, 0, len(declaration.inputs))
	for _, input := range declaration.inputs {
		parameters = append(parameters, input.name+" "+input.goType)
	}
	data := sourceGoTemplateDeclaration{Name: declaration.name, Parameters: strings.Join(parameters, ", ")}
	if declaration.output == nil {
		return data, nil
	}
	data.Result = declaration.output.goType
	result := declaration.body
	if !declaration.bodyReady {
		result = sourceGoZero(data.Result)
	}
	var expression bytes.Buffer
	err := format.Node(&expression, token.NewFileSet(), result)
	data.Return = expression.String()
	return data, err
}
