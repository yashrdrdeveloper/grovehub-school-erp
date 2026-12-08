package errors

import "errors"

var (
	ErrInvalidRoleDraft   = errors.New("invalid role draft")
	ErrInvalidRoleID      = errors.New("invalid role identifier")
	ErrInvalidRoleVersion = errors.New("invalid role version")
	ErrInvalidRoleSearch  = errors.New("invalid role search")
)
