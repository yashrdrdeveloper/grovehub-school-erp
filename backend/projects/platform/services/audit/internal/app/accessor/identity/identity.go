// Package identity defines the permission decision capability Audit consumes.
package identity

import (
	"context"

	"grovehub/libs/platform/session"
	identitypermissions "grovehub/services/identity/client/permissions"
)

type (
	CheckRequest         = identitypermissions.CheckRequest
	CheckResponse        = identitypermissions.CheckResponse
	Decision             = identitypermissions.Decision
	Registration         = identitypermissions.Registration
	RegistrationResult   = identitypermissions.RegistrationResult
	FeatureDefinition    = identitypermissions.FeatureDefinition
	PermissionDefinition = identitypermissions.PermissionDefinition
)

// @Accessor identityAccessor
type Accessor interface {
	// @RequestConsumer client.Check
	Check(ctx context.Context, request CheckRequest) (CheckResponse, error)
	Register(context.Context, Registration) (RegistrationResult, error)
	AccessVerifier() session.AccessVerifier
}
