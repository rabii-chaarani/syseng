package artifactgeneration

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func renderRustContract(u *sourcePortableUnit, d *sourcePortableDeclaration, ext string) (bc.SourceFile, error) {
	text, err := renderContractTemplate(rustContractTemplate, contractSignatureFor(d, ": ", sourceRustType))
	return bc.SourceFile{Path: u.outputPath(ext), Contents: text}, err
}

func validateRustContract(u *sourcePortableUnit) {
	sourceRustValidateUnit(u)
	if u.declarations[0].name == "String" {
		sourcePortableBlockUnit(u, "trait shadows Rust scalar String")
	}
}
