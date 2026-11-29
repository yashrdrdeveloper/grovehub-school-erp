package config_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"grovehub/launcher/internal/src/config"
)

// @Testing suite=LauncherConfig
func ConfigSpecs() {
	Describe("FromEnv", func() {
		It("uses the default listener and reads every environment binding", func() {
			t := GinkgoT()
			t.Setenv("GROOVEHUB_HTTP_ADDR", "")
			t.Setenv("IDENTITY_ALLOWED_ORIGIN", "https://school.example")
			t.Setenv("PLATFORM_WORKLOAD_CONFIG", "{}")
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "test-platform")
			t.Setenv("PLATFORM_SESSION_PROJECT_ID", "")
			value, err := config.FromEnv()
			Expect(err).NotTo(HaveOccurred())
			Expect(value).To(Equal(config.Config{
				Address: "127.0.0.1:8080", AllowedOrigin: "https://school.example",
				Workload: "{}", RegistryAudience: "test-platform",
			}))
		})
		It("preserves an explicit address and defaults the Registry audience", func() {
			t := GinkgoT()
			t.Setenv("GROOVEHUB_HTTP_ADDR", "127.0.0.1:9090")
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "")
			value, err := config.FromEnv()
			Expect(err).NotTo(HaveOccurred())
			Expect(value.Address).To(Equal("127.0.0.1:9090"))
			Expect(value.RegistryAudience).To(Equal("platform"))
		})
	})
}
