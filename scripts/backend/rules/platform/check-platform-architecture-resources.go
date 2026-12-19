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

func resourceRootViolations(root string) []string {
	var violations []string
	services, err := os.ReadDir(root)
	if err != nil {
		return []string{fmt.Sprintf("read Platform services: %v", err)}
	}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		resourcesRoot := filepath.Join(root, service.Name(), "internal", "app", "services")
		resources, err := os.ReadDir(resourcesRoot)
		if err != nil {
			continue
		}
		for _, resource := range resources {
			if !resource.IsDir() || (resource.Name() == "helpers" && (service.Name() == "audit" || service.Name() == "registry")) {
				continue
			}
			path := filepath.Join(resourcesRoot, resource.Name())
			entries, err := os.ReadDir(path)
			if err != nil {
				violations = append(violations, fmt.Sprintf("read resource root %s: %v", path, err))
				continue
			}
			files := make([]string, 0, 1)
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
					files = append(files, entry.Name())
				}
			}
			if issue := validateResourceRoot(resource.Name(), files); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
	}
	return violations
}

func validateResourceRoot(resource string, files []string) string {
	if len(files) != 1 || files[0] != resource+".go" {
		return fmt.Sprintf("resource root must contain only %s.go; found %v", resource, files)
	}
	return ""
}

func operationRootViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if !entry.IsDir() || entry.Name() != "operations" {
			return nil
		}
		serviceMarker := "/internal/app/services/"
		resourcePath, ok := strings.CutPrefix(normalized, strings.SplitN(normalized, serviceMarker, 2)[0]+serviceMarker)
		if !ok {
			return nil
		}
		parts := strings.Split(resourcePath, "/")
		if len(parts) != 2 || parts[1] != "operations" {
			return nil
		}
		children, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, child := range children {
			if !child.IsDir() {
				continue
			}
			operationPath := filepath.Join(path, child.Name())
			files, err := os.ReadDir(operationPath)
			if err != nil {
				return err
			}
			var goFiles []string
			for _, file := range files {
				if !file.IsDir() && strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), "_test.go") {
					goFiles = append(goFiles, file.Name())
				}
			}
			if issue := validateOperationRoot(child.Name(), goFiles); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", operationPath, issue))
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("operation root scan failed: %v", err))
	}
	return violations
}

func validateOperationRoot(operation string, goFiles []string) string {
	expected := operation + ".go"
	if len(goFiles) != 1 || goFiles[0] != expected {
		return fmt.Sprintf("expected exactly one root entry %q, found %v", expected, goFiles)
	}
	return ""
}

func operationContractViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if !entry.IsDir() || entry.Name() != "operations" {
			return nil
		}
		operations, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, operation := range operations {
			if !operation.IsDir() {
				continue
			}
			operationPath := filepath.Join(path, operation.Name())
			if _, err := os.Stat(filepath.Join(operationPath, "impl")); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return err
			}
			contract := filepath.Join(operationPath, operation.Name()+".go")
			source, err := os.ReadFile(contract)
			if err != nil {
				violations = append(violations, fmt.Sprintf("%s: operation with impl/ must define its contract at %s", operationPath, contract))
				continue
			}
			if issue := operationContractSourceViolation(string(source)); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", contract, issue))
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("operation contract scan failed: %v", err))
	}
	return violations
}

func operationContractSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "operation.go", source, parser.AllErrors)
	if err != nil {
		return "operation contract source did not parse"
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Body != nil {
			return fmt.Sprintf("operation root contains executable function %s; move it into impl/", function.Name.Name)
		}
	}
	return ""
}

func constantsFunctionViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parts := strings.Split(normalized, "/")
		inConstants := false
		for _, part := range parts {
			if part == "constants" {
				inConstants = true
				break
			}
		}
		if !inConstants {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if issue := constantsFunctionSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("constants package scan failed: %v", err))
	}
	return violations
}

func constantsFunctionSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "constants.go", source, parser.AllErrors)
	if err != nil {
		return "source did not parse"
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Body != nil {
			return fmt.Sprintf("executable function %s belongs in a helpers or implementation package", function.Name.Name)
		}
	}
	return ""
}
