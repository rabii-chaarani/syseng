package artifactgeneration

import (
	"bytes"
	_ "embed"
	"go/format"
	"text/template"
)

//go:embed source_go_file.gotmpl
var sourceGoFileTemplate string

var sourceGoFile = template.Must(template.New("source file").Parse(sourceGoFileTemplate))

type sourceGoTemplateInput struct {
	Package      string
	Imports      []string
	Declarations []sourceGoTemplateDeclaration
}

func sourceGoRender(unit *sourceGoUnit) ([]byte, error) {
	imports, err := sourceGoImports(unit)
	if err != nil {
		return nil, err
	}
	declarations, err := sourceGoTemplateDeclarations(unit)
	if err != nil {
		return nil, err
	}
	input := sourceGoTemplateInput{Package: unit.packageName, Imports: imports, Declarations: declarations}
	var output bytes.Buffer
	if err := sourceGoFile.Execute(&output, input); err != nil {
		return nil, err
	}
	return format.Source(output.Bytes())
}
