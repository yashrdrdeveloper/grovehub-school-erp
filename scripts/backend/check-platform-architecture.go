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
	violations = append(violations, gatewayArchitectureViolations()...)
	if !phase12ImportForbidden("shared", "grovehub/services/identity/bootstrap") ||
		phase12ImportForbidden("shared", "grovehub/libs/core/database") ||
		!phase12ImportForbidden("launcher", "grovehub/services/identity/internal/app/bootstrap/impl") ||
		!phase12ImportForbidden("launcher", "grovehub/services/identity/internal") ||
		phase12ImportForbidden("launcher", "grovehub/services/identity/bootstrap") ||
		!phase12ImportForbidden("cmd", "database/sql") ||
		phase12ImportForbidden("cmd", "grovehub/launcher") {
		violations = append(violations, "Phase 12 dependency checker self-test failed")
	}
	violations = append(violations, phase12ArchitectureViolations()...)
	violations = append(violations, phase12FacadeViolations()...)
	violations = append(violations, phase12ConfigurationViolations()...)
	violations = append(violations, phase12CommandViolations()...)
	violations = append(violations, bootstrapArchitectureViolations(root)...)
	if len(publicBootstrapViolations("package bootstrap\ntype Runtime = internal.Runtime\nvar New = impl.New")) != 0 ||
		len(publicBootstrapViolations("package bootstrap\nfunc New() { work() }")) == 0 ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/services/account/impl/account.go", "grovehub/services/identity/internal/app/bootstrap") == "" ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/bootstrap.go", "grovehub/services/identity/internal/app/bootstrap") != "" {
		violations = append(violations, "bootstrap architecture checker self-test failed")
	}
	if bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/bootstrap.go", "grovehub/services/integration/internal/app/bootstrap/impl") == "" ||
		bootstrapDirectoryViolation("backend/projects/platform/services/identity/internal/app/bootstrap/account") == "" ||
		bootstrapDirectoryViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/services/account") != "" ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/services/account/impl/account.go", "grovehub/services/identity/internal/app/services/account/operations/bootstrap/impl") != "" {
		violations = append(violations, "bootstrap ownership checker self-test failed")
	}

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
	if adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/mail/impl/mail.go", "github.com/nats-io/nats.go") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/mail/impl/mail.go", "grovehub/services/infrastructure/internal/app/adapters/messaging/nats") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/connection/impl/connection.go", "grovehub/services/integration/internal/app/adapters/mail/gmail") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/adapters/mail/gmail/impl/mail.go", "grovehub/services/integration/internal/app/repository/connection") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/infrastructure/internal/app/adapters/messaging/nats/impl/messaging.go", "github.com/nats-io/nats.go") != "" ||
		adapterDirectorySourceViolation("backend/projects/platform/services/identity/internal/app/providers") == "" ||
		adapterDirectorySourceViolation("backend/projects/platform/services/integration/internal/app/adapters/mail/gmail/impl") != "" {
		violations = append(violations, "adapter architecture checker self-test failed")
	}
	if validateOperationRoot("create", []string{"create.go"}) != "" ||
		validateOperationRoot("create", []string{"create.go", "helpers.go"}) == "" {
		violations = append(violations, "operation root checker self-test failed")
	}
	if operationContractSourceViolation("package create\ntype Operation interface { Create() error }\ntype Request struct { ID string }") != "" ||
		operationContractSourceViolation("package create\ntype operation struct{}\nfunc (operation *operation) Create() error { return nil }") == "" {
		violations = append(violations, "operation contract checker self-test failed")
	}
	if validateResourceRoot("account", []string{"account.go"}) != "" ||
		validateResourceRoot("account", []string{"account.go", "helpers.go"}) == "" {
		violations = append(violations, "resource root checker self-test failed")
	}
	if identityServicePersistenceSourceViolation("package app\nfunc f(db *gorm.DB) { db.Exec(\"DELETE FROM t\") }") == "" ||
		identityServicePersistenceSourceViolation("package app\nfunc f(uow UnitOfWork) { _ = uow.Run(nil, nil) }") != "" {
		violations = append(violations, "Identity persistence-boundary checker self-test failed")
	}
	if concreteRepositoryImportSourceViolation("package app\nimport _ \"grovehub/services/integration/internal/app/repository/connection/impl\"") == "" ||
		concreteRepositoryImportSourceViolation("package app\nimport _ \"grovehub/services/integration/internal/app/repository/connection\"") != "" {
		violations = append(violations, "concrete repository import checker self-test failed")
	}
	if len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\nvar New = implementation.New"))) != 0 ||
		len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\nfunc New() Client { return nil }"))) == 0 ||
		len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\ntype implementation struct{}\nfunc (implementation) Get() error { return nil }"))) == 0 {
		violations = append(violations, "public Client implementation checker self-test failed")
	}
	if constantsFunctionSourceViolation("package constants\nfunc Lookup() bool { return true }") == "" ||
		constantsFunctionSourceViolation("package constants\nconst Value = 1") != "" {
		violations = append(violations, "constants-package function checker self-test failed")
	}
	if len(controllerPipelineSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"net/http\"\ntype Controller struct{}\nfunc (*Controller) Get(w http.ResponseWriter, r *http.Request) { run(w, r) }\nfunc (*Controller) run(w http.ResponseWriter, r *http.Request) { pipeline.RunStruct(w, r) }"))) != 0 ||
		len(controllerPipelineSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"net/http\"\ntype Controller struct{}\nfunc (*Controller) Get(w http.ResponseWriter, r *http.Request) {}"))) == 0 {
		violations = append(violations, "typed controller pipeline checker self-test failed")
	}
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/get.go", []byte("package impl\nimport \"database/sql\"\nfunc (*Controller) Get() {}"))) == 0 ||
		len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nfunc New() {}"))) != 0 {
		violations = append(violations, "controller architecture checker self-test failed")
	}
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nfunc (*Controller) Get() { _ = struct { ID string }{ID: \"id\"} }"))) == 0 {
		violations = append(violations, "anonymous controller DTO checker self-test failed")
	}
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"encoding/json\"\nfunc (*Controller) Get(r *http.Request) { _ = json.NewDecoder(r.Body) }"))) == 0 {
		violations = append(violations, "manual controller body decoding checker self-test failed")
	}
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte(`package impl
import "net/http"
func (*Controller) Get(w http.ResponseWriter, r *http.Request) { _ = r.PathValue("id") }`))) == 0 {
		violations = append(violations, "manual controller path extraction checker self-test failed")
	}
	if controllerImplementationFilesIssue("authentication", []string{"authentication.go"}) != "" ||
		controllerImplementationFilesIssue("authentication", []string{"get.go", "login.go"}) == "" ||
		controllerImplementationFilesIssue("authentication", []string{"authentication.go", "helpers.go"}) == "" ||
		controllerImplementationFilesIssue("authentication", nil) == "" {
		violations = append(violations, "controller implementation layout checker self-test failed")
	}
	if controllerAccessLayoutIssue("identity", "account", "restricted", []string{"account.go"}, false, nil) != "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"receipt.go"}, true, []string{"receipt.go"}) != "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", nil, true, []string{"receipt.go"}) == "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"receipt.go"}, false, nil) == "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"wrong.go"}, true, []string{"receipt.go"}) == "" ||
		controllerAccessLayoutIssue("identity", "account", "public", []string{"account.go"}, false, nil) == "" {
		violations = append(violations, "controller access contract checker self-test failed")
	}
	if eventRootIssue("producers", "account", []string{"account.go"}) != "" ||
		eventRootIssue("producers", "account", []string{"producer.go"}) == "" ||
		eventOperationRootIssue("changed", []string{"changed.go"}) != "" ||
		eventOperationRootIssue("changed", []string{"pipeline.go"}) == "" ||
		!eventPayloadOutsideDTO("services/example/internal/app/events/producers/account/account.go", []byte("// @Event topic=x type=x.v1\ntype Changed struct{}")) {
		violations = append(violations, "event architecture checker self-test failed")
	}
	if eventImplementationRootIssue("person", nil) == "" ||
		eventContractSourceViolation([]byte("package person\ntype Producer interface { Publish() error }")) != "" ||
		eventContractSourceViolation([]byte("package person\ntype producer struct{}\nfunc New() {}")) == "" ||
		!eventFilesystemFixtureRejected() {
		violations = append(violations, "event resource and operation implementation checker self-test failed")
	}
	if !eventPayloadOutsideDTO("services/example/internal/app/events/producers/account/operations/changed/flows/changed.go", []byte("package flows\ntype Event struct { ID string `json:\"id\"` }")) ||
		!eventPayloadOutsideDTO("services/example/internal/app/events/dto/account/events.go", []byte("package dto\ntype Event struct{}")) ||
		eventPayloadOutsideDTO("services/example/internal/app/dto/account/events.go", []byte("package dto\n// @Event topic=x type=x.v1\ntype Event struct{}")) ||
		eventDirectoryIssue("backend/projects/platform/services/audit/internal/app/events/consumers/helpers") != "" ||
		eventDirectoryIssue("backend/projects/platform/services/audit/internal/app/events/identity") == "" ||
		eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/audit/internal/app/mappers/activity") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/audit/internal/app/mappers/activity/impl") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/infrastructure/client/messaging") ||
		eventImportViolation("backend/projects/platform/services/infrastructure/internal/app/events/x.go", "github.com/nats-io/nats.go") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/x.go", "github.com/nats-io/nats.go") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/x.go", "grovehub/services/identity/internal/app/services/account/impl") {
		violations = append(violations, "event ownership dependency checker self-test failed")
	}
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

