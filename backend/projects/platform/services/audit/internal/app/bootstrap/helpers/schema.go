package helpers

import (
	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/repository/schema"
)

func CheckSchema(repository schema.Repository) error {
	if err := repository.CheckActivity(); err != nil {
		return coreerrors.Wrap(constants.ActivityMigrationRequired, err)
	}
	if err := repository.CheckRejection(); err != nil {
		return coreerrors.Wrap(constants.RejectionMigrationRequired, err)
	}
	if err := repository.CheckReceipt(); err != nil {
		return coreerrors.Wrap(constants.ReceiptMigrationRequired, err)
	}
	if err := repository.CheckProjectActivity(); err != nil {
		return coreerrors.Wrap(constants.ProjectActivityMigrationRequired, err)
	}
	if err := repository.CheckMutationReceipt(); err != nil {
		return coreerrors.Wrap(constants.MutationReceiptMigrationRequired, err)
	}
	return nil
}
