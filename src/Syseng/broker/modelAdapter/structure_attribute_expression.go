package modeladapter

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
