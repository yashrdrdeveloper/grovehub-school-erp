package impl

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/accessor/identity"
)

type accessor struct{ resolve func() session.AccessVerifier }

var _ identity.Accessor = (*accessor)(nil)

func New(resolve func() session.AccessVerifier) identity.Accessor { return &accessor{resolve: resolve} }

func (a *accessor) AccessVerifier() session.AccessVerifier {
	if a == nil || a.resolve == nil {
		return nil
	}
	verifier := a.resolve()
	if utils.IsNull(verifier) {
		return nil
	}
	return verifier
}
