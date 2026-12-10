package registry

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var ErrInvalidBatch = errors.New("invalid capability registration batch")
var ErrConflict = errors.New("registered capability has a conflicting module or feature binding")
var ErrFeatureMissing = errors.New("permission feature is not registered")

type Result struct {
	FeaturesCreated    int
	PermissionsCreated int
}

type Batch struct {
	Features    []authconstants.FeatureDefinition
	Permissions []authconstants.PermissionDefinition
}

type Request struct {
	Features              []authconstants.FeatureCode
	Permissions           []authconstants.PermissionCode
	Module                string
	FeatureDefinitions    []authconstants.FeatureDefinition
	PermissionDefinitions []authconstants.PermissionDefinition
}

// Service is an internal operation. A future restricted workload adapter must
// authorize registration before calling it. It is not a browser API.
type Service interface {
	Register(ctx context.Context, request Request) (Result, error)
}
