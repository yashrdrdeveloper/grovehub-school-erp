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

const importPrefix = "grovehub/services/"

func main() {
	root := "backend/projects/platform/services"
	var violations []string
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
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		consumer := serviceName(path)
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
					filepath.Base(path) == "main.go" || temporaryMailReconciliationException(path, importPath)) {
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
	adapter := normalized == "backend/projects/platform/services/identity/client/invitation/reconciliation.go"
	if !command && !adapter {
		return false
	}
	if command && importPath != "grovehub/services/integration" && !strings.HasPrefix(importPath, "grovehub/services/integration/client/") {
		return false
	}
	if adapter && importPath != "grovehub/services/integration/client/mail" {
		return false
	}
	return fileContains(path, "TODO(communication-service)")
}

func documentedCompositionException(path, importPath string) bool {
	if filepath.ToSlash(path) != "backend/projects/platform/services/audit/internal/app/strategies/command/auditreplay/helpers/replay.go" ||
		importPath != "grovehub/services/infrastructure" {
		return false
	}
	return fileContains(path, "Infrastructure-owned replay source")
}

func fileContains(path, marker string) bool {
	contents, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(contents), marker)
}
