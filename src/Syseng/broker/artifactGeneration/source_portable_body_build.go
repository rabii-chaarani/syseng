package artifactgeneration

func sourcePortableBuildBody(plan *sourcePortablePlan, unit *sourcePortableUnit, declaration *sourcePortableDeclaration) string {
	identity := declaration.evidence.QualifiedName
	if declaration.evidence.Body == nil || declaration.missingDefinition {
		return "definition body is unavailable: " + identity
	}
	if declaration.output == nil {
		return "body result has no output: " + identity
	}
	refs := make(map[string]*sourcePortableDeclaration)
	body, err := sourcePortableCompileExpression(*declaration.evidence.Body, unit, declaration, plan, refs)
	if err != nil {
		return err.Error()
	}
	if body.typeIdentity != declaration.output.typeIdentity {
		return "expression result type does not match " + identity
	}
	declaration.body, declaration.bodyReady, declaration.refs = body, true, refs
	return ""
}
