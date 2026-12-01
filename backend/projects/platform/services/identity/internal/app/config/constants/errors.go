package constants

import "errors"

var (
	ErrStrictRBAC    = errors.New("Identity requires strict RBAC")
	ErrOrigin        = errors.New("identity allowed origin must be HTTPS, or HTTP on loopback")
	ErrEncryptionKey = errors.New("identity invitation encryption key must be configured")
	ErrSetupURL      = errors.New("approval execution requires a trusted HTTPS setup URL")
	ErrResetURL      = errors.New("password recovery requires a trusted HTTPS reset URL")
)
