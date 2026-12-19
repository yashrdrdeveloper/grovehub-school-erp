package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func gatewayArchitectureViolations() []string {
	var issues []string
	for _, root := range []string{"backend/libs/core/gateway", "backend/libs/platform/gateway"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if strings.HasPrefix(imp, importPrefix) || strings.Contains(imp, "/internal/app/repository") || strings.Contains(imp, "/internal/app/services/") {
					issues = append(issues, fmt.Sprintf("%s imports service/business implementation %s", path, imp))
				}
			}
			if isGatewayFacade(path) {
				for _, issue := range gatewayFacadeSourceViolations(file) {
					issues = append(issues, path+": "+issue)
				}
			}
			for _, declaration := range file.Decls {
				general, ok := declaration.(*ast.GenDecl)
				if !ok || general.Tok != token.VAR {
					continue
				}
				for _, spec := range general.Specs {
					value, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					if containsMutableGatewayState(value.Type) {
						issues = append(issues, fmt.Sprintf("%s declares global mutable Gateway state", path))
					}
					for _, expression := range value.Values {
						if containsMutableGatewayState(expression) {
							issues = append(issues, fmt.Sprintf("%s declares global mutable Gateway state", path))
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			issues = append(issues, err.Error())
		}
	}
	if len(gatewayFacadeSourceViolations(parseSource("package gateway\nfunc New() { run() }"))) == 0 ||
		!containsMutableGatewayState(parseExpression("map[string]int{}")) {
		issues = append(issues, "Gateway architecture checker self-test failed")
	}
	return issues
}

func isGatewayFacade(path string) bool {
	rel := filepath.ToSlash(path)
	return rel == "backend/libs/core/gateway/gateway.go" || rel == "backend/libs/platform/gateway/gateway.go" ||
		rel == "backend/libs/platform/gateway/workload/delegation/delegation.go"
}

func gatewayFacadeSourceViolations(file *ast.File) []string {
	var issues []string
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			if value.Body != nil {
				issues = append(issues, "public Gateway facade contains operational function body")
			}
		case *ast.GenDecl:
			if value.Tok != token.VAR {
				continue
			}
			for _, item := range value.Specs {
				spec, ok := item.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if len(spec.Names) == 1 && spec.Names[0].Name == "_" {
					continue // compile-time interface assertions are not facade operations.
				}
				for _, expression := range spec.Values {
					if _, ok := expression.(*ast.CallExpr); ok {
						issues = append(issues, "public Gateway facade constructs an implementation instead of exposing a reference")
					}
				}
			}
		}
	}
	return issues
}

func containsMutableGatewayState(node ast.Node) bool {
	if node == nil {
		return false
	}
	mutable := false
	ast.Inspect(node, func(candidate ast.Node) bool {
		switch value := candidate.(type) {
		case *ast.MapType:
			mutable = true
			return false
		case *ast.ArrayType:
			if value.Len == nil {
				mutable = true
				return false
			}
			mutable = true
			return false
		case *ast.SelectorExpr:
			if value.Sel.Name == "Mutex" || value.Sel.Name == "RWMutex" {
				mutable = true
				return false
			}
		case *ast.CallExpr:
			if function, ok := value.Fun.(*ast.Ident); ok && function.Name == "make" && len(value.Args) > 0 {
				switch value.Args[0].(type) {
				case *ast.MapType:
					mutable = true
					return false
				case *ast.ArrayType:
					mutable = true
					return false
				}
			}
		case *ast.CompositeLit:
			if _, ok := value.Type.(*ast.MapType); ok {
				mutable = true
				return false
			}
		}
		return true
	})
	return mutable
}
