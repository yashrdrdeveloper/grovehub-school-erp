package impl

import (
	"strings"

	"grovehub/services/identity/internal/app/validators/account/constants"
)

func (Validator) NormalizeUsername(username string) (string, error) {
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
