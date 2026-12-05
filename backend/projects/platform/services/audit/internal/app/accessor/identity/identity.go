// Package identity defines the permission decision capability Audit consumes.
package identity

import (
	"context"

	identitypermissions "grovehub/services/identity/client/permissions"
)

type (
	CheckRequest  = identitypermissions.CheckRequest
	CheckResponse = identitypermissions.CheckResponse
	Decision      = identitypermissions.Decision
)

type Accessor interface {
	Check(context.Context, CheckRequest) (CheckResponse, error)
}
