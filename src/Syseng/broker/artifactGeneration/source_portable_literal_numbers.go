package artifactgeneration

import (
	"fmt"
	"math"
	"strconv"
)

func sourcePortableIntegerLiteral(value string) (string, error) {
	integer, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid Integer literal %q", value)
	}
	return strconv.FormatInt(integer, 10), nil
}

func sourcePortableRealLiteral(value string) (string, error) {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return "", fmt.Errorf("invalid Real literal %q", value)
	}
	return strconv.FormatFloat(number, 'g', -1, 64), nil
}
