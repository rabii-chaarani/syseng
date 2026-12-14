package artifactgeneration

import (
	_ "embed"
	"text/template"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

//go:embed source_script_file.tmpl
var sourceScriptFileSource string

//go:embed source_script_declarations.tmpl
var sourceScriptDeclarationsSource string

var (
	sourceScriptFileTemplate        = template.Must(template.New("script source").Parse(sourceScriptFileSource))
	sourceScriptDeclarationTemplate = template.Must(template.New("script declarations").Parse(sourceScriptDeclarationsSource))
)

type sourceScriptFunction struct {
	Name       string
	Parameters string
	Result     string
	Statement  string
}

type sourceScriptTemplateInput struct {
	Imports      []sourceScriptImport
	Declarations []sourceScriptFunction
}

type sourceScriptUnitOutput struct {
	files    []brokercontracts.SourceFile
	missing  []string
	complete bool
}

func sourceScriptRenderUnit(unit *sourcePortableUnit, language string) (sourceScriptUnitOutput, error) {
	output := sourceScriptUnitOutput{complete: unit.complete}
	inputExtension, targetExtension := sourceScriptExtensions(language)
	imports, aliases, err := sourceScriptImports(unit, inputExtension, targetExtension)
	if err != nil {
		return sourceScriptUnitOutput{missing: []string{err.Error()}}, nil
	}
	functions, complete, missing, err := sourceScriptFunctions(unit, aliases)
	if err != nil {
		return sourceScriptUnitOutput{missing: missing}, nil
	}
	output.complete = output.complete && complete
	output.missing = append(output.missing, missing...)
	source, err := sourceScriptRenderTemplate(sourceScriptFileTemplate, sourceScriptTemplateInput{Imports: imports, Declarations: functions})
	if err != nil {
		return sourceScriptUnitOutput{}, err
	}
	compiled, diagnostic := sourceScriptTransform(source, unit.outputPath(".ts"))
	if diagnostic != "" {
		output.complete = false
		output.missing = append(output.missing, "invalid TypeScript source: "+diagnostic)
		return output, nil
	}
	output.files, err = sourceScriptFiles(unit, language, source, compiled, functions)
	return output, err
}
