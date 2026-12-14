package agentHostProfile

func validUnicodeEscapes(frame []byte) bool {
	inString := false
	for i := 0; i < len(frame); {
		next, ok := scanUnicodeByte(frame, i, &inString)
		if !ok {
			return false
		}
		i = next
	}
	return !inString
}

func scanUnicodeByte(frame []byte, offset int, inString *bool) (int, bool) {
	switch frame[offset] {
	case '"':
		*inString = !*inString
		return offset + 1, true
	case '\\':
		return scanUnicodeEscape(frame, offset, *inString)
	default:
		return offset + 1, true
	}
}
