package modeladapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func literalText(raw json.RawMessage, scalar string) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", fmt.Errorf("decode literal value: %w", err)
	}
	switch value := value.(type) {
	case string:
		if scalar == "String" {
			return value, nil
		}
	case json.Number:
		if scalar == "Real" || (scalar == "Integer" && !strings.ContainsAny(value.String(), ".eE")) {
			return value.String(), nil
		}
	case bool:
		if scalar == "Boolean" {
			return strconv.FormatBool(value), nil
		}
	}
	return "", fmt.Errorf("OpenSysML literal value %T is inconsistent with %s", value, scalar)
}
