package helpers

import (
	"strings"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	roledto "grovehub/services/identity/internal/app/dto/role"
)

func NormalizeUpdateMetadata(request roledto.UpdateMetadata) (roledto.UpdateMetadata, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	return request, nil
}

func ValidateUpdateMetadata(request roledto.UpdateMetadata) error {
	if request.Version < 1 {
		return apperrors.ErrInvalidRoleVersion
	}
	return ValidateCreateDraft(roledto.CreateDraft{Name: request.Name, Description: request.Description, Personas: request.Personas})
}
