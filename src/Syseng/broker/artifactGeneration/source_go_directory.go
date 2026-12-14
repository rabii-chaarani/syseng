package artifactgeneration

import (
	"slices"
	"strings"
)

func supportedGoDirectory(directory string) bool {
	return validSourceGoModulePath(directory) && !slices.ContainsFunc(strings.Split(directory, "/"), reservedGoDirectory)
}

func reservedGoDirectory(segment string) bool {
	return strings.EqualFold(segment, "vendor") || strings.HasPrefix(segment, "_") || reservedWindowsName(segment)
}
