package workload_test

import (
	"context"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	mockexternal "grovehub/launcher/internal/resources/tests/mocks/gateway/external"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type actors struct{}

func (actors) VerifyAccess(context.Context, string) (session.Principal, error) {
	return session.Principal{}, core.ErrWorkloadDenied
}
func (actors) AuthorizeProtectedRoute(context.Context, string) error {
	return core.ErrWorkloadDenied
}

type registry struct{ calls int }

func (r *registry) Verify(ctx context.Context, req authorization.Request) (context.Context, error) {
	r.calls++
	if req.Capability != integration.CatalogCapability || req.Target.Level != scope.Platform {
		return nil, core.ErrWorkloadDenied
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: req.Target, Capability: req.Capability,
		PrincipalType: scope.Workload, PrincipalID: "catalog", WorkloadID: "catalog",
	})
}

// @Testing suite=LauncherWorkloads
func GenericWorkloadSpecs() {
	Describe("Composed live Registry boundary", func() {
		It("dispatches only an exact Gmail webhook to the provider verifier", func() {
			r := httptest.NewRequest(http.MethodPost, "/integrations/restricted/webhooks/gmail", nil)
			r.Pattern = "POST /integrations/restricted/webhooks/gmail"
			ctx := r.Context()
			webhook := mockexternal.NewMockWorkloadVerifier(gomock.NewController(GinkgoT()))
			webhook.EXPECT().VerifyWorkload(ctx, r).Return(ctx, nil)
			reg := &registry{}
			v := workload.NewRegistry(reg, actors{}, webhook)
			got, err := v.VerifyWorkload(ctx, r)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(ctx))
			Expect(reg.calls).To(Equal(0))
			for _, path := range []string{
				"/integrations/restricted/webhooks/gmail?x=1",
				"/integrations/restricted/webhooks/unknown",
				"/audit/restricted/search",
				"/integrations/restricted/mail/reconciliation/search",
			} {
				bad := httptest.NewRequest(http.MethodPost, path, nil)
				bad.Pattern = "POST " + bad.URL.Path
				_, err := v.VerifyWorkload(ctx, bad)
				Expect(err).To(MatchError(core.ErrWorkloadDenied))
			}
		})
		It("uses the live catalog grant and never retries a rejected proof", func() {
			reg := &registry{}
			v := workload.NewRegistry(reg, actors{}, nil)
			r := httptest.NewRequest(http.MethodGet, integration.CatalogPath, nil)
			r.Pattern = integration.CatalogPattern
			r.Header.Set("Authorization", "Bearer signed")
			ctx, err := v.VerifyWorkload(r.Context(), r)
			Expect(err).NotTo(HaveOccurred())
			_, err = scope.Require(ctx, scope.Target{Level: scope.Platform}, integration.CatalogCapability)
			Expect(err).NotTo(HaveOccurred())
			Expect(reg.calls).To(Equal(1))
			r.Header.Set("X-GH-Identity-Proof", "forged")
			_, err = v.VerifyWorkload(r.Context(), r)
			Expect(err).To(MatchError(core.ErrWorkloadDenied))
			Expect(reg.calls).To(Equal(1))
		})
		It("fails closed without required dependencies or a registered route", func() {
			r := httptest.NewRequest(http.MethodGet, "/unknown/restricted/search", nil)
			r.Pattern = "GET /unknown/restricted/search"
			for _, v := range []core.WorkloadVerifier{
				workload.NewRegistry(nil, actors{}, nil),
				workload.NewRegistry(&registry{}, nil, nil),
				workload.NewRegistry(&registry{}, actors{}, nil),
			} {
				_, err := v.VerifyWorkload(r.Context(), r)
				Expect(err).To(MatchError(core.ErrWorkloadDenied))
			}
		})
	})
}
