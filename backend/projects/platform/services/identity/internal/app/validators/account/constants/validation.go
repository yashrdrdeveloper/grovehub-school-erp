package constants

import "errors"

const (
	MaxNameBytes      = 100
	MinUsernameLength = 3
	MaxUsernameLength = 40
)

var (
	ErrInvalidEmail           = errors.New("invalid email")
	ErrInvalidPhone           = errors.New("invalid phone")
	ErrInvalidRegistration    = errors.New("invalid registration")
	ErrInvalidUsername        = errors.New("invalid username")
	ErrInvalidSearch          = errors.New("invalid account search")
	ErrInvalidPrimaryRole     = errors.New("invalid primary role")
	ErrInvalidSecondaryRoles  = errors.New("invalid secondary roles")
	ErrDuplicateSecondaryRole = errors.New("invalid or duplicate secondary role")
)
