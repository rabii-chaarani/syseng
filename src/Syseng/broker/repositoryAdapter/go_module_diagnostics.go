package repositoryAdapter

import (
	"regexp"
	"strings"
)

var goDeclarationDiagnostic = regexp.MustCompile(
	`^go\.mod:[0-9]+(?::[0-9]+)?: (?:unknown (?:directive|block type):|syntax error|unexpected (?:input character|token after version|(?:EOF|newline) in string)|` +
		`repeated (?:module|go|toolchain) statement|invalid (?:quoted string|go version|toolchain version|module path)|` +
		`(?:go|toolchain|tool|ignore) directive expects exactly one argument|usage: |replacement (?:module|directory) (?:without|must|cannot|appears)|` +
		`mod files must use // comments|replacement module directory path .* cannot have version|` +
		`expected (?:'\[' or version|version after '\['|',' after version|version after ','|'\]' after version)|` +
		`no module directive found|unquoted string cannot contain quote)`,
)

func onlyGoDeclarationDiagnostics(report string) bool {
	diagnosed := false
	for _, message := range strings.Split(report, "\n") {
		if strings.HasPrefix(message, "\t or ") {
			continue
		}
		if !goDeclarationDiagnostic.MatchString(message) {
			return false
		}
		diagnosed = true
	}
	return diagnosed
}
