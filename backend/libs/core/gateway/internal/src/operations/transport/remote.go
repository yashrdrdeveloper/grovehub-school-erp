package transport

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxRemoteResponseBytes = 8 << 20

// NewRemoteHandler adapts generated HTTP-handler clients to a fixed remote
// origin. The workload transport signs each request and rejects redirects.
func NewRemoteHandler(config *WorkloadTransport) (http.Handler, error) {
	if config == nil || config.Origin == nil {
		return nil, errors.New("remote workload origin required")
	}

	origin := *config.Origin
	if origin.Hostname() == "" || origin.User != nil || origin.Opaque != "" ||
		origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		origin.RawFragment != "" || origin.RawPath != "" ||
		(origin.Path != "" && origin.Path != "/") ||
		(origin.Scheme != "https" && !(origin.Scheme == "http" &&
			(origin.Hostname() == "127.0.0.1" || origin.Hostname() == "::1"))) {
		return nil, errors.New("invalid remote workload origin")
	}

	// Snapshot mutable caller configuration before serving concurrent requests.
	options := *config
	options.Origin = &origin
	options.PrivateKey = append(options.PrivateKey[:0:0], config.PrivateKey...)
	client, err := NewWorkloadHTTPClient(&options)
	if err != nil {
		return nil, err
	}

	return &remoteHandler{origin: origin, client: client}, nil
}

type remoteHandler struct {
	origin url.URL
	client *http.Client
}

func (h *remoteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r == nil || r.URL == nil || r.Context().Err() != nil ||
		r.URL.User != nil || r.URL.Opaque != "" || r.URL.Fragment != "" ||
		!strings.HasPrefix(r.URL.Path, "/") || strings.HasPrefix(r.URL.Path, "//") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	out := r.Clone(r.Context())
	target := h.origin
	target.Path = r.URL.Path
	target.RawPath = r.URL.RawPath
	target.RawQuery = r.URL.RawQuery
	target.ForceQuery = r.URL.ForceQuery
	out.URL = &target
	out.Host = target.Host
	out.RequestURI = ""
	out.Close = false

	response, err := h.client.Do(out)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || (response.StatusCode >= 300 && response.StatusCode < 400) {
		w.WriteHeader(http.StatusBadGateway)
		return
	}

	// Buffer before writing so a truncated or oversized response never looks
	// like a successful typed operation to the generated client.
	body, err := io.ReadAll(io.LimitReader(response.Body, maxRemoteResponseBytes+1))
	if err != nil || len(body) > maxRemoteResponseBytes {
		w.WriteHeader(http.StatusBadGateway)
		return
	}

	for _, name := range []string{"Content-Type", "Retry-After", "X-Correlation-ID", "X-Request-ID"} {
		for _, value := range response.Header.Values(name) {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	if response.StatusCode != http.StatusNoContent {
		_, _ = w.Write(body)
	}
}
