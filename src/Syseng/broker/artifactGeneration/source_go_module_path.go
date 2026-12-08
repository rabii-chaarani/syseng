package artifactgeneration

import (
	"io/fs"
	"strings"
)

func validSourceGoModulePath(value string) bool {
	const moduleCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~/"
	return value != "." && fs.ValidPath(value) && strings.IndexFunc(value, func(character rune) bool {
		return !strings.ContainsRune(moduleCharacters, character)
	}) < 0
}

func sourceGoImportVisible(consumer, imported string) bool {
	index := strings.LastIndex(imported+"/", "/internal/")
	if index < 0 {
		return true
	}
	parent := imported[:index]
	return consumer == parent || strings.HasPrefix(consumer, parent+"/")
}
