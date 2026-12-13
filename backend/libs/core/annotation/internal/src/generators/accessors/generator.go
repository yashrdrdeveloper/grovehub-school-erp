// Package accessors generates typed forwarding methods for service-owned Accessors.
package accessors

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"grovehub/libs/core/annotation/internal/src/helpers/output"
)

type method struct {
	name, receiver, dependency, target, signature, arguments string
}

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
		targets, err := os.ReadDir(accessors)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, target := range targets {
			if !target.IsDir() || strings.HasPrefix(target.Name(), ".") {
				continue
			}
			root := filepath.Join(accessors, target.Name())
			methods, imports, annotated, err := discover(root)
			if err != nil {
				return fmt.Errorf("%s accessor %s: %w", owner.Name(), target.Name(), err)
			}
			implementation := filepath.Join(root, "impl", target.Name()+".go")
			outputPath := filepath.Join(services, owner.Name(), ".generated", "internal", "app", "accessor", target.Name(), "impl", "zz_accessors.gen.go")
			if !annotated {
				if err := os.Remove(outputPath); err != nil && !os.IsNotExist(err) {
					return err
				}
				continue
			}
			if err := validateImplementation(implementation, methods); err != nil {
				return fmt.Errorf("%s: %w", implementation, err)
			}
			if err := write(outputPath, imports, methods); err != nil {
				return fmt.Errorf("%s: %w", outputPath, err)
			}
		}
	}
	return nil
}

func discover(root string) ([]method, []*ast.ImportSpec, bool, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, false, err
	}
	var result []method
	var imports []*ast.ImportSpec
	annotated := false
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		filename := filepath.Join(root, entry.Name())
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, filename, nil, parser.ParseComments)
		if err != nil {
			return nil, nil, false, err
		}
		for _, declaration := range file.Decls {
			group, ok := declaration.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, spec := range group.Specs {
				typeSpec := spec.(*ast.TypeSpec)
				iface, ok := typeSpec.Type.(*ast.InterfaceType)
				if !ok {
					continue
				}
				doc := typeSpec.Doc
				if doc == nil {
					doc = group.Doc
				}
				receiver, found, err := directive(doc, "Accessor")
				if err != nil {
					return nil, nil, false, err
				}
				if !found {
					continue
				}
				annotated = true
				if !token.IsIdentifier(receiver) {
					return nil, nil, false, fmt.Errorf("invalid @Accessor receiver %q", receiver)
				}
				for _, member := range iface.Methods.List {
					if len(member.Names) != 1 {
						return nil, nil, false, fmt.Errorf("@Accessor %s cannot embed interfaces", typeSpec.Name.Name)
					}
					name := member.Names[0].Name
					if _, ok := member.Type.(*ast.FuncType); !ok {
						return nil, nil, false, fmt.Errorf("%s is not a method", name)
					}
					binding, found, err := directive(member.Doc, "RequestConsumer")
					if err != nil {
						return nil, nil, false, err
					}
					if !found {
						return nil, nil, false, fmt.Errorf("%s is missing @RequestConsumer", name)
					}
					parts := strings.Split(binding, ".")
					if len(parts) != 2 || !token.IsIdentifier(parts[0]) || !token.IsIdentifier(parts[1]) {
						return nil, nil, false, fmt.Errorf("%s has invalid @RequestConsumer target %q", name, binding)
					}
					if seen[name] {
						return nil, nil, false, fmt.Errorf("duplicate generated Accessor method %s", name)
					}
					seen[name] = true
					fn := member.Type.(*ast.FuncType)
					var args []string
					for _, field := range fn.Params.List {
						if len(field.Names) == 0 {
							return nil, nil, false, fmt.Errorf("%s arguments must be named", name)
						}
						for _, argument := range field.Names {
							args = append(args, argument.Name)
						}
					}
					var signature bytes.Buffer
					if err := format.Node(&signature, set, fn); err != nil {
						return nil, nil, false, err
					}
					result = append(result, method{name: name, receiver: receiver, dependency: parts[0], target: parts[1], signature: strings.TrimPrefix(signature.String(), "func"), arguments: strings.Join(args, ", ")})
				}
				imports = append(imports, usedImports(file.Imports, iface)...)
			}
		}
	}
	if !annotated {
		return nil, nil, false, nil
	}
	if len(result) == 0 {
		return nil, nil, false, fmt.Errorf("@Accessor declarations contain no request methods")
	}
	return result, dedupeImports(imports), true, nil
}

