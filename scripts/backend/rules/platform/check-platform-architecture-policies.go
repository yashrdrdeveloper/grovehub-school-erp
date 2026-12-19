package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func sharedLibraryViolations() []string {
	var violations []string
	for _, library := range []string{"core", "platform"} {
		module := filepath.Join("backend/libs", library)
		command := exec.Command("go", "list", "-deps", "./...")
		command.Dir = module
		command.Env = append(os.Environ(), "GOWORK=off", "GO111MODULE=on")
		output, err := command.CombinedOutput()
		if err != nil {
			violations = append(violations, fmt.Sprintf("%s package graph failed: %s", module, strings.TrimSpace(string(output))))
			continue
		}
		for _, imported := range strings.Split(string(output), "\n") {
			if forbiddenSharedDependency(library, imported) {
				violations = append(violations, fmt.Sprintf("shared library %s has forbidden dependency on %s", library, imported))
			}
		}
	}
	if !forbiddenSharedDependency("core", "grovehub/libs/platform/bootstrap") ||
		forbiddenSharedDependency("platform", "grovehub/libs/core/events") ||
		forbiddenSharedDependency("platform", "grovehub/libs/platform/bootstrap") {
		violations = append(violations, "shared library dependency checker self-test failed")
	}
	return violations
}

func forbiddenSharedDependency(library, imported string) bool {
	switch library {
	case "core":
		return strings.HasPrefix(imported, "grovehub/libs/platform/") ||
			strings.HasPrefix(imported, importPrefix) ||
			strings.Contains(imported, "/backend/projects/")
	case "platform":
		return strings.HasPrefix(imported, importPrefix) ||
			strings.Contains(imported, "/backend/projects/")
	default:
		return true
	}
}

func policyOwnershipViolations() []string {
	var violations []string
	for _, root := range []string{"backend/libs/core", "backend/libs/platform"} {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return walkErr
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			if launcherPolicyMap(file) {
				violations = append(violations, fmt.Sprintf("shared library contains a service-owned route/capability policy map in %s", path))
			}
			return nil
		})
	}
	for _, root := range []string{"backend/libs/platform/gateway", "backend/projects/platform/launcher"} {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return walkErr
			}
			normalized := filepath.ToSlash(path)
			if strings.Contains(normalized, "/gateway/policies/") || strings.Contains(normalized, "/gateway/workload/strategies/") {
				violations = append(violations, fmt.Sprintf("service policy/strategy is stored in shared gateway or Launcher: %s", path))
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			if strings.HasPrefix(root, "backend/projects/platform/launcher") && launcherPolicyMap(file) {
				violations = append(violations, fmt.Sprintf("Launcher contains a service-owned route/capability policy map in %s", path))
			}
			return nil
		})
	}
	return violations
}

func servicePolicyLiteral(value string) bool {
	for _, service := range []string{"identity", "foundation", "integration", "audit", "registry"} {
		if strings.HasPrefix(value, "/"+service+"/") || (!strings.Contains(value, "/") && strings.HasPrefix(value, service+".")) {
			return true
		}
	}
	return false
}

func launcherPolicyMap(file *ast.File) bool {
	policyMap := false
	serviceLiteral := false
	ast.Inspect(file, func(node ast.Node) bool {
		if mapping, ok := node.(*ast.MapType); ok {
			if selector, ok := mapping.Value.(*ast.SelectorExpr); ok && selector.Sel.Name == "RoutePolicy" {
				policyMap = true
			}
			if ident, ok := mapping.Value.(*ast.Ident); ok && ident.Name == "RoutePolicy" {
				policyMap = true
			}
		}
		if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
			if value, err := strconv.Unquote(literal.Value); err == nil && servicePolicyLiteral(value) {
				serviceLiteral = true
			}
		}
		return true
	})
	return policyMap && serviceLiteral
}

func negativePolicyFixtureRejected() bool {
	fixture := `package launcher
type RoutePolicy struct { Capability string }
func identityPolicies() map[string]RoutePolicy {
	return map[string]RoutePolicy{"POST /identity/protected/accounts": {Capability: "identity.accounts.search"}}
}`
	file, err := parser.ParseFile(token.NewFileSet(), "identity-policy.go.fixture", fixture, parser.AllErrors)
	return err == nil && launcherPolicyMap(file)
}
