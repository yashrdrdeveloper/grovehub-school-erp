package config

import "grovehub/libs/core/annotation"

// Config is decoded once at startup. Registry is the authoritative tenant owner.
// @Configuration
type Config struct {
	// @Env
	// @Default
	Address string `env:"GROOVEHUB_HTTP_ADDR" default:"127.0.0.1:8080"`
	// @Env
	AllowedOrigin string `env:"IDENTITY_ALLOWED_ORIGIN"`
	// @Env
	// @Default
	RegistryAudience string `env:"PLATFORM_REGISTRY_AUDIENCE" default:"platform"`
	// @Env
	SessionProjectID string `env:"PLATFORM_SESSION_PROJECT_ID"`
	// @Env
	Workload string `env:"PLATFORM_WORKLOAD_CONFIG"`
}

func FromEnv() (Config, error) {
	return annotation.ConfigurationFromEnv[Config]()
}
