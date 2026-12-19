package main

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func parseSource(source string) *ast.File {
	file, _ := parser.ParseFile(token.NewFileSet(), "fixture.go", source, 0)
	return file
}

func parseExpression(source string) ast.Expr {
	expression, _ := parser.ParseExpr(source)
	return expression
}
