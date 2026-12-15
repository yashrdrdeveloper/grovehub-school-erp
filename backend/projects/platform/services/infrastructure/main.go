// Package infrastructure exposes the typed runtime bootstrap and operator data sources.
package infrastructure

import (
	"grovehub/services/infrastructure/bootstrap"
)

func Bootstrap() bootstrap.Bootstrap { return bootstrap.New() }
