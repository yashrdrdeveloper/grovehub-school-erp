// Package bootstrap exposes the School Registry bootstrap registration.
package bootstrap

import (
	internal "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/bootstrap"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/bootstrap/impl"
)

type (
	Dependencies = internal.Dependencies
	Runtime      = internal.Runtime
	Bootstrap    = internal.Bootstrap
)

var New = implementation.NewBootstrap
