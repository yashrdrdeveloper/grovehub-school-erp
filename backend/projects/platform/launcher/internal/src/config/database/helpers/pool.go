package helpers

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

const (
	maxOpenEnvSuffix       = "_MAX_OPEN"
	maxIdleEnvSuffix       = "_MAX_IDLE"
	invalidPoolLimitPrefix = "invalid "
	minimumOpenConnections = 1
	maximumOpenConnections = 100
	minimumIdleConnections = 0
)

func PoolLimits(prefix string, defaultOpen, defaultIdle int) (int, int, error) {
	read := func(suffix string, fallback, min, max int) (int, error) {
		raw := strings.TrimSpace(os.Getenv(prefix + suffix))
		if raw == "" {
			return fallback, nil
		}

		n, err := strconv.Atoi(raw)
		if err != nil || n < min || n > max {
			return 0, errors.New(invalidPoolLimitPrefix + prefix + suffix)
		}

		return n, nil
	}
	open, err := read(maxOpenEnvSuffix, defaultOpen, minimumOpenConnections, maximumOpenConnections)
	if err != nil {
		return 0, 0, err
	}

	idle, err := read(maxIdleEnvSuffix, min(defaultIdle, open), minimumIdleConnections, open)
	if err != nil {
		return 0, 0, err
	}

	return open, idle, nil
}
