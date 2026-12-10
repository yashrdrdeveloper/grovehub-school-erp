package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/account"
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
)

type StatusWriter struct {
	db *gorm.DB
}

var _ account.StatusWriter = (*StatusWriter)(nil)

func NewStatusWriter(db *gorm.DB) account.StatusWriter {
	return &StatusWriter{db: db}
}

func (writer *StatusWriter) ChangeStatus(ctx context.Context, request account.StatusChange) error {
	id, err := uuid.Parse(request.AccountID)
	if err != nil || utils.IsEqual(id, uuid.Nil) || utils.IsEmpty(strings.TrimSpace(request.TenantID)) || utils.IsNotEqual(strings.TrimSpace(request.TenantID), request.TenantID) {
		return account.ErrNotFound
	}
	if request.Version < 1 || request.UpdatedAt.IsZero() || !validStatusChange(request.Before, request.After) {
		return account.ErrConflict
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) {
		return coredatabase.ErrMissingDatabase
	}
	result := coredatabase.TransactionDB(ctx, writer.db).Exec(queries.ChangeStatus, request.After, request.UpdatedAt, request.TenantID, id.String(), request.Version, request.Before)
	if result.Error != nil {
		return result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return account.ErrVersionConflict
	}
	return nil
}

func validStatusChange(before domainconstants.AccountStatus, after domainconstants.AccountStatus) bool {
	switch before {
	case domainconstants.Active:
		return utils.IsEqual(after, domainconstants.Suspended) || utils.IsEqual(after, domainconstants.Deactivated)
	case domainconstants.Suspended:
		return utils.IsEqual(after, domainconstants.Active) || utils.IsEqual(after, domainconstants.Deactivated)
	case domainconstants.PendingSetup:
		return utils.IsEqual(after, domainconstants.Deactivated)
	default:
		return false
	}
}
