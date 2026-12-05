package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/repository/role/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/operations/lifecycle"
)

type Operation struct {
	guard  authority.Guard
	writer role.LifecycleWriter
}

var _ lifecycle.Operation = (*Operation)(nil)

func New(guard authority.Guard, writer role.LifecycleWriter) lifecycle.Operation {
	return &Operation{guard: guard, writer: writer}
}

func (operation *Operation) Execute(ctx context.Context, request role.Transition) (role.Detail, error) {
	request, err := helpers.NormalizeTransition(request)
	if err != nil {
		return role.Detail{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.writer) {
		return role.Detail{}, authorization.ErrUnavailable
	}
	var detail role.Detail
	err = operation.guard.Run(ctx, request.TenantID, func(tx context.Context) error {
		var err error
		detail, err = operation.writer.Transition(tx, request)
		return err
	})
	if err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
