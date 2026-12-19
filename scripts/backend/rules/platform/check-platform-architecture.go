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
	violations := sharedLibraryViolations()
	violations = append(violations, gatewayArchitectureViolations()...)
	violations = append(violations, checkerSelfTestPhase12DependencyCheckerSelfTestFailed()...)
	violations = append(violations, phase12ArchitectureViolations()...)
	violations = append(violations, phase12FacadeViolations()...)
	violations = append(violations, phase12ConfigurationViolations()...)
	violations = append(violations, phase12CommandViolations()...)
	violations = append(violations, bootstrapArchitectureViolations(root)...)
	violations = append(violations, checkerSelfTestBootstrapArchitectureCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestBootstrapOwnershipCheckerSelfTestFailed()...)

	violations = append(violations, adapterArchitectureViolations(root)...)
	violations = append(violations, clientAccessorSurfaceViolations(root)...)
	violations = append(violations, policyOwnershipViolations()...)
	violations = append(violations, permissionOwnershipViolations()...)
	violations = append(violations, registryCapabilityViolations()...)
	violations = append(violations, resourceRootViolations(root)...)
	violations = append(violations, operationRootViolations(root)...)
	violations = append(violations, operationContractViolations(root)...)
	violations = append(violations, constantsFunctionViolations(root)...)
	violations = append(violations, controllerArchitectureViolations(root)...)
	violations = append(violations, controllerStructureViolations(root)...)
	violations = append(violations, eventArchitectureViolations(root)...)
	violations = append(violations, identityServicePersistenceViolations()...)
	violations = append(violations, registryServicePersistenceViolations()...)
	violations = append(violations, allServicePersistenceViolations()...)
	violations = append(violations, checkerSelfTestAdapterArchitectureCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestOperationRootCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestOperationContractCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestResourceRootCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestIdentityPersistenceBoundaryCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestConcreteRepositoryImportCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestPublicClientImplementationCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestConstantsPackageFunctionCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestTypedControllerPipelineCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestControllerArchitectureCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestAnonymousControllerDTOCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestManualControllerBodyDecodingCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestManualControllerPathExtractionCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestControllerImplementationLayoutCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestControllerAccessContractCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestEventArchitectureCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestEventResourceAndOperationImplementationCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestEventOwnershipDependencyCheckerSelfTestFailed()...)
	violations = append(violations, checkerSelfTestArchitectureCheckerSelfTestDidNotRejectTheRelocatedIdentityPoliciesFixture()...)
	violations = append(violations, checkerSelfTestArchitectureCheckerSelfTestDidNotRejectAForeignSchemaSQLFixture()...)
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
				if documentedCompositionException(path, importPath) {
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
					(filepath.ToSlash(path) == "backend/projects/platform/services/identity/bootstrap/bootstrap.go" && provider == "integration") ||
					(filepath.ToSlash(path) == "backend/projects/platform/launcher/internal/src/bootstrap/impl/services.go")) {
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
