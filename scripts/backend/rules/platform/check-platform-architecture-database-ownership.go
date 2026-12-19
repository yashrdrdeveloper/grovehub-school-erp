package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func astWalk(file *ast.File, visit func(string)) {
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		value, err := strconv.Unquote(literal.Value)
		if err == nil {
			visit(value)
		}
		return true
	})
}

func foreignSchemaReferences(path, owner string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("parse SQL ownership source %s: %v", path, err)}
	}
	var violations []string
	astWalk(file, func(value string) {
		upper := strings.ToUpper(value)
		if !(strings.Contains(upper, "SELECT ") || strings.Contains(upper, "INSERT ") || strings.Contains(upper, "UPDATE ") || strings.Contains(upper, "DELETE ") || strings.Contains(upper, "JOIN ") || strings.Contains(upper, "TABLE ")) {
			return
		}
		violations = append(violations, foreignSchemasInText(path, owner, value)...)
	})
	return violations
}

func migrationOwner(path string) string {
	clean := filepath.ToSlash(path)
	prefix := "backend/projects/platform/services/"
	if !strings.HasPrefix(clean, prefix) || !strings.Contains(clean, "/internal/resources/migrations/") {
		return ""
	}
	rest := strings.TrimPrefix(clean, prefix)
	owner, _, _ := strings.Cut(rest, "/")
	return owner
}

func foreignSchemaText(path, owner string) []string {
	contents, err := os.ReadFile(path)
	if err != nil {
		return []string{fmt.Sprintf("read SQL ownership source %s: %v", path, err)}
	}
	return foreignSchemasInText(path, owner, string(contents))
}

func foreignSchemasInText(path, owner, value string) []string {
	value = regexp.MustCompile(`(?s)/\*.*?\*/|--[^\r\n]*`).ReplaceAllString(value, " ")
	schemas := []string{"foundation", "identity", "integration", "audit", "registry", "infrastructure"}
	var violations []string
	for _, schema := range schemas {
		if schema != owner && regexp.MustCompile(`(?i)\b`+schema+`\s*\.`).MatchString(value) {
			violations = append(violations, fmt.Sprintf("%s SQL references foreign schema %s", path, schema))
		}
	}
	return violations
}

func registryCapabilityViolations() []string {
	root := "backend/projects/platform/services/registry/internal/resources/migrations"
	foreignCode := regexp.MustCompile(`'(foundation|identity|integration|audit)\.[a-z0-9_.-]+'`)
	var violations []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".sql") {
			return walkErr
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, code := range foreignCode.FindAll(contents, -1) {
			violations = append(violations, fmt.Sprintf("Registry migration owns foreign capability %s in %s", code, path))
		}
		return nil
	})
	return violations
}