func phase12ArchitectureViolations() []string {
	var violations []string
	sharedRoot := "backend/libs/platform"
	launcherRoot := "backend/projects/platform/launcher"
	cmdRoot := "backend/projects/platform/cmd"
	servicesRoot := "backend/projects/platform/services"
	workerFiles := 0
	for _, root := range []string{sharedRoot, launcherRoot, cmdRoot, servicesRoot} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if strings.Contains(path, "/internal/resources/tests") || strings.Contains(path, "/.generated") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, "/services/audit/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/identity/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/infrastructure/internal/app/bootstrap/helpers/workers.go") ||
				strings.HasSuffix(path, "/services/integration/internal/app/bootstrap/helpers/workers.go") {
				workerFiles++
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
					continue
				}
				layer := map[string]string{sharedRoot: "shared", launcherRoot: "launcher", cmdRoot: "cmd", servicesRoot: "service"}[root]
				if phase12ImportForbidden(layer, importPath) {
					violations = append(violations, fmt.Sprintf("%s boundary violation: import %s from %s", layer, importPath, path))
				}
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("Phase 12 architecture scan failed for %s: %v", root, err))
		}
	}
	if workerFiles != 0 {
		violations = append(violations, fmt.Sprintf("service-owned duplicate worker lifecycle implementations remain: %d", workerFiles))
	}
	if err := filepath.WalkDir(servicesRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (strings.Contains(path, "/internal/resources/tests") || strings.Contains(path, "/.generated")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			if strings.ToLower(entry.Name()) != entry.Name() {
				violations = append(violations, fmt.Sprintf("mixed-case service package directory: %s", path))
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, spec := range file.Imports {
			importPath, _ := strconv.Unquote(spec.Path.Value)
			if strings.HasPrefix(importPath, "grovehub/launcher/") || strings.HasPrefix(importPath, "grovehub/cmd/") {
				violations = append(violations, fmt.Sprintf("service imports forbidden application package %s: %s", importPath, path))
			}
		}
		return nil
	}); err != nil {
		violations = append(violations, fmt.Sprintf("service dependency scan failed: %v", err))
	}
	if _, err := os.Stat("backend/libs/platform/bootstrap/internal/src/operations/workers/impl/workers.go"); err != nil {
		violations = append(violations, "shared worker lifecycle implementation is missing")
	}
	for _, obsolete := range []string{
		"backend/projects/platform/cmd/internal/src/bootstrap",
		"backend/projects/platform/cmd/internal/src/operations/execution",
		"backend/projects/platform/launcher/internal/src/services/serviceConfiguration",
	} {
		if exactDirectoryExists(obsolete) {
			violations = append(violations, fmt.Sprintf("obsolete Phase 12 package remains: %s", obsolete))
		}
	}
	return violations
}

