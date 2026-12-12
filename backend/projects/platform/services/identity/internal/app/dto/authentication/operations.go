package authentication

import "grovehub/libs/core/request"

type LoginRequest struct {
	request.Request
	// @Valid
	RequestBody Login `validate:"valid"`
}

type ForgotPasswordRequest struct {
	request.Request
	// @Valid
	RequestBody ForgotPassword `validate:"valid"`
}

type ResetPasswordRequest struct {
	request.Request
	// @Valid
	RequestBody ResetPassword `validate:"valid"`
}

type ChangePasswordRequest struct {
	request.Request
	// @Valid
	RequestBody ChangePassword `validate:"valid"`
}

type ReauthenticateRequest struct {
	request.Request
	// @Valid
	RequestBody Reauthenticate `validate:"valid"`
}

type EmptyRequest struct {
	request.Request
}

type SessionParams struct {
	SessionID string `path:"sessionId" normalize:"trim" validate:"notblank"`
}

type RevokeSessionRequest struct {
	request.Request
	// @Valid
	Params SessionParams `validate:"valid"`
}
