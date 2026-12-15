package eventreceipt

import (
	"context"
	"errors"

	"grovehub/services/audit/internal/app/entity"
	repositoryconstants "grovehub/services/audit/internal/app/repository/constants"
)

var (
	ErrConflict            = repositoryconstants.ErrIdentityConflict
	ErrTransactionRequired = errors.New("event receipt write requires the audit transaction")
)

// @Repository entity=EventReceipt
type Repository interface {
	Create(ctx context.Context, receipt entity.EventReceipt) error
	Check(ctx context.Context) error
}
