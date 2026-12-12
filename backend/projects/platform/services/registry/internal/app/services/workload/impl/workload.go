package impl

import (
	workloadrepo "grovehub/services/registry/internal/app/repository/workload"
	grantrepo "grovehub/services/registry/internal/app/repository/workloadgrant"
	keyrepo "grovehub/services/registry/internal/app/repository/workloadkey"
	workloadservice "grovehub/services/registry/internal/app/services/workload"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus"
	changestatusoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/changestatus/impl"
	statusimpl "grovehub/services/registry/internal/app/services/workload/operations/changestatus/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/create"
	createoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/create/impl"
	createimpl "grovehub/services/registry/internal/app/services/workload/operations/create/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant"
	creategrantoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/creategrant/impl"
	creategrantimpl "grovehub/services/registry/internal/app/services/workload/operations/creategrant/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/get"
	getoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/get/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey"
	registerkeyoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/registerkey/impl"
	registerkeyimpl "grovehub/services/registry/internal/app/services/workload/operations/registerkey/strategies/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/revokegrant"
	revokegrantoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/revokegrant/impl"
	"grovehub/services/registry/internal/app/services/workload/operations/revokekey"
	revokekeyoperationimpl "grovehub/services/registry/internal/app/services/workload/operations/revokekey/impl"
	workloadvalidator "grovehub/services/registry/internal/app/validators/workload"
)

// @Service
type WorkloadService struct {
	get.GetOperation
	create.CreateOperation
	changestatus.ChangeStatusOperation
	registerkey.RegisterKeyOperation
	revokekey.RevokeKeyOperation
	creategrant.CreateGrantOperation
	revokegrant.RevokeGrantOperation
}

var _ workloadservice.WorkloadService = (*WorkloadService)(nil)

func NewWorkloadService(workloads workloadrepo.WorkloadRepository, keys keyrepo.KeyRepository, grants grantrepo.GrantRepository, validator workloadvalidator.Validator) workloadservice.WorkloadService {
	return &WorkloadService{
		GetOperation:          getoperationimpl.New(workloads, validator),
		CreateOperation:       createoperationimpl.New(createimpl.New(workloads, validator)),
		ChangeStatusOperation: changestatusoperationimpl.New(statusimpl.New(workloads, validator)),
		RegisterKeyOperation:  registerkeyoperationimpl.New(registerkeyimpl.New(keys, validator)),
		RevokeKeyOperation:    revokekeyoperationimpl.New(keys, validator),
		CreateGrantOperation:  creategrantoperationimpl.New(creategrantimpl.New(grants, validator)),
		RevokeGrantOperation:  revokegrantoperationimpl.New(grants, validator),
	}
}
