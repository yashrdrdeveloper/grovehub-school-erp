// Package workload defines the route configuration needed by the Internal Tool verifier.
package workload

import (
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Verifier interface {
	coregateway.WorkloadVerifier
	SetRoutes(platformbootstrap.Routes) error
}
