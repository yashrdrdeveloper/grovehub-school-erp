package integration

import (
	"context"
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
	mail "grovehub/services/integration/client/mail"
	"grovehub/services/registry/client/authorization"
)

const webhookPattern = "POST /integrations/restricted/webhooks/gmail"

// WithRegistry owns the Integration business boundary. The shared catalog
// path selects exactly one authorization mode by proof presence. Failed
// authorization never falls through to another strategy or to static keys.
// Reconciliation has its own PLATFORM grant; only the provider-authenticated
// Gmail webhook reaches the next verifier.
func WithRegistry(registry authorization.Verifier, actors session.AccessVerifier, next core.WorkloadVerifier) core.WorkloadVerifier {
	return &registryVerifier{
		delegated:      NewDelegated(registry, actors),
		callback:       NewCallback(registry),
		catalog:        NewCatalog(registry),
		reconciliation: NewReconciliation(registry),
		next:           next,
	}
}

// @Strategy
type registryVerifier struct {
	delegated      *Delegated
	callback       *Callback
	catalog        *Catalog
	reconciliation *Reconciliation
	next           core.WorkloadVerifier
}

var _ core.WorkloadVerifier = (*registryVerifier)(nil)

func (v *registryVerifier) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil {
		return nil, core.ErrWorkloadDenied
	}
	switch r.Pattern {
	case CallbackPattern:
		return v.callback.VerifyWorkload(ctx, r)
	case CatalogPattern:
		if len(r.Header.Values("X-GH-Identity-Proof")) == 0 {
			return v.catalog.VerifyWorkload(ctx, r)
		}
		return v.delegated.VerifyWorkload(ctx, r)
	case "POST " + mail.ReconciliationPath:
		return v.reconciliation.VerifyWorkload(ctx, r)
	case webhookPattern:
		// Provider verification remains isolated from Registry workload grants.
	default:
		if policies.IsIntegrationActorRoute(r.Pattern) {
			return v.delegated.VerifyWorkload(ctx, r)
		}
		// An unclassified Integration route must not use a legacy verifier.
		_, path, _ := strings.Cut(r.Pattern, " ")
		if strings.HasPrefix(path, "/integrations/restricted/") ||
			strings.HasPrefix(r.URL.Path, "/integrations/restricted/") {
			return nil, core.ErrWorkloadDenied
		}
	}
	if v.next == nil {
		return nil, core.ErrWorkloadDenied
	}
	return v.next.VerifyWorkload(ctx, r)
}
