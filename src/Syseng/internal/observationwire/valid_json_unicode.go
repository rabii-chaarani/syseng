package observationwire

import (
	"unicode/utf8"
)

// ValidJSONUnicode rejects invalid UTF-8 and unpaired UTF-16 surrogate escapes.
func ValidJSONUnicode(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for index := 0; index < len(data); index++ {
		if data[index] != '\\' {
			continue
		}
		end, valid := unicodeEscapeEnd(data, index)
		if !valid {
			return false
		}
		index = end
	}
	return true
}
