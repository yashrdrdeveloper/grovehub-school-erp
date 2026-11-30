// Package workload composes the live Registry authorization strategies.
package workload

import (
	"context"
	"net/http"

	auditstrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/audit"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/foundation"
	identitystrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	integrationstrategy "grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

// ActorVerifier independently authenticates user sessions and authorizes
// protected operations. It does not accept workload-asserted user identities.
type ActorVerifier interface {
	session.AccessVerifier
	session.ProtectedRouteAuthorizer
}

// NewRegistry composes the same boundary for the launcher and test runtimes.
// Every business route uses live grants; the final verifier handles only
// the provider-authenticated Gmail webhook.
func NewRegistry(registry authorization.Verifier, actors ActorVerifier, webhook core.WorkloadVerifier) core.WorkloadVerifier {
	if registry == nil || actors == nil {
		return &denyAll{}
	}
	var verifier core.WorkloadVerifier = &denyAll{}
	if webhook != nil {
		verifier = integrationstrategy.NewWebhook(webhook)
	}
	verifier = auditstrategy.WithRegistry(registry, actors, verifier)
	verifier = integrationstrategy.WithRegistry(registry, actors, verifier)
	verifier = identitystrategy.WithRegistry(registry, actors, verifier)
	return foundation.WithRegistry(registry, verifier)
}

type denyAll struct{}

func (*denyAll) VerifyWorkload(context.Context, *http.Request) (context.Context, error) {
	return nil, core.ErrWorkloadDenied
}
