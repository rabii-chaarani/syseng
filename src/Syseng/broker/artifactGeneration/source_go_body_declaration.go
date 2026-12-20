package artifactgeneration

func sourceGoBodyDeclaration(plan *sourceGoPlan, unit *sourceGoUnit, declaration *sourceGoDeclaration) {
	refs := make(map[string]*sourceGoDeclaration)
	body, typeIdentity, err := sourceGoExpression(*declaration.evidence.Body, unit, declaration, plan.symbols, refs)
	if err != nil {
		unit.complete = false
		unit.missing = append(unit.missing, err.Error())
		return
	}
	if declaration.output == nil || typeIdentity != declaration.output.typeIdentity {
		unit.complete = false
		unit.missing = append(unit.missing, "expression result type does not match "+declaration.evidence.QualifiedName)
		return
	}
	declaration.body, declaration.bodyReady, declaration.refs = body, true, refs
}