func phase12FacadeViolations() []string {
	var violations []string
	launcher := "backend/projects/platform/launcher/launcher.go"
	if source, err := os.ReadFile(launcher); err != nil {
		violations = append(violations, err.Error())
	} else if file, err := parser.ParseFile(token.NewFileSet(), launcher, source, parser.ParseComments); err != nil {
		violations = append(violations, err.Error())
	} else {
		for _, declaration := range file.Decls {
			if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) != 0 {
				violations = append(violations, fmt.Sprintf("public Launcher contains operational function %s", fn.Name.Name))
			}
		}
	}
	bootstrap := "backend/libs/platform/bootstrap/bootstrap.go"
	if source, err := os.ReadFile(bootstrap); err != nil {
		violations = append(violations, err.Error())
	} else if file, err := parser.ParseFile(token.NewFileSet(), bootstrap, source, parser.ParseComments); err != nil {
		violations = append(violations, err.Error())
	} else {
		for _, declaration := range file.Decls {
			fn, ok := declaration.(*ast.FuncDecl)
			if !ok || fn.Body == nil || len(fn.Body.List) == 0 {
				continue
			}
			if fn.Name.Name != "NewRegistration" && fn.Name.Name != "NewBootstrap" {
				violations = append(violations, fmt.Sprintf("shared bootstrap public package contains operational function %s", fn.Name.Name))
			}
		}
	}
	commandBootstrap := "backend/projects/platform/launcher/internal/src/operations/command/bootstrap/bootstrap.go"
	if source, err := os.ReadFile(commandBootstrap); err != nil {
		violations = append(violations, err.Error())
	} else if publicFacadeSourceRejected(string(source)) {
		violations = append(violations, "public command bootstrap contains operational function bodies")
	}
	if !publicFacadeSourceRejected("package launcher\nfunc Run() { run() }") || publicFacadeSourceRejected("package launcher\nvar Run = impl.Run") {
		violations = append(violations, "public Launcher facade checker self-test failed")
	}
	if !sharedBootstrapSourceRejected("package bootstrap\nfunc BuildAll() { work() }") || sharedBootstrapSourceRejected("package bootstrap\nfunc NewBootstrap[T any]() {}") {
		violations = append(violations, "shared bootstrap facade checker self-test failed")
	}
	return violations
}

func publicFacadeSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "launcher.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) > 0 {
			return true
		}
	}
	return false
}

func sharedBootstrapSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "bootstrap.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Body != nil && len(fn.Body.List) > 0 && fn.Name.Name != "NewRegistration" && fn.Name.Name != "NewBootstrap" {
			return true
		}
	}
	return false
}

func phase12CommandViolations() []string {
	var violations []string
	contractPath := "backend/libs/platform/command/command.go"
	source, err := os.ReadFile(contractPath)
	if err != nil {
		return []string{fmt.Sprintf("read command contract: %v", err)}
	}
	file, err := parser.ParseFile(token.NewFileSet(), contractPath, source, 0)
	if err != nil {
		return []string{fmt.Sprintf("parse command contract: %v", err)}
	}
	contextAware := false
	for _, declaration := range file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != "Command" {
				continue
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, method := range iface.Methods.List {
				fn, ok := method.Type.(*ast.FuncType)
				if !ok || len(method.Names) == 0 || method.Names[0].Name != "Run" || fn.Params == nil || len(fn.Params.List) == 0 {
					continue
				}
				selector, ok := fn.Params.List[0].Type.(*ast.SelectorExpr)
				if ok && selector.Sel.Name == "Context" {
					if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == "context" {
						contextAware = true
					}
				}
			}
		}
	}
	if !contextAware {
		violations = append(violations, "shared command contract does not accept context.Context")
	}
	if !commandContextSourceRejected("package command\ntype Command interface { Run(args []string) int }") || commandContextSourceRejected("package command\ntype Command interface { Run(ctx context.Context, args []string) int }") {
		violations = append(violations, "command context checker self-test failed")
	}
	for _, root := range []string{"backend/projects/platform/launcher/internal/src/strategies", "backend/projects/platform/services"} {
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
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if !strings.Contains(filepath.ToSlash(path), "/strategies/command/") && !strings.Contains(filepath.ToSlash(path), "/operations/cli/") {
				return nil
			}
			contents, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if strings.Contains(string(contents), "context.WithTimeout(context.Background()") {
				violations = append(violations, fmt.Sprintf("operator command detaches its timeout from command context: %s", path))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("command context scan failed for %s: %v", root, err))
		}
	}
	return violations
}

func commandContextSourceRejected(source string) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "command.go", source, 0)
	if err != nil {
		return true
	}
	for _, declaration := range file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != "Command" {
				continue
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			for _, method := range iface.Methods.List {
				if method.Names[0].Name == "Run" {
					fn := method.Type.(*ast.FuncType)
					return len(fn.Params.List) == 0 || func() bool {
						if selector, ok := fn.Params.List[0].Type.(*ast.SelectorExpr); ok {
							return selector.Sel.Name != "Context"
						}
						return true
					}()
				}
			}
		}
	}
	return true
}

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

// clientAccessorSurfaceViolations keeps public Client packages contract-only
// and ensures Accessor declarations stay within the consuming service's
// internal application boundary. Cross-service Client imports are checked in
// the package import walk in main.
func clientAccessorSurfaceViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.Contains(normalized, "/client/") && !strings.Contains(normalized, "/internal/app/client/") {
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, issue := range publicClientSourceViolations(path, source) {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if strings.Contains(normalized, "/accessor/") && !strings.Contains(normalized, "/internal/app/accessor/") {
			violations = append(violations, fmt.Sprintf("%s declares an Accessor outside internal/app/accessor", path))
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("Client/Accessor architecture scan failed: %v", err))
	}
	return violations
}

func publicClientSourceViolations(path string, source []byte) []string {
	file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("parse public Client source: %v", err)}
	}
	var violations []string
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Body == nil || len(function.Body.List) == 0 {
			continue
		}
		violations = append(violations, fmt.Sprintf("public Client package contains function implementation %s", function.Name.Name))
	}
	return violations
}

func eventArchitectureViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && strings.Contains(normalized, "/internal/app/events/") {
			if issue := eventDirectoryIssue(normalized); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			if strings.HasSuffix(normalized, "/internal/app/events/projection") {
				violations = append(violations, fmt.Sprintf("%s retains the legacy parallel event projection package", path))
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			if strings.Contains(normalized, "/internal/app/events/") {
				violations = append(violations, fmt.Sprintf("%s contains event tests; place them under internal/resources/tests", path))
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if eventPayloadOutsideDTO(path, source) {
			violations = append(violations, fmt.Sprintf("%s declares an event schema outside the DTO layer", path))
		}
		if eventContractRoot(path) {
			if issue := eventContractSourceViolation(source); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
		if strings.Contains(normalized, "/internal/app/events/") {
			file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
			if err != nil {
				return fmt.Errorf("parse event source %s: %w", path, err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					continue
				}
				if eventImportViolation(normalized, importPath) {
					violations = append(violations, fmt.Sprintf("%s imports concrete or broker dependency %s", path, importPath))
				}
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("event architecture scan failed: %v", err))
	}
	for _, service := range []string{"foundation", "identity", "integration", "audit", "infrastructure", "registry"} {
		serviceRoot := filepath.Join(root, service, "internal", "app", "events")
		for _, kind := range []string{"producers", "consumers"} {
			resourceRoot := filepath.Join(serviceRoot, kind)
			resources, err := os.ReadDir(resourceRoot)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				violations = append(violations, fmt.Sprintf("read event %s %s: %v", service, kind, err))
				continue
			}
			for _, resource := range resources {
				if !resource.IsDir() {
					if resource.Name() == "helpers" || resource.Name() == "constants" {
						continue
					}
					violations = append(violations, fmt.Sprintf("%s has a source file at the %s collection root", filepath.Join(resourceRoot, resource.Name()), kind))
					continue
				}
				if resource.Name() == "helpers" || resource.Name() == "constants" {
					continue
				}
				resourcePath := filepath.Join(resourceRoot, resource.Name())
				resourceChildren, childErr := os.ReadDir(resourcePath)
				if childErr == nil {
					for _, child := range resourceChildren {
						if child.IsDir() && child.Name() != "impl" && child.Name() != "operations" && child.Name() != "helpers" && child.Name() != "constants" {
							violations = append(violations, fmt.Sprintf("%s: unapproved resource subdirectory %s", resourcePath, child.Name()))
						}
					}
				}
				resourceFiles, err := goSourceNames(resourcePath)
				if err != nil {
					violations = append(violations, fmt.Sprintf("read event resource %s: %v", resourcePath, err))
					continue
				}
				if issue := eventRootIssue(kind, resource.Name(), resourceFiles); issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", resourcePath, issue))
				}
				implementationPath := filepath.Join(resourcePath, "impl")
				if issue, err := eventImplementationDirectoryIssue(implementationPath, resource.Name()); err != nil {
					violations = append(violations, fmt.Sprintf("%s: required resource implementation directory is missing or unreadable", implementationPath))
				} else if issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", implementationPath, issue))
				}
				for _, category := range []string{"operations"} {
					categoryPath := filepath.Join(resourcePath, category)
					children, err := os.ReadDir(categoryPath)
					if os.IsNotExist(err) {
						continue
					}
					if err != nil {
						violations = append(violations, fmt.Sprintf("read event category %s: %v", categoryPath, err))
						continue
					}
					for _, child := range children {
						if !child.IsDir() {
							if strings.HasSuffix(child.Name(), ".go") && !strings.HasSuffix(child.Name(), "_test.go") {
								violations = append(violations, fmt.Sprintf("%s: operation collection may contain operation directories only", filepath.Join(categoryPath, child.Name())))
							}
							continue
						}
						files, err := goSourceNames(filepath.Join(categoryPath, child.Name()))
						if err != nil {
							violations = append(violations, fmt.Sprintf("read event operation %s: %v", child.Name(), err))
							continue
						}
						if category == "operations" {
							if issue := eventOperationRootIssue(child.Name(), files); issue != "" {
								violations = append(violations, fmt.Sprintf("%s: %s", filepath.Join(categoryPath, child.Name()), issue))
							}
							operationImpl := filepath.Join(categoryPath, child.Name(), "impl")
							if issue, implErr := eventImplementationDirectoryIssue(operationImpl, child.Name()); implErr != nil {
								violations = append(violations, fmt.Sprintf("%s: required operation implementation directory is missing or unreadable", operationImpl))
							} else if issue != "" {
								violations = append(violations, fmt.Sprintf("%s: %s", operationImpl, issue))
							}
						}
					}
				}
			}
		}
	}
	return violations
}

func eventImplementationDirectoryIssue(root, name string) (string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(files) != 1 || files[0] != name+".go" {
		return fmt.Sprintf("implementation directory must contain only %s.go", name), nil
	}
	return "", nil
}

func goSourceNames(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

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

func controllerArchitectureViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/internal/resources/tests/") || strings.Contains(normalized, "/internal/generated/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.Contains(normalized, "/internal/app/controller/") {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			violations = append(violations, fmt.Sprintf("%s contains controller tests; place them under internal/resources/tests", path))
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, violation := range controllerSourceViolations(path, source) {
			violations = append(violations, violation)
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("controller architecture scan failed: %v", err))
	}
	return violations
}

