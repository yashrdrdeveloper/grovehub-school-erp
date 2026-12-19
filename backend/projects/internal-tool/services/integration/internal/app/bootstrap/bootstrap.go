// Package bootstrap defines the typed Internal Tool Integration runtime contract.
package bootstrap

import (
	"crypto/ed25519"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/client/identity"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
)

type PlatformWorkloadConfig struct {
	Origin string
	// ProjectID is the Platform Registry ID owned by this Internal Tool deployment.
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
	IdentityClient() identityclient.Client
	SessionVerifier() platformsession.AccessVerifier
}

type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]
