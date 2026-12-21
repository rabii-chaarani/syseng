package artifactgeneration

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func validateScriptContract(u *sourcePortableUnit) {
	for _, p := range u.declarations[0].inputs {
		if !sourceScriptIdentifier(p.name) || p.name == "eval" || p.name == "arguments" {
			sourcePortableBlockUnit(u, "unsafe script parameter: "+p.name)
			return
		}
	}
	text, err := renderScriptContract(u, u.declarations[0], ".d.ts")
	if err != nil {
		sourcePortableBlockUnit(u, err.Error())
		return
	}
	if _, diagnostic := sourceScriptTransform(text.Contents, text.Path); diagnostic != "" {
		sourcePortableBlockUnit(u, "invalid script declaration: "+diagnostic)
	}
}
func renderScriptContract(u *sourcePortableUnit, d *sourcePortableDeclaration, ext string) (bc.SourceFile, error) {
	sig := contractSignatureFor(d, ": ", sourceScriptType)
	if sig.Result == "" {
		sig.Result = "void"
	}
	text, err := sourceScriptRenderTemplate(sourceScriptDeclarationTemplate, []contractSignature{sig})
	return bc.SourceFile{Path: u.outputPath(ext), Contents: text}, err
}
