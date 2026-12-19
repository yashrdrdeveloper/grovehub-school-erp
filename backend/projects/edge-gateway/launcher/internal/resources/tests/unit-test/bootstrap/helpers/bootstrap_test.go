package helpers_test

import (
	"net/url"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/bootstrap/helpers"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

var _ = Describe("Project route composition", func() {
	It("creates HTTP routes only for configured HTTP targets", func() {
		target, err := url.Parse("http://127.0.0.1:8001")
		Expect(err).NotTo(HaveOccurred())
		cfg := contracts.EdgeConfig{Projects: []contracts.Project{
			{Name: "platform", Prefix: "/platform", HTTPTarget: target},
			{Name: "school", Prefix: "/school", HTTPTarget: target, ProjectID: "school-project", SetProjectID: true},
		}}
		Expect(helpers.CreateHTTPProjects(cfg)).To(Equal([]contracts.HTTPProject{
			{Prefix: "/platform", Target: target.String()},
			{Prefix: "/school", Target: target.String(), ProjectID: "school-project", SetProjectID: true},
		}))
	})

	It("creates one gRPC route for every explicitly configured service", func() {
		cfg := contracts.EdgeConfig{Projects: []contracts.Project{{
			GRPCTarget:    "127.0.0.1:9001",
			GRPCTLSCAFile: "/tmp/platform-ca.pem",
			GRPCServices:  []string{"grovehub.identity.v1.Identity", "grovehub.audit.v1.Audit"},
		}}}
		services := helpers.CreateGRPCProjects(cfg)
		Expect(services).To(HaveLen(2))
		Expect(services[0].Name).To(Equal("grovehub.identity.v1.Identity"))
		Expect(services[0].Target).To(Equal("127.0.0.1:9001"))
		Expect(services[0].TLSCAFile).To(Equal("/tmp/platform-ca.pem"))
	})
})
