package config_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/config/helpers"
)

var _ = Describe("edge Gateway configuration", func() {
	It("defaults Platform, School, and Internal Tool to their private HTTP upstreams", func() {
		t := GinkgoT()
		for _, name := range []string{"EDGE_HTTP_ADDR", "EDGE_GRPC_ADDR", "EDGE_GRPC_TLS_CERT_FILE", "EDGE_GRPC_TLS_KEY_FILE", "PLATFORM_HTTP_TARGET", "PLATFORM_GRPC_TARGET", "PLATFORM_GRPC_TLS_CA_FILE", "PLATFORM_GRPC_SERVICES", "SCHOOL_HTTP_TARGET", "SCHOOL_GRPC_TARGET", "SCHOOL_GRPC_TLS_CA_FILE", "SCHOOL_GRPC_SERVICES", "SCHOOL_PLATFORM_PROJECT_ID", "INTERNAL_TOOL_HTTP_TARGET", "INTERNAL_TOOL_GRPC_TARGET", "INTERNAL_TOOL_GRPC_TLS_CA_FILE", "INTERNAL_TOOL_GRPC_SERVICES", "INTERNAL_TOOL_PLATFORM_PROJECT_ID"} {
			t.Setenv(name, "")
		}
		value, err := helpers.FromEnv()
		Expect(err).NotTo(HaveOccurred())
		Expect(value.HTTPAddress).To(Equal("127.0.0.1:8000"))
		Expect(value.GRPCAddress).To(BeEmpty())
		Expect(value.Projects).To(HaveLen(3))
		Expect(value.Projects[0].Name).To(Equal("platform"))
		Expect(value.Projects[0].HTTPTarget.String()).To(Equal("http://127.0.0.1:8001"))
		Expect(value.Projects[1].Name).To(Equal("school"))
		Expect(value.Projects[1].Prefix).To(Equal("/school"))
		Expect(value.Projects[1].HTTPTarget.String()).To(Equal("http://127.0.0.1:8002"))
		Expect(value.Projects[2].Name).To(Equal("internal-tool"))
		Expect(value.Projects[2].Prefix).To(Equal("/internal-tool"))
		Expect(value.Projects[2].HTTPTarget.String()).To(Equal("http://127.0.0.1:8003"))
	})

	It("requires a service map for configured gRPC targets", func() {
		t := GinkgoT()
		t.Setenv("PLATFORM_GRPC_TARGET", "127.0.0.1:9001")
		t.Setenv("PLATFORM_GRPC_SERVICES", "")
		_, err := helpers.FromEnv()
		Expect(err).To(MatchError(ContainSubstring("requires at least one fully qualified service")))
	})

	It("loads the project scope that the Gateway must pin to School routes", func() {
		t := GinkgoT()
		t.Setenv("SCHOOL_PLATFORM_PROJECT_ID", "school-project")
		t.Setenv("INTERNAL_TOOL_PLATFORM_PROJECT_ID", "internal-tool-project")
		value, err := helpers.FromEnv()
		Expect(err).NotTo(HaveOccurred())
		Expect(value.Projects[1].ProjectID).To(Equal("school-project"))
		Expect(value.Projects[1].SetProjectID).To(BeTrue())
		Expect(value.Projects[2].ProjectID).To(Equal("internal-tool-project"))
		Expect(value.Projects[2].SetProjectID).To(BeTrue())
	})

	It("requires TLS credentials before exposing a gRPC listener", func() {
		t := GinkgoT()
		t.Setenv("EDGE_GRPC_ADDR", "127.0.0.1:9000")
		t.Setenv("PLATFORM_GRPC_TARGET", "127.0.0.1:9001")
		t.Setenv("PLATFORM_GRPC_SERVICES", "grovehub.platform.identity.v1.IdentityService")
		t.Setenv("EDGE_GRPC_TLS_CERT_FILE", "")
		t.Setenv("EDGE_GRPC_TLS_KEY_FILE", "")
		_, err := helpers.FromEnv()
		Expect(err).To(MatchError(ContainSubstring("TLS_CERT_FILE and EDGE_GRPC_TLS_KEY_FILE are required")))
	})

	It("rejects invalid HTTP target URLs", func() {
		t := GinkgoT()
		t.Setenv("PLATFORM_HTTP_TARGET", "//platform:8001")
		_, err := helpers.FromEnv()
		Expect(err).To(MatchError(ContainSubstring("invalid platform HTTP target")))
	})
})
