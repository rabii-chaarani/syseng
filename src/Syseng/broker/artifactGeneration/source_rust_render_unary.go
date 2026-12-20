package artifactgeneration

func sourceRustUnaryOperator(expression *sourcePortableExpression, grouped bool) (string, error) {
	operand, err := sourceRustExpressionAt(expression.operands[0], true)
	if err != nil {
		return "", err
	}
	result := "!" + operand
	if grouped {
		result = "(" + result + ")"
	}
	return result, nil
}
