package invitation

import "errors"

var (
	ErrDependenciesUnavailable    = errors.New("invitation dependencies unavailable")
	ErrEncryptionUnavailable      = errors.New("invitation encryption unavailable")
	ErrAccountScopeRequired       = errors.New("invitation requires a tenant-scoped account")
	ErrInvalidPurpose             = errors.New("invalid invitation purpose")
	ErrInvalidAccountState        = errors.New("invalid invitation account state")
	ErrInvalidTrustedURL          = errors.New("invalid trusted reset/setup URL")
	ErrWorkerUnavailable          = errors.New("invitation worker dependencies unavailable")
	ErrTenantStateUnavailable     = errors.New("tenant state resolver unavailable")
	ErrTenantOwnershipUnavailable = errors.New("tenant project ownership unavailable")
)
