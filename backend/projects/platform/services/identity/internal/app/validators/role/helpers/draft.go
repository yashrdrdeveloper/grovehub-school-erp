package helpers

import (
	"strings"
	"unicode/utf8"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	roledto "grovehub/services/identity/internal/app/dto/role"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	roleconstants "grovehub/services/identity/internal/app/validators/role/constants"
)

func NormalizeCreateDraft(request roledto.CreateDraft) (roledto.CreateDraft, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	return request, nil
}

func ValidateCreateDraft(request roledto.CreateDraft) error {
	if utils.IsEmpty(request.Name) || !utf8.ValidString(request.Name) || !utf8.ValidString(request.Description) || strings.ContainsRune(request.Name, 0) || strings.ContainsRune(request.Description, 0) {
		return apperrors.ErrInvalidRoleDraft
	}
	if utf8.RuneCountInString(request.Name) > roleconstants.MaxNameLength || utf8.RuneCountInString(request.Description) > roleconstants.MaxDescriptionLength {
		return apperrors.ErrInvalidRoleDraft
	}
	if utils.IsEmpty(request.Personas) || len(request.Personas) > authconstants.MaxPersonasPerRole {
		return apperrors.ErrInvalidRoleDraft
	}
	seen := make(map[authconstants.PersonaCode]bool, len(request.Personas))
	for _, code := range request.Personas {
		if !authhelpers.IsKnownPersona(code) || seen[code] {
			return apperrors.ErrInvalidRoleDraft
		}
		seen[code] = true
	}
	return nil
}
