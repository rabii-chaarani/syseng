package artifactgeneration

import (
	"io/fs"
	"strings"
)

func sourceModuleRootContains(root, directory string) bool {
	if !fs.ValidPath(root) || strings.ContainsAny(root, "\\:") {
		return false
	}
	return root == "." || directory == root || strings.HasPrefix(directory, root+"/")
}
