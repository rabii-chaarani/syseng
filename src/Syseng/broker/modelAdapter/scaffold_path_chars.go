package modeladapter

import "strings"

func portableScaffoldCharacters(name string) bool {
	for _, character := range name {
		if character < 0x20 || character > 0x7e || strings.ContainsRune(`<>:"/\\|?*`, character) {
			return false
		}
	}
	return true
}
