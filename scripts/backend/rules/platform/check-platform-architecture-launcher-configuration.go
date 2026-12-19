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

func phase12ConfigurationViolations() []string {
	var violations []string
	root := "backend/projects/platform/launcher/internal/src"
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && (strings.Contains(path, "/resources/tests") || strings.Contains(path, "/.generated")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(filepath.ToSlash(path), "/config/") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			importPath, _ := strconv.Unquote(spec.Path.Value)
			if importPath == "os" {
				if strings.Contains(string(source), "os.Getenv") {
					violations = append(violations, fmt.Sprintf("environment loading outside Launcher config: %s", path))
				}
			}
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("configuration ownership scan failed: %v", err))
	}
	return violations
}

func phase12ImportForbidden(layer, importPath string) bool {
	switch layer {
	case "shared":
		return strings.HasPrefix(importPath, "grovehub/services/") ||
			strings.HasPrefix(importPath, "grovehub/launcher/") ||
			strings.HasPrefix(importPath, "grovehub/projects/")
	case "launcher":
		return strings.HasPrefix(importPath, "grovehub/services/") &&
			(strings.HasSuffix(importPath, "/internal") || strings.Contains(importPath, "/internal/"))
	case "cmd":
		switch importPath {
		case "grovehub/launcher", "context", "io", "os", "os/signal", "syscall":
			return false
		default:
			return true
		}
	default:
		return false
	}
}

func exactDirectoryExists(path string) bool {
	parent, name := filepath.Dir(path), filepath.Base(path)
	entries, err := os.ReadDir(parent)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() == name {
			return true
		}
	}
	return false
}