func directive(group *ast.CommentGroup, name string) (string, bool, error) {
	if group == nil {
		return "", false, nil
	}
	value := ""
	for _, comment := range group.List {
		line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(comment.Text), "//"))
		if !strings.HasPrefix(line, "@"+name) {
			continue
		}
		fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(line, "@"+name)))
		if len(fields) != 1 || value != "" {
			return "", false, fmt.Errorf("invalid or duplicate @%s directive", name)
		}
		value = fields[0]
	}
	return value, value != "", nil
}

func usedImports(imports []*ast.ImportSpec, iface *ast.InterfaceType) []*ast.ImportSpec {
	used := map[string]bool{}
	ast.Inspect(iface, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok {
			if ident, ok := selector.X.(*ast.Ident); ok {
				used[ident.Name] = true
			}
		}
		return true
	})
	var result []*ast.ImportSpec
	for _, spec := range imports {
		name := pathBase(spec.Path.Value)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if used[name] {
			result = append(result, spec)
		}
	}
	return result
}

func pathBase(value string) string {
	value, _ = strconv.Unquote(value)
	parts := strings.Split(value, "/")
	return parts[len(parts)-1]
}

func dedupeImports(imports []*ast.ImportSpec) []*ast.ImportSpec {
	seen := map[string]bool{}
	result := make([]*ast.ImportSpec, 0, len(imports))
	for _, spec := range imports {
		if !seen[spec.Path.Value] {
			seen[spec.Path.Value] = true
			result = append(result, spec)
		}
	}
	return result
}

func validateImplementation(filename string, methods []method) error {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, filename, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	receivers := map[string]map[string]bool{}
	fields := map[string]map[string]bool{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typeSpec := spec.(*ast.TypeSpec)
			structure, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			fields[typeSpec.Name.Name] = map[string]bool{}
			for _, field := range structure.Fields.List {
				for _, name := range field.Names {
					fields[typeSpec.Name.Name][name.Name] = true
				}
			}
		}
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv == nil || len(function.Recv.List) == 0 {
			continue
		}
		name := receiverName(function.Recv.List[0].Type)
		if receivers[name] == nil {
			receivers[name] = map[string]bool{}
		}
		receivers[name][function.Name.Name] = true
	}
	for _, item := range methods {
		if fields[item.receiver] == nil {
			return fmt.Errorf("implementation receiver %q is missing", item.receiver)
		}
		if !fields[item.receiver][item.dependency] {
			return fmt.Errorf("implementation receiver %q has no dependency field %q", item.receiver, item.dependency)
		}
		if receivers[item.receiver][item.name] {
			return fmt.Errorf("method %s is implemented manually and generated", item.name)
		}
	}
	return nil
}

func receiverName(expression ast.Expr) string {
	if pointer, ok := expression.(*ast.StarExpr); ok {
		expression = pointer.X
	}
	if ident, ok := expression.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func write(filename string, imports []*ast.ImportSpec, methods []method) error {
	var source strings.Builder
	source.WriteString("// Code generated by GrooveHub @Accessor/@RequestConsumer. DO NOT EDIT.\npackage impl\n\nimport (\n")
	for _, spec := range imports {
		if spec.Name != nil {
			fmt.Fprintf(&source, "%s ", spec.Name.Name)
		}
		fmt.Fprintf(&source, "%s\n", spec.Path.Value)
	}
	source.WriteString(")\n\n")
	for _, item := range methods {
		fmt.Fprintf(&source, "func (a *%s) %s%s {\n", item.receiver, item.name, item.signature)
		if item.signatureHasResults() {
			source.WriteString("return ")
		}
		fmt.Fprintf(&source, "a.%s.%s(%s)\n}\n\n", item.dependency, item.target, item.arguments)
	}
	return output.WriteGo(filename, []byte(source.String()), "format generated accessor")
}

func (item method) signatureHasResults() bool {
	return strings.Contains(item.signature, ") (") || strings.HasSuffix(strings.TrimSpace(item.signature), " error") || strings.HasSuffix(strings.TrimSpace(item.signature), " error)")
}
