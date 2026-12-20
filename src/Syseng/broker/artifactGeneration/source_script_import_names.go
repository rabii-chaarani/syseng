package artifactgeneration

import "slices"

func sourceScriptImportBindings(unit *sourcePortableUnit, targets map[string]*sourcePortableDeclaration) ([]sourceScriptImportBinding, map[string]string, error) {
	names := make([]string, 0, len(targets))
	counts := make(map[string]int, len(targets))
	for name, target := range targets {
		names = append(names, name)
		counts[target.name]++
	}
	slices.Sort(names)
	used := sourceScriptLocalNames(unit)
	bindings := make([]sourceScriptImportBinding, 0, len(names))
	aliases := make(map[string]string, len(names))
	for _, name := range names {
		target := targets[name]
		local, err := sourceScriptImportLocalName(target, counts[target.name], used)
		if err != nil {
			return nil, nil, err
		}
		used[local] = true
		aliases[name] = local
		bindings = append(bindings, sourceScriptImportBinding{target: target, localName: local})
	}
	return bindings, aliases, nil
}
