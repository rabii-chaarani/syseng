package artifactgeneration

import "fmt"

func sourceGoRecordPackageSymbol(unit *sourceGoUnit, declaration *sourceGoDeclaration, names map[string]*sourceGoDeclaration) {
	if unit.blocked {
		return
	}
	key := unit.directory + "::" + declaration.name
	if prior := names[key]; prior != nil {
		reason := fmt.Sprintf("Go declarations %q and %q share package name %q",
			prior.evidence.QualifiedName, declaration.evidence.QualifiedName, declaration.name)
		sourceGoBlockUnit(prior.unit, reason)
		sourceGoBlockUnit(unit, reason)
		return
	}
	names[key] = declaration
}
