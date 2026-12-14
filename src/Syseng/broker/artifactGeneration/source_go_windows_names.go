package artifactgeneration

import "strings"

func reservedWindowsName(name string) bool {
	name = strings.ToLower(name)
	switch name {
	case "con", "prn", "aux", "nul":
		return true
	}
	if len(name) != 4 {
		return false
	}
	return (strings.HasPrefix(name, "com") || strings.HasPrefix(name, "lpt")) &&
		name[3] >= '1' && name[3] <= '9'
}
