package artifactgeneration

import (
	"fmt"
	"strconv"
)

func sourceScriptLiteral(identity, value string) (string, error) {
	switch identity {
	case "ScalarValues::Boolean":
		return sourceScriptBoolean(value)
	case "ScalarValues::Integer":
		return sourceScriptInteger(value)
	case "ScalarValues::Real":
		return sourceScriptReal(value)
	case "ScalarValues::String":
		return sourceScriptString(value)
	default:
		return "", fmt.Errorf("unsupported script literal type %q", identity)
	}
}

func sourceScriptBoolean(value string) (string, error) {
	if value != "true" && value != "false" {
		return "", fmt.Errorf("invalid Boolean literal %q", value)
	}
	return value, nil
}

func sourceScriptInteger(value string) (string, error) {
	integer, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid Integer literal %q", value)
	}
	return strconv.FormatInt(integer, 10) + "n", nil
}
