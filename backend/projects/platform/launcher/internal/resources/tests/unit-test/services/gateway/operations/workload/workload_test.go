package workload_test

import (
	"context"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	mockexternal "grovehub/launcher/internal/resources/tests/mocks/gateway/external"
	mock "grovehub/launcher/internal/resources/tests/mocks/gateway/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	core "grovehub/libs/core/gateway"
)

var delegated *mock.MockDelegatedIdentity

// @BeforeEach
func SetupDelegatedIdentity() {
	delegated = mock.NewMockDelegatedIdentity(gomock.NewController(GinkgoT()))
}

// @Testing suite=LauncherWorkloads
func GenericWorkloadSpecs() {
	Describe("Provider webhook boundary", func() {
		It("rejects all static configuration", func() {
			for _, raw := range []string{"{", "{}", "{\"Keys\":[]}", "{\"InternalToolKeys\":[]}"} {
				_, err := workload.NewPlatformWorkloads(raw, nil, nil)
				Expect(err).To(HaveOccurred())
			}
		})
		It("dispatches only the exact Gmail webhook to its provider verifier", func() {
			request := httptest.NewRequest(http.MethodPost, "/integrations/restricted/webhooks/gmail", nil)
			request.Pattern = "POST /integrations/restricted/webhooks/gmail"
			empty, err := workload.NewPlatformWorkloads("", nil, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = empty.VerifyWorkload(context.Background(), nil)
			Expect(err).To(MatchError(core.ErrWorkloadDenied))
			_, err = empty.VerifyWorkload(context.Background(), request)
			Expect(err).To(MatchError(core.ErrWorkloadDenied))
			webhook := mockexternal.NewMockWorkloadVerifier(gomock.NewController(GinkgoT()))
			ctx := request.Context()
			webhook.EXPECT().VerifyWorkload(ctx, request).Return(ctx, nil)
			v, err := workload.NewPlatformWorkloads("", nil, webhook)
			Expect(err).NotTo(HaveOccurred())
			got, err := v.VerifyWorkload(ctx, request)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(ctx))
			for _, path := range []string{"/integrations/restricted/webhooks/gmail?x=1", "/audit/restricted/search", "/integrations/restricted/mail/reconciliation/search"} {
				r := httptest.NewRequest(http.MethodPost, path, nil)
				r.Pattern = "POST "+r.URL.Path
				_, err := v.VerifyWorkload(ctx,r)
				Expect(err).To(MatchError(core.ErrWorkloadDenied))
			}
		})
	})
}
