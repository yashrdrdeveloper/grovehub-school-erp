package execute

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/events/producers/resource"
	"grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/account/operations/transition"
	rolepermissions "grovehub/services/identity/internal/app/services/role/operations/permissions"
)

type AccountLifecycle interface {
	Execute(ctx context.Context, request transition.Request) (accountdto.Account, error)
}

type RoleLifecycle interface {
	Execute(ctx context.Context, request rolerepo.Transition) (rolerepo.Detail, error)
}

type AssignmentEffect interface {
	Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error)
}

type PendingInvitation interface {
	Queue(ctx context.Context, tenantID string, assignment accountrole.Assignment) error
}

type Effects struct {
	PendingInvitation PendingInvitation
	Audit             resource.Recorder
	ApprovalEvents    approvalproducer.Recorder
	AccountLifecycle  AccountLifecycle
	RoleLifecycle     RoleLifecycle
	Permissions       rolepermissions.Operation
	Assignment        AssignmentEffect
}
