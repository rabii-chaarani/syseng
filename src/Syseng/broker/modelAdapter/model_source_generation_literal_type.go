package modeladapter

import "fmt"

var sourceLiteralScalars = map[string]string{
	"LiteralBoolean":  "Boolean",
	"LiteralInteger":  "Integer",
	"LiteralRational": "Real",
	"LiteralString":   "String",
}

func (p *sourceGenerationProjector) literalScalar(element apiElement) (string, error) {
	scalar, supported := sourceLiteralScalars[element.Type]
	if !supported {
		return "", fmt.Errorf("unsupported OpenSysML expression type %s", element.Type)
	}
	evaluationName := "Performances::" + element.Type + "Evaluation"
	if len(element.Output) != 1 ||
		!p.isLibraryReference(apiReferenceID(element.TypedBy), evaluationName) ||
		!p.isLibraryReference(element.Output[0].ID, evaluationName+"::result") {
		return "", fmt.Errorf("%s has no matching OpenSysML evaluation and result", element.Type)
	}
	return scalar, nil
}

func (p *sourceGenerationProjector) isLibraryReference(id, name string) bool {
	element := p.model.byID[id]
	return element.IsLibraryElement && element.QualifiedName == name
}
