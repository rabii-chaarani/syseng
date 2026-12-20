package artifactgeneration

import (
	"bytes"
	_ "embed"
	"fmt"
	"text/template"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

//go:embed source_rust_file.rstmpl
var sourceRustFileTemplate string

var sourceRustFile = template.Must(template.New("Rust source file").Parse(sourceRustFileTemplate))

type sourceRustTemplateInput struct {
	Declarations []sourceRustTemplateDeclaration
}

type sourceRustTemplateDeclaration struct {
	Name       string
	Parameters []sourceRustTemplateParameter
	Result     string
	Body       string
}

type sourceRustTemplateParameter struct {
	Name string
	Type string
}

func sourceRustRenderUnit(unit *sourcePortableUnit) (agcontracts.PartEvidence, *brokercontracts.SourceFile, error) {
	part := agcontracts.PartEvidence{
		PartName:                          unit.evidence.QualifiedName,
		BehaviourAndDependenciesSpecified: unit.complete && !unit.blocked,
		MissingDependencies:               sourcePortableSortedUnique(unit.missing),
	}
	if unit.blocked {
		return part, nil, nil
	}
	path := unit.outputPath(".rs")
	contents, err := sourceRustRender(unit)
	if err != nil {
		return agcontracts.PartEvidence{}, nil, fmt.Errorf("render Rust source for %s: %w", unit.evidence.QualifiedName, err)
	}
	file := &brokercontracts.SourceFile{Path: path, Contents: string(contents)}
	if part.BehaviourAndDependenciesSpecified {
		part.FullFileKeys = []string{path}
	} else {
		part.FallbackFileKeys = []string{path}
	}
	return part, file, nil
}

func sourceRustRender(unit *sourcePortableUnit) ([]byte, error) {
	input := sourceRustTemplateInput{Declarations: make([]sourceRustTemplateDeclaration, 0, len(unit.declarations))}
	for _, declaration := range unit.declarations {
		compiled, err := sourceRustRenderDeclaration(declaration)
		if err != nil {
			return nil, err
		}
		input.Declarations = append(input.Declarations, compiled)
	}
	var output bytes.Buffer
	if err := sourceRustFile.Execute(&output, input); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}
