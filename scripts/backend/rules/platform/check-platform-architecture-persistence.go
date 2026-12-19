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

func identityServicePersistenceViolations() []string {
	root := "backend/projects/platform/services/identity/internal/app/services"
	var violations []string
	for _, resource := range []string{"authorization/authority", "authorization/readmodel", "approvalpolicy", "bootstrapadmin", "capability", "projectcatalog", "rbacprovision"} {
		path := filepath.Join(root, resource)
		err := filepath.WalkDir(path, func(filePath string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
				return nil
			}
			source, err := os.ReadFile(filePath)
			if err != nil {
				return err
			}
			if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("Identity %s persistence scan failed: %v", resource, err))
		}
	}
	return violations
}

func registryServicePersistenceViolations() []string {
	root := "backend/projects/platform/services/registry/internal/app/services/authorization/readmodel"
	var violations []string
	err := filepath.WalkDir(root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		if issue := concreteRepositoryImportSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("Registry authorization readmodel persistence scan failed: %v", err))
	}
	return violations
}

func concreteRepositoryImportSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "service.go", source, parser.ImportsOnly)
	if err != nil {
		return "source did not parse"
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		repositoryIndex := strings.Index(importPath, "/internal/app/repository/")
		if repositoryIndex < 0 {
			continue
		}
		repositoryPath := importPath[repositoryIndex+len("/internal/app/repository/"):]
		if strings.HasSuffix(repositoryPath, "/impl") || strings.Contains(repositoryPath, "/impl/") {
			return fmt.Sprintf("service code imports concrete repository implementation %s", importPath)
		}
	}
	return ""
}

func allServicePersistenceViolations() []string {
	root := "backend/projects/platform/services"
	var violations []string
	err := filepath.WalkDir(root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(filePath)
		if entry.IsDir() || !strings.Contains(normalized, "/internal/app/services/") || !strings.HasSuffix(normalized, ".go") || strings.HasSuffix(normalized, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		if issue := concreteRepositoryImportSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("Platform service persistence scan failed: %v", err))
	}
	return violations
}

func identityServicePersistenceSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "identity-service.go", source, parser.ImportsOnly)
	if err != nil {
		return "source did not parse"
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if importPath == "gorm.io/gorm" || importPath == "database/sql" {
			return fmt.Sprintf("service code imports concrete persistence package %s", importPath)
		}
	}
	file, err = parser.ParseFile(token.NewFileSet(), "identity-service.go", source, parser.AllErrors)
	if err != nil {
		return "source did not parse"
	}
	var method string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && (selector.Sel.Name == "Exec" || selector.Sel.Name == "Raw" || selector.Sel.Name == "Transaction") {
			method = selector.Sel.Name
		}
		return true
	})
	if method != "" {
		return fmt.Sprintf("service code calls direct database method %s", method)
	}
	return ""
}

func permissionOwnershipViolations() []string {
	root := "backend/projects/platform/services/identity/internal/app"
	foreignAuditDefinition := regexp.MustCompile(`\b(AuditManagement|AuditView)\b|IDENTITY_AUDIT_(MANAGEMENT|VIEW)`)
	var violations []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if match := foreignAuditDefinition.Find(contents); match != nil {
			violations = append(violations, fmt.Sprintf("Identity contains an Audit-owned permission or feature definition in %s: %s", path, match))
		}
		return nil
	})
	return violations
}

func negativeForeignSQLFixtureRejected() bool {
	violations := foreignSchemasInText("identity-fixture.go", "identity", `SELECT p.gid FROM foundation.persons p`)
	return len(violations) == 1 && strings.Contains(violations[0], "foundation")
}