func controllerStructureViolations(root string) []string {
	var violations []string
	services, err := os.ReadDir(root)
	if err != nil {
		return []string{fmt.Sprintf("read Platform services: %v", err)}
	}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		controllerRoot := filepath.Join(root, service.Name(), "internal", "app", "controller")
		resources, err := os.ReadDir(controllerRoot)
		if err != nil {
			// Infrastructure has no HTTP controllers; its event and worker entry
			// points are checked by the transport boundary checks below.
			if service.Name() == "infrastructure" && os.IsNotExist(err) {
				continue
			}
			violations = append(violations, fmt.Sprintf("read controller root %s: %v", controllerRoot, err))
			continue
		}
		for _, resource := range resources {
			if !resource.IsDir() || resource.Name() == "constants" || resource.Name() == "helpers" || resource.Name() == "contracts" {
				continue
			}
			resourcePath := filepath.Join(controllerRoot, resource.Name())
			accesses, err := os.ReadDir(resourcePath)
			if err != nil {
				violations = append(violations, fmt.Sprintf("read controller resource %s: %v", resourcePath, err))
				continue
			}
			var accessCount int
			for _, child := range accesses {
				if child.IsDir() && (child.Name() == "public" || child.Name() == "protected" || child.Name() == "restricted") {
					accessCount++
					continue
				}
				if child.IsDir() && child.Name() != "constants" && child.Name() != "helpers" && child.Name() != "contracts" && child.Name() != "impl" {
					violations = append(violations, fmt.Sprintf("%s has unsupported controller access/category directory", filepath.Join(resourcePath, child.Name())))
				}
				if child.IsDir() && child.Name() == "impl" {
					violations = append(violations, fmt.Sprintf("%s places implementation outside an access/impl directory", filepath.Join(resourcePath, child.Name())))
				}
				if !child.IsDir() && strings.HasSuffix(child.Name(), ".go") && !strings.HasSuffix(child.Name(), "_test.go") {
					violations = append(violations, fmt.Sprintf("%s places controller Go source outside an access directory", filepath.Join(resourcePath, child.Name())))
				}
			}
			if accessCount == 0 {
				violations = append(violations, fmt.Sprintf("%s has no public, protected or restricted controller access directory", resourcePath))
			}
			for _, access := range accesses {
				if !access.IsDir() || (access.Name() != "public" && access.Name() != "protected" && access.Name() != "restricted") {
					continue
				}
				accessPath := filepath.Join(resourcePath, access.Name())
				entries, err := os.ReadDir(accessPath)
				if err != nil {
					violations = append(violations, fmt.Sprintf("read controller access %s: %v", accessPath, err))
					continue
				}
				var roots []string
				for _, entry := range entries {
					if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
						roots = append(roots, entry.Name())
					}
				}
				implementationPath := filepath.Join(accessPath, "impl")
				implementations, implementationErr := os.ReadDir(implementationPath)
				implementationExists := implementationErr == nil
				if implementationErr != nil && !os.IsNotExist(implementationErr) {
					violations = append(violations, fmt.Sprintf("read controller implementation %s: %v", implementationPath, implementationErr))
				}
				var implementationFiles []string
				for _, implementation := range implementations {
					if !implementation.IsDir() && strings.HasSuffix(implementation.Name(), ".go") && !strings.HasSuffix(implementation.Name(), "_test.go") {
						implementationFiles = append(implementationFiles, implementation.Name())
					}
				}
				if issue := controllerAccessLayoutIssue(service.Name(), resource.Name(), access.Name(), roots, implementationExists, implementationFiles); issue != "" {
					violations = append(violations, fmt.Sprintf("%s: %s", accessPath, issue))
				}
			}
		}
	}
	return violations
}

func controllerAccessLayoutIssue(service, resource, access string, contracts []string, implementationExists bool, implementations []string) string {
	contractName := resource + ".go"
	privateContractOnly := service == "identity" && resource == "account" && access == "restricted"
	if privateContractOnly {
		if len(contracts) != 1 || contracts[0] != contractName {
			return fmt.Sprintf("private Account routing contract must contain only %s; found %v", contractName, contracts)
		}
		if implementationExists || len(implementations) != 0 {
			return "private Account routing contract must remain contract-only"
		}
		return ""
	}
	if len(contracts) != 1 || contracts[0] != contractName {
		return fmt.Sprintf("must contain exactly the %s resource contract; found %v", contractName, contracts)
	}
	if !implementationExists {
		return fmt.Sprintf("missing required impl/%s.go implementation directory", resource)
	}
	return controllerImplementationFilesIssue(resource, implementations)
}

func controllerImplementationFilesIssue(resource string, filenames []string) string {
	if len(filenames) != 1 || filenames[0] != resource+".go" {
		return fmt.Sprintf("impl must contain only %s.go; found %v", resource, filenames)
	}
	return ""
}

func controllerSourceViolations(path string, source []byte) []string {
	var violations []string
	file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("parse controller %s: %v", path, err)}
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if importPath == "database/sql" || importPath == "database/sql/driver" || importPath == "gorm.io/gorm" || importPath == "gorm.io/gorm/clause" {
			violations = append(violations, fmt.Sprintf("%s imports persistence implementation package %s", path, importPath))
		}
		for _, forbidden := range []string{"/repository/", "/services/", "/validators/", "/providers/"} {
			if strings.Contains(importPath, forbidden) && strings.HasSuffix(importPath, "/impl") {
				violations = append(violations, fmt.Sprintf("%s imports concrete implementation package %s", path, importPath))
			}
		}
	}
	violations = append(violations, controllerPipelineSourceViolations(path, source)...)
	ast.Inspect(file, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.CompositeLit:
			if _, anonymous := value.Type.(*ast.StructType); anonymous {
				violations = append(violations, fmt.Sprintf("%s constructs an anonymous fixed-schema value; declare a resource-owned DTO", path))
			}
		case *ast.CallExpr:
			selector, ok := value.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if selector.Sel.Name == "PathValue" && strings.Contains(filepath.ToSlash(path), "/controller/") &&
				!strings.HasSuffix(filepath.ToSlash(path), "/services/registry/internal/app/controller/helpers/http.go") {
				violations = append(violations, fmt.Sprintf("%s manually extracts a business path parameter; use typed request binding", path))
			}
			if packageName, ok := selector.X.(*ast.Ident); ok && packageName.Name == "json" && selector.Sel.Name == "NewDecoder" {
				violations = append(violations, fmt.Sprintf("%s decodes request bodies directly; use the Core typed request pipeline", path))
			}
			if selector.Sel.Name == "Query" {
				if receiver, ok := selector.X.(*ast.SelectorExpr); ok && receiver.Sel.Name == "URL" {
					violations = append(violations, fmt.Sprintf("%s parses query parameters directly; use the Core typed request pipeline", path))
				}
			}
		}
		return true
	})
	return violations
}

func controllerPipelineSourceViolations(path string, source []byte) []string {
	normalized := filepath.ToSlash(path)
	if !strings.Contains(normalized, "/controller/") || !strings.Contains(normalized, "/impl/") {
		return nil
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return []string{fmt.Sprintf("parse controller pipeline %s: %v", path, err)}
	}
	methods := make(map[string][]*ast.FuncDecl)
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Recv != nil {
			methods[function.Name.Name] = append(methods[function.Name.Name], function)
		}
	}
	var violations []string
	for name, functions := range methods {
		for _, function := range functions {
			if !isHTTPHandler(function) || controllerPipelineException(normalized, name) {
				continue
			}
			if !controllerMethodReachesPipeline(name, methods, map[string]bool{}) {
				violations = append(violations, fmt.Sprintf("%s handler %s does not reach a typed Core request pipeline", path, name))
				break
			}
		}
	}
	return violations
}

