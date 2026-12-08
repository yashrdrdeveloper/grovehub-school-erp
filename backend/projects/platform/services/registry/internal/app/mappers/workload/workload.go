package workload

import (
	"grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

func ToResponse(value entity.Workload) workload.Response {
	return workload.Response{
		WorkloadID: value.WorkloadID,
		ProjectID:  value.ProjectID,
		Subject:    value.Subject,
		Issuer:     value.Issuer,
		Status:     value.Status,
		Version:    value.Version,
		CreatedAt:  value.CreatedAt,
		UpdatedAt:  value.UpdatedAt,
	}
}
