package registrationreceipt

import (
	"context"
	"errors"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
)

var (
	ErrNotFound            = apperrors.ErrAccountNotFound
	ErrConflict            = apperrors.ErrAccountConflict
	ErrTransactionRequired = errors.New("registration receipt requires an active identity transaction")
)

// Lookup contains the registration result bound to a stored idempotency receipt.
type Lookup struct {
	AccountID string
	PersonGID string `gorm:"column:person_gid"`
	Email     string
	Digest    string `gorm:"column:request_sha256"`
}

// @Repository entity=RegistrationReceipt
type Repository interface {
	Find(ctx context.Context, tenantID string, actorID string, key string) (Lookup, error)
	Create(ctx context.Context, receipt entity.RegistrationReceipt) error
}
