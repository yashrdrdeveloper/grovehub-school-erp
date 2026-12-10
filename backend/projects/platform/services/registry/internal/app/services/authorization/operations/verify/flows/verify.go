package flows

import (
	coreauthorization "grovehub/libs/platform/authorization"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
)

type Verify struct {
	Request    coreauthorization.Request
	KeyID      string
	Credential readmodel.Credential
}
