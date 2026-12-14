package artifactgeneration

import (
	"fmt"
	"path"
	"slices"
	"strings"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoLayout(evidence brokercontracts.SourceGenerationUnit) (*sourceGoUnit, error) {
	namespace, err := sourceGoNamespace([]string(evidence.OwningNamespaces))
	if err != nil {
		return nil, fmt.Errorf("source unit %q: %w", evidence.QualifiedName, err)
	}
	qualified, err := sourceGoQualifiedName(evidence.QualifiedName)
	if err != nil {
		return nil, err
	}
	if !sourceGoNamespaceMatches(qualified, namespace) {
		return nil, fmt.Errorf("qualified identity %q does not match owning namespace %q", evidence.QualifiedName, strings.Join(namespace, "::"))
	}
	directory := path.Join(namespace...)
	packageName := strings.ToLower(namespace[len(namespace)-1])
	unit := &sourceGoUnit{
		evidence: evidence, path: path.Join(directory, ordinaryGoFileName(qualified[len(qualified)-1])),
		directory: directory, packageName: packageName,
		imports: make(map[string]string), complete: true,
	}
	if !sourceGoIdentifier(packageName) || packageName == "documentation" || !supportedGoDirectory(directory) {
		sourceGoBlockUnit(unit, "Go package directory is not portable: "+directory)
	}
	return unit, nil
}

func sourceGoNamespaceMatches(qualified, namespace []string) bool {
	if len(qualified) <= len(namespace) {
		return false
	}
	end := len(qualified) - 1
	return slices.Equal(qualified[end-len(namespace):end], namespace)
}
