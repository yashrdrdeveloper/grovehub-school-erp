package transport_test

import (
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"grovehub/libs/core/gateway"
)

func remoteConfig(t *testing.T, raw string) *gateway.WorkloadTransport {
	t.Helper()
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	origin, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return &gateway.WorkloadTransport{
		Origin: origin, KeyID: "test-key", Issuer: "test", Subject: "test",
		Audience: "platform", PrivateKey: key,
		Policy: func(r *http.Request) (gateway.WorkloadClaims, error) {
			return gateway.WorkloadClaims{Scopes: []string{"test.read"}}, nil
		},
	}
}

func TestRemoteHandlerRejectsInvalidOrigin(t *testing.T) {
	for _, raw := range []string{"http://example.com", "https://", "https://example.com/api", "https://example.com?x=1", "https://user@example.com", "https://example.com#fragment"} {
		if _, err := gateway.NewRemoteHandler(remoteConfig(t, raw)); err == nil {
			t.Errorf("accepted invalid origin %s", raw)
		}
	}
	if _, err := gateway.NewRemoteHandler(nil); err == nil {
		t.Fatal("accepted nil config")
	}
}

func TestRemoteHandlerDoesNotFollowRedirects(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("redirect followed")
		w.WriteHeader(http.StatusOK)
	}))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	handler, err := gateway.NewRemoteHandler(remoteConfig(t, server.URL))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/restricted/read", nil))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("unexpected status %d", w.Code)
	}
}

func TestRemoteHandlerBoundsResponseAndPreservesStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oversized" {
			_, _ = w.Write([]byte(strings.Repeat("x", (8<<20)+1)))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "untrusted=value")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte("{\"error\":\"conflict\"}"))
	}))
	defer server.Close()

	handler, err := gateway.NewRemoteHandler(remoteConfig(t, server.URL))
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/oversized", nil))
	if w.Code != http.StatusBadGateway || w.Body.Len() != 0 {
		t.Fatal("oversized response accepted")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/conflict", nil))
	if w.Code != http.StatusConflict || w.Header().Get("Set-Cookie") != "" ||
		w.Body.String() != "{\"error\":\"conflict\"}" {
		t.Fatal("response status, header isolation or body incorrect")
	}
}
