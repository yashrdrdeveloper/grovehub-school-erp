package contracts

import "errors"

var (
	ErrDuplicateService = errors.New("duplicate service bootstrap")
	ErrDuplicateRoute   = errors.New("duplicate platform route")
	ErrMissingRoute     = errors.New("platform route is incomplete")
	ErrMissingBuilder   = errors.New("service bootstrap builder is required")
)
