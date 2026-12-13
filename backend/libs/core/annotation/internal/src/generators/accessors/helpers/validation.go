package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func ValidateImplementation(filename string, methods []Method) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, filename, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	receivers := map[string]map[string]bool{}
	fields := map[string]map[string]bool{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typeSpec := spec.(*ast.TypeSpec)
			structure, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			fields[typeSpec.Name.Name] = map[string]bool{}
			for _, field := range structure.Fields.List {
				for _, name := range field.Names {
					fields[typeSpec.Name.Name][name.Name] = true
				}
			}
		}
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv == nil || len(function.Recv.List) == 0 {
			continue
		}
		name := receiverName(function.Recv.List[0].Type)
		if receivers[name] == nil {
			receivers[name] = map[string]bool{}
		}
		receivers[name][function.Name.Name] = true
	}
	for _, item := range methods {
		if fields[item.Receiver] == nil {
			return fmt.Errorf("implementation receiver %q is missing", item.Receiver)
		}
		if !fields[item.Receiver][item.Dependency] {
			return fmt.Errorf("implementation receiver %q has no dependency field %q", item.Receiver, item.Dependency)
		}
		if receivers[item.Receiver][item.Name] {
			return fmt.Errorf("method %s is implemented manually and generated", item.Name)
		}
	}
	return nil
}

func receiverName(expression ast.Expr) string {
	if pointer, ok := expression.(*ast.StarExpr); ok {
		expression = pointer.X
	}
	if ident, ok := expression.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}
