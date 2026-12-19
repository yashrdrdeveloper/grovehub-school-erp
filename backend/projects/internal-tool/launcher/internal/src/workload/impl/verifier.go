package impl

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/workload"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type verifier struct {
	credentials coregateway.CredentialVerifier
	audience    string
	mu          sync.RWMutex
	routes      map[string]coregateway.RoutePolicy
}

var _ workload.Verifier = (*verifier)(nil)

func New(credentials coregateway.CredentialVerifier, audience string) workload.Verifier {
	return &verifier{credentials: credentials, audience: audience}
}

func (v *verifier) SetRoutes(routes platformbootstrap.Routes) error {
	policies := make(map[string]coregateway.RoutePolicy)
	for _, route := range routes {
		if !route.Policy.RequireWorkload {
			continue
		}
		if route.Pattern == "" || route.Policy.Capability == "" {
			return errors.New("Internal Tool workload route has no pattern or capability")
		}
		if _, duplicate := policies[route.Pattern]; duplicate {
			return errors.New("duplicate Internal Tool workload route pattern")
		}
		policies[route.Pattern] = coregateway.RoutePolicy{Scope: route.Policy.Capability, RequireActor: route.Policy.RequireActor}
	}
	if len(policies) == 0 {
		return errors.New("Internal Tool has no workload-protected routes")
	}
	v.mu.Lock()
	v.routes = policies
	v.mu.Unlock()
	return nil
}

func (v *verifier) VerifyWorkload(ctx context.Context, request *http.Request) (context.Context, error) {
	v.mu.RLock()
	routes := v.routes
	v.mu.RUnlock()
	return (coregateway.ScopedWorkloadVerifier{Credentials: v.credentials, Audience: v.audience, Routes: routes}).VerifyWorkload(ctx, request)
}
