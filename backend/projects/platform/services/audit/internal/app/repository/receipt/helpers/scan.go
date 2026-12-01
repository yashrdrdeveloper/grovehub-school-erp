package helpers

import "grovehub/services/audit/internal/app/entity"

type Scanner interface {
	Scan(dest ...any) error
}

func Scan(row Scanner) (entity.MutationReceipt, error) {
	var value entity.MutationReceipt
	err := row.Scan(
		&value.ProjectID, &value.TenantID, &value.ExecutionID, &value.WorkloadID,
		&value.ResourceType, &value.ResourceID, &value.Operation, &value.PreviousVersion,
		&value.CorrelationID, &value.OccurredAt,
	)
	return value, err
}
