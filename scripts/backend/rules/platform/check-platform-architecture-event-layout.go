package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func eventRootIssue(kind, resource string, files []string) string {
	return eventFileIssue(kind, resource, files)
}

func eventContractRoot(path string) bool {
	normalized := filepath.ToSlash(path)
	if !strings.Contains(normalized, "/internal/app/events/") || !strings.HasSuffix(normalized, ".go") {
		return false
	}
	base := filepath.Base(path)
	parent := filepath.Base(filepath.Dir(path))
	return base == parent+".go" && (strings.Contains(normalized, "/producers/") || strings.Contains(normalized, "/consumers/"))
}

func eventContractSourceViolation(source []byte) string {
	file, err := parser.ParseFile(token.NewFileSet(), "event-contract.go", source, parser.ParseComments)
	if err != nil {
		return "contract source does not parse"
	}
	foundInterface := false
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			return "contract root contains executable function declarations"
		case *ast.GenDecl:
			for _, spec := range value.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				switch typeSpec.Type.(type) {
				case *ast.InterfaceType:
					foundInterface = true
				case *ast.StructType:
					if typeSpec.Name.IsExported() {
						continue // exported value types may be part of a public contract
					}
					return "contract root contains a concrete implementation struct"
				}
			}
		}
	}
	if !foundInterface {
		return "contract root must declare an interface"
	}
	return ""
}

func eventFilesystemFixtureRejected() bool {
	root, err := os.MkdirTemp("", "event-layout-*")
	if err != nil {
		return false
	}
	defer os.RemoveAll(root)
	missing := filepath.Join(root, "missing", "impl")
	if err := os.MkdirAll(filepath.Dir(missing), 0o755); err != nil {
		return false
	}
	if _, err := goSourceNames(missing); !os.IsNotExist(err) {
		return false
	}
	empty := filepath.Join(root, "empty", "impl")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		return false
	}
	files, err := goSourceNames(empty)
	if err != nil || eventImplementationRootIssue("empty", files) == "" {
		return false
	}
	wrong := filepath.Join(root, "wrong", "impl")
	if err := os.MkdirAll(wrong, 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(filepath.Join(wrong, "producer.go"), []byte("package impl"), 0o600); err != nil {
		return false
	}
	files, err = goSourceNames(wrong)
	if err != nil || eventImplementationRootIssue("wrong", files) == "" {
		return false
	}
	extra := filepath.Join(root, "extra", "impl")
	if err := os.MkdirAll(extra, 0o755); err != nil {
		return false
	}
	for _, name := range []string{"extra.go", "changed.go"} {
		if err := os.WriteFile(filepath.Join(extra, name), []byte("package impl"), 0o600); err != nil {
			return false
		}
	}
	files, err = goSourceNames(extra)
	if err != nil || eventImplementationRootIssue("extra", files) == "" {
		return false
	}
	valid := filepath.Join(root, "valid", "impl")
	if err := os.MkdirAll(valid, 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(filepath.Join(valid, "valid.go"), []byte("package impl"), 0o600); err != nil {
		return false
	}
	files, err = goSourceNames(valid)
	if err != nil || eventImplementationRootIssue("valid", files) != "" {
		return false
	}
	nested := filepath.Join(root, "nested", "impl")
	if err := os.MkdirAll(filepath.Join(nested, "helpers"), 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(filepath.Join(nested, "nested.go"), []byte("package impl"), 0o600); err != nil {
		return false
	}
	if err := os.WriteFile(filepath.Join(nested, "helpers", "hidden.go"), []byte("package helpers"), 0o600); err != nil {
		return false
	}
	issue, err := eventImplementationDirectoryIssue(nested, "nested")
	return err == nil && issue != ""
}

func eventOperationRootIssue(operation string, files []string) string {
	return eventFileIssue("operation", operation, files)
}

func eventImplementationRootIssue(resource string, files []string) string {
	return eventFileIssue("implementation", resource, files)
}

func eventFileIssue(kind, resource string, files []string) string {
	expected := resource + ".go"
	if kind == "implementation" {
		expected = resource + ".go"
	}
	if kind == "operation" {
		expected = resource + ".go"
	}
	if len(files) != 1 || files[0] != expected {
		return fmt.Sprintf("%s root must contain only %s", kind, expected)
	}
	return ""
}

func eventPayloadOutsideDTO(path string, source []byte) bool {
	normalized := filepath.ToSlash(path)
	if !strings.Contains(normalized, "/internal/app/events/") {
		return false
	}
	if strings.Contains(normalized, "/internal/app/events/dto/") {
		return true
	}
	if strings.Contains(string(source), "@Event") {
		return true
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return false
	}
	for _, declaration := range file.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.TYPE {
			continue
		}
		for _, spec := range general.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			structure, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range structure.Fields.List {
				if field.Tag != nil && strings.Contains(field.Tag.Value, "json:") {
					return true
				}
			}
		}
	}
	return false
}

func eventImportViolation(sourcePath, importPath string) bool {
	service := serviceName(sourcePath)
	if service != "infrastructure" && (importPath == "github.com/nats-io/nats.go" || strings.HasPrefix(importPath, "github.com/nats-io/nats.go/") ||
		importPath == "github.com/ThreeDotsLabs/watermill" || strings.HasPrefix(importPath, "github.com/ThreeDotsLabs/watermill/") ||
		importPath == "github.com/ThreeDotsLabs/watermill-nats/v2" || strings.HasPrefix(importPath, "github.com/ThreeDotsLabs/watermill-nats/v2/")) {
		return true
	}
	return strings.Contains(importPath, "/mappers/") && strings.HasSuffix(importPath, "/impl") ||
		strings.Contains(importPath, "/validators/") && strings.HasSuffix(importPath, "/impl") ||
		(strings.Contains(importPath, "/repository/") || strings.Contains(importPath, "/providers/") || strings.Contains(importPath, "/externalService/") || strings.Contains(importPath, "/adapters/")) && strings.HasSuffix(importPath, "/impl") ||
		strings.Contains(importPath, "/internal/app/services/") && strings.HasSuffix(importPath, "/impl") ||
		importPath == "grovehub/services/infrastructure/client/messaging"
}

func eventDirectoryIssue(path string) string {
	normalized := filepath.ToSlash(path)
	marker := "/internal/app/events/"
	index := strings.Index(normalized, marker)
	if index < 0 {
		return ""
	}
	relative := strings.Trim(normalized[index+len(marker):], "/")
	parts := strings.Split(relative, "/")
	if len(parts) == 1 {
		switch parts[0] {
		case "producers", "consumers", "helpers", "constants":
			return ""
		default:
			return "unapproved standalone event package"
		}
	}
	if len(parts) == 2 && (parts[0] == "producers" || parts[0] == "consumers") && (parts[1] == "helpers" || parts[1] == "constants") {
		return ""
	}
	return ""
}
