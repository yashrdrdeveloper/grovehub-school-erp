package database

import (
	"errors"
	"fmt"
	"os"
	"strings"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	poolhelpers "grovehub/launcher/internal/src/config/database/helpers"
)

var ErrRuntimeURLRequired = errors.New(bootstrapconstants.ServiceDatabaseURLRequiredMessage)
var ErrOperatorURLRequired = errors.New(bootstrapconstants.DatabaseURLRequiredMessage)

type Runtime struct {
	Service          string
	URL              string
	MaxOpen, MaxIdle int
}

type OperatorPool struct {
	URL              string
	MaxOpen, MaxIdle int
}

func BusinessFromEnv() (OperatorPool, error) {
	url := strings.TrimSpace(os.Getenv(bootstrapconstants.DatabaseURLEnv))
	if url == "" {
		return OperatorPool{}, ErrOperatorURLRequired
	}
	open, idle, err := poolhelpers.PoolLimits(bootstrapconstants.PlatformPoolPrefix, bootstrapconstants.PlatformPoolMaxOpen, bootstrapconstants.PlatformPoolMaxIdle)
	return OperatorPool{URL: url, MaxOpen: open, MaxIdle: idle}, err
}

func AuditFromEnv(sharedAvailable bool) (OperatorPool, error) {
	auditURL := strings.TrimSpace(os.Getenv(bootstrapconstants.AuditDatabaseURLEnv))
	url := auditURL
	if url == "" && sharedAvailable {
		return OperatorPool{}, nil
	}
	if url == "" {
		url = strings.TrimSpace(os.Getenv(bootstrapconstants.DatabaseURLEnv))
	}
	if url == "" {
		return OperatorPool{}, ErrOperatorURLRequired
	}
	open, idle, err := poolhelpers.PoolLimits(bootstrapconstants.AuditPoolPrefix, bootstrapconstants.AuditPoolMaxOpen, bootstrapconstants.AuditPoolMaxIdle)
	return OperatorPool{URL: url, MaxOpen: open, MaxIdle: idle}, err
}

func RuntimeSetFromEnv(services []string) (map[string]Runtime, error) {
	settings := make(map[string]Runtime, len(services))
	for _, service := range services {
		value, err := RuntimeFromEnv(service)
		if err != nil {
			return nil, err
		}
		settings[value.Service] = value
	}
	return settings, nil
}

func RuntimeFromEnv(service string) (Runtime, error) {
	service = strings.ToLower(strings.TrimSpace(service))
	variable := strings.ToUpper(service) + bootstrapconstants.ServiceDatabaseURLEnvSuffix
	url := strings.TrimSpace(os.Getenv(variable))
	if url == "" {
		return Runtime{}, fmt.Errorf(bootstrapconstants.ServiceDatabaseURLErrorFormat, ErrRuntimeURLRequired, variable)
	}
	open, idle, err := poolhelpers.PoolLimits(strings.ToUpper(service)+bootstrapconstants.ServicePoolPrefixSuffix, bootstrapconstants.ServicePoolMaxOpen, bootstrapconstants.ServicePoolMaxIdle)
	if err != nil {
		return Runtime{}, err
	}
	return Runtime{Service: service, URL: url, MaxOpen: open, MaxIdle: idle}, nil
}
