package observationwire

import "strconv"

func lowSurrogateEnd(data []byte, highEnd int) (int, bool) {
	if highEnd+6 >= len(data) || data[highEnd+1] != '\\' || data[highEnd+2] != 'u' {
		return 0, false
	}
	low, err := strconv.ParseUint(string(data[highEnd+3:highEnd+7]), 16, 16)
	if err != nil || low < 0xDC00 || low > 0xDFFF {
		return 0, false
	}
	return highEnd + 6, true
}
