package helpers

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/contracts"
)

func CheckSchema(ctx context.Context, checks contracts.SchemaChecks) error {
	order := []constants.SchemaCheckType{
		constants.ActivitySchema,
		constants.RejectionSchema,
		constants.EventReceiptsSchema,
		constants.ProjectActivitySchema,
		constants.MutationReceiptSchema,
	}

	for _, key := range order {
		check, exists := checks[key]
		if !exists || utils.IsNull(check.Run) {
			return coreerrors.NewError(constants.DependenciesRequired)
		}
		if err := check.Run(ctx); err != nil {
			return coreerrors.Wrap(check.Definition, err)
		}
	}

	return nil
}
