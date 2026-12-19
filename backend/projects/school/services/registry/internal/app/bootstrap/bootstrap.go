// Package bootstrap defines the School Registry runtime composition contract.
package bootstrap

import (
	integrationregistry "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/registry"
	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/client/registry"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Dependencies struct {
	ProjectID        string
	Integration      integrationregistry.Client
	WorkloadVerifier coregateway.WorkloadVerifier
}

type Runtime interface {
	platformbootstrap.Runtime
	Client() registryclient.Client
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
