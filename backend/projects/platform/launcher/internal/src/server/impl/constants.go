package impl

import "time"

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 45 * time.Second
	idleTimeout       = 60 * time.Second
	maxHeaderBytes    = 1 << 20
	shutdownTimeout   = 15 * time.Second

	bindHTTPListenerError = "bind HTTP listener %s: %w"
	serveHTTPError        = "serve HTTP: %w"
	serverStartedMessage  = "HTTP server started"
)
