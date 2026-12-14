package discovery

import (
	"cmp"
)

func rewritePrerequisiteAliases(prerequisites []string, aliases map[string]string) []string {
	for index, task := range prerequisites {
		prerequisites[index] = cmp.Or(aliases[task], task)
	}
	return uniqueStrings(prerequisites)
}
