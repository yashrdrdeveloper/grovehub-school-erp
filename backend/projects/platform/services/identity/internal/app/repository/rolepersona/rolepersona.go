package rolepersona

import (
	"context"
	"errors"

	"grovehub/services/identity/internal/app/entity"
)

var (
	ErrInvalid             = errors.New("invalid role persona persistence request")
	ErrTransactionRequired = errors.New("role persona mutation requires an active identity transaction")
)

// @Repository entity=RolePersona
type Repository interface {
	Create(ctx context.Context, persona entity.RolePersona) error
	DeleteForRole(ctx context.Context, tenantID string, roleID string) error
}
