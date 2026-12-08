package eligibility

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"

	"grovehub/services/identity/internal/app/entity"
)

// ProofRunner is the setup proof admission contract shared by account and authentication.
type ProofRunner interface {
	Run(ctx context.Context, secret string, purpose authenticationconstants.TokenPurpose, operation func(context.Context, entity.PasswordToken) error) error
}