func isHTTPHandler(function *ast.FuncDecl) bool {
	if function.Type.Params == nil || len(function.Type.Params.List) < 2 {
		return false
	}
	writer := function.Type.Params.List[0].Type
	request := function.Type.Params.List[1].Type
	writerType, writerOK := writer.(*ast.SelectorExpr)
	requestPointer, pointerOK := request.(*ast.StarExpr)
	if !writerOK || writerType.Sel.Name != "ResponseWriter" || !pointerOK {
		return false
	}
	requestType, requestOK := requestPointer.X.(*ast.SelectorExpr)
	return requestOK && requestType.Sel.Name == "Request"
}

func controllerMethodReachesPipeline(name string, methods map[string][]*ast.FuncDecl, visiting map[string]bool) bool {
	if visiting[name] {
		return false
	}
	functions := methods[name]
	if len(functions) == 0 {
		return false
	}
	visiting[name] = true
	found := false
	for _, function := range functions {
		if function.Body == nil {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := controllerCallName(call.Fun)
			switch callee {
			case "Run", "RunStruct", "RunREST", "RunAuthorized", "RunAuthenticated":
				found = true
				return false
			}
			if len(methods[callee]) > 0 && controllerMethodReachesPipeline(callee, methods, visiting) {
				found = true
				return false
			}
			return true
		})
		if found {
			break
		}
	}
	delete(visiting, name)
	return found
}

func controllerCallName(expression ast.Expr) string {
	switch target := expression.(type) {
	case *ast.SelectorExpr:
		return target.Sel.Name
	case *ast.Ident:
		return target.Name
	case *ast.IndexExpr:
		return controllerCallName(target.X)
	case *ast.IndexListExpr:
		return controllerCallName(target.X)
	}
	return ""
}

func controllerPipelineException(path, method string) bool {
	return (strings.HasSuffix(path, "/identity/internal/app/controller/session/restricted/impl/session.go") && method == "Resolve") ||
		(strings.HasSuffix(path, "/integration/internal/app/controller/webhook/restricted/impl/webhook.go") && method == "GmailPush")
}

func resourceRootViolations(root string) []string {
	var violations []string
	services, err := os.ReadDir(root)
	if err != nil {
		return []string{fmt.Sprintf("read Platform services: %v", err)}
	}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		resourcesRoot := filepath.Join(root, service.Name(), "internal", "app", "services")
		resources, err := os.ReadDir(resourcesRoot)
		if err != nil {
			continue
		}
		for _, resource := range resources {
			if !resource.IsDir() || (resource.Name() == "helpers" && (service.Name() == "audit" || service.Name() == "registry")) {
				continue
			}
			path := filepath.Join(resourcesRoot, resource.Name())
			entries, err := os.ReadDir(path)
			if err != nil {
				violations = append(violations, fmt.Sprintf("read resource root %s: %v", path, err))
				continue
			}
			files := make([]string, 0, 1)
			for _, entry := range entries {
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
					files = append(files, entry.Name())
				}
			}
			if issue := validateResourceRoot(resource.Name(), files); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
			}
		}
	}
	return violations
}

func validateResourceRoot(resource string, files []string) string {
	if len(files) != 1 || files[0] != resource+".go" {
		return fmt.Sprintf("resource root must contain only %s.go; found %v", resource, files)
	}
	return ""
}

func operationRootViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if !entry.IsDir() || entry.Name() != "operations" {
			return nil
		}
		serviceMarker := "/internal/app/services/"
		resourcePath, ok := strings.CutPrefix(normalized, strings.SplitN(normalized, serviceMarker, 2)[0]+serviceMarker)
		if !ok {
			return nil
		}
		parts := strings.Split(resourcePath, "/")
		if len(parts) != 2 || parts[1] != "operations" {
			return nil
		}
		children, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, child := range children {
			if !child.IsDir() {
				continue
			}
			operationPath := filepath.Join(path, child.Name())
			files, err := os.ReadDir(operationPath)
			if err != nil {
				return err
			}
			var goFiles []string
			for _, file := range files {
				if !file.IsDir() && strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), "_test.go") {
					goFiles = append(goFiles, file.Name())
				}
			}
			if issue := validateOperationRoot(child.Name(), goFiles); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", operationPath, issue))
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("operation root scan failed: %v", err))
	}
	return violations
}

func validateOperationRoot(operation string, goFiles []string) string {
	expected := operation + ".go"
	if len(goFiles) != 1 || goFiles[0] != expected {
		return fmt.Sprintf("expected exactly one root entry %q, found %v", expected, goFiles)
	}
	return ""
}

func operationContractViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if !entry.IsDir() || entry.Name() != "operations" {
			return nil
		}
		operations, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, operation := range operations {
			if !operation.IsDir() {
				continue
			}
			operationPath := filepath.Join(path, operation.Name())
			if _, err := os.Stat(filepath.Join(operationPath, "impl")); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return err
			}
			contract := filepath.Join(operationPath, operation.Name()+".go")
			source, err := os.ReadFile(contract)
			if err != nil {
				violations = append(violations, fmt.Sprintf("%s: operation with impl/ must define its contract at %s", operationPath, contract))
				continue
			}
			if issue := operationContractSourceViolation(string(source)); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", contract, issue))
			}
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("operation contract scan failed: %v", err))
	}
	return violations
}

func operationContractSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "operation.go", source, parser.AllErrors)
	if err != nil {
		return "operation contract source did not parse"
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Body != nil {
			return fmt.Sprintf("operation root contains executable function %s; move it into impl/", function.Name.Name)
		}
	}
	return ""
}

func constantsFunctionViolations(root string) []string {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(path)
		if entry.IsDir() && (strings.Contains(normalized, "/.generated/") || strings.Contains(normalized, "/internal/resources/tests/")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parts := strings.Split(normalized, "/")
		inConstants := false
		for _, part := range parts {
			if part == "constants" {
				inConstants = true
				break
			}
		}
		if !inConstants {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if issue := constantsFunctionSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", path, issue))
		}
		return nil
	})
	if err != nil {
		return append(violations, fmt.Sprintf("constants package scan failed: %v", err))
	}
	return violations
}

func constantsFunctionSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "constants.go", source, parser.AllErrors)
	if err != nil {
		return "source did not parse"
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Body != nil {
			return fmt.Sprintf("executable function %s belongs in a helpers or implementation package", function.Name.Name)
		}
	}
	return ""
}

