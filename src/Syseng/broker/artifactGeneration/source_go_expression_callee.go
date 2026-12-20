package artifactgeneration

import (
	"go/ast"
	"go/token"
)

func sourceGoCallee(target *sourceGoDeclaration, unit *sourceGoUnit, declaration *sourceGoDeclaration) (ast.Expr, error) {
	local := target.unit.directory == unit.directory
	name := target.name
	if !local {
		name = target.unit.packageName
	}
	for _, input := range declaration.inputs {
		if input.name == name {
			return nil, sourceGoExpressionError{message: "Go reference is shadowed by parameter " + input.name}
		}
	}
	if local {
		return ast.NewIdent(name), nil
	}
	if !token.IsExported(target.name) || name == "main" || !sourceGoSymbol(name) {
		return nil, sourceGoExpressionError{message: "Go declaration is unavailable to import: " + target.evidence.QualifiedName}
	}
	return &ast.SelectorExpr{X: ast.NewIdent(name), Sel: ast.NewIdent(target.name)}, nil
}
