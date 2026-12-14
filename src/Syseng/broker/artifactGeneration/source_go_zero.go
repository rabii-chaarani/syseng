package artifactgeneration

import (
	"go/ast"
	"go/token"
)

func sourceGoZero(goType string) ast.Expr {
	switch goType {
	case "bool":
		return ast.NewIdent("false")
	case "string":
		return &ast.BasicLit{Kind: token.STRING, Value: "\"\""}
	case "int64":
		return &ast.BasicLit{Kind: token.INT, Value: "0"}
	default:
		return &ast.BasicLit{Kind: token.FLOAT, Value: "0"}
	}
}
