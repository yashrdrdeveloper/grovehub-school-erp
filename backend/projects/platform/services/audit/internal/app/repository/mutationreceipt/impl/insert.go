package impl

import (
	"context"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/helpers"
	"grovehub/services/audit/internal/app/repository/mutationreceipt"
	queries "grovehub/services/audit/internal/app/repository/mutationreceipt/constants/query"
)

func (repository *Repository) Insert(ctx context.Context, value entity.MutationReceipt) error {
	return helpers.InsertImmutable(ctx, repository.db, queries.Insert, queries.Identical, receipt.ErrConflict,
		value.ProjectID, value.TenantID, value.ExecutionID, value.WorkloadID,
		value.ResourceType, value.ResourceID, value.Operation, value.PreviousVersion,
		value.CorrelationID, value.OccurredAt,
	)
}
