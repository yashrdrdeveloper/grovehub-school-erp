package eligibility

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

// ProofRunner is the setup proof admission contract shared by account and authentication.
type ProofRunner interface {
	Run(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.PasswordToken) error) error
}
