package workload_test

import (
	"context"
	"net/http/httptest"

	ginkgo "github.com/onsi/ginkgo/v2"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
)

// @Testing suite=LauncherWorkloads
func TenantAccessSpecs() {
	ginkgo.Describe("Retired static tenant access", func() {
		ginkgo.It("never accepts tenant search on the static boundary", func() {
			t := ginkgo.GinkgoT()
			v, err := workload.NewPlatformWorkloads("", nil, nil)
			if err != nil { t.Fatal(err) }
			r := httptest.NewRequest("POST", "/audit/restricted/search", nil)
			r.Pattern = "POST /audit/restricted/search"
			r.Header.Set("X-GH-Identity-Proof", "opaque-proof")
			if _, err := v.VerifyWorkload(context.Background(), r); err == nil {
				t.Fatal("retired static tenant access accepted")
			}
		})
	})
}
