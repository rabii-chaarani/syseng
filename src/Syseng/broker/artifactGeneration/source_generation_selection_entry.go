package artifactgeneration

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

func isCanonicalSourceSelectionEntry(entry string) bool {
	return fs.ValidPath(entry) && filepath.IsLocal(entry) && !strings.ContainsAny(entry, "\\\x00") &&
		strings.EqualFold(path.Ext(entry), ".sysml")
}
