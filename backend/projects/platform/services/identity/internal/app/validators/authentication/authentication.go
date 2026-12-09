package authentication

import (
	coreannotation "grovehub/libs/core/annotation"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
)

// Validator exposes request rules for authentication operations with public input.
// Credential policy remains owned by the credential service.
type Validator interface {
	LoginRules() coreannotation.ValidationRules[authdto.Login]
	ForgotRules() coreannotation.ValidationRules[authdto.ForgotPassword]
}
