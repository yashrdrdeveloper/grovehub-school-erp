package helpers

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
)

func Discover(root string) ([]Method, []*ast.ImportSpec, bool, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, false, err
	}
	var result []Method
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
		localTypes := localTypeNames(file)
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
				receiver, found, err := Directive(doc, "Accessor")
				if err != nil {
					return nil, nil, false, fmt.Errorf("%s: %w", typeSpec.Name.Name, err)
				}
				if !found {
					continue
				}
				annotated = true
				if !token.IsIdentifier(receiver) {
					return nil, nil, false, fmt.Errorf("%s: invalid @Accessor receiver %q", typeSpec.Name.Name, receiver)
				}
				for _, member := range iface.Methods.List {
					if len(member.Names) != 1 {
						return nil, nil, false, fmt.Errorf("@Accessor %s cannot embed interfaces", typeSpec.Name.Name)
					}
					name := member.Names[0].Name
					fn, ok := member.Type.(*ast.FuncType)
					if !ok {
						return nil, nil, false, fmt.Errorf("%s is not a method", name)
					}
					binding, found, err := Directive(member.Doc, "RequestConsumer")
					if err != nil {
						return nil, nil, false, fmt.Errorf("%s: %w", name, err)
					}
					if !found {
						// Accessors may combine generated provider forwarding with
						// locally composed runtime capabilities. Only methods carrying
						// @RequestConsumer are generated; unannotated methods remain
						// the responsibility of the handwritten implementation.
						continue
					}
					parts := strings.Split(binding, ".")
					if len(parts) != 2 || !token.IsIdentifier(parts[0]) || !token.IsIdentifier(parts[1]) {
						return nil, nil, false, fmt.Errorf("%s has invalid @RequestConsumer target %q", name, binding)
					}
					identity := receiver + "." + name
					if seen[identity] {
						return nil, nil, false, fmt.Errorf("duplicate generated method %s", identity)
					}
					seen[identity] = true
					args, variadic, err := argumentNames(fn)
					if err != nil {
						return nil, nil, false, fmt.Errorf("%s: %w", identity, err)
					}
					accessorAlias := chooseAccessorAlias(file.Imports)
					qualifyFunction(fn, localTypes, accessorAlias)
					var signature bytes.Buffer
					if err := format.Node(&signature, set, fn); err != nil {
						return nil, nil, false, err
					}
					methodImports := usedImports(file.Imports, member)
					importAliases := make(map[string]string, len(methodImports))
					for _, importSpec := range methodImports {
						importAliases[importName(importSpec)] = importSpec.Path.Value
					}
					method := Method{
						Interface: typeSpec.Name.Name, Name: name, Receiver: receiver, Dependency: parts[0], Target: parts[1],
						Signature: strings.TrimPrefix(signature.String(), "func"), Arguments: args,
						HasResults: fn.Results != nil && len(fn.Results.List) > 0,
						Variadic:   variadic, Imports: methodImports, ImportAliases: importAliases, AccessorAlias: accessorAlias,
					}
					result = append(result, method)
					imports = append(imports, method.Imports...)
				}
			}
		}
	}
	if !annotated {
		return nil, nil, false, nil
	}
	if len(result) == 0 {
		return nil, nil, false, fmt.Errorf("@Accessor declarations contain no request methods")
	}
	return result, uniqueImports(imports), true, nil
}

func argumentNames(fn *ast.FuncType) (string, bool, error) {
	var args []string
	variadic := false
	for _, field := range fn.Params.List {
		if len(field.Names) == 0 {
			return "", false, fmt.Errorf("all arguments must be named")
		}
		_, isVariadic := field.Type.(*ast.Ellipsis)
		for _, name := range field.Names {
			arg := name.Name
			if isVariadic {
				arg += "..."
				variadic = true
			}
			args = append(args, arg)
		}
	}
	return strings.Join(args, ", "), variadic, nil
}

func localTypeNames(file *ast.File) map[string]bool {
	result := map[string]bool{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typeSpec := spec.(*ast.TypeSpec)
			result[typeSpec.Name.Name] = true
		}
	}
	return result
}

func usedImports(imports []*ast.ImportSpec, declaration ast.Node) []*ast.ImportSpec {
	used := map[string]bool{}
	ast.Inspect(declaration, func(node ast.Node) bool {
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
		name := importName(spec)
		if used[name] {
			result = append(result, spec)
		}
	}
	return result
}

func importName(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	path, _ := strconv.Unquote(spec.Path.Value)
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}

func uniqueImports(imports []*ast.ImportSpec) []*ast.ImportSpec {
	seen := map[string]bool{}
	var result []*ast.ImportSpec
	for _, spec := range imports {
		if !seen[spec.Path.Value] {
			seen[spec.Path.Value] = true
			result = append(result, spec)
		}
	}
	return result
}

func chooseAccessorAlias(imports []*ast.ImportSpec) string {
	alias := "accessor"
	for _, spec := range imports {
		if importName(spec) == alias {
			alias = "accessorContract"
			break
		}
	}
	return alias
}

func qualifyFunction(fn *ast.FuncType, localTypes map[string]bool, packageAlias string) {
	for _, field := range fn.Params.List {
		field.Type = qualifyType(field.Type, localTypes, packageAlias)
	}
	if fn.Results != nil {
		for _, field := range fn.Results.List {
			field.Type = qualifyType(field.Type, localTypes, packageAlias)
		}
	}
}

func qualifyType(expression ast.Expr, localTypes map[string]bool, packageAlias string) ast.Expr {
	switch value := expression.(type) {
	case *ast.Ident:
		if localTypes[value.Name] {
			return &ast.SelectorExpr{X: ast.NewIdent(packageAlias), Sel: ast.NewIdent(value.Name)}
		}
	case *ast.ArrayType:
		value.Elt = qualifyType(value.Elt, localTypes, packageAlias)
	case *ast.ChanType:
		value.Value = qualifyType(value.Value, localTypes, packageAlias)
	case *ast.Ellipsis:
		value.Elt = qualifyType(value.Elt, localTypes, packageAlias)
	case *ast.FuncType:
		qualifyFunction(value, localTypes, packageAlias)
	case *ast.IndexExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
		value.Index = qualifyType(value.Index, localTypes, packageAlias)
	case *ast.IndexListExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
		for index := range value.Indices {
			value.Indices[index] = qualifyType(value.Indices[index], localTypes, packageAlias)
		}
	case *ast.InterfaceType:
		for _, field := range value.Methods.List {
			field.Type = qualifyType(field.Type, localTypes, packageAlias)
		}
	case *ast.MapType:
		value.Key = qualifyType(value.Key, localTypes, packageAlias)
		value.Value = qualifyType(value.Value, localTypes, packageAlias)
	case *ast.ParenExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
	case *ast.SelectorExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
	case *ast.StarExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
	case *ast.StructType:
		for _, field := range value.Fields.List {
			field.Type = qualifyType(field.Type, localTypes, packageAlias)
		}
	case *ast.UnaryExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
	case *ast.BinaryExpr:
		value.X = qualifyType(value.X, localTypes, packageAlias)
		value.Y = qualifyType(value.Y, localTypes, packageAlias)
	}
	return expression
}
