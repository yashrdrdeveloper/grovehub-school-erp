package helpers

import (
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/helpers"
)

func Scan(row helpers.Scanner) (entity.ProjectActivity, error) {
	var value entity.ProjectActivity
	err := row.Scan(
		&value.ProjectID, &value.EventID, &value.WorkloadID, &value.ActorID,
		&value.ResourceID, &value.Operation, &value.OccurredAt, &value.CorrelationID,
	)
	return value, err
}
