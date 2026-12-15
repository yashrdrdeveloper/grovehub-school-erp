package config

import (
	"errors"
	"os"
	"strings"

	configconstants "grovehub/launcher/internal/src/config/constants"
	"grovehub/libs/core/annotation"
)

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
}

type loggingEnvironment struct {
	// @Env
	LogLevels string `env:"GROVEHUB_LOG_LEVELS"`
}

func LogLevelsFromEnv() (string, error) {
	value, err := annotation.ConfigurationFromEnv[loggingEnvironment]()
	return value.LogLevels, err
}

func FromEnv() (Config, error) {
	value, err := annotation.ConfigurationFromEnv[Config]()
	rawAudience := os.Getenv(configconstants.RegistryAudienceEnv)
	if err == nil && (strings.TrimSpace(rawAudience) != rawAudience || value.RegistryAudience == "") {
		err = errors.New(configconstants.InvalidRegistryAudience)
	}
	return value, err
}
