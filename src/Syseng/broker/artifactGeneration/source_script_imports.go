package artifactgeneration

type sourceScriptImportName struct {
	Exported string
	Local    string
}

type sourceScriptImport struct {
	Path  string
	Names []sourceScriptImportName
}

type sourceScriptImportBinding struct {
	target    *sourcePortableDeclaration
	localName string
}

func sourceScriptImports(unit *sourcePortableUnit, inputExtension, targetExtension string) ([]sourceScriptImport, map[string]string, error) {
	targets := sourceScriptReferenceTargets(unit)
	bindings, aliases, err := sourceScriptImportBindings(unit, targets)
	if err != nil {
		return nil, nil, err
	}
	return sourceScriptGroupImports(unit, bindings, inputExtension, targetExtension), aliases, nil
}
