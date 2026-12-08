package artifactgeneration

import (
	"fmt"
	"go/ast"
	"go/token"
	"math"
	"strconv"
	"strings"
)

func sourceGoIntegerLiteral(value string) (ast.Expr, error) {
	integer, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid Integer literal %q", value)
	}
	literal := strconv.FormatInt(integer, 10)
	if strings.HasPrefix(literal, "-") {
		return &ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.INT, Value: strings.TrimPrefix(literal, "-")}}, nil
	}
	return &ast.BasicLit{Kind: token.INT, Value: literal}, nil
}

func sourceGoRealLiteral(value string) (ast.Expr, error) {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return nil, fmt.Errorf("invalid Real literal %q", value)
	}
	literal := strconv.FormatFloat(number, 'g', -1, 64)
	if strings.HasPrefix(literal, "-") {
		return &ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.FLOAT, Value: strings.TrimPrefix(literal, "-")}}, nil
	}
	return &ast.BasicLit{Kind: token.FLOAT, Value: literal}, nil
}
