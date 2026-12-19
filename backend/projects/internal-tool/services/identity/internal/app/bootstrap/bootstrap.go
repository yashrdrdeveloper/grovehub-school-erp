// Package bootstrap defines the Internal Tool Identity runtime composition contract.
package bootstrap

import (
	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/client/identity"
	integrationidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/client/identity"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Dependencies struct {
	Integration      integrationidentity.Client
	WorkloadVerifier coregateway.WorkloadVerifier
}

type Runtime interface {
	platformbootstrap.Runtime
	Client() identityclient.Client
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
