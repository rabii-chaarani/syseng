package modeladapter

import (
	"errors"
	"strings"
	"unicode/utf8"
)

func validateScaffoldName(name string) error {
	if name == "" || name == "." || name == ".." || strings.TrimSpace(name) != name || !utf8.ValidString(name) {
		return errors.New("component name is not a portable path segment")
	}
	if !portableScaffoldCharacters(name) || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") || reservedScaffoldName(name) {
		return errors.New("component name is not portable on supported filesystems")
	}
	return nil
}
