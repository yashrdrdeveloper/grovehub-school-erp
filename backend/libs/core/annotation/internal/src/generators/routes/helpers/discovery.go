package helpers

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"grovehub/libs/core/annotation/internal/src/helpers/layout"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func DiscoverWithTier(dir, servicePath string, configured, restrictedOnly bool) ([]routeGroup, error) {
	return discoverWithTier(dir, servicePath, configured, restrictedOnly, false)
}

// DiscoverLauncher accepts the Launcher-owned health controller, whose
// routes deliberately have no service access tier.
func DiscoverLauncher(dir string) ([]routeGroup, error) {
	return discoverWithTier(dir, "", false, false, true)
}

func discoverWithTier(dir, servicePath string, configured, restrictedOnly, launcher bool) ([]routeGroup, error) {
	// Support legacy controller/<tier>, resource-owned
	// controller/<resource>/<tier>, and nested resource paths such as
	// controller/integration/audit/<tier>.
	type category struct{ dir, tier, resource string }
	directories := []category{{dir: dir}}
	if err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dir || !entry.IsDir() || !containsTier(entry.Name()) {
			return nil
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		resource := filepath.Dir(relative)
		if resource == "." {
			resource = ""
		}
		directories = append(directories, category{dir: path, tier: entry.Name(), resource: filepath.ToSlash(resource)})
		return nil
	}); err != nil {
		return nil, err
	}

	groups := make([]routeGroup, 0)
	patterns := make(map[string]string)
	for _, directory := range directories {
		info, err := os.Stat(directory.dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s: controller category must be a directory", directory.dir)
		}
		files, err := layout.GoFiles(directory.dir)
		if err != nil {
			return nil, err
		}
		for _, filename := range files {
			if strings.HasSuffix(filename, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), filename, nil, parser.ParseComments)
			if err != nil {
				return nil, err
			}
			wantPackage := directory.tier
			if wantPackage == "" {
				wantPackage = "controller"
			}
			if file.Name.Name != wantPackage {
				return nil, fmt.Errorf("%s: expected controller package %q", filename, wantPackage)
			}
			for _, declaration := range file.Decls {
				gen, ok := declaration.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, typ := range layout.TypeSpecs(gen) {
					doc := typ.Doc
					if doc == nil {
						doc = gen.Doc
					}
					resourcePath, annotated, err := prefixFor(doc)
					if err != nil {
						return nil, fmt.Errorf("%s.%s: %w", filename, typ.Name.Name, err)
					}
					if !annotated {
						continue
					}
					controllerPolicy, _, err := platformRoutePolicy(doc, true)
					if err != nil {
						return nil, fmt.Errorf("%s.%s: %w", filename, typ.Name.Name, err)
					}
					if directory.tier == "" && !launcher {
						return nil, fmt.Errorf("%s: controller @Routes must live in public/, protected/ or restricted/", filename)
					}
					if !configured && !launcher {
						return nil, fmt.Errorf("%s: categorized controller requires a service @Routes prefix on routes.PlatformRoutes", filename)
					}
					iface, ok := typ.Type.(*ast.InterfaceType)
					if !ok || !strings.HasSuffix(typ.Name.Name, "Controller") {
						return nil, fmt.Errorf("%s: @Routes requires a Controller interface", filename)
					}
					group := routeGroup{name: typ.Name.Name, tier: directory.tier, resource: directory.resource}
					if controllerPolicy.access != "" || controllerPolicy.exposure != "" {
						group.access = strings.ToLower(controllerPolicy.access)
						group.exposure = strings.ToLower(controllerPolicy.exposure)
						if group.access == "restricted" && group.exposure != "internal" {
							return nil, fmt.Errorf("%s.%s: restricted routes must use INTERNAL exposure", filename, typ.Name.Name)
						}
						if group.access != "restricted" && group.exposure != "external" {
							return nil, fmt.Errorf("%s.%s: public and protected routes must use EXTERNAL exposure", filename, typ.Name.Name)
						}
					} else {
						group.access = directory.tier
						group.exposure = "external"
						if directory.tier == "restricted" {
							group.exposure = "internal"
						}
					}
					for _, member := range iface.Methods.List {
						if len(member.Names) != 1 {
							return nil, fmt.Errorf("%s cannot embed interfaces", group.name)
						}
						if !validSignature(member.Type) {
							return nil, fmt.Errorf("%s.%s must accept http.ResponseWriter and *http.Request", group.name, member.Names[0].Name)
						}
						item, err := methodFor(member.Doc)
						if err != nil {
							return nil, err
						}
						if item.verb == "" {
							return nil, fmt.Errorf("%s.%s missing @GET/@POST/etc", group.name, member.Names[0].Name)
						}
						limit, err := routeLimitFor(member.Doc)
						if err != nil {
							return nil, fmt.Errorf("%s.%s: %w", group.name, member.Names[0].Name, err)
						}
						item.limit = limit
						methodPolicy, _, err := platformRoutePolicy(member.Doc, false)
						if err != nil {
							return nil, fmt.Errorf("%s.%s: %w", group.name, member.Names[0].Name, err)
						}
						if err := validateMethodPolicy(methodPolicy, group.access); err != nil {
							return nil, fmt.Errorf("%s.%s: %w", group.name, member.Names[0].Name, err)
						}
						item.capability = methodPolicy.capability
						item.targetScope = methodPolicy.targetScope
						item.targetProjectSource = methodPolicy.targetProjectSource
						item.targetTenantSource = methodPolicy.targetTenantSource
						item.requireActor = methodPolicy.requireActor
						item.requireAuthorization = methodPolicy.requireAuthorization
						item.requireWorkload = methodPolicy.requireWorkload
						item.requireProvider = methodPolicy.requireProvider
						item.requireIdentityProof = methodPolicy.requireIdentityProof
						item.identityProofTarget = methodPolicy.identityProofTarget
						item.requireCSRF = methodPolicy.requireCSRF
						item.method = member.Names[0].Name
						if err := validatePath(item.path); err != nil {
							return nil, fmt.Errorf("%s.%s: %w", group.name, item.method, err)
						}
						routeTier := directory.tier
						if restrictedOnly {
							if !configured || routeTier == "" {
								return nil, fmt.Errorf("%s: restricted project requires categorized service routes", filename)
							}
							routeTier = "restricted"
						}
						item.path = joinPaths(servicePath, routeTier, resourcePath, item.path)
						key := item.verb + " " + item.path
						if owner, duplicate := patterns[key]; duplicate {
							return nil, fmt.Errorf("duplicate route %s: %s and %s.%s", key, owner, group.name, item.method)
						}
						patterns[key] = group.name + "." + item.method
						group.routes = append(group.routes, item)
					}
					groups = append(groups, group)
				}
			}
		}
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].tier+":"+groups[i].name < groups[j].tier+":"+groups[j].name
	})
	return groups, nil
}

func containsTier(value string) bool {
	for _, tier := range accessTiers {
		if tier == value {
			return true
		}
	}
	return false
}
