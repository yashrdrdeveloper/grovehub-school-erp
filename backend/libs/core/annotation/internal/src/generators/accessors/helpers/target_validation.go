package helpers

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

func ValidateTargets(backend, service, resource, implementation string, methods []Method) error {
	accessorPattern := "./services/" + service + "/internal/app/accessor/" + resource
	implementationPattern := accessorPattern + "/impl"
	overlay, err := generatedOverlay(backend)
	if err != nil {
		return fmt.Errorf("read generated overlay sources: %w", err)
	}
	config := &packages.Config{
		Dir: backend,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedDeps | packages.NeedSyntax |
			packages.NeedTypes | packages.NeedTypesInfo | packages.NeedTypesSizes,
		Overlay: overlay,
	}
	loaded, err := packages.Load(config, accessorPattern, implementationPattern)
	if err != nil {
		return fmt.Errorf("load Accessor and implementation packages: %w", err)
	}
	if len(loaded) != 2 {
		return fmt.Errorf("load Accessor and implementation packages: expected two packages, loaded %d", len(loaded))
	}
	accessorPackage, implementationPackage := loaded[0], loaded[1]
	if len(accessorPackage.Errors) > 0 {
		return fmt.Errorf("type-check Accessor package: %s", accessorPackage.Errors[0].Msg)
	}
	if accessorPackage.Types == nil || accessorPackage.TypesInfo == nil || implementationPackage.TypesInfo == nil {
		return fmt.Errorf("Go type information is unavailable for generated forwarding validation")
	}

	dependencyTypes := map[string]types.Type{}
	for _, item := range methods {
		if _, exists := dependencyTypes[item.Receiver+"."+item.Dependency]; exists {
			continue
		}
		dependencyType, err := implementationDependencyType(implementationPackage, item.Receiver, item.Dependency)
		if err != nil {
			return methodError(item, err.Error())
		}
		dependencyTypes[item.Receiver+"."+item.Dependency] = dependencyType
	}

	for _, item := range methods {
		if err := validateTargetMethod(accessorPackage, dependencyTypes[item.Receiver+"."+item.Dependency], item); err != nil {
			return err
		}
	}
	return nil
}

func validateTargetMethod(accessorPackage *packages.Package, dependencyType types.Type, item Method) error {
	contractObject := accessorPackage.Types.Scope().Lookup(item.Interface)
	if contractObject == nil {
		return methodError(item, "annotated Accessor interface is missing from the type-checked package")
	}
	contract, ok := contractObject.Type().Underlying().(*types.Interface)
	if !ok {
		return methodError(item, "annotated Accessor declaration is not an interface")
	}
	contract.Complete()
	accessorSelection := types.NewMethodSet(contract).Lookup(accessorPackage.Types, item.Name)
	if accessorSelection == nil {
		return methodError(item, "method is missing from its annotated interface")
	}
	accessorMethod := accessorSelection.Obj()
	accessorSignature, ok := accessorMethod.Type().(*types.Signature)
	if !ok {
		return methodError(item, "Accessor method has no Go function signature")
	}
	if accessorSignature.Params().Len() == 0 || !isContextType(accessorSignature.Params().At(0).Type()) {
		return methodError(item, "first parameter must be context.Context so caller context is forwarded")
	}

	methodSet := types.NewMethodSet(dependencyType)
	selection := methodSet.Lookup(accessorPackage.Types, item.Target)
	if selection == nil {
		return methodError(item, "target method does not exist on the injected dependency")
	}
	targetMethod := selection.Obj()
	if !targetMethod.Exported() {
		return methodError(item, "target method is not exported and cannot be called from the generated package")
	}
	targetSignature, ok := targetMethod.Type().(*types.Signature)
	if !ok {
		return methodError(item, "target method has no Go function signature")
	}
	if accessorSignature.Variadic() != targetSignature.Variadic() {
		return methodError(item, "variadic parameter declarations do not match")
	}
	if accessorSignature.Params().Len() != targetSignature.Params().Len() {
		return methodError(item, fmt.Sprintf("parameter count mismatch: Accessor has %d, target has %d", accessorSignature.Params().Len(), targetSignature.Params().Len()))
	}
	if targetSignature.Params().Len() == 0 || !isContextType(targetSignature.Params().At(0).Type()) {
		return methodError(item, "target first parameter must be context.Context")
	}
	for index := 0; index < accessorSignature.Params().Len(); index++ {
		accessorType := accessorSignature.Params().At(index).Type()
		targetType := targetSignature.Params().At(index).Type()
		if !types.AssignableTo(accessorType, targetType) {
			return methodError(item, fmt.Sprintf("parameter %d is not assignable to the target parameter (%s to %s)", index+1, accessorType, targetType))
		}
	}
	if accessorSignature.Results().Len() != targetSignature.Results().Len() {
		return methodError(item, fmt.Sprintf("return count mismatch: Accessor has %d, target has %d", accessorSignature.Results().Len(), targetSignature.Results().Len()))
	}
	for index := 0; index < accessorSignature.Results().Len(); index++ {
		accessorType := accessorSignature.Results().At(index).Type()
		targetType := targetSignature.Results().At(index).Type()
		if !types.AssignableTo(targetType, accessorType) {
			return methodError(item, fmt.Sprintf("target return %d is not assignable to the Accessor return (%s to %s)", index+1, targetType, accessorType))
		}
	}
	return nil
}

func implementationDependencyType(pkg *packages.Package, receiver, dependency string) (types.Type, error) {
	for _, file := range pkg.Syntax {
		for _, declaration := range file.Decls {
			group, ok := declaration.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, specification := range group.Specs {
				typeSpec, ok := specification.(*ast.TypeSpec)
				if !ok || typeSpec.Name.Name != receiver {
					continue
				}
				structure, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					return nil, fmt.Errorf("implementation receiver %q is not a struct", receiver)
				}
				for _, field := range structure.Fields.List {
					for _, name := range field.Names {
						if name.Name != dependency {
							continue
						}
						dependencyType := pkg.TypesInfo.TypeOf(field.Type)
						if dependencyType == nil {
							return nil, fmt.Errorf("dependency field %q has unresolved Go type", dependency)
						}
						return dependencyType, nil
					}
				}
				return nil, fmt.Errorf("implementation receiver %q has no dependency field %q", receiver, dependency)
			}
		}
	}
	return nil, fmt.Errorf("implementation receiver %q is missing", receiver)
}

func isContextType(value types.Type) bool {
	named, ok := value.(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	return object.Name() == "Context" && object.Pkg() != nil && object.Pkg().Path() == "context"
}

func methodError(item Method, detail string) error {
	return fmt.Errorf("Accessor %s.%s on receiver %s: dependency %s target %s: %s", item.Interface, item.Name, item.Receiver, item.Dependency, item.Target, detail)
}

func generatedOverlay(backend string) (map[string][]byte, error) {
	serviceRoot := filepath.Join(backend, "services")
	services, err := os.ReadDir(serviceRoot)
	if err != nil {
		return nil, err
	}
	overlay := map[string][]byte{}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		owner := filepath.Join(serviceRoot, service.Name())
		generatedRoot := filepath.Join(owner, ".generated")
		err := filepath.WalkDir(generatedRoot, func(path string, entry os.DirEntry, walkErr error) error {
			if os.IsNotExist(walkErr) {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				return nil
			}
			relative, err := filepath.Rel(generatedRoot, path)
			if err != nil {
				return err
			}
			contents, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			overlay[filepath.Join(owner, relative)] = contents
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", service.Name(), err)
		}
	}
	return overlay, nil
}
