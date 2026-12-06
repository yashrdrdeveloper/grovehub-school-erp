package launcher_test

import (
	"bytes"
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"grovehub/launcher"
)

// @Testing suite=LauncherFacade
func LauncherSpecs() {
	Describe("Public Launcher facade", func() {
		It("exposes startup helpers and requires a configured Registry runtime pool", func() {
			t := GinkgoT()
			t.Setenv("GROVEHUB_LOG_LEVELS", "")
			t.Setenv("DATABASE_URL", "")
			for _, service := range []string{"AUDIT", "FOUNDATION", "IDENTITY", "INFRASTRUCTURE", "INTEGRATION", "REGISTRY"} {
				t.Setenv(service+"_DATABASE_URL", "")
			}
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "platform")
			logger, err := launcher.NewLogger(&bytes.Buffer{})
			Expect(err).NotTo(HaveOccurred())
			Expect(logger).NotTo(BeNil())
			Expect(launcher.Run(logger)).To(MatchError(ContainSubstring("REGISTRY_DATABASE_URL")))
			_, err = launcher.NewPostgresDB(context.Background())
			Expect(err).To(MatchError(launcher.ErrDatabaseURLRequired))
			_, _, err = launcher.NewAuditPostgresDB(context.Background(), nil)
			Expect(err).To(MatchError(launcher.ErrDatabaseURLRequired))
		})
	})
}
