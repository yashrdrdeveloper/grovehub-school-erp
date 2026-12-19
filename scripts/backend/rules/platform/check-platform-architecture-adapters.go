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

func adapterArchitectureViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() {
			if strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/") {
				return filepath.SkipDir
			}
			if issue := adapterDirectorySourceViolation(path); issue != "" {
				violations = append(violations, issue)
			}
			return nil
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
				return err
			}
			if issue := adapterImportSourceViolation(path, importPath); issue != "" {
				violations = append(violations, issue)
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("adapter architecture scan failed: %v", err))
	}
	return violations
}

func adapterDirectorySourceViolation(path string) string {
	normalized := filepath.ToSlash(path)
	if strings.HasSuffix(normalized, "/internal/app/externalService") || strings.Contains(normalized, "/internal/app/externalService/") {
		return normalized + " uses the legacy externalService hierarchy; use internal/app/adapters"
	}
	if strings.HasSuffix(normalized, "/internal/app/providers") || strings.Contains(normalized, "/internal/app/providers/") {
		return normalized + " uses the legacy standalone providers hierarchy; use internal/app/adapters"
	}
	if strings.Contains(normalized, "/internal/app/adapters/adapters/") || strings.Contains(normalized, "/internal/app/adapters/mail/mail/") || strings.Contains(normalized, "/internal/app/adapters/messaging/messaging/") {
		return normalized + " contains a redundant nested adapter directory"
	}
	return ""
}

func adapterImportSourceViolation(sourcePath, importPath string) string {
	source := filepath.ToSlash(sourcePath)
	if strings.Contains(importPath, "/internal/app/externalService/") || strings.Contains(importPath, "/internal/app/providers/") {
		return source + " imports legacy adapter path " + importPath
	}
	if strings.Contains(importPath, "/internal/app/adapters/") {
		parts := strings.Split(importPath, "/")
		if len(parts) > 3 && parts[0] == "grovehub" && parts[1] == "services" && serviceName(sourcePath) != parts[2] {
			return source + " imports a concrete or private adapter owned by another service: " + importPath
		}
	}
	underAdapters := strings.Contains(source, "/internal/app/adapters/")
	underBusinessService := strings.Contains(source, "/internal/app/services/")
	underApplicationWorkflow := strings.Contains(source, "/internal/app/services/") || strings.Contains(source, "/internal/app/events/") || strings.Contains(source, "/internal/app/controller/") || strings.Contains(source, "/internal/app/client/") || strings.Contains(source, "/internal/app/accessor/")
	if underApplicationWorkflow && !underAdapters && !strings.Contains(source, "/internal/app/bootstrap/") && concreteAdapterImport(importPath) {
		return source + " application workflow imports a concrete vendor adapter " + importPath
	}
	if underAdapters && (strings.Contains(importPath, "/internal/app/services/") || strings.Contains(importPath, "/internal/app/repository/") || strings.Contains(importPath, "/internal/app/controller/") || strings.Contains(importPath, "/internal/app/events/")) {
		return source + " adapter imports application business workflow package " + importPath
	}
	if underBusinessService && concreteExternalSDKImport(importPath) {
		return source + " business service imports concrete external SDK " + importPath
	}
	if (strings.Contains(source, "/client/") || strings.Contains(source, "/accessor/")) && concreteExternalSDKImport(importPath) {
		return source + " exposes or consumes a concrete external SDK outside its adapter: " + importPath
	}
	return ""
}

// Concrete adapters expose an entrypoint alongside an impl directory. Discover
// those boundaries from the service tree so new vendors are covered as well.
func concreteAdapterImport(importPath string) bool {
	parts := strings.Split(importPath, "/")
	if len(parts) < 7 || parts[0] != "grovehub" || parts[1] != "services" ||
		parts[3] != "internal" || parts[4] != "app" || parts[5] != "adapters" {
		return false
	}
	// Only an adapter entrypoint or its implementation is concrete. Sibling
	// contracts, constants and DTO packages remain capability-neutral.
	for end := 7; end <= len(parts); end++ {
		candidate := filepath.Join(append([]string{"backend/projects/platform/services"}, parts[2:end]...)...)
		if info, err := os.Stat(filepath.Join(candidate, "impl")); err == nil && info.IsDir() {
			if end == len(parts) || parts[end] == "impl" {
				return true
			}
		}
	}
	return false
}

func concreteExternalSDKImport(importPath string) bool {
	for _, prefix := range []string{
		"github.com/nats-io/", "github.com/ThreeDotsLabs/watermill", "github.com/ThreeDotsLabs/watermill-nats/",
		"google.golang.org/api/", "golang.org/x/oauth2/", "github.com/microsoftgraph/", "github.com/Azure/azure-sdk-for-go/",
	} {
		if importPath == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(importPath, prefix) {
			return true
		}
	}
	return false
}

func serviceName(path string) string {
	rel, _ := filepath.Rel("backend/projects/platform/services", path)
	name, _, _ := strings.Cut(rel, string(filepath.Separator))
	return name
}

func documentedCompositionException(path, importPath string) bool {
	return filepath.ToSlash(path) == "backend/projects/platform/launcher/internal/src/operations/command/bootstrap/bootstrap.go" &&
		importPath == "grovehub/services/infrastructure"
}
