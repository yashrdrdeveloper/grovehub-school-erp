package workload_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
)

// @Testing suite=LauncherWorkloads
func StrategyFailureSpecs() {
	Describe("Registry-only workload routes", func() {
		It("rejects any retired static route configuration", func() {
			for _, pattern := range []string{
				"POST /integrations/restricted/connections",
				"GET /integrations/restricted/providers",
				"GET /integrations/restricted/connections/oauth/{provider}/callback",
				"POST /audit/restricted/search",
				"POST /integrations/restricted/mail/reconciliation/search",
			} {
				raw, err := json.Marshal(map[string]any{"Routes":map[string]any{pattern:map[string]any{"Scope":"old"}}})
				Expect(err).NotTo(HaveOccurred())
				_, err = workload.NewPlatformWorkloads(string(raw), delegated, nil)
				Expect(err).To(MatchError(ContainSubstring("static Platform workload configuration")))
			}
		})
	})
}
