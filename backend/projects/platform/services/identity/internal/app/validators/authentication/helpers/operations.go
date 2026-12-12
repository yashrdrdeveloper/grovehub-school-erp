package helpers

import (
	"strings"

	"grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

func NormalizeLogin(request authdto.Login) (authdto.Login, error) {
	request.Identifier = strings.ToLower(strings.TrimSpace(request.Identifier))
	return request, nil
}

func ValidateLogin(request authdto.Login) error {
	if utils.IsEmpty(request.Identifier) || utils.IsEmpty(request.Password) || !strings.Contains(request.Identifier, "@") {
		return apperrors.ErrInvalidCredentials
	}
	return nil
}

func NormalizeForgot(request authdto.ForgotPassword) (authdto.ForgotPassword, error) {
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	return request, nil
}

func ValidateForgot(request authdto.ForgotPassword) error {
	if !strings.Contains(request.Email, "@") {
		return apperrors.ErrInvalidCredentials
	}
	return nil
}
