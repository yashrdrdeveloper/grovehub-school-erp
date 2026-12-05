package helpers

import (
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/constants"
)

// ValidatePassword checks the existing password length policy before hashing.
func ValidatePassword(password string) error {
	if len(password) < constants.MinPasswordLength || len(password) > constants.MaxPasswordLength {
		return credential.ErrInvalidPasswordLength
	}
	return nil
}
