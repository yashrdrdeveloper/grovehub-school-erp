package impl

import "grovehub/services/registry/internal/app/mappers/workload"

type WorkloadMapper struct{}

var _ workload.Mapper = (*WorkloadMapper)(nil)

func NewWorkloadMapper() workload.Mapper {
	return &WorkloadMapper{}
}
