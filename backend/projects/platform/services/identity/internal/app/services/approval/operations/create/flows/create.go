package flows

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Create struct {
	Actor          principal.Principal
	RequestType    kind.RequestType
	Permission     authconstants.PermissionCode
	Reason         string
	IdempotencyKey string
	Payload        []byte
	Digest         string
	Validate       func(context.Context) error
	Policy         repo.Policy
}
