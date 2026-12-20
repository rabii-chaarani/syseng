package artifactgeneration

import (
	"cmp"
	"slices"
)

func sourceScriptGroupImports(unit *sourcePortableUnit, bindings []sourceScriptImportBinding, inputExtension, targetExtension string) []sourceScriptImport {
	grouped := make(map[string][]sourceScriptImportName)
	for _, binding := range bindings {
		importPath := sourceScriptRelativeImport(unit.outputPath(inputExtension), binding.target.unit.outputPath(targetExtension))
		grouped[importPath] = append(grouped[importPath], sourceScriptImportName{Exported: binding.target.name, Local: binding.localName})
	}
	paths := make([]string, 0, len(grouped))
	for importPath := range grouped {
		paths = append(paths, importPath)
	}
	slices.Sort(paths)
	imports := make([]sourceScriptImport, 0, len(paths))
	for _, importPath := range paths {
		names := grouped[importPath]
		slices.SortFunc(names, func(a, b sourceScriptImportName) int {
			return cmp.Or(cmp.Compare(a.Exported, b.Exported), cmp.Compare(a.Local, b.Local))
		})
		imports = append(imports, sourceScriptImport{Path: importPath, Names: names})
	}
	return imports
}
