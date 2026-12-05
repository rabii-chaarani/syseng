package modeladapter

import (
	"errors"
	"math"
	"strconv"
)

func parseScenarioInteger(value string) (any, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, errors.New("is not a valid Integer")
	}
	return parsed, nil
}

func parseScenarioBoolean(value string) (any, error) {
	if value != "true" && value != "false" {
		return nil, errors.New("is not a valid Boolean")
	}
	return value == "true", nil
}

func parseScenarioReal(value string) (any, error) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsInf(parsed, 0) || math.IsNaN(parsed) {
		return nil, errors.New("is not a valid Real")
	}
	return parsed, nil
}
