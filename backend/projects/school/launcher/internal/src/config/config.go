// Package config loads the School Launcher process configuration.
package config

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	configconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/launcher/internal/src/config/constants"
	"grovehub/libs/core/annotation"
)

// Config is read once while School starts.
// @Configuration
type Config struct {
	// @Env
	// @Default
	Address string `env:"SCHOOL_HTTP_ADDR" default:"127.0.0.1:8002"`
	// @Env
	// @Default
	PlatformURL string `env:"SCHOOL_PLATFORM_URL" default:"http://127.0.0.1:8001"`
	// @Env
	// @Default
	AllowedOrigin string `env:"SCHOOL_ALLOWED_ORIGIN" default:"http://127.0.0.1:8081"`
	// @Env
	PlatformProjectID string `env:"SCHOOL_PLATFORM_PROJECT_ID"`
	// @Env
	PlatformWorkloadKeyID string `env:"SCHOOL_INTEGRATION_WORKLOAD_KEY_ID"`
	// @Env
	PlatformWorkloadIssuer string `env:"SCHOOL_INTEGRATION_WORKLOAD_ISSUER"`
	// @Env
	PlatformWorkloadSubject string `env:"SCHOOL_INTEGRATION_WORKLOAD_SUBJECT"`
	// @Env
	// @Default
	PlatformWorkloadAudience string `env:"SCHOOL_INTEGRATION_WORKLOAD_AUDIENCE" default:"platform"`
	// @Env
	PlatformWorkloadPrivateKey string `env:"SCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY"`
	// @Env
	// @Default
	WorkloadAudience string `env:"SCHOOL_WORKLOAD_AUDIENCE" default:"school"`
	// @Env
	WorkloadKeyID string `env:"SCHOOL_WORKLOAD_KEY_ID"`
	// @Env
	WorkloadPublicKey string `env:"SCHOOL_WORKLOAD_PUBLIC_KEY"`
	// @Env
	WorkloadIssuer string `env:"SCHOOL_WORKLOAD_ISSUER"`
	// @Env
	WorkloadSubject string `env:"SCHOOL_WORKLOAD_SUBJECT"`
	// @Env
	WorkloadScopes string `env:"SCHOOL_WORKLOAD_SCOPES"`
}

type Workload struct {
	PlatformPrivateKey ed25519.PrivateKey
	IncomingPublicKey  ed25519.PublicKey
	IncomingScopes     []string
}

func FromEnv() (Config, Workload, error) {
	value, err := annotation.ConfigurationFromEnv[Config]()
	if err != nil {
		return Config{}, Workload{}, err
	}
	if strings.TrimSpace(value.Address) != value.Address || value.Address == "" || strings.TrimSpace(value.PlatformURL) != value.PlatformURL || value.PlatformURL == "" || strings.TrimSpace(value.PlatformProjectID) != value.PlatformProjectID || value.PlatformProjectID == "" {
		return Config{}, Workload{}, errors.New(configconstants.InvalidWorkloadConfig)
	}
	privateKey, err := decodeKey(value.PlatformWorkloadPrivateKey, ed25519.PrivateKeySize)
	if err != nil {
		return Config{}, Workload{}, fmt.Errorf(configconstants.InvalidWorkloadKeyFormat, "SCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY")
	}
	publicKey, err := decodeKey(value.WorkloadPublicKey, ed25519.PublicKeySize)
	if err != nil {
		return Config{}, Workload{}, fmt.Errorf(configconstants.InvalidWorkloadKeyFormat, "SCHOOL_WORKLOAD_PUBLIC_KEY")
	}
	if value.PlatformWorkloadKeyID == "" || value.PlatformWorkloadIssuer == "" || value.PlatformWorkloadSubject == "" || value.PlatformWorkloadAudience == "" || value.WorkloadAudience == "" || value.WorkloadKeyID == "" || value.WorkloadIssuer == "" || value.WorkloadSubject == "" {
		return Config{}, Workload{}, errors.New(configconstants.InvalidWorkloadConfig)
	}
	scopes, err := parseScopes(value.WorkloadScopes)
	if err != nil {
		return Config{}, Workload{}, err
	}
	return value, Workload{PlatformPrivateKey: ed25519.PrivateKey(privateKey), IncomingPublicKey: ed25519.PublicKey(publicKey), IncomingScopes: scopes}, nil
}

func decodeKey(value string, size int) ([]byte, error) {
	key, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(key) != size {
		return nil, errors.New(configconstants.InvalidWorkloadConfig)
	}
	return key, nil
}

func parseScopes(value string) ([]string, error) {
	seen := make(map[string]struct{})
	var scopes []string
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			return nil, errors.New(configconstants.InvalidWorkloadConfig)
		}
		if _, duplicate := seen[item]; duplicate {
			return nil, errors.New(configconstants.InvalidWorkloadConfig)
		}
		seen[item] = struct{}{}
		scopes = append(scopes, item)
	}
	if len(scopes) == 0 {
		return nil, errors.New(configconstants.InvalidWorkloadConfig)
	}
	return scopes, nil
}
