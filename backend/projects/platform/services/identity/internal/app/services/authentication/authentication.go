package authentication

import (
	"context"
	"errors"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

var (
	ErrInvalidCredentials        = apperrors.ErrInvalidCredentials
	ErrInvalidRefreshToken       = errors.New("invalid refresh token")
	ErrInvalidProofPurpose       = errors.New("invalid proof purpose")
	ErrInvalidProof              = errors.New("invalid proof")
	ErrExpiredProof              = errors.New("invalid or expired proof")
	ErrInvalidResetGrant         = errors.New("invalid reset grant")
	ErrInvalidAccountStatus      = errors.New("invalid account status")
	ErrInvalidSessionID          = errors.New("invalid session ID")
	ErrInvalidSecretSize         = errors.New("invalid secret size")
	ErrInvalidCredentialEncoding = errors.New("invalid credential")
)

type Cookies struct {
	Access  string
	Refresh string
}

type SessionResult struct {
	Data    authdto.LoginResult
	Cookies Cookies
}

type RefreshResult struct {
	Data    authdto.RefreshResult
	Cookies Cookies
}

type Grant struct {
	Secret string
	Data   authdto.GrantResult
}

// Service owns the complete authentication use-case surface.
// Login is delegated to the configured credential Strategy. Password setup
// and registration are separate account workflows.
type Service interface {
	Login(context.Context, authdto.Login, string) (SessionResult, error)
	Refresh(context.Context, string) (RefreshResult, error)
	Forgot(context.Context, string) error
	Exchange(context.Context, string, string) (Grant, error)
	InspectProof(context.Context, string, string) (authdto.GrantResult, error)
	ResetPassword(context.Context, string, string) error
	Reauthenticate(context.Context, string) error
	ChangePassword(context.Context, string) error
	Logout(context.Context) error
	LogoutAll(context.Context) (int64, error)
	ListSessions(context.Context) (authdto.SessionsResult, error)
	RevokeSession(context.Context, string) error
	Me(context.Context) (accountdto.Account, error)
}
