package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	math "math"
	"strings"

	dto "grovehub/services/identity/internal/app/dto/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/validators/account/constants"
)

func (Validator) UpdateRules() coreannotation.ValidationRules[dto.Update] {
	return coreannotation.ValidationRules[dto.Update]{Normalize: normalizeUpdate}
}

func normalizeUpdate(request dto.Update) (dto.Update, error) {
	if request.RoleAssignment != nil || request.Username == nil || request.Version == nil || *request.Version < 1 || *request.Version == math.MaxInt64 {
		return dto.Update{}, repo.ErrConflict
	}
	username, err := normalizeUsername(*request.Username)
	if err != nil {
		return dto.Update{}, err
	}
	request.Username = &username
	return request, nil
}

func normalizeUsername(username string) (string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if len(username) < constants.MinUsernameLength || len(username) > constants.MaxUsernameLength {
		return "", constants.ErrInvalidUsername
	}
	for _, char := range username {
		letter := char >= 'a' && char <= 'z'
		digit := char >= '0' && char <= '9'
		punctuation := char == '.' || char == '_' || char == '-'
		if !letter && !digit && !punctuation {
			return "", constants.ErrInvalidUsername
		}
	}
	return username, nil
}
