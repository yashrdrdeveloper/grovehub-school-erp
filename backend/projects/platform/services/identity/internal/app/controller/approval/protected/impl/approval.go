package impl

import (
	"grovehub/services/identity/internal/app/controller/approval/protected"
	"grovehub/services/identity/internal/app/services/approval"
)

type Controller struct {
	service   approval.Reader
	mutations approval.Service
	executor  approval.Executor
}

var _ protected.ApprovalController = (*Controller)(nil)

// Missing mutation/execution dependencies deny their respective operations.
// Production composition supplies all three; isolated read fixtures may not.
func New(service approval.Reader, mutations approval.Service, executor approval.Executor) protected.ApprovalController {
	return &Controller{service: service, mutations: mutations, executor: executor}
}
