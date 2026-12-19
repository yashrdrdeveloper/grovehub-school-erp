// Package bootstrap exposes the typed School Integration runtime contract.
package bootstrap

import (
	internal "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/bootstrap"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/bootstrap/impl"
)

type (
	PlatformWorkloadConfig = internal.PlatformWorkloadConfig
	Dependencies           = internal.Dependencies
	Runtime                = internal.Runtime
	Bootstrap              = internal.Bootstrap
)

var New = implementation.NewBootstrap
