package impl

import (
	"errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"sync/atomic"
)

type identityBinding struct{ verifier atomic.Pointer[boundIdentity] }
type boundIdentity struct{ value session.AccessVerifier }

func (b *identityBinding) bind(value session.AccessVerifier) error {
	if utils.IsNull(value) {
		return errors.New("Identity verifier required")
	}
	if !b.verifier.CompareAndSwap(nil, &boundIdentity{value: value}) {
		return errors.New("Identity verifier already bound")
	}
	return nil
}
func (b *identityBinding) resolve() session.AccessVerifier {
	if value := b.verifier.Load(); value != nil {
		return value.value
	}
	return nil
}
