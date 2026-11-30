package workload_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	fixture "grovehub/launcher/internal/resources/tests/helpers/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	core "grovehub/libs/core/gateway"
)

// @Testing suite=LauncherWorkloads
func StrategyFailureSpecs() {
	Describe("Registry-only Integration routes", func() {
		It("rejects every retired static Integration grant", func() {
			for _, pattern := range []string{
				"POST /integrations/restricted/connections",
				"GET /integrations/restricted/connections/{id}",
				"GET /integrations/restricted/connections",
				"DELETE /integrations/restricted/connections/{id}",
				"POST /integrations/restricted/connections/{id}/oauth/start",
				"POST /integrations/restricted/connections/{id}/test",
				"GET /integrations/restricted/connections/{id}/tests",
				"POST /integrations/restricted/connections/{id}/watch",
				"POST /integrations/restricted/connections/system-mail/sender",
				"POST /integrations/restricted/connections/{id}/actions/{action}",
				"GET /integrations/restricted/providers",
				"GET /integrations/restricted/providers/{provider}",
				"GET /integrations/restricted/connections/oauth/{provider}/callback",
			} {
				routes := workloadRoutes(pattern)
				key, _, err := fixture.Key("school", "school", "school", workloadScopes(routes))
				Expect(err).NotTo(HaveOccurred())
				_, err = workload.NewPlatformWorkloads(workloadJSON(workload.WorkloadConfig{Keys: []core.WorkloadKeyConfig{key}, Routes: routes}), delegated, nil)
				Expect(err).To(MatchError(ContainSubstring("invalid workload route policy")))
			}
		})
	})
}
