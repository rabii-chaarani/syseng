package artifactgeneration

import (
	"fmt"
	"strings"
	"unicode"
)

func sourceRustStringLiteral(value string) string {
	var literal strings.Builder
	literal.WriteByte('"')
	for _, character := range value {
		switch character {
		case '\\', '"':
			literal.WriteByte('\\')
			literal.WriteRune(character)
		case '\n':
			literal.WriteString("\\n")
		case '\r':
			literal.WriteString("\\r")
		case '\t':
			literal.WriteString("\\t")
		case '\x00':
			literal.WriteString("\\0")
		default:
			if unicode.IsControl(character) {
				fmt.Fprintf(&literal, "\\u{%x}", character)
			} else {
				literal.WriteRune(character)
			}
		}
	}
	literal.WriteByte('"')
	return literal.String()
}
