package impl_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"

	serverimpl "grovehub/launcher/internal/src/server/impl"
)

func TestClosedServerCannotBindOrRunAgain(t *testing.T) {
	server := serverimpl.New("127.0.0.1:0", http.NotFoundHandler(), slog.New(slog.NewTextHandler(io.Discard, nil)), &atomic.Bool{})
	if err := server.Bind(); err != nil {
		t.Fatal(err)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := server.Bind(); err == nil {
		t.Fatal("closed server rebound a listener")
	}
	if err := server.Run(context.Background()); err == nil {
		t.Fatal("closed server restarted")
	}
}
