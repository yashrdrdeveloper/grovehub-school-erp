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
			t.Setenv("GROOVEHUB_GRPC_ADDR", "")
			t.Setenv("GROOVEHUB_GRPC_TLS_CERT_FILE", "")
			t.Setenv("GROOVEHUB_GRPC_TLS_KEY_FILE", "")
			t.Setenv("IDENTITY_ALLOWED_ORIGIN", "https://school.example")
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "test-platform")
			value, err := config.FromEnv()
			Expect(err).NotTo(HaveOccurred())
			Expect(value).To(Equal(config.Config{
				Address: "127.0.0.1:8001", GRPCAddress: "", GRPCTLSCertFile: "", GRPCTLSKeyFile: "", AllowedOrigin: "https://school.example",
				RegistryAudience: "test-platform",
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
		It("requires TLS credentials before enabling a gRPC listener", func() {
			t := GinkgoT()
			t.Setenv("GROOVEHUB_HTTP_ADDR", "127.0.0.1:8001")
			t.Setenv("GROOVEHUB_GRPC_ADDR", "127.0.0.1:9001")
			t.Setenv("GROOVEHUB_GRPC_TLS_CERT_FILE", "")
			t.Setenv("GROOVEHUB_GRPC_TLS_KEY_FILE", "")
			t.Setenv("PLATFORM_REGISTRY_AUDIENCE", "platform")
			_, err := config.FromEnv()
			Expect(err).To(MatchError(ContainSubstring("GROOVEHUB_GRPC_TLS_CERT_FILE and GROOVEHUB_GRPC_TLS_KEY_FILE are required")))
		})
	})
}
