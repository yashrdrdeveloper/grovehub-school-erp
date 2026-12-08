package role

import (
	"strings"
	"unicode/utf8"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	roledto "grovehub/services/identity/internal/app/dto/role"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	roleconstants "grovehub/services/identity/internal/app/validators/role/constants"
)

func NormalizeCreateDraft(request roledto.CreateDraft) (roledto.CreateDraft, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Description = strings.TrimSpace(request.Description)
	if utils.IsEmpty(request.Name) || !utf8.ValidString(request.Name) || !utf8.ValidString(request.Description) || strings.ContainsRune(request.Name, 0) || strings.ContainsRune(request.Description, 0) {
		return roledto.CreateDraft{}, ErrInvalidDraft
	}
	if utf8.RuneCountInString(request.Name) > roleconstants.MaxNameLength || utf8.RuneCountInString(request.Description) > roleconstants.MaxDescriptionLength {
		return roledto.CreateDraft{}, ErrInvalidDraft
	}
	if utils.IsEmpty(request.Personas) || len(request.Personas) > authconstants.MaxPersonasPerRole {
		return roledto.CreateDraft{}, ErrInvalidDraft
	}
	seen := make(map[authconstants.PersonaCode]bool, len(request.Personas))
	for _, code := range request.Personas {
		if !authhelpers.IsKnownPersona(code) || seen[code] {
			return roledto.CreateDraft{}, ErrInvalidDraft
		}
		seen[code] = true
	}
	return request, nil
}
