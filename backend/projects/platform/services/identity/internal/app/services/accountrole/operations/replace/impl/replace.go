package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/accountrole/helpers"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Operation struct {
	guard  authority.Guard
	writer accountrole.Writer
}

var _ replace.Operation = (*Operation)(nil)

func New(guard authority.Guard, writer accountrole.Writer) replace.Operation {
	return &Operation{guard: guard, writer: writer}
}

func (operation *Operation) Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error) {
	request, err := helpers.NormalizeReplacement(request)
	if err != nil {
		return accountrole.Assignment{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.writer) {
		return accountrole.Assignment{}, authorization.ErrUnavailable
	}
	var assignment accountrole.Assignment
	err = operation.guard.Run(ctx, request.TenantID, func(tx context.Context) error {
		var err error
		assignment, err = operation.writer.Replace(tx, request)
		return err
	})
	if err != nil {
		return accountrole.Assignment{}, err
	}
	return assignment, nil
}
