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

func phase12ArchitectureViolations() []string {
	var violations []string
	sharedRoot := "backend/libs/platform"
	launcherRoot := "backend/projects/platform/launcher"
	cmdRoot := "backend/projects/platform/cmd"
	servicesRoot := "backend/projects/platform/services"
	workerFiles := 0
	for _, root := range []string{sharedRoot, launcherRoot, cmdRoot, servicesRoot} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if strings.Contains(path, "/internal/resources/tests") || strings.Contains(path, "/.generated") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, "/services/audit/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/identity/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/infrastructure/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/integration/internal/app/bootstrap/helpers/workers.go") {
				workerFiles++
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return fmt.Errorf("parse %s: %w", path, err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					continue
				}
				layer := map[string]string{sharedRoot: "shared", launcherRoot: "launcher", cmdRoot: "cmd", servicesRoot: "service"}[root]
				if phase12ImportForbidden(layer, importPath) {
					violations = append(violations, fmt.Sprintf("%s boundary violation: import %s from %s", layer, importPath, path))
				}
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("Phase 12 architecture scan failed for %s: %v", root, err))
		}
	}
	if workerFiles != 0 {
		violations = append(violations, fmt.Sprintf("service-owned duplicate worker lifecycle implementations remain: %d", workerFiles))
	}
	if err := filepath.WalkDir(servicesRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (strings.Contains(path, "/internal/resources/tests") || strings.Contains(path, "/.generated")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			if strings.ToLower(entry.Name()) != entry.Name() {
				violations = append(violations, fmt.Sprintf("mixed-case service package directory: %s", path))
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, spec := range file.Imports {
			importPath, _ := strconv.Unquote(spec.Path.Value)
			if strings.HasPrefix(importPath, "grovehub/launcher/") || strings.HasPrefix(importPath, "grovehub/cmd/") {
				violations = append(violations, fmt.Sprintf("service imports forbidden application package %s: %s", importPath, path))
			}
		}
		return nil
	}); err != nil {
		violations = append(violations, fmt.Sprintf("service dependency scan failed: %v", err))
	}
	if _, err := os.Stat("backend/libs/platform/bootstrap/internal/src/operations/workers/impl/workers.go"); err != nil {
		violations = append(violations, "shared worker lifecycle implementation is missing")
	}
	for _, obsolete := range []string{
		"backend/projects/platform/cmd/internal/src/bootstrap",
		"backend/projects/platform/cmd/internal/src/operations/execution",
		"backend/projects/platform/launcher/internal/src/services/serviceConfiguration",
	} {
		if exactDirectoryExists(obsolete) {
			violations = append(violations, fmt.Sprintf("obsolete Phase 12 package remains: %s", obsolete))
		}
	}
	return violations
}

func phase12FacadeViolations() []string {
	var violations []string
	launcher := "backend/projects/platform/launcher/launcher.go"
	if source, err := os.ReadFile(launcher); err != nil {
		violations = append(violations, err.Error())
	} else if file, err := parser.ParseFile(token.NewFileSet(), launcher, source, parser.ParseComments); err != nil {
		violations = append(violations, err.Error())
	} else {
		for _, declaration := range file.Decls {
			if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) != 0 {
				violations = append(violations, fmt.Sprintf("public Launcher contains operational function %s", fn.Name.Name))
			}
		}
	}
	bootstrap := "backend/libs/platform/bootstrap/bootstrap.go"
	if source, err := os.ReadFile(bootstrap); err != nil {
		violations = append(violations, err.Error())
	} else if file, err := parser.ParseFile(token.NewFileSet(), bootstrap, source, parser.ParseComments); err != nil {
		violations = append(violations, err.Error())
	} else {
		for _, declaration := range file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || fn.Body == nil || len(fn.Body.List) == 0 {
				continue
			}
			if fn.Name.Name != "NewRegistration" && fn.Name.Name != "NewBootstrap" {
				violations = append(violations, fmt.Sprintf("shared bootstrap public package contains operational function %s", fn.Name.Name))
			}
		}
	}
	commandBootstrap := "backend/projects/platform/launcher/internal/src/operations/command/bootstrap/bootstrap.go"
	if source, err := os.ReadFile(commandBootstrap); err != nil {
		violations = append(violations, err.Error())
	} else if publicFacadeSourceRejected(string(source)) {
		violations = append(violations, "public command bootstrap contains operational function bodies")
	}
	if !publicFacadeSourceRejected("package launcher\nfunc Run() { run() }") || publicFacadeSourceRejected("package launcher\nvar Run = impl.Run") {
		violations = append(violations, "public Launcher facade checker self-test failed")
	}
	if !sharedBootstrapSourceRejected("package bootstrap\nfunc BuildAll() { work() }") || sharedBootstrapSourceRejected("package bootstrap\nfunc NewBootstrap[T any]() {}") {
		violations = append(violations, "shared bootstrap facade checker self-test failed")
	}
	return violations
}

func publicFacadeSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "launcher.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) > 0 {
			return true
		}
	}
	return false
}

func sharedBootstrapSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "bootstrap.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) > 0 && fn.Name.Name != "NewRegistration" && fn.Name.Name != "NewBootstrap" {
			return true
		}
	}
	return false
}
