package helpers

import (
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/helpers"
)

func Scan(row helpers.Scanner) (entity.MutationReceipt, error) {
	var value entity.MutationReceipt
	err := row.Scan(
		&value.ProjectID, &value.TenantID, &value.ExecutionID, &value.WorkloadID,
		&value.ResourceType, &value.ResourceID, &value.Operation, &value.PreviousVersion,
		&value.CorrelationID, &value.OccurredAt,
	)
	return value, err
}
