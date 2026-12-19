package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

func controllerSourceViolations(path string, source []byte) []string {
	var violations []string
	file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("parse controller %s: %v", path, err)}
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if importPath == "database/sql" || importPath == "database/sql/driver" || importPath == "gorm.io/gorm" || importPath == "gorm.io/gorm/clause" {
			violations = append(violations, fmt.Sprintf("%s imports persistence implementation package %s", path, importPath))
		}
		for _, forbidden := range []string{"/repository/", "/services/", "/validators/", "/providers/"} {
			if strings.Contains(importPath, forbidden) && strings.HasSuffix(importPath, "/impl") {
				violations = append(violations, fmt.Sprintf("%s imports concrete implementation package %s", path, importPath))
			}
		}
	}
	violations = append(violations, controllerPipelineSourceViolations(path, source)...)
	ast.Inspect(file, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.CompositeLit:
			if _, anonymous := value.Type.(*ast.StructType); anonymous {
				violations = append(violations, fmt.Sprintf("%s constructs an anonymous fixed-schema value; declare a resource-owned DTO", path))
			}
		case *ast.CallExpr:
			selector, ok := value.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if selector.Sel.Name == "PathValue" && strings.Contains(filepath.ToSlash(path), "/controller/") &&
				!strings.HasSuffix(filepath.ToSlash(path), "/services/registry/internal/app/controller/helpers/http.go") {
				violations = append(violations, fmt.Sprintf("%s manually extracts a business path parameter; use typed request binding", path))
			}
			if packageName, ok := selector.X.(*ast.Ident); ok && packageName.Name == "json" && selector.Sel.Name == "NewDecoder" {
				violations = append(violations, fmt.Sprintf("%s decodes request bodies directly; use the Core typed request pipeline", path))
			}
			if selector.Sel.Name == "Query" {
				if receiver, ok := selector.X.(*ast.SelectorExpr); ok && receiver.Sel.Name == "URL" {
					violations = append(violations, fmt.Sprintf("%s parses query parameters directly; use the Core typed request pipeline", path))
				}
			}
		}
		return true
	})
	return violations
}

func controllerPipelineSourceViolations(path string, source []byte) []string {
	normalized := filepath.ToSlash(path)
	if !strings.Contains(normalized, "/controller/") || !strings.Contains(normalized, "/impl/") {
		return nil
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return []string{fmt.Sprintf("parse controller pipeline %s: %v", path, err)}
	}
	methods := make(map[string][]*ast.FuncDecl)
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Recv != nil {
			methods[function.Name.Name] = append(methods[function.Name.Name], function)
		}
	}
	var violations []string
	for name, functions := range methods {
		for _, function := range functions {
			if !isHTTPHandler(function) || controllerPipelineException(normalized, name) {
				continue
			}
			if !controllerMethodReachesPipeline(name, methods, map[string]bool{}) {
				violations = append(violations, fmt.Sprintf("%s handler %s does not reach a typed Core request pipeline", path, name))
				break
			}
		}
	}
	return violations
}

func isHTTPHandler(function *ast.FuncDecl) bool {
	if function.Type.Params == nil || len(function.Type.Params.List) < 2 {
		return false
	}
	writer := function.Type.Params.List[0].Type
	request := function.Type.Params.List[1].Type
	writerType, writerOK := writer.(*ast.SelectorExpr)
	requestPointer, pointerOK := request.(*ast.StarExpr)
	if !writerOK || writerType.Sel.Name != "ResponseWriter" || !pointerOK {
		return false
	}
	requestType, requestOK := requestPointer.X.(*ast.SelectorExpr)
	return requestOK && requestType.Sel.Name == "Request"
}

func controllerMethodReachesPipeline(name string, methods map[string][]*ast.FuncDecl, visiting map[string]bool) bool {
	if visiting[name] {
		return false
	}
	functions := methods[name]
	if len(functions) == 0 {
		return false
	}
	visiting[name] = true
	found := false
	for _, function := range functions {
		if function.Body == nil {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := controllerCallName(call.Fun)
			switch callee {
			case "Run", "RunStruct", "RunREST", "RunAuthorized", "RunAuthenticated":
				found = true
				return false
			}
			if len(methods[callee]) > 0 && controllerMethodReachesPipeline(callee, methods, visiting) {
				found = true
				return false
			}
			return true
		})
		if found {
			break
		}
	}
	delete(visiting, name)
	return found
}

func controllerCallName(expression ast.Expr) string {
	switch target := expression.(type) {
	case *ast.SelectorExpr:
		return target.Sel.Name
	case *ast.Ident:
		return target.Name
	case *ast.IndexExpr:
		return controllerCallName(target.X)
	case *ast.IndexListExpr:
		return controllerCallName(target.X)
	}
	return ""
}

func controllerPipelineException(path, method string) bool {
	return (strings.HasSuffix(path, "/identity/internal/app/controller/session/restricted/impl/session.go") && method == "Resolve") ||
		(strings.HasSuffix(path, "/integration/internal/app/controller/webhook/restricted/impl/webhook.go") && method == "GmailPush")
}
