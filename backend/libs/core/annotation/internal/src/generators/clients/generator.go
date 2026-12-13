// Package clients generates typed client methods from @Client contracts.
package clients

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"grovehub/libs/core/annotation/internal/src/generators/clients/helpers"
)

func GenerateAll(backend string) error {
	services, err := os.ReadDir(filepath.Join(backend, "services"))
	if err != nil {
		return err
	}
	for _, service := range services {
		if !service.IsDir() {
			continue
		}
		owner := filepath.Join(backend, "services", service.Name())
		if err := generateService(owner, service.Name()); err != nil {
			return err
		}
	}
	return nil
}

func generateService(owner, service string) error {
	publicRoot := filepath.Join(owner, "client")
	internalRoot := filepath.Join(owner, "internal", "app", "client")
	relativeResources, err := resourceDirectories(publicRoot, internalRoot)
	if err != nil {
		return fmt.Errorf("%s clients: %w", service, err)
	}
	generatedRoutes := filepath.Join(owner, ".generated", "routes", "zz_routes.gen.go")
	if _, err := os.Stat(filepath.Join(owner, "internal", "app", "routes")); err == nil {
		generatedRoutes = filepath.Join(owner, ".generated", "internal", "app", "routes", "zz_routes.gen.go")
	}
	allowedOutputs := map[string]bool{}

	for _, rel := range relativeResources {
		publicDir := resourcePath(publicRoot, rel)
		internalDir := resourcePath(internalRoot, rel)
		publicContracts, publicExists, err := discoverIfPresent(publicDir, generatedRoutes)
		if err != nil {
			return fmt.Errorf("%s public client %s: %w", service, rel, err)
		}
		internalContracts, internalExists, err := discoverIfPresent(internalDir, generatedRoutes)
		if err != nil {
			return fmt.Errorf("%s internal client %s: %w", service, rel, err)
		}
		if len(publicContracts) > 0 && len(internalContracts) > 0 {
			return fmt.Errorf("%s client %s: duplicate authoritative @Client declarations in public and internal packages", service, rel)
		}

		contracts := publicContracts
		outputRoot := filepath.Join(owner, ".generated", "client")
		if internalExists || hasInternalImplementation(internalDir) {
			outputRoot = filepath.Join(owner, ".generated", "internal", "app", "client")
		}
		if len(internalContracts) > 0 {
			contracts = internalContracts
		}
		if !publicExists && !internalExists && len(contracts) == 0 {
			continue
		}
		outputDir := resourcePath(outputRoot, rel)
		output := filepath.Join(outputDir, "impl", "zz_clients.gen.go")
		if len(contracts) == 0 {
			if err := removeIfExists(output); err != nil {
				return fmt.Errorf("%s client %s stale output: %w", service, rel, err)
			}
			continue
		}
		allowedOutputs[filepath.Clean(output)] = true
		if err := helpers.WriteProxies(contracts, output); err != nil {
			return fmt.Errorf("%s client %s: %w", service, rel, err)
		}
		if len(internalContracts) > 0 {
			legacyOutput := filepath.Join(resourcePath(filepath.Join(owner, ".generated", "client"), rel), "impl", "zz_clients.gen.go")
			if err := removeIfExists(legacyOutput); err != nil {
				return fmt.Errorf("%s client %s legacy output: %w", service, rel, err)
			}
		}
	}
	return cleanStaleOutputs(owner, allowedOutputs)
}

func cleanStaleOutputs(owner string, allowed map[string]bool) error {
	for _, root := range []string{
		filepath.Join(owner, ".generated", "client"),
		filepath.Join(owner, ".generated", "internal", "app", "client"),
	} {
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if os.IsNotExist(walkErr) {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || entry.Name() != "zz_clients.gen.go" {
				return nil
			}
			if allowed[filepath.Clean(path)] {
				return nil
			}
			return os.Remove(path)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func discoverIfPresent(dir, generatedRoutes string) ([]helpers.ClientProxy, bool, error) {
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.IsDir() {
		return nil, false, fmt.Errorf("%s is not a directory", dir)
	}
	contracts, err := helpers.Discover(dir, generatedRoutes)
	if err != nil {
		return nil, true, err
	}
	return contracts, true, nil
}

func resourceDirectories(roots ...string) ([]string, error) {
	resources := map[string]bool{".": true}
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() && entry.Name() != "impl" && !strings.HasPrefix(entry.Name(), ".") {
				resources[entry.Name()] = true
			}
		}
	}
	result := make([]string, 0, len(resources))
	for resource := range resources {
		result = append(result, resource)
	}
	sort.Strings(result)
	return result, nil
}

func resourcePath(root, relative string) string {
	if relative == "." {
		return root
	}
	return filepath.Join(root, relative)
}

func hasInternalImplementation(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "impl"))
	return err == nil && info.IsDir()
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
