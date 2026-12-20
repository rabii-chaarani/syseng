package artifactgeneration

import "regexp"

var (
	portableIdentifierPattern = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")
	portableDeviceNamePattern = regexp.MustCompile("(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])$")
)

func sourcePortableIdentifier(value string) bool {
	return value != "_" && portableIdentifierPattern.MatchString(value)
}

func sourcePortablePathSegment(value string) bool {
	return sourcePortableIdentifier(value) && !portableDeviceNamePattern.MatchString(value)
}
