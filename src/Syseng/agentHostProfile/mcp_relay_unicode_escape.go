package agentHostProfile

import "strconv"

func scanUnicodeEscape(frame []byte, offset int, inString bool) (int, bool) {
	if !inString || offset+1 >= len(frame) {
		return offset + 1, true
	}
	if frame[offset+1] != 'u' {
		return offset + 2, true
	}
	return scanUnicodeCodeUnit(frame, offset)
}

func unicodeEscapeUnit(frame []byte, offset int) (uint16, bool) {
	if offset+6 > len(frame) || frame[offset] != '\\' || frame[offset+1] != 'u' {
		return 0, false
	}
	value, err := strconv.ParseUint(string(frame[offset+2:offset+6]), 16, 16)
	return uint16(value), err == nil
}
