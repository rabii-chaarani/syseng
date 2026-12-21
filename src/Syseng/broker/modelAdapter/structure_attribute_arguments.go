package modeladapter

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
