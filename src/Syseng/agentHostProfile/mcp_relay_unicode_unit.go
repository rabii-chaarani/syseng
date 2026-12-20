package agentHostProfile

func scanUnicodeCodeUnit(frame []byte, offset int) (int, bool) {
	unit, ok := unicodeEscapeUnit(frame, offset)
	if !ok || unit >= 0xDC00 && unit <= 0xDFFF {
		return offset, false
	}
	if unit >= 0xD800 && unit <= 0xDBFF {
		return scanUnicodeSurrogatePair(frame, offset)
	}
	return offset + 6, true
}

func scanUnicodeSurrogatePair(frame []byte, offset int) (int, bool) {
	low, ok := unicodeEscapeUnit(frame, offset+6)
	return offset + 12, ok && low >= 0xDC00 && low <= 0xDFFF
}
