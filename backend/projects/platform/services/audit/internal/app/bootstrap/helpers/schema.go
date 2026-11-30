package helpers

import (
	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/bootstrap/constants"
)

// SchemaChecks composes checks supplied by the repositories that own the tables.
type SchemaChecks struct {
	Activity        func() error
	Rejection       func() error
	EventReceipts   func() error
	ProjectActivity func() error
	MutationReceipt func() error
}

func CheckSchema(checks SchemaChecks) error {
	if err := checks.Activity(); err != nil {
		return coreerrors.Wrap(constants.ActivityMigrationRequired, err)
	}
	if err := checks.Rejection(); err != nil {
		return coreerrors.Wrap(constants.RejectionMigrationRequired, err)
	}
	if err := checks.EventReceipts(); err != nil {
		return coreerrors.Wrap(constants.ReceiptMigrationRequired, err)
	}
	if err := checks.ProjectActivity(); err != nil {
		return coreerrors.Wrap(constants.ProjectActivityMigrationRequired, err)
	}
	if err := checks.MutationReceipt(); err != nil {
		return coreerrors.Wrap(constants.MutationReceiptMigrationRequired, err)
	}
	return nil
}
