// Package bootstrap defines the typed Integration runtime composition contract.
package bootstrap

import (
	"crypto/ed25519"

	auditclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/audit"
	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/identity"
	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/registry"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
)

type PlatformWorkloadConfig struct {
	Origin string
	// ProjectID is the Platform Registry ID owned by this School deployment.
	ProjectID  string
	KeyID      string
	Issuer     string
	Subject    string
	Audience   string
	PrivateKey ed25519.PrivateKey
}

type Dependencies struct {
	Platform         PlatformWorkloadConfig
	WorkloadVerifier coregateway.WorkloadVerifier
}

type Runtime interface {
	platformbootstrap.Runtime
	Client() auditclient.Client
	IdentityClient() identityclient.Client
	RegistryClient() registryclient.Client
	SessionVerifier() platformsession.AccessVerifier
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
