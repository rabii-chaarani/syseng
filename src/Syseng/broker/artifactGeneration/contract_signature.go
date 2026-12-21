package artifactgeneration

import (
	"bytes"
	_ "embed"
	"strings"
	"text/template"
)

type contractSignature struct {
	Package, Name, Parameters, Result string
}

//go:embed contract_go.gotmpl
var goContractText string

//go:embed contract_rust.gotmpl
var rustContractText string

var goContractTemplate = template.Must(template.New("interface").Parse(goContractText))
var rustContractTemplate = template.Must(template.New("trait").Parse(rustContractText))

func contractSignatureFor(d *sourcePortableDeclaration, separator string, lookup func(string) (string, bool)) contractSignature {
	var args []string
	for _, p := range d.inputs {
		typ, _ := lookup(p.typeIdentity)
		args = append(args, p.name+separator+typ)
	}
	signature := contractSignature{Name: d.name, Parameters: strings.Join(args, ", ")}
	if d.output != nil {
		signature.Result, _ = lookup(d.output.typeIdentity)
	}
	return signature
}

func renderContractTemplate(t *template.Template, s contractSignature) (string, error) {
	var b bytes.Buffer
	err := t.Execute(&b, s)
	return b.String(), err
}