func identityServicePersistenceViolations() []string {
	root := "backend/projects/platform/services/identity/internal/app/services"
	var violations []string
	for _, resource := range []string{"authorization/authority", "authorization/readmodel", "approvalpolicy", "bootstrapadmin", "capability", "projectcatalog", "rbacprovision"} {
		path := filepath.Join(root, resource)
		err := filepath.WalkDir(path, func(filePath string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
				return nil
			}
			source, err := os.ReadFile(filePath)
			if err != nil {
				return err
			}
			if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
				violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
			}
			return nil
		})
		if err != nil {
			violations = append(violations, fmt.Sprintf("Identity %s persistence scan failed: %v", resource, err))
		}
	}
	return violations
}

func registryServicePersistenceViolations() []string {
	root := "backend/projects/platform/services/registry/internal/app/services/authorization/readmodel"
	var violations []string
	err := filepath.WalkDir(root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		if issue := concreteRepositoryImportSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("Registry authorization readmodel persistence scan failed: %v", err))
	}
	return violations
}

func concreteRepositoryImportSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "service.go", source, parser.ImportsOnly)
	if err != nil {
		return "source did not parse"
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		repositoryIndex := strings.Index(importPath, "/internal/app/repository/")
		if repositoryIndex < 0 {
			continue
		}
		repositoryPath := importPath[repositoryIndex+len("/internal/app/repository/"):]
		if strings.HasSuffix(repositoryPath, "/impl") || strings.Contains(repositoryPath, "/impl/") {
			return fmt.Sprintf("service code imports concrete repository implementation %s", importPath)
		}
	}
	return ""
}

func allServicePersistenceViolations() []string {
	root := "backend/projects/platform/services"
	var violations []string
	err := filepath.WalkDir(root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		normalized := filepath.ToSlash(filePath)
		if entry.IsDir() || !strings.Contains(normalized, "/internal/app/services/") || !strings.HasSuffix(normalized, ".go") || strings.HasSuffix(normalized, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		if issue := identityServicePersistenceSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		if issue := concreteRepositoryImportSourceViolation(string(source)); issue != "" {
			violations = append(violations, fmt.Sprintf("%s: %s", filePath, issue))
		}
		return nil
	})
	if err != nil {
		violations = append(violations, fmt.Sprintf("Platform service persistence scan failed: %v", err))
	}
	return violations
}

func identityServicePersistenceSourceViolation(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "identity-service.go", source, parser.ImportsOnly)
	if err != nil {
		return "source did not parse"
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if importPath == "gorm.io/gorm" || importPath == "database/sql" {
			return fmt.Sprintf("service code imports concrete persistence package %s", importPath)
		}
	}
	file, err = parser.ParseFile(token.NewFileSet(), "identity-service.go", source, parser.AllErrors)
	if err != nil {
		return "source did not parse"
	}
	var method string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if ok && (selector.Sel.Name == "Exec" || selector.Sel.Name == "Raw" || selector.Sel.Name == "Transaction") {
			method = selector.Sel.Name
		}
		return true
	})
	if method != "" {
		return fmt.Sprintf("service code calls direct database method %s", method)
	}
	return ""
}

func permissionOwnershipViolations() []string {
	root := "backend/projects/platform/services/identity/internal/app"
	foreignAuditDefinition := regexp.MustCompile(`\b(AuditManagement|AuditView)\b|IDENTITY_AUDIT_(MANAGEMENT|VIEW)`)
	var violations []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if match := foreignAuditDefinition.Find(contents); match != nil {
			violations = append(violations, fmt.Sprintf("Identity contains an Audit-owned permission or feature definition in %s: %s", path, match))
		}
		return nil
	})
	return violations
}

func negativeForeignSQLFixtureRejected() bool {
	violations := foreignSchemasInText("identity-fixture.go", "identity", `SELECT p.gid FROM foundation.persons p`)
	return len(violations) == 1 && strings.Contains(violations[0], "foundation")
}

func sharedLibraryViolations() []string {
	var violations []string
	for _, library := range []string{"core", "platform"} {
		module := filepath.Join("backend/libs", library)
		command := exec.Command("go", "list", "-deps", "./...")
		command.Dir = module
		command.Env = append(os.Environ(), "GOWORK=off", "GO111MODULE=on")
		output, err := command.CombinedOutput()
		if err != nil {
			violations = append(violations, fmt.Sprintf("%s package graph failed: %s", module, strings.TrimSpace(string(output))))
			continue
		}
		for _, imported := range strings.Split(string(output), "\n") {
			if forbiddenSharedDependency(library, imported) {
				violations = append(violations, fmt.Sprintf("shared library %s has forbidden dependency on %s", library, imported))
			}
		}
	}
	if !forbiddenSharedDependency("core", "grovehub/libs/platform/bootstrap") ||
		forbiddenSharedDependency("platform", "grovehub/libs/core/events") ||
		forbiddenSharedDependency("platform", "grovehub/libs/platform/bootstrap") {
		violations = append(violations, "shared library dependency checker self-test failed")
	}
	return violations
}

func forbiddenSharedDependency(library, imported string) bool {
	switch library {
	case "core":
		return strings.HasPrefix(imported, "grovehub/libs/platform/") ||
			strings.HasPrefix(imported, importPrefix) ||
			strings.Contains(imported, "/backend/projects/")
	case "platform":
		return strings.HasPrefix(imported, importPrefix) ||
			strings.Contains(imported, "/backend/projects/")
	default:
		return true
	}
}

func policyOwnershipViolations() []string {
	var violations []string
	for _, root := range []string{"backend/libs/core", "backend/libs/platform"} {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return walkErr
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			if launcherPolicyMap(file) {
				violations = append(violations, fmt.Sprintf("shared library contains a service-owned route/capability policy map in %s", path))
			}
			return nil
		})
	}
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

// Public bootstrap packages expose aliases and constructor references only.
func publicBootstrapViolations(source string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), "bootstrap.go", source, 0)
	if err != nil {
		return []string{err.Error()}
	}
	var issues []string
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			issues = append(issues, "public bootstrap implements "+d.Name.Name)
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			for _, spec := range d.Specs {
				switch v := spec.(type) {
				case *ast.TypeSpec:
					if !v.Assign.IsValid() {
						issues = append(issues, "public bootstrap defines type "+v.Name.Name)
					}
				case *ast.ValueSpec:
					for _, value := range v.Values {
						switch value.(type) {
						case *ast.SelectorExpr, *ast.BasicLit:
						default:
							issues = append(issues, "public bootstrap contains an initialized expression")
						}
					}
				}
			}
		}
	}
	return issues
}

