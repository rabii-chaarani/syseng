package artifactgeneration

import "slices"

func sourcePortableBlockUnit(unit *sourcePortableUnit, reason string) {
	unit.blocked, unit.complete = true, false
	unit.missing = append(unit.missing, reason)
}

func sourcePortableAddMissing(unit *sourcePortableUnit, reason string) {
	unit.complete = false
	unit.missing = append(unit.missing, reason)
}

func sourcePortableSortedUnique(values []string) []string {
	result := slices.DeleteFunc(slices.Clone(values), func(value string) bool { return value == "" })
	slices.Sort(result)
	return slices.Compact(result)
}

func sourcePortableResolvedType(identity string) bool {
	switch identity {
	case "ScalarValues::Boolean", "ScalarValues::Integer", "ScalarValues::Real", "ScalarValues::String":
		return true
	default:
		return false
	}
}
