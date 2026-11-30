package policies_test

import (
	"testing"

	"grovehub/launcher/internal/src/services/gateway/policies"
)

func TestRouteOwnershipRequiresExactRegisteredPolicy(t *testing.T) {
	for _, tc := range []struct {
		pattern          string
		foundation       bool
		integrationActor bool
	}{
		{"POST /foundation/restricted/persons", true, false},
		{"GET /foundation/restricted/persons/{gid}", true, false},
		{"GET /foundation/restricted/persons/actual-id", false, false},
		{"GET /foundation/protected/persons/{gid}", false, false},
		{"GET /integrations/restricted/providers", false, true},
		{"POST /integrations/restricted/connections/{id}/actions/{action}", false, true},
		{"GET /integrations/restricted/connections/oauth/{provider}/callback", false, false},
		{"POST /integrations/restricted/mail/reconciliation/search", false, false},
		{"POST /integrations/restricted/webhooks/gmail", false, false},
		{"HEAD /integrations/restricted/providers", false, false},
		{"GET /integrations/restricted/unknown", false, false},
		{"GET /identity/restricted/auth/me", false, false},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			if policies.IsFoundationRoute(tc.pattern) != tc.foundation ||
				policies.IsIntegrationActorRoute(tc.pattern) != tc.integrationActor {
				t.Fatal("unexpected route ownership")
			}
		})
	}
}
