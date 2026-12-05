package role

import "errors"

var (
	ErrInvalidDraft   = errors.New("invalid role draft")
	ErrInvalidID      = errors.New("invalid role identifier")
	ErrInvalidVersion = errors.New("invalid role version")
)
