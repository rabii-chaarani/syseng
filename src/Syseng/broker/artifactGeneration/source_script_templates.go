package artifactgeneration

import (
	"bytes"
	"text/template"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceScriptExtensions(language string) (string, string) {
	if language == "JavaScript" {
		return ".mjs", ".mjs"
	}
	return ".ts", ".js"
}

func sourceScriptRenderTemplate(target *template.Template, value any) (string, error) {
	var output bytes.Buffer
	if err := target.Execute(&output, value); err != nil {
		return "", err
	}
	return output.String(), nil
}

func sourceScriptFiles(unit *sourcePortableUnit, language, source, compiled string, functions []sourceScriptFunction) ([]brokercontracts.SourceFile, error) {
	if language == "TypeScript" {
		return []brokercontracts.SourceFile{{Path: unit.outputPath(".ts"), Contents: source}}, nil
	}
	declarations, err := sourceScriptRenderTemplate(sourceScriptDeclarationTemplate, functions)
	if err != nil {
		return nil, err
	}
	return []brokercontracts.SourceFile{
		{Path: unit.outputPath(".d.mts"), Contents: declarations},
		{Path: unit.outputPath(".mjs"), Contents: compiled},
	}, nil
}
