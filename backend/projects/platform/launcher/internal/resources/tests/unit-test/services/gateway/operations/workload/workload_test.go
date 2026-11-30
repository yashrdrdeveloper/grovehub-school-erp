package workload_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	fixture "grovehub/launcher/internal/resources/tests/helpers/workload"
	mockexternal "grovehub/launcher/internal/resources/tests/mocks/gateway/external"
	mock "grovehub/launcher/internal/resources/tests/mocks/gateway/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	mail "grovehub/services/integration/client/mail"
)

var delegated *mock.MockDelegatedIdentity

// @BeforeEach
func SetupDelegatedIdentity() {
	delegated = mock.NewMockDelegatedIdentity(gomock.NewController(GinkgoT()))
}

func workloadJSON(config workload.WorkloadConfig) string {
	raw, err := json.Marshal(config)
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

func workloadRoutes(patterns ...string) map[string]core.RoutePolicy {
	routes := make(map[string]core.RoutePolicy, len(patterns))
	for _, pattern := range patterns {
		policy, ok := policies.Find(pattern)
		Expect(ok).To(BeTrue(), pattern)
		routes[pattern] = policy
	}

	return routes
}

func workloadScopes(routes map[string]core.RoutePolicy) []string {
	scopes := make([]string, 0, len(routes))
	for _, policy := range routes {
		scopes = append(scopes, policy.Scope)
	}

	return scopes
}

func signedCall(verifier core.WorkloadVerifier, pattern, path string, key core.WorkloadKeyConfig, private ed25519.PrivateKey, claims core.WorkloadClaims, headers map[string][]string) (context.Context, error) {
	request, err := fixture.Request(pattern, path, key, private, claims)
	Expect(err).NotTo(HaveOccurred())
	for header, values := range headers {
		for _, value := range values {
			request.Header.Add(header, value)
		}
	}

	return verifier.VerifyWorkload(context.Background(), request)
}

// @Testing suite=LauncherWorkloads
func GenericWorkloadSpecs() {
	Describe("NewPlatformWorkloads", func() {
		It("rejects malformed, trailing and incomplete configuration and unsafe route grants", func() {
			for _, raw := range []string{"{", "{\"unexpected\":true}", "{} {}", "{}"} {
				_, err := workload.NewPlatformWorkloads(raw, nil, nil)
				Expect(err).To(HaveOccurred())
			}

			key, _, err := fixture.Key("school", "school", "school", []string{"identity.auth.me"})
			Expect(err).NotTo(HaveOccurred())
			for _, cfg := range []workload.WorkloadConfig{
				{Keys: []core.WorkloadKeyConfig{key}},
				{Keys: []core.WorkloadKeyConfig{key}, Routes: map[string]core.RoutePolicy{"GET /unknown": {Scope: "identity.auth.me"}}},
				{Keys: []core.WorkloadKeyConfig{key}, Routes: workloadRoutes("GET /identity/restricted/auth/me")},
			} {
				_, err := workload.NewPlatformWorkloads(workloadJSON(cfg), nil, nil)
				Expect(err).To(HaveOccurred())
			}

			// A valid key and actor verifier must not revive Registry-owned routes.
			for _, pattern := range []string{"GET /identity/restricted/auth/me", "POST /identity/restricted/auth/login", policies.SessionResolutionPattern, "POST /foundation/restricted/persons"} {
				policy, found := policies.Find(pattern)
				if !found {
					policy = core.RoutePolicy{Scope: policies.SessionResolutionCapability}
				}
				_, err := workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{
					Keys: []core.WorkloadKeyConfig{key}, Routes: map[string]core.RoutePolicy{pattern: policy},
				}), delegated, nil)
				Expect(err).To(MatchError(ContainSubstring("invalid workload route policy")))
			}
			key.Scopes = []string{"integration.list"}
			_, err = workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{
				Keys: []core.WorkloadKeyConfig{key}, Routes: workloadRoutes("GET /integrations/restricted/connections"),
			}), nil, nil)
			Expect(err).To(MatchError(ContainSubstring("invalid workload route policy")))
			key.Scopes = []string{mail.ReconciliationScope}
			_, err = workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{Keys: []core.WorkloadKeyConfig{key}, Routes: workloadRoutes("POST " + mail.ReconciliationPath)}), nil, nil)
			Expect(err).To(HaveOccurred())
		})
		It("delegates only the exact Gmail webhook route to its isolated verifier", func() {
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
		})
	})
	Describe("Generic route authorization", func() {
		It("accepts only the independently configured reconciliation operator", func() {
			pattern := "POST " + mail.ReconciliationPath
			operator, private, err := fixture.Key("mail", mail.ReconciliationSubject, mail.ReconciliationSubject, []string{mail.ReconciliationScope})
			Expect(err).NotTo(HaveOccurred())
			v, err := workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{Keys: []core.WorkloadKeyConfig{operator}, Routes: workloadRoutes(pattern)}), nil, nil)
			Expect(err).NotTo(HaveOccurred())
			_, err = signedCall(v, pattern, mail.ReconciliationPath, operator, private, core.WorkloadClaims{Scopes: operator.Scopes}, nil)
			Expect(err).NotTo(HaveOccurred())
			for _, header := range []string{"Cookie", "X-GH-Identity-Proof"} {
				_, err := signedCall(v, pattern, mail.ReconciliationPath, operator, private, core.WorkloadClaims{Scopes: operator.Scopes}, map[string][]string{header: {"forged"}})
				Expect(err).To(MatchError(core.ErrWorkloadDenied))
			}
			_, err = signedCall(v, pattern, mail.ReconciliationPath+"?unexpected=1", operator, private, core.WorkloadClaims{Scopes: operator.Scopes}, nil)
			Expect(err).To(MatchError(core.ErrWorkloadDenied))
		})
		It("rejects retired static Audit search credentials", func() {
			key, _, err := fixture.Key("school", "school", "school", []string{"audit.search"})
			Expect(err).NotTo(HaveOccurred())
			_, err = workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{Keys: []core.WorkloadKeyConfig{key}, Routes: workloadRoutes("POST /audit/restricted/search")}), delegated, nil)
			Expect(err).To(MatchError(ContainSubstring("invalid workload route policy")))
		})
	})
}
