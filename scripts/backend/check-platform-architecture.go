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
	"regexp"
	"strconv"
	"strings"
)

const importPrefix = "grovehub/services/"

func main() {
	root := "backend/projects/platform/services"
	violations := sharedLibraryViolations()
	violations = append(violations, policyOwnershipViolations()...)
	violations = append(violations, registryCapabilityViolations()...)
	if !negativePolicyFixtureRejected() {
		violations = append(violations, "architecture checker self-test did not reject the relocated identityPolicies fixture")
	}
	if !negativeForeignSQLFixtureRejected() {
		violations = append(violations, "architecture checker self-test did not reject a foreign-schema SQL fixture")
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && (strings.Contains(path, "/internal/resources/tests") || strings.Contains(path, "/internal/generated")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".sql") {
			if owner := migrationOwner(path); owner != "" {
				if sql := foreignSchemaText(path, owner); len(sql) > 0 {
					violations = append(violations, sql...)
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		consumer := serviceName(path)
		if sql := foreignSchemaReferences(path, consumer); len(sql) > 0 {
			violations = append(violations, sql...)
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil || !strings.HasPrefix(importPath, importPrefix) {
				continue
			}
			rest := strings.TrimPrefix(importPath, importPrefix)
			provider, suffix, _ := strings.Cut(rest, "/")
			if provider == consumer {
				continue
			}
			if suffix == "internal" || strings.HasPrefix(suffix, "internal/") {
				violations = append(violations, fmt.Sprintf("%s imports foreign internal package %s", path, importPath))
				continue
			}
			if suffix == "" {
				if documentedCompositionException(path, importPath) || temporaryMailReconciliationException(path, importPath) {
					continue
				}
				violations = append(violations, fmt.Sprintf("%s imports foreign service root %s", path, importPath))
				continue
			}
			if strings.HasPrefix(suffix, "client/") &&
				(strings.Contains(path, "/internal/app/accessor/"+provider+"/") ||
					strings.Contains(path, "/internal/app/bootstrap/") ||
					(filepath.ToSlash(path) == "backend/projects/platform/services/foundation/bootstrap/bootstrap.go" && provider == "infrastructure") ||
					(filepath.ToSlash(path) == "backend/projects/platform/services/identity/bootstrap/bootstrap.go" && provider == "foundation") ||
					(filepath.ToSlash(path) == "backend/projects/platform/launcher/internal/src/bootstrap/impl/services.go") ||
					temporaryMailReconciliationException(path, importPath)) {
				continue
			}
			violations = append(violations, fmt.Sprintf("%s imports foreign public client %s outside accessor/composition", path, importPath))
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]", err)
		os.Exit(2)
	}
	if len(violations) != 0 {
		for _, violation := range violations {
			fmt.Fprintln(os.Stderr, "[ERROR]", violation)
		}
		os.Exit(1)
	}
	fmt.Println("[INFO] Platform service import boundaries passed")
}

func negativeForeignSQLFixtureRejected() bool {
	violations := foreignSchemasInText("identity-fixture.go", "identity", `SELECT p.gid FROM foundation.persons p`)
	return len(violations) == 1 && strings.Contains(violations[0], "foundation")
}

func sharedLibraryViolations() []string {
	var violations []string
	for _, module := range []string{"backend/libs/core", "backend/libs/platform"} {
		command := exec.Command("go", "list", "-deps", "./...")
		command.Dir = module
		command.Env = append(os.Environ(), "GOWORK=off", "GO111MODULE=on")
		output, err := command.CombinedOutput()
		if err != nil {
			violations = append(violations, fmt.Sprintf("%s package graph failed: %s", module, strings.TrimSpace(string(output))))
			continue
		}
		for _, imported := range strings.Split(string(output), "\n") {
			if strings.HasPrefix(imported, importPrefix) {
				violations = append(violations, fmt.Sprintf("shared library %s depends on platform service package %s", module, imported))
			}
		}
	}
	return violations
}

func policyOwnershipViolations() []string {
	var violations []string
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

func serviceName(path string) string {
	rel, _ := filepath.Rel("backend/projects/platform/services", path)
	name, _, _ := strings.Cut(rel, string(filepath.Separator))
	return name
}

func temporaryMailReconciliationException(path, importPath string) bool {
	// This isolated operator command remains until the Communication service
	// client replaces Integration reconciliation. Keep the exception tied to
	// the exact command and its explicit TODO marker.
	normalized := filepath.ToSlash(path)
	command := normalized == "backend/projects/platform/services/identity/internal/app/strategies/command/mailreconcile/mailreconcile.go"
	if !command {
		return false
	}
	if importPath != "grovehub/services/integration" && !strings.HasPrefix(importPath, "grovehub/services/integration/client/") {
		return false
	}
	return fileContains(path, "TODO(communication-service)")
}

func documentedCompositionException(path, importPath string) bool {
	return filepath.ToSlash(path) == "backend/projects/platform/launcher/internal/src/operations/command/bootstrap/bootstrap.go" &&
		importPath == "grovehub/services/infrastructure"
}

func fileContains(path, marker string) bool {
	contents, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(contents), marker)
}
