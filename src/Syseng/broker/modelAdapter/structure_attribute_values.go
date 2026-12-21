package modeladapter

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func literalStringMembership(attribute apiElement, byID map[string]apiElement) contracts.CategoryEvidence {
	var valueReference apiReference
	if len(attribute.Value) == 0 || json.Unmarshal(attribute.Value, &valueReference) != nil || valueReference.ID == "" {
		return structureCategory(false, nil)
	}
	expression, ok := byID[valueReference.ID]
	if !ok {
		return structureCategory(false, nil)
	}
	values, complete := literalStringExpression(expression, byID)
	return structureCategory(complete, values)
}

func literalStringExpression(expression apiElement, byID map[string]apiElement) ([]string, bool) {
	switch expression.Type {
	case "NullExpression":
		return []string{}, true
	case "LiteralString":
		value, ok := literalStringValue(expression)
		return []string{value}, ok
	case "OperatorExpression":
		return literalStringArguments(expression, byID)
	default:
		return nil, false
	}
}

func literalStringArguments(expression apiElement, byID map[string]apiElement) ([]string, bool) {
	if expression.Operator != "," || len(expression.Argument) == 0 {
		return nil, false
	}
	values := make([]string, 0, len(expression.Argument))
	for _, reference := range expression.Argument {
		argument, ok := byID[reference.ID]
		if reference.ID == "" || !ok || argument.Type != "LiteralString" {
			return nil, false
		}
		value, ok := literalStringValue(argument)
		if !ok {
			return nil, false
		}
		values = append(values, value)
	}
	return values, true
}

func literalStringValue(element apiElement) (string, bool) {
	var value string
	if len(element.Value) == 0 || json.Unmarshal(element.Value, &value) != nil {
		return "", false
	}
	return value, true
}
