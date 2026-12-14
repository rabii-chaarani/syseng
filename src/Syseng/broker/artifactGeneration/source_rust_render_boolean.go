package artifactgeneration

func sourceRustBooleanOperator(expression *sourcePortableExpression, grouped bool) (string, error) {
	left, err := sourceRustExpressionAt(expression.operands[0], true)
	if err != nil {
		return "", err
	}
	right, err := sourceRustExpressionAt(expression.operands[1], true)
	if err != nil {
		return "", err
	}
	operator := "&&"
	if expression.value == "or" {
		operator = "||"
	}
	result := left + " " + operator + " " + right
	if grouped {
		result = "(" + result + ")"
	}
	return result, nil
}
