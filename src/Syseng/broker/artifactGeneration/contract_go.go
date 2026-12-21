package artifactgeneration

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"go/format"
)

func validateGoContract(u *sourcePortableUnit) {
	d := u.declarations[0]
	pkg := u.pathSegments[len(u.pathSegments)-2]
	if !sourceGoSymbol(pkg) || !sourceGoSymbol(d.name) || d.name == "init" || ordinaryGoFileName(d.name) != d.name+".go" {
		sourcePortableBlockUnit(u, "unsafe Go contract name: "+u.evidence.QualifiedName)
	}
	for _, p := range d.inputs {
		if !sourceGoSymbol(p.name) {
			sourcePortableBlockUnit(u, "unsafe Go parameter: "+p.name)
		}
	}
}

func renderGoContract(u *sourcePortableUnit, d *sourcePortableDeclaration, ext string) (bc.SourceFile, error) {
	signature := contractSignatureFor(d, " ", sourceGoType)
	signature.Package = u.pathSegments[len(u.pathSegments)-2]
	text, err := renderContractTemplate(goContractTemplate, signature)
	if err != nil {
		return bc.SourceFile{}, err
	}
	formatted, err := format.Source([]byte(text))
	return bc.SourceFile{Path: u.outputPath(ext), Contents: string(formatted)}, err
}
