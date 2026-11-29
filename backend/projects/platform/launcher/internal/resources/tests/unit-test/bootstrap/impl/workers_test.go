package impl_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	"grovehub/launcher/internal/src/bootstrap"
	"grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/launcher/internal/src/config"
)

// @Testing suite=LauncherBootstrapImplementation
func WorkerSpecs() {
	Describe("Worker ownership", func() {
		It("starts the tenant reconciler only with a validated policy and stops it before dependencies after server failure", func() {
			fixture := newCompositionFixture("")
			expectScopedAuditSchema(fixture)
			cfg := config.Config{Address: "127.0.0.1:0", RegistryAudience: "platform"}
			failure := errors.New("server failed")
			fixture.server.EXPECT().Run(gomock.Any()).Return(failure)
			Expect(bootstrap.Run(impl.NewWithDependencies(compositionLogger(), cfg, fixture.dependencies))).To(MatchError(failure))
			Expect(fixture.started).To(ContainElement("tenant worker"))
			Expect(fixture.closed).To(Equal([]string{"tenant worker", "audit", "audit database", "identity", "integration", "foundation", "infrastructure"}))
		})
		It("rejects invalid project configuration before opening the database", func() {
			cfg := config.Config{RegistryAudience: "platform", SessionProjectID: "invalid"}
			fixture := newCompositionFixture("")
			runtime, err := impl.NewWithDependencies(compositionLogger(), cfg, fixture.dependencies).Build()
			Expect(runtime).To(BeNil())
			Expect(err).To(MatchError(ContainSubstring("invalid Registry session configuration")))
			Expect(fixture.started).To(BeEmpty())
		})
	})
}
