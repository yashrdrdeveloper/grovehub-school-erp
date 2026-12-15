package helpers

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

func PrepareImports(accessorImport string, methods []Method) ([]*ast.ImportSpec, string, error) {
	paths := map[string]string{}
	usedNames := map[string]bool{}
	for _, method := range methods {
		for sourceName, path := range method.ImportAliases {
			if _, exists := paths[path]; !exists {
				paths[path] = sourceName
			}
		}
	}
	pathKeys := make([]string, 0, len(paths))
	for path := range paths {
		pathKeys = append(pathKeys, path)
	}
	sort.Strings(pathKeys)
	globalNames := map[string]string{}
	for _, path := range pathKeys {
		base := paths[path]
		name := base
		for suffix := 2; usedNames[name]; suffix++ {
			name = fmt.Sprintf("%s%d", base, suffix)
		}
		usedNames[name] = true
		globalNames[path] = name
	}
	accessorAlias := "accessor"
	for suffix := 2; usedNames[accessorAlias]; suffix++ {
		accessorAlias = fmt.Sprintf("accessor%d", suffix)
	}
	usedNames[accessorAlias] = true

	accessorNeeded := false
	for index := range methods {
		method := &methods[index]
		expression, err := parser.ParseExpr("func" + method.Signature)
		if err != nil {
			return nil, "", fmt.Errorf("parse generated signature %s: %w", method.Name, err)
		}
		function, ok := expression.(*ast.FuncType)
		if !ok {
			return nil, "", fmt.Errorf("generated signature %s is not a function", method.Name)
		}
		ast.Inspect(function, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			qualifier, ok := selector.X.(*ast.Ident)
			if !ok {
				return true
			}
			if qualifier.Name == method.AccessorAlias {
				qualifier.Name = accessorAlias
				accessorNeeded = true
				return true
			}
			if path := method.ImportAliases[qualifier.Name]; path != "" {
				qualifier.Name = globalNames[path]
			}
			return true
		})
		var rendered strings.Builder
		if err := format.Node(&rendered, token.NewFileSet(), function); err != nil {
			return nil, "", err
		}
		method.Signature = strings.TrimPrefix(rendered.String(), "func")
	}

	imports := make([]*ast.ImportSpec, 0, len(globalNames)+1)
	if accessorNeeded {
		imports = append(imports, &ast.ImportSpec{
			Name: ast.NewIdent(accessorAlias),
			Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(accessorImport)},
		})
	}
	for _, path := range pathKeys {
		imports = append(imports, &ast.ImportSpec{
			Name: ast.NewIdent(globalNames[path]),
			Path: &ast.BasicLit{Kind: token.STRING, Value: path},
		})
	}
	return imports, accessorAlias, nil
}
