package constants

import "time"

const (
	DisabledGRPCAddress = ""
	DisabledListener    = "disabled"
	ShutdownTimeout     = 10 * time.Second
	ReadHeaderTimeout   = 5 * time.Second
	ReadTimeout         = 30 * time.Second
	WriteTimeout        = 30 * time.Second
	IdleTimeout         = 90 * time.Second
	MaxHeaderBytes      = 1 << 20
)
