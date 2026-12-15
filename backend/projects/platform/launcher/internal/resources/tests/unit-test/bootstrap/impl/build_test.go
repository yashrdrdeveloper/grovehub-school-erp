package impl_test

import (
	"context"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"

	"grovehub/launcher/internal/src/bootstrap/impl"
)

func verifyBuildRejectsMissingDatabase() {
	t := ginkgo.GinkgoT()
	t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "platform")
	t.Setenv("DATABASE_URL", "")
	runtime, err := impl.New(nil).Build(context.Background())
	if runtime != nil || err == nil {
		t.Fatal("missing database URL accepted")
	}
}

// @Testing suite=LauncherBootstrapImplementation
func BuildSpecs() {
	ginkgo.Describe("Build", func() {
		ginkgo.It("Build Rejects Missing Database", verifyBuildRejectsMissingDatabase)
		ginkgo.It("rejects invalid environment configuration before opening resources", func() {
			t := ginkgo.GinkgoT()
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", " invalid ")
			runtime, err := impl.New(nil).Build(context.Background())
			if runtime != nil || err == nil || !strings.Contains(err.Error(), "load launcher configuration") {
				t.Fatal("invalid configuration accepted", err)
			}
		})
	})
}
