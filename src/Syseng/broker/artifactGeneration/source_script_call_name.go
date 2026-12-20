package artifactgeneration

import "fmt"

func sourceScriptCallName(target *sourcePortableDeclaration, unit *sourcePortableUnit, caller *sourcePortableDeclaration, importedNames map[string]string) (string, error) {
	if target.unit == unit {
		if sourceScriptParameterShadows(caller, target.name) {
			return "", fmt.Errorf("local source call %s is shadowed by input %q", target.evidence.QualifiedName, target.name)
		}
		return target.name, nil
	}
	name := importedNames[target.evidence.QualifiedName]
	if name == "" {
		return "", fmt.Errorf("missing import for %s", target.evidence.QualifiedName)
	}
	return name, nil
}

func sourceScriptParameterShadows(caller *sourcePortableDeclaration, name string) bool {
	for _, input := range caller.inputs {
		if input.name == name {
			return true
		}
	}
	return false
}
