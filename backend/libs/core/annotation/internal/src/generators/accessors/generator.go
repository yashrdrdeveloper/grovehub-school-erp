// Package accessors generates implementations for @Accessor contracts.
package accessors

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"grovehub/libs/core/annotation/internal/src/generators/accessors/helpers"
)

func GenerateAll(backend string) error {
	services := filepath.Join(backend, "services")
	owners, err := os.ReadDir(services)
	if err != nil {
		return err
	}
	for _, owner := range owners {
		if !owner.IsDir() {
			continue
		}
		accessors := filepath.Join(services, owner.Name(), "internal", "app", "accessor")
		targets, err := accessorPackages(accessors)
		if os.IsNotExist(err) {
			if err := cleanStaleOutputs(filepath.Join(services, owner.Name(), ".generated", "internal", "app", "accessor"), nil); err != nil {
				return fmt.Errorf("service %s accessors: %w", owner.Name(), err)
			}
			continue
		}
		if err != nil {
			return err
		}
		allowedOutputs := map[string]bool{}
		for _, root := range targets {
			target, err := filepath.Rel(accessors, root)
			if err != nil {
				return err
			}
			target = filepath.ToSlash(target)
			methods, imports, annotated, err := helpers.Discover(root)
			if err != nil {
				return fmt.Errorf("service %s accessor %s: %w", owner.Name(), target, err)
			}
			outputPath := filepath.Join(services, owner.Name(), ".generated", "internal", "app", "accessor", filepath.FromSlash(target), "impl", "zz_accessors.gen.go")
			if !annotated {
				if err := os.Remove(outputPath); err != nil && !os.IsNotExist(err) {
					return err
				}
				continue
			}
			implementation := filepath.Join(root, "impl", filepath.Base(target)+".go")
			if err := helpers.ValidateImplementation(implementation, methods); err != nil {
				return fmt.Errorf("service %s accessor %s: %w", owner.Name(), target, err)
			}
			if err := helpers.ValidateTargets(backend, owner.Name(), target, implementation, methods); err != nil {
				return fmt.Errorf("service %s accessor %s: %w", owner.Name(), target, err)
			}
			accessorImport, err := moduleImportPath(backend, owner.Name(), target)
			if err != nil {
				return err
			}
			imports, _, err = helpers.PrepareImports(accessorImport, methods)
			if err != nil {
				return fmt.Errorf("service %s accessor %s: %w", owner.Name(), target, err)
			}
			if err := helpers.Write(outputPath, imports, methods); err != nil {
				return fmt.Errorf("service %s accessor %s: %w", owner.Name(), target, err)
			}
			allowedOutputs[filepath.Clean(outputPath)] = true
		}
		if err := cleanStaleOutputs(filepath.Join(services, owner.Name(), ".generated", "internal", "app", "accessor"), allowedOutputs); err != nil {
			return fmt.Errorf("service %s accessors: %w", owner.Name(), err)
		}
	}
	return nil
}

func accessorPackages(root string) ([]string, error) {
	var packages []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if path != root && (entry.Name() == "impl" || strings.HasPrefix(entry.Name(), ".")) {
			return filepath.SkipDir
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, item := range entries {
			if !item.IsDir() && strings.HasSuffix(item.Name(), ".go") && !strings.HasSuffix(item.Name(), "_test.go") {
				packages = append(packages, path)
				break
			}
		}
		return nil
	})
	return packages, err
}

func cleanStaleOutputs(root string, allowed map[string]bool) error {
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if os.IsNotExist(walkErr) {
			return nil
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "zz_accessors.gen.go" {
			return nil
		}
		if allowed[filepath.Clean(path)] {
			return nil
		}
		return os.Remove(path)
	})
	return err
}

func moduleImportPath(backend, service, target string) (string, error) {
	data, err := os.ReadFile(filepath.Join(backend, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return strings.TrimRight(fields[1], "/") + "/services/" + service + "/internal/app/accessor/" + filepath.ToSlash(target), nil
		}
	}
	return "", fmt.Errorf("module path not found in %s/go.mod", backend)
}
