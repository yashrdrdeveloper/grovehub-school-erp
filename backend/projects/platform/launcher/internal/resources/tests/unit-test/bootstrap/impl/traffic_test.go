package impl_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/launcher/internal/src/controller"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func TestReadinessTracksStartupAndDraining(t *testing.T) {
	started, draining := &atomic.Bool{}, &atomic.Bool{}
	health := bootstrapimpl.NewHealthHandler(nil, nil, draining, started)
	probe := func() int {
		r := httptest.NewRequest(http.MethodGet, controller.ReadyRoute, nil)
		w := httptest.NewRecorder()
		health.ServeHTTP(w, r)
		return w.Code
	}
	if got := probe(); got != http.StatusServiceUnavailable {
		t.Fatalf("before startup status=%d", got)
	}
	started.Store(true)
	if got := probe(); got != http.StatusOK {
		t.Fatalf("started status=%d", got)
	}
	draining.Store(true)
	if got := probe(); got != http.StatusServiceUnavailable {
		t.Fatalf("draining status=%d", got)
	}
}

func TestReadinessRejectsUnhealthyRequiredRuntimeAndAllowsAbsentOptionalProvider(t *testing.T) {
	started, draining := &atomic.Bool{}, &atomic.Bool{}
	started.Store(true)
	probe := func(runtimes []platformbootstrap.Runtime) int {
		health := bootstrapimpl.NewHealthHandler(nil, runtimes, draining, started)
		w := httptest.NewRecorder()
		health.ServeHTTP(w, httptest.NewRequest(http.MethodGet, controller.ReadyRoute, nil))
		return w.Code
	}
	if got := probe(nil); got != http.StatusOK {
		t.Fatalf("missing optional provider status=%d", got)
	}
	if got := probe([]platformbootstrap.Runtime{unhealthyRuntime{}}); got != http.StatusServiceUnavailable {
		t.Fatalf("unhealthy required runtime status=%d", got)
	}
}

func TestBusinessTrafficGatePreservesHealthAndDrainsAcceptedRequest(t *testing.T) {
	started, draining := &atomic.Bool{}, &atomic.Bool{}
	var businesses atomic.Int32
	blocked, release := make(chan struct{}), make(chan struct{})
	gateway := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		businesses.Add(1)
		close(blocked)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})
	health := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := bootstrapimpl.NewApplicationHandler(logger, gateway, health, draining, started)

	check := httptest.NewRecorder()
	handler.ServeHTTP(check, httptest.NewRequest(http.MethodGet, "/business", nil))
	if check.Code != http.StatusServiceUnavailable {
		t.Fatalf("startup business status=%d", check.Code)
	}
	check = httptest.NewRecorder()
	handler.ServeHTTP(check, httptest.NewRequest(http.MethodGet, controller.ReadyRoute, nil))
	if check.Code != http.StatusOK {
		t.Fatalf("readiness endpoint status=%d", check.Code)
	}

	started.Store(true)
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/business", nil))
		result <- w
	}()
	<-blocked
	draining.Store(true)
	close(release)
	if got := <-result; got.Code != http.StatusNoContent {
		t.Fatalf("accepted request status=%d", got.Code)
	}
	check = httptest.NewRecorder()
	handler.ServeHTTP(check, httptest.NewRequest(http.MethodGet, "/business", nil))
	if check.Code != http.StatusServiceUnavailable || businesses.Load() != 1 {
		t.Fatalf("draining status=%d requests=%d", check.Code, businesses.Load())
	}
}

type unhealthyRuntime struct{}

func (unhealthyRuntime) Routes() platformbootstrap.Routes             { return nil }
func (unhealthyRuntime) Start(context.Context, context.Context) error { return nil }
func (unhealthyRuntime) Ready(context.Context) error                  { return context.Canceled }
func (unhealthyRuntime) Close(context.Context) error                  { return nil }
