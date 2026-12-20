package observationwire

import "strconv"

func unicodeEscapeEnd(data []byte, slash int) (int, bool) {
	index := slash + 1
	if data[index] != 'u' {
		return index, true
	}
	unit, _ := strconv.ParseUint(string(data[index+1:index+5]), 16, 16)
	index += 4
	if unit < 0xD800 || unit > 0xDFFF {
		return index, true
	}
	if unit >= 0xDC00 {
		return 0, false
	}
	return lowSurrogateEnd(data, index)
}
