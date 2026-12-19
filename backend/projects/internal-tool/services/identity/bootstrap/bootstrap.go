// Package bootstrap exposes the Internal Tool Identity bootstrap registration.
package bootstrap

import (
	internal "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/bootstrap"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/bootstrap/impl"
)

type (
	Dependencies = internal.Dependencies
	Runtime      = internal.Runtime
	Bootstrap    = internal.Bootstrap
)

var New = implementation.NewBootstrap
