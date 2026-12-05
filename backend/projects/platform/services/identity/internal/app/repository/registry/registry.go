package registry

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var (
	ErrConflict       = errors.New("registered capability has a conflicting module or feature binding")
	ErrFeatureMissing = errors.New("permission feature is not registered")
)

// Batch contains validated, code-owned definitions. No lifecycle or grant state
// is supplied by the caller.
type Batch struct {
	Features    []authconstants.FeatureDefinition
	Permissions []authconstants.PermissionDefinition
}

type Result struct {
	FeaturesCreated    int
	PermissionsCreated int
}

type Repository interface {
	Register(ctx context.Context, batch Batch) (Result, error)
}
