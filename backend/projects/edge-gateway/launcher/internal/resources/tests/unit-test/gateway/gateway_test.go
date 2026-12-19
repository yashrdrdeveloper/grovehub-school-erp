package gateway_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/gateway/impl"
)

var _ = Describe("project Gateway", func() {
	It("forwards a project prefix to its target and limits forwarded headers", func() {
		var received *http.Request
		upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			received = request.Clone(request.Context())
			received.Header = request.Header.Clone()
			body, _ := io.ReadAll(request.Body)
			writer.WriteHeader(http.StatusAccepted)
			_, _ = writer.Write(body)
		}))
		defer upstream.Close()
		target, err := url.Parse(upstream.URL)
		Expect(err).NotTo(HaveOccurred())
		edge, err := impl.New(contracts.GatewayConfig{HTTPProjects: []contracts.HTTPProject{{Prefix: "/platform", Target: target.String()}}})
		Expect(err).NotTo(HaveOccurred())
		defer edge.Close()

		request := httptest.NewRequest(http.MethodPost, "/platform/identity/protected/accounts?active=true", strings.NewReader("payload"))
		request.Header.Set("Authorization", "Bearer signed-session")
		request.Header.Set("X-Correlation-ID", "correlation-1")
		request.Header.Set("Origin", "https://school.example")
		request.Header.Set("X-CSRF-Token", "csrf-token")
		request.Header.Set("X-GH-Meta-Region", "west")
		request.Header.Set("X-Unapproved", "must-not-forward")
		response := httptest.NewRecorder()
		edge.HTTPHandler().ServeHTTP(response, request)

		Expect(response.Code).To(Equal(http.StatusAccepted))
		Expect(response.Body.String()).To(Equal("payload"))
		Expect(received.URL.Path).To(Equal("/identity/protected/accounts"))
		Expect(received.URL.Query().Get("active")).To(Equal("true"))
		Expect(received.Header.Get("Authorization")).To(Equal("Bearer signed-session"))
		Expect(received.Header.Get("X-Correlation-ID")).To(Equal("correlation-1"))
		Expect(received.Header.Get("Origin")).To(Equal("https://school.example"))
		Expect(received.Header.Get("X-CSRF-Token")).To(Equal("csrf-token"))
		Expect(received.Header.Get("X-GH-Meta-Region")).To(Equal("west"))
		Expect(received.Header.Get("X-Unapproved")).To(BeEmpty())
	})

	It("overwrites caller supplied project scope with the configured project ID", func() {
		var received *http.Request
		upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			received = request.Clone(request.Context())
			received.Header = request.Header.Clone()
			writer.WriteHeader(http.StatusNoContent)
		}))
		defer upstream.Close()
		edge, err := impl.New(contracts.GatewayConfig{HTTPProjects: []contracts.HTTPProject{{
			Prefix: "/school", Target: upstream.URL, ProjectID: "school-project", SetProjectID: true,
		}}})
		Expect(err).NotTo(HaveOccurred())
		defer edge.Close()
		request := httptest.NewRequest(http.MethodPost, "/school/public/identity/auth/login", strings.NewReader(`{"identifier":"person@example.test","password":"secret"}`))
		request.Header.Add("X-GH-Project-ID", "forged-project")
		request.Header.Add("X-GH-Project-ID", "another-forged-project")
		request.Header.Set("X-GH-Tenant-ID", "forged-tenant")
		response := httptest.NewRecorder()
		edge.HTTPHandler().ServeHTTP(response, request)
		Expect(response.Code).To(Equal(http.StatusNoContent))
		Expect(received.Header.Values("X-GH-Project-ID")).To(Equal([]string{"school-project"}))
		Expect(received.Header.Get("X-GH-Tenant-ID")).To(BeEmpty())
	})

	It("serves its own health endpoint without forwarding", func() {
		edge, err := impl.New(contracts.GatewayConfig{HTTPProjects: []contracts.HTTPProject{{Prefix: "/platform", Target: "http://127.0.0.1:8001"}}})
		Expect(err).NotTo(HaveOccurred())
		defer edge.Close()
		response := httptest.NewRecorder()
		edge.HTTPHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
		Expect(response.Code).To(Equal(http.StatusOK))
		Expect(response.Body.String()).To(Equal("ok\n"))
	})

	It("returns 404 for an unconfigured project prefix", func() {
		edge, err := impl.New(contracts.GatewayConfig{HTTPProjects: []contracts.HTTPProject{{Prefix: "/platform", Target: "http://127.0.0.1:8001"}}})
		Expect(err).NotTo(HaveOccurred())
		defer edge.Close()
		response := httptest.NewRecorder()
		edge.HTTPHandler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/school/tenants", nil))
		Expect(response.Code).To(Equal(http.StatusNotFound))
	})

	It("rejects oversized project metadata before forwarding", func() {
		upstream := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			Fail("oversized metadata should not reach the upstream")
		}))
		defer upstream.Close()
		edge, err := impl.New(contracts.GatewayConfig{HTTPProjects: []contracts.HTTPProject{{Prefix: "/platform", Target: upstream.URL}}})
		Expect(err).NotTo(HaveOccurred())
		defer edge.Close()
		request := httptest.NewRequest(http.MethodGet, "/platform/identity", nil)
		request.Header.Set("X-GH-Meta-Context", strings.Repeat("x", 17<<10))
		response := httptest.NewRecorder()
		edge.HTTPHandler().ServeHTTP(response, request)
		Expect(response.Code).To(Equal(http.StatusRequestHeaderFieldsTooLarge))
	})

	It("rejects duplicate gRPC service routes", func() {
		_, err := impl.New(contracts.GatewayConfig{GRPCServices: []contracts.GRPCService{
			{Name: "grovehub.identity.v1.IdentityService", Target: "127.0.0.1:9001"},
			{Name: "grovehub.identity.v1.IdentityService", Target: "127.0.0.1:9002"},
		}})
		Expect(err).To(MatchError(ContainSubstring("duplicate gRPC service route")))
	})
})
