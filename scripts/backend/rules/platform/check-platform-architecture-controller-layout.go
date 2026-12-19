package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func controllerArchitectureViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.Contains(normalized, "/internal/app/controller/") {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			violations = append(violations, fmt.Sprintf("%s contains controller tests; place them under internal/resources/tests", path))
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, violation := range controllerSourceViolations(path, source) {
			violations = append(violations, violation)
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("controller architecture scan failed: %v", err))
	}
	return violations
}

func controllerStructureViolations(root string) []string {
	var violations []string
	services, err := os.ReadDir(root)
	if err != nil {
		return []string{fmt.Sprintf("read Platform services: %v", err)}
	}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		controllerRoot := filepath.Join(root, service.Name(), "internal", "app", "controller")
		resources, err := os.ReadDir(controllerRoot)
		if err != nil {
			// Infrastructure has no HTTP controllers; its event and worker entry
			// points are checked by the transport boundary checks below.
			if service.Name() == "infrastructure" && os.IsNotExist(err) {
				continue
			}
			violations = append(violations, fmt.Sprintf("read controller root %s: %v", controllerRoot, err))
			continue
		}
		for _, resource := range resources {
			if !resource.IsDir() || resource.Name() == "constants" || resource.Name() == "helpers" || resource.Name() == "contracts" {
				continue
			}
			resourcePath := filepath.Join(controllerRoot, resource.Name())
			accesses, err := os.ReadDir(resourcePath)
			if err != nil {
				violations = append(violations, fmt.Sprintf("read controller resource %s: %v", resourcePath, err))
				continue
			}
			var accessCount int
			for _, child := range accesses {
				if child.IsDir() && child.Name() == "restricted" {
					accessCount++
					continue
				}
				if child.IsDir() && (child.Name() == "public" || child.Name() == "protected") {
					violations = append(violations, fmt.Sprintf("%s: Platform controllers must use only restricted access", filepath.Join(resourcePath, child.Name())))
					continue
				}
				if child.IsDir() && child.Name() != "constants" && child.Name() != "helpers" && child.Name() != "contracts" && child.Name() != "impl" {
					violations = append(violations, fmt.Sprintf("%s has unsupported controller access/category directory", filepath.Join(resourcePath, child.Name())))
				}
				if child.IsDir() && child.Name() == "impl" {
					violations = append(violations, fmt.Sprintf("%s places implementation outside an access/impl directory", filepath.Join(resourcePath, child.Name())))
				}
				if !child.IsDir() && strings.HasSuffix(child.Name(), ".go") && !strings.HasSuffix(child.Name(), "_test.go") {
					violations = append(violations, fmt.Sprintf("%s places controller Go source outside an access directory", filepath.Join(resourcePath, child.Name())))
				}
			}
			if accessCount == 0 {
				violations = append(violations, fmt.Sprintf("%s has no restricted controller access directory", resourcePath))
			}
			for _, access := range accesses {
				if !access.IsDir() || access.Name() != "restricted" {
					continue
				}
				accessPath := filepath.Join(resourcePath, access.Name())
				entries, err := os.ReadDir(accessPath)
				if err != nil {
					violations = append(violations, fmt.Sprintf("read controller access %s: %v", accessPath, err))
					continue
				}
				var roots []string
				for _, entry := range entries {
					if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
						roots = append(roots, entry.Name())
						source, sourceErr := os.ReadFile(filepath.Join(accessPath, entry.Name()))
						if sourceErr != nil {
							violations = append(violations, fmt.Sprintf("read controller contract %s: %v", filepath.Join(accessPath, entry.Name()), sourceErr))
						} else if !strings.Contains(string(source), "@Access RESTRICTED") || !strings.Contains(string(source), "@Exposure INTERNAL") {
							violations = append(violations, fmt.Sprintf("%s: restricted controllers must declare RESTRICTED access and INTERNAL exposure", filepath.Join(accessPath, entry.Name())))
						}
					}
				}
				implementationPath := filepath.Join(accessPath, "impl")
				implementations, implementationErr := os.ReadDir(implementationPath)
				implementationExists := implementationErr == nil
				if implementationErr != nil && !os.IsNotExist(implementationErr) {
					violations = append(violations, fmt.Sprintf("read controller implementation %s: %v", implementationPath, implementationErr))
				}
				var implementationFiles []string
				for _, implementation := range implementations {
					if !implementation.IsDir() && strings.HasSuffix(implementation.Name(), ".go") && !strings.HasSuffix(implementation.Name(), "_test.go") {
						implementationFiles = append(implementationFiles, implementation.Name())
					}
				}
				if issue := controllerAccessLayoutIssue(service.Name(), resource.Name(), access.Name(), roots, implementationExists, implementationFiles); issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", accessPath, issue))
				}
			}
		}
	}
	return violations
}

func controllerAccessLayoutIssue(service, resource, access string, contracts []string, implementationExists bool, implementations []string) string {
	contractName := resource + ".go"
	if len(contracts) != 1 || contracts[0] != contractName {
		return fmt.Sprintf("must contain exactly the %s resource contract; found %v", contractName, contracts)
	}
	if !implementationExists {
		return fmt.Sprintf("missing required impl/%s.go implementation directory", resource)
	}
	return controllerImplementationFilesIssue(resource, implementations)
}

func controllerImplementationFilesIssue(resource string, filenames []string) string {
	if len(filenames) != 1 || filenames[0] != resource+".go" {
		return fmt.Sprintf("impl must contain only %s.go; found %v", resource, filenames)
	}
	return ""
}
