package impl_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"

	serverimpl "grovehub/launcher/internal/src/server/impl"
)

func TestGRPCLifecycleStartsAndStopsWithHTTP(t *testing.T) {
	httpAddress := freeAddress(t)
	grpcAddress := freeAddress(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	transport := serverimpl.NewWithGRPC(httpAddress, grpcAddress, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), grpc.NewServer(), logger, &atomic.Bool{})
	if err := transport.Bind(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- transport.Run(ctx) }()
	defer transport.Close()

	deadline := time.Now().Add(2 * time.Second)
	var httpReady, grpcReady bool
	for time.Now().Before(deadline) && (!httpReady || !grpcReady) {
		if !httpReady {
			response, err := http.Get("http://" + httpAddress)
			if err == nil {
				httpReady = response.StatusCode == http.StatusNoContent
				_ = response.Body.Close()
			}
		}
		if !grpcReady {
			connection, err := net.DialTimeout("tcp", grpcAddress, 50*time.Millisecond)
			if err == nil {
				grpcReady = true
				_ = connection.Close()
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !httpReady || !grpcReady {
		t.Fatalf("listeners readiness: HTTP=%t gRPC=%t", httpReady, grpcReady)
	}
	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("server shutdown error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("HTTP and gRPC listeners did not stop")
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}
