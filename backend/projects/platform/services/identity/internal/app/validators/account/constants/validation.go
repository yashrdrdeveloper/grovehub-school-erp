package constants

import "errors"

const (
	MaxNameBytes      = 100
	MinUsernameLength = 3
	MaxUsernameLength = 40
)

var (
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidPhone        = errors.New("invalid phone")
	ErrInvalidRegistration = errors.New("invalid registration")
	ErrInvalidUsername     = errors.New("invalid username")
)
