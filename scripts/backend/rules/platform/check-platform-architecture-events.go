package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func eventArchitectureViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && strings.Contains(normalized, "/internal/app/events/") {
			if issue := eventDirectoryIssue(normalized); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			if strings.HasSuffix(normalized, "/internal/app/events/projection") {
				violations = append(violations, fmt.Sprintf("%s retains the legacy parallel event projection package", path))
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			if strings.Contains(normalized, "/internal/app/events/") {
				violations = append(violations, fmt.Sprintf("%s contains event tests; place them under internal/resources/tests", path))
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if eventPayloadOutsideDTO(path, source) {
			violations = append(violations, fmt.Sprintf("%s declares an event schema outside the DTO layer", path))
		}
		if eventContractRoot(path) {
			if issue := eventContractSourceViolation(source); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if strings.Contains(normalized, "/internal/app/events/") {
			file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
			if err != nil {
				return fmt.Errorf("parse event source %s: %w", path, err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					continue
				}
				if eventImportViolation(normalized, importPath) {
					violations = append(violations, fmt.Sprintf("%s imports concrete or broker dependency %s", path, importPath))
				}
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("event architecture scan failed: %v", err))
	}
	for _, service := range []string{"foundation", "identity", "integration", "audit", "infrastructure", "registry"} {
		serviceRoot := filepath.Join(root, service, "internal", "app", "events")
		for _, kind := range []string{"producers", "consumers"} {
			resourceRoot := filepath.Join(serviceRoot, kind)
			resources, err := os.ReadDir(resourceRoot)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				violations = append(violations, fmt.Sprintf("read event %s %s: %v", service, kind, err))
				continue
			}
			for _, resource := range resources {
				if !resource.IsDir() {
					if resource.Name() == "helpers" || resource.Name() == "constants" {
						continue
					}
					violations = append(violations, fmt.Sprintf("%s has a source file at the %s collection root", filepath.Join(resourceRoot, resource.Name()), kind))
					continue
				}
				if resource.Name() == "helpers" || resource.Name() == "constants" {
					continue
				}
				resourcePath := filepath.Join(resourceRoot, resource.Name())
				resourceChildren, childErr := os.ReadDir(resourcePath)
				if childErr == nil {
					for _, child := range resourceChildren {
						if child.IsDir() && child.Name() != "impl" && child.Name() != "operations" && child.Name() != "helpers" && child.Name() != "constants" {
							violations = append(violations, fmt.Sprintf("%s: unapproved resource subdirectory %s", resourcePath, child.Name()))
						}
					}
				}
				resourceFiles, err := goSourceNames(resourcePath)
				if err != nil {
					violations = append(violations, fmt.Sprintf("read event resource %s: %v", resourcePath, err))
					continue
				}
				if issue := eventRootIssue(kind, resource.Name(), resourceFiles); issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", resourcePath, issue))
				}
				implementationPath := filepath.Join(resourcePath, "impl")
				if issue, err := eventImplementationDirectoryIssue(implementationPath, resource.Name()); err != nil {
					violations = append(violations, fmt.Sprintf("%s: required resource implementation directory is missing or unreadable", implementationPath))
				} else if issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", implementationPath, issue))
				}
				for _, category := range []string{"operations"} {
					categoryPath := filepath.Join(resourcePath, category)
					children, err := os.ReadDir(categoryPath)
					if os.IsNotExist(err) {
						continue
					}
					if err != nil {
						violations = append(violations, fmt.Sprintf("read event category %s: %v", categoryPath, err))
						continue
					}
					for _, child := range children {
						if !child.IsDir() {
							if strings.HasSuffix(child.Name(), ".go") && !strings.HasSuffix(child.Name(), "_test.go") {
								violations = append(violations, fmt.Sprintf("%s: operation collection may contain operation directories only", filepath.Join(categoryPath, child.Name())))
							}
							continue
						}
						files, err := goSourceNames(filepath.Join(categoryPath, child.Name()))
						if err != nil {
							violations = append(violations, fmt.Sprintf("read event operation %s: %v", child.Name(), err))
							continue
						}
						if category == "operations" {
							if issue := eventOperationRootIssue(child.Name(), files); issue != "" {
								violations = append(violations, fmt.Sprintf("%s: %s", filepath.Join(categoryPath, child.Name()), issue))
							}
							operationImpl := filepath.Join(categoryPath, child.Name(), "impl")
							if issue, implErr := eventImplementationDirectoryIssue(operationImpl, child.Name()); implErr != nil {
								violations = append(violations, fmt.Sprintf("%s: required operation implementation directory is missing or unreadable", operationImpl))
							} else if issue != "" {
								violations = append(violations, fmt.Sprintf("%s: %s", operationImpl, issue))
							}
						}
					}
				}
			}
		}
	}
	return violations
}

func eventImplementationDirectoryIssue(root, name string) (string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(files) != 1 || files[0] != name+".go" {
		return fmt.Sprintf("implementation directory must contain only %s.go", name), nil
	}
	return "", nil
}

func goSourceNames(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
