package flows

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Create struct {
	Actor          principal.Principal
	RequestType    kind.RequestType
	Permission     permission.Code
	Reason         string
	IdempotencyKey string
	Payload        []byte
	Digest         string
	Validate       func(context.Context) error
	Policy         repo.Policy
}
