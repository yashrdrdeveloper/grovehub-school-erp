package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"grovehub/libs/core/annotation/internal/src/helpers/layout"
)

func destinationType(backend, modulePath, service string, imports []layout.ImportBinding, expr ast.Expr) ([]string, error) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return nil, fmt.Errorf("mapped return type must be an imported DTO struct")
	}
	alias, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil, fmt.Errorf("unsupported destination type")
	}
	var importPath string
	for _, entry := range imports {
		if entry.Name == alias.Name {
			importPath = entry.Path
			break
		}
	}
	servicePrefix := modulePath + "/services/" + service + "/"
	if service == "" || !strings.HasPrefix(importPath, servicePrefix) {
		return nil, fmt.Errorf("destination %s is not owned by mapper service %q", alias.Name, service)
	}
	dir, err := layout.ResolveImport(backend, modulePath, importPath)
	if err != nil {
		return nil, err
	}
	files, err := layout.GoFiles(dir)
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		astFile, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range astFile.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range layout.TypeSpecs(group) {
				if spec.Name.Name != sel.Sel.Name {
					continue
				}
				typ, ok := spec.Type.(*ast.StructType)
				if !ok {
					return nil, fmt.Errorf("destination %s is not a struct", sel.Sel.Name)
				}
				fields := make([]string, 0, len(typ.Fields.List))
				seen := make(map[string]struct{}, len(typ.Fields.List))
				for _, field := range typ.Fields.List {
					if len(field.Names) == 0 {
						name, err := embeddedFieldName(field.Type)
						if err != nil {
							return nil, err
						}
						if !token.IsExported(name) {
							return nil, fmt.Errorf("embedded destination field %s is not exported", name)
						}
						if _, duplicate := seen[name]; duplicate {
							return nil, fmt.Errorf("duplicate destination field %s", name)
						}
						seen[name] = struct{}{}
						fields = append(fields, name)
						continue
					}
					for _, name := range field.Names {
						if _, duplicate := seen[name.Name]; duplicate {
							return nil, fmt.Errorf("duplicate destination field %s", name.Name)
						}
						seen[name.Name] = struct{}{}
						fields = append(fields, name.Name)
					}
				}
				return fields, nil
			}
		}
	}
	return nil, fmt.Errorf("destination struct %s not found in %s", sel.Sel.Name, dir)
}

// embeddedFieldName returns the legal keyed-literal field for a named
// embedded struct. Pointer and generic embeddings are rejected as unsupported.
func embeddedFieldName(expr ast.Expr) (string, error) {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name, nil
	case *ast.SelectorExpr:
		if _, ok := value.X.(*ast.Ident); !ok {
			return "", fmt.Errorf("unsupported embedded destination field")
		}
		return value.Sel.Name, nil
	default:
		return "", fmt.Errorf("unsupported embedded destination field")
	}
}

func mapperService(backend, dir string) (string, error) {
	servicesRoot := filepath.Join(backend, "services")
	relative, err := filepath.Rel(servicesRoot, dir)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("mapper resource %s is outside services", dir)
	}
	parts := strings.Split(relative, string(filepath.Separator))
	if len(parts) < 2 || parts[0] == "" || parts[0] == "." {
		return "", fmt.Errorf("cannot determine mapper service for %s", dir)
	}
	return parts[0], nil
}
