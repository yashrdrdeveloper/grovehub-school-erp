package helpers

import "grovehub/launcher/internal/src/services"

func CopyConfigurations(values []services.Configuration) []services.Configuration {
	result := make([]services.Configuration, len(values))
	for index, value := range values {
		dependencies := make([]string, len(value.Dependencies))
		copy(dependencies, value.Dependencies)
		deferred := make([]string, len(value.DeferredDependencies))
		copy(deferred, value.DeferredDependencies)
		result[index] = services.Configuration{
			Name:                 value.Name,
			Dependencies:         dependencies,
			DeferredDependencies: deferred,
		}
	}
	return result
}
