package artifactgeneration

import (
	"fmt"
	"slices"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourcePortableLayoutUnit(input brokercontracts.SourceGenerationUnit) *sourcePortableUnit {
	unit := &sourcePortableUnit{evidence: input, modelGap: len(input.UnresolvedDependencies) != 0}
	unit.missing = append(unit.missing, input.Gaps...)
	unit.missing = append(unit.missing, input.UnresolvedDependencies...)
	unit.complete = len(unit.missing) == 0
	segments, err := sourcePortableQualifiedName(input.QualifiedName)
	if err != nil {
		sourcePortableBlockUnit(unit, err.Error())
		return unit
	}
	if !sourcePortableAncestry(input.OwningNamespaces, segments[:len(segments)-1]) {
		sourcePortableBlockUnit(unit, "owning namespaces do not match qualified unit "+input.QualifiedName)
		return unit
	}
	unit.pathSegments = segments
	return unit
}

func sourcePortableQualifiedName(name string) ([]string, error) {
	segments := strings.Split(name, "::")
	if len(segments) < 2 || slices.ContainsFunc(segments, func(segment string) bool { return !sourcePortablePathSegment(segment) }) {
		return nil, fmt.Errorf("unsafe or unqualified source identity %q", name)
	}
	return segments, nil
}
