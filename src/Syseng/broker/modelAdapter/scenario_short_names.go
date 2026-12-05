package modeladapter

import (
	"regexp"
	"slices"
	"strings"
)

// A quoted SysML name can contain a colon or escaped quote without introducing a namespace separator.
var scenarioQualifiedToken = regexp.MustCompile(`'(?:[^'\\]|\\.)*'|::`)

func scenarioShortNames(element apiElement) []string {
	var names []string
	if element.Name != "" && !strings.Contains(element.Name, "::") {
		names = append(names, element.Name)
	}
	start := 0
	for _, token := range scenarioQualifiedToken.FindAllStringIndex(element.QualifiedName, -1) {
		if element.QualifiedName[token[0]:token[1]] == "::" {
			start = token[1]
		}
	}
	shortName := element.QualifiedName[start:]
	if shortName != "" && !slices.Contains(names, shortName) {
		names = append(names, shortName)
	}
	return names
}
