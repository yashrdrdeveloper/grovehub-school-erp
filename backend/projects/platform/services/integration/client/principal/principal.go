// Package principal carries identities established by a trusted gateway.
package principal

import "grovehub/services/integration/internal/app/client/principal/helpers"

type VerifiedPrincipal = helpers.VerifiedPrincipal

// WithVerifiedPrincipal must only be called after authentication at a trusted
// entrypoint. Untrusted HTTP headers cannot establish a principal.
var (
	WithVerifiedPrincipal = helpers.WithVerifiedPrincipal
	From                  = helpers.From
)
