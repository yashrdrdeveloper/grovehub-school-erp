package impl_test

import (
	ginkgo "github.com/onsi/ginkgo/v2"

	"grovehub/launcher/internal/src/bootstrap/impl"
)

func verifyBuildRejectsMissingDatabase() {
	t := ginkgo.GinkgoT()
	t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "platform")
	t.Setenv("DATABASE_URL", "")
	runtime, err := impl.New(nil).Build()
	if runtime != nil || err == nil {
		t.Fatal("missing database URL accepted")
	}
}

// @Testing suite=LauncherBootstrapImplementation
func BuildSpecs() {
	ginkgo.Describe("Build", func() {
		ginkgo.It("Build Rejects Missing Database", verifyBuildRejectsMissingDatabase)
	})
}
