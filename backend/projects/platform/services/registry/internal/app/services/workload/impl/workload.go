package impl

import (
	workloadrepo "grovehub/services/registry/internal/app/repository/workload"
	grantrepo "grovehub/services/registry/internal/app/repository/workloadgrant"
	keyrepo "grovehub/services/registry/internal/app/repository/workloadkey"
	workloadservice "grovehub/services/registry/internal/app/services/workload"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus"
	statusimpl "grovehub/services/registry/internal/app/services/workload/operations/changestatus/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/create"
	createimpl "grovehub/services/registry/internal/app/services/workload/operations/create/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant"
	creategrantimpl "grovehub/services/registry/internal/app/services/workload/operations/creategrant/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/get"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey"
	registerkeyimpl "grovehub/services/registry/internal/app/services/workload/operations/registerkey/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/revokegrant"
	"grovehub/services/registry/internal/app/services/workload/operations/revokekey"
	workloadvalidator "grovehub/services/registry/internal/app/validators/workload"
)

// @Service
type WorkloadService struct {
	*get.GetOperation
	*create.CreateOperation
	*changestatus.ChangeStatusOperation
	*registerkey.RegisterKeyOperation
	*revokekey.RevokeKeyOperation
	*creategrant.CreateGrantOperation
	*revokegrant.RevokeGrantOperation
}

var _ workloadservice.WorkloadService = (*WorkloadService)(nil)

func NewWorkloadService(workloads workloadrepo.WorkloadRepository, keys keyrepo.KeyRepository, grants grantrepo.GrantRepository, validator workloadvalidator.Validator) workloadservice.WorkloadService {
	return &WorkloadService{
		GetOperation:          get.New(workloads, validator),
		CreateOperation:       create.New(createimpl.New(workloads, validator)),
		ChangeStatusOperation: changestatus.New(statusimpl.New(workloads, validator)),
		RegisterKeyOperation:  registerkey.New(registerkeyimpl.New(keys, validator)),
		RevokeKeyOperation:    revokekey.New(keys, validator),
		CreateGrantOperation:  creategrant.New(creategrantimpl.New(grants, validator)),
		RevokeGrantOperation:  revokegrant.New(grants, validator),
	}
}
