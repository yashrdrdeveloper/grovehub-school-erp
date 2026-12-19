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

// clientAccessorSurfaceViolations keeps public Client packages contract-only
// and ensures Accessor declarations stay within the consuming service's
// internal application boundary. Cross-service Client imports are checked in
// the package import walk in main.
func clientAccessorSurfaceViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.Contains(normalized, "/client/") && !strings.Contains(normalized, "/internal/app/client/") {
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, issue := range publicClientSourceViolations(path, source) {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if strings.Contains(normalized, "/accessor/") && !strings.Contains(normalized, "/internal/app/accessor/") {
			violations = append(violations, fmt.Sprintf("%s declares an Accessor outside internal/app/accessor", path))
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("Client/Accessor architecture scan failed: %v", err))
	}
	return violations
}

func publicClientSourceViolations(path string, source []byte) []string {
	file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("parse public Client source: %v", err)}
	}
	var violations []string
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Body == nil || len(function.Body.List) == 0 {
			continue
		}
		violations = append(violations, fmt.Sprintf("public Client package contains function implementation %s", function.Name.Name))
	}
	return violations
}
