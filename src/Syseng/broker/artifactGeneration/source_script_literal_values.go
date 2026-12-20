package artifactgeneration

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

func sourceScriptReal(value string) (string, error) {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return "", fmt.Errorf("invalid Real literal %q", value)
	}
	return strconv.FormatFloat(number, 'g', -1, 64), nil
}

func sourceScriptString(value string) (string, error) {
	literal, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(literal), nil
}