func bootstrapImportViolation(path, imp string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(imp, importPrefix) {
		return ""
	}
	parts := strings.Split(imp, "/")
	if len(parts) < 4 || !(parts[3] == "bootstrap" || (len(parts) >= 6 && parts[3] == "internal" && parts[4] == "app" && parts[5] == "bootstrap")) {
		return ""
	}
	owner := serviceName(path)
	if path == "backend/projects/platform/services/"+owner+"/main.go" && owner == parts[2] {
		return ""
	}
	if owner != parts[2] {
		return path + " imports foreign service bootstrap " + imp
	}
	if strings.Contains(path, "/internal/app/bootstrap/") || strings.Contains(path, "/internal/app/bootstrap.") ||
		strings.Contains(path, "/"+owner+"/bootstrap/") {
		return ""
	}
	return path + " imports service bootstrap " + imp
}

func bootstrapDirectoryViolation(path string) string {
	path = filepath.ToSlash(path)
	marker := "/internal/app/bootstrap/"
	_, relative, ok := strings.Cut(path, marker)
	if !ok || relative == "" {
		return ""
	}
	first, _, _ := strings.Cut(relative, "/")
	switch first {
	case "impl", "constants", "helpers", "contracts":
		return ""
	default:
		return path + " is an obsolete bootstrap composition directory"
	}
}

func bootstrapArchitectureViolations(root string) []string {
	var issues []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if issue := bootstrapDirectoryViolation(path); issue != "" {
				issues = append(issues, issue)
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(filepath.ToSlash(path), "/resources/") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(path)
		if strings.HasSuffix(rel, "/bootstrap/bootstrap.go") && !strings.Contains(rel, "/internal/") && strings.Count(rel, "/") == 6 {
			for _, issue := range publicBootstrapViolations(string(source)) {
				issues = append(issues, path+": "+issue)
			}
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if issue := bootstrapImportViolation(path, imp); issue != "" {
				issues = append(issues, issue)
			}
		}
		if strings.Contains(rel, "/internal/app/bootstrap/") && (strings.HasSuffix(rel, "/build.go") || strings.HasSuffix(rel, "/entrypoint.go")) {
			issues = append(issues, path+" is a redundant bootstrap entrypoint")
		}
		return nil
	})
	if err != nil {
		issues = append(issues, err.Error())
	}
	return issues
}

func gatewayArchitectureViolations() []string {
	var issues []string
	for _, root := range []string{"backend/libs/core/gateway", "backend/libs/platform/gateway"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.ParseComments)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if strings.HasPrefix(imp, importPrefix) || strings.Contains(imp, "/internal/app/repository") || strings.Contains(imp, "/internal/app/services/") {
					issues = append(issues, fmt.Sprintf("%s imports service/business implementation %s", path, imp))
				}
			}
			if isGatewayFacade(path) {
				for _, issue := range gatewayFacadeSourceViolations(file) {
					issues = append(issues, path+": "+issue)
				}
			}
			for _, declaration := range file.Decls {
				general, ok := declaration.(*ast.GenDecl)
				if !ok || general.Tok != token.VAR {
					continue
				}
				for _, spec := range general.Specs {
					value, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					if containsMutableGatewayState(value.Type) {
						issues = append(issues, fmt.Sprintf("%s declares global mutable Gateway state", path))
					}
					for _, expression := range value.Values {
						if containsMutableGatewayState(expression) {
							issues = append(issues, fmt.Sprintf("%s declares global mutable Gateway state", path))
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			issues = append(issues, err.Error())
		}
	}
	if len(gatewayFacadeSourceViolations(parseSource("package gateway\nfunc New() { run() }"))) == 0 ||
		!containsMutableGatewayState(parseExpression("map[string]int{}")) {
		issues = append(issues, "Gateway architecture checker self-test failed")
	}
	return issues
}

func isGatewayFacade(path string) bool {
	rel := filepath.ToSlash(path)
	return rel == "backend/libs/core/gateway/gateway.go" || rel == "backend/libs/platform/gateway/gateway.go" ||
		rel == "backend/libs/platform/gateway/workload/delegation/delegation.go"
}

func gatewayFacadeSourceViolations(file *ast.File) []string {
	var issues []string
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			if value.Body != nil {
				issues = append(issues, "public Gateway facade contains operational function body")
			}
		case *ast.GenDecl:
			if value.Tok != token.VAR {
				continue
			}
			for _, item := range value.Specs {
				spec, ok := item.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if len(spec.Names) == 1 && spec.Names[0].Name == "_" {
					continue // compile-time interface assertions are not facade operations.
				}
				for _, expression := range spec.Values {
					if _, ok := expression.(*ast.CallExpr); ok {
						issues = append(issues, "public Gateway facade constructs an implementation instead of exposing a reference")
					}
				}
			}
		}
	}
	return issues
}

func containsMutableGatewayState(node ast.Node) bool {
	if node == nil {
		return false
	}
	mutable := false
	ast.Inspect(node, func(candidate ast.Node) bool {
		switch value := candidate.(type) {
		case *ast.MapType:
			mutable = true
			return false
		case *ast.ArrayType:
			if value.Len == nil {
				mutable = true
				return false
			}
			mutable = true
			return false
		case *ast.SelectorExpr:
			if value.Sel.Name == "Mutex" || value.Sel.Name == "RWMutex" {
				mutable = true
				return false
			}
		case *ast.CallExpr:
			if function, ok := value.Fun.(*ast.Ident); ok && function.Name == "make" && len(value.Args) > 0 {
				switch value.Args[0].(type) {
				case *ast.MapType:
					mutable = true
					return false
				case *ast.ArrayType:
					mutable = true
					return false
				}
			}
		case *ast.CompositeLit:
			if _, ok := value.Type.(*ast.MapType); ok {
				mutable = true
				return false
			}
		}
		return true
	})
	return mutable
}

func parseSource(source string) *ast.File {
	file, _ := parser.ParseFile(token.NewFileSet(), "fixture.go", source, 0)
	return file
}

func parseExpression(source string) ast.Expr {
	expression, _ := parser.ParseExpr(source)
	return expression
}
