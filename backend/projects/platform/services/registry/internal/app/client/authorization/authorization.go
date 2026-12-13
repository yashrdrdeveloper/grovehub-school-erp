// Package authorization defines Registry's foundational trust interfaces.
package authorization

import (
	"context"
	"crypto/ed25519"

	platformauthorization "grovehub/libs/platform/authorization"
)

// Client combines live verification with Registry tenant directory lookup.
// It remains a local trust primitive because protecting this method with the
// same verifier would create recursive authentication.
type Client interface {
	platformauthorization.Verifier
	TenantState(ctx context.Context, projectID, tenantID string) (TenantState, error)
}

type TenantState struct {
	Active            bool
	SessionGeneration int64
}

// RemoteConfig is owned by the calling workload. Registry never receives
// its private key. Audience must match the destination deployment.
type RemoteConfig struct {
	Origin     string
	Audience   string
	Issuer     string
	Subject    string
	KeyID      string
	PrivateKey ed25519.PrivateKey
}
