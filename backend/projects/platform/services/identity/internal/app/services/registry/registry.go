package registry

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	registryrepo "grovehub/services/identity/internal/app/repository/registry"
)

var ErrInvalidBatch = errors.New("invalid capability registration batch")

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
	Register(ctx context.Context, request Request) (registryrepo.Result, error)
}
