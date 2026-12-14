package artifactgeneration

func sourceScriptShadowedLocalCall(expression *sourcePortableExpression, unit *sourcePortableUnit, caller *sourcePortableDeclaration) *sourcePortableDeclaration {
	if expression == nil {
		return nil
	}
	target := expression.reference
	if target != nil && target.unit == unit && sourceScriptParameterShadows(caller, target.name) {
		return target
	}
	for _, operand := range expression.operands {
		if target := sourceScriptShadowedLocalCall(operand, unit, caller); target != nil {
			return target
		}
	}
	return nil
}
