package modeladapter

import (
	"sort"
	"strings"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func sortScaffoldUsages(usages []apiElement) {
	sort.Slice(usages, func(i, j int) bool {
		left := strings.ToLower(usages[i].Name)
		right := strings.ToLower(usages[j].Name)
		if left == right {
			return usages[i].QualifiedName < usages[j].QualifiedName
		}
		return left < right
	})
}

func sortScaffoldComponents(components []facts.ModelledComponent) {
	sort.Slice(components, func(i, j int) bool {
		left := scaffoldPath(components[i])
		right := scaffoldPath(components[j])
		leftFold := strings.ToLower(left)
		rightFold := strings.ToLower(right)
		if leftFold == rightFold {
			return left < right
		}
		return leftFold < rightFold
	})
}
