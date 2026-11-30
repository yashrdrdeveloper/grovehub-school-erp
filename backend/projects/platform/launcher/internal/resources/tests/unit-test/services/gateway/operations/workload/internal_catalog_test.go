package workload_test

import (
	"context"
	"net/http/httptest"

	ginkgo "github.com/onsi/ginkgo/v2"
	"grovehub/launcher/internal/src/services/gateway/operations/workload"
)

// @Testing suite=LauncherWorkloads
func InternalCatalogSpecs() {
	ginkgo.Describe("Retired static catalog", func() {
		ginkgo.It("rejects obsolete configuration and cannot dispatch catalog requests", func() {
			t := ginkgo.GinkgoT()
			if _, err := workload.NewPlatformWorkloads(`{"InternalToolKeys":[]}`, nil, nil); err == nil {
				t.Fatal("obsolete catalog configuration accepted")
			}
			v, err := workload.NewPlatformWorkloads("", nil, nil)
			if err != nil { t.Fatal(err) }
			r := httptest.NewRequest("GET", "/integrations/restricted/providers", nil)
			r.Pattern = "GET /integrations/restricted/providers"
			if _, err := v.VerifyWorkload(context.Background(), r); err == nil {
				t.Fatal("static catalog authorized")
			}
		})
	})
}
