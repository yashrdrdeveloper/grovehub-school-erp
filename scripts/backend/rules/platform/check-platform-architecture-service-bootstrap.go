package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Public bootstrap packages expose aliases and constructor references only.
func publicBootstrapViolations(source string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), "bootstrap.go", source, 0)
	if err != nil {
		return []string{err.Error()}
	}
	var issues []string
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			issues = append(issues, "public bootstrap implements "+d.Name.Name)
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			for _, spec := range d.Specs {
				switch v := spec.(type) {
				case *ast.TypeSpec:
					if !v.Assign.IsValid() {
						issues = append(issues, "public bootstrap defines type "+v.Name.Name)
					}
				case *ast.ValueSpec:
					for _, value := range v.Values {
						switch value.(type) {
						case *ast.SelectorExpr, *ast.BasicLit:
						default:
							issues = append(issues, "public bootstrap contains an initialized expression")
						}
					}
				}
			}
		}
	}
	return issues
}

func bootstrapImportViolation(path, imp string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(imp, importPrefix) {
		return ""
	}
	parts := strings.Split(imp, "/")
	if len(parts) < 4 || !(parts[3] == "bootstrap" || (len(parts) >= 6 && parts[3] == "internal" && parts[4] == "app" && parts[5] == "bootstrap")) {
		return ""
	}
	owner := serviceName(path)
	if path == "backend/projects/platform/services/"+owner+"/main.go" && owner == parts[2] {
		return ""
	}
	if owner != parts[2] {
		return path + " imports foreign service bootstrap " + imp
	}
	if strings.Contains(path, "/internal/app/bootstrap/") || strings.Contains(path, "/internal/app/bootstrap.") ||
		strings.Contains(path, "/"+owner+"/bootstrap/") {
		return ""
	}
	return path + " imports service bootstrap " + imp
}

func bootstrapDirectoryViolation(path string) string {
	path = filepath.ToSlash(path)
	marker := "/internal/app/bootstrap/"
	_, relative, ok := strings.Cut(path, marker)
	if !ok || relative == "" {
		return ""
	}
	first, _, _ := strings.Cut(relative, "/")
	switch first {
	case "impl", "constants", "helpers", "contracts":
		return ""
	default:
		return path + " is an obsolete bootstrap composition directory"
	}
}

func bootstrapArchitectureViolations(root string) []string {
	var issues []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if issue := bootstrapDirectoryViolation(path); issue != "" {
				issues = append(issues, issue)
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(filepath.ToSlash(path), "/resources/") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(path)
		if strings.HasSuffix(rel, "/bootstrap/bootstrap.go") && !strings.Contains(rel, "/internal/") && strings.Count(rel, "/") == 6 {
			for _, issue := range publicBootstrapViolations(string(source)) {
				issues = append(issues, path+": "+issue)
			}
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if issue := bootstrapImportViolation(path, imp); issue != "" {
				issues = append(issues, issue)
			}
		}
		if strings.Contains(rel, "/internal/app/bootstrap/") && (strings.HasSuffix(rel, "/build.go") || strings.HasSuffix(rel, "/entrypoint.go")) {
			issues = append(issues, path+" is a redundant bootstrap entrypoint")
		}
		return nil
	})
	if err != nil {
		issues = append(issues, err.Error())
	}
	return issues
}
