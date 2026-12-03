package reviewers

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

// Validator rechecks every recorded reviewer against current authority.
type Validator interface {
	Validate(ctx context.Context, request entity.ApprovalRequest) error
}
