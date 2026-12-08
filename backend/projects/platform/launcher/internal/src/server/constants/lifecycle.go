package constants

import "time"

const (
	ReadHeaderTimeout = 5 * time.Second
	ReadTimeout       = 15 * time.Second
	WriteTimeout      = 45 * time.Second
	IdleTimeout       = 60 * time.Second
	MaxHeaderBytes    = 1 << 20
	ShutdownTimeout   = 15 * time.Second

	BindHTTPListenerError = "bind HTTP listener %s: %w"
	ServeHTTPError        = "serve HTTP: %w"
	ServerStartedMessage  = "HTTP server started"
)
