package modeladapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/artifactpath"
	"strings"
)

func portableScaffoldCharacters(name string) bool {
	if len(name) > artifactpath.MaxSegmentBytes {
		return false
	}
	for _, character := range name {
		if character < 0x20 || character > 0x7e || strings.ContainsRune(`<>:"/\\|?*`, character) {
			return false
		}
	}
	return true
}
