package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func phase12CommandViolations() []string {
	var violations []string
	contractPath := "backend/libs/platform/command/command.go"
	source, err := os.ReadFile(contractPath)
	if err != nil {
		return []string{fmt.Sprintf("read command contract: %v", err)}
	}
	file, err := parser.ParseFile(token.NewFileSet(), contractPath, source, 0)
	if err != nil {
		return []string{fmt.Sprintf("parse command contract: %v", err)}
	}
	contextAware := false
	for _, declaration := range file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != "Command" {
				continue
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, method := range iface.Methods.List {
				fn, ok := method.Type.(*ast.FuncType)
				if !ok || len(method.Names) == 0 || method.Names[0].Name != "Run" || fn.Params == nil || len(fn.Params.List) == 0 {
					continue
				}
				selector, ok := fn.Params.List[0].Type.(*ast.SelectorExpr)
				if ok && selector.Sel.Name == "Context" {
					if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "context" {
						contextAware = true
					}
				}
			}
		}
	}
	if !contextAware {
		violations = append(violations, "shared command contract does not accept context.Context")
	}
	if !commandContextSourceRejected("package command\ntype Command interface { Run(args []string) int }") || commandContextSourceRejected("package command\ntype Command interface { Run(ctx context.Context, args []string) int }") {
		violations = append(violations, "command context checker self-test failed")
	}
	for _, root := range []string{"backend/projects/platform/launcher/internal/src/strategies", "backend/projects/platform/services"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() && (strings.Contains(path, "/resources/tests") || strings.Contains(path, "/.generated")) {
				return filepath.SkipDir
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if !strings.Contains(filepath.ToSlash(path), "/strategies/command/") && !strings.Contains(filepath.ToSlash(path), "/operations/cli/") {
				return nil
			}
			contents, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if strings.Contains(string(contents), "context.WithTimeout(context.Background()") {
				violations = append(violations, fmt.Sprintf("operator command detaches its timeout from command context: %s", path))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("command context scan failed for %s: %v", root, err))
		}
	}
	return violations
}

func commandContextSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "command.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != "Command" {
				continue
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, method := range iface.Methods.List {
				if method.Names[0].Name == "Run" {
					fn := method.Type.(*ast.FuncType)
					return len(fn.Params.List) == 0 || func() bool {
						if selector, ok := fn.Params.List[0].Type.(*ast.SelectorExpr); ok {
							return selector.Sel.Name != "Context"
						}
						return true
					}()
				}
			}
		}
	}
	return true
}
