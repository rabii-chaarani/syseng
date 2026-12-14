package artifactgeneration

import (
	"fmt"
	"unicode/utf8"
)

func sourcePortableStringLiteral(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("invalid UTF-8 String literal")
	}
	return value, nil
}
