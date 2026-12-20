package artifactgeneration

import "regexp"

var sourceScriptIdentifierPattern = regexp.MustCompile("^[A-Za-z_$][A-Za-z0-9_$]*\\z")

func sourceScriptIdentifier(value string) bool {
	return value != "this" && sourceScriptIdentifierPattern.MatchString(value)
}
