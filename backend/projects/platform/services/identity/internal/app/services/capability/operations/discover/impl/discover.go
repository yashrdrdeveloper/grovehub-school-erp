package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	capabilityconstants "grovehub/services/identity/internal/app/constants/capability"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/capability"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/capability/helpers"
	"grovehub/services/identity/internal/app/services/capability/operations/discover"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	gate       discover.Gate
	locker     authority.Locker
	authorizer authorization.Service
}

var _ discover.Operation = (*Operation)(nil)

func New(gate discover.Gate, locker authority.Locker, authorizer authorization.Service) discover.Operation {
	return &Operation{gate: gate, locker: locker, authorizer: authorizer}
}

func (operation *Operation) Execute(ctx context.Context) (dto.Discovery, error) {
	if utils.IsNull(ctx) {
		return dto.Discovery{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.Discovery{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.locker) || utils.IsNull(operation.authorizer) {
		return dto.Discovery{}, authorization.ErrUnavailable
	}
	var result dto.Discovery
	err = operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		effective, err := operation.authorizer.Effective(tx)
		if err != nil {
			return err
		}
		result.Permissions = append([]permission.Code{}, effective...)
		result.Actions = helpers.Actions(effective)
		result.ExecutionConfigured = utils.IsNotNull(operation.gate) && operation.gate.Configured(tx)
		result.ExecutionRequiresReauthentication = result.ExecutionConfigured && operation.gate.Require(tx) != nil
		result.Actions[capabilityconstants.AccountCreate] = result.ExecutionConfigured && slices.Contains(effective, permission.AccountCreate)
		result.Actions[capabilityconstants.AccountUpdate] = result.ExecutionConfigured && slices.Contains(effective, permission.AccountUpdate)
		result.Actions[capabilityconstants.AccountResendInvitation] = result.ExecutionConfigured && slices.Contains(effective, permission.AccountResendInvitation)
		return nil
	})
	if err != nil {
		return dto.Discovery{}, err
	}
	return result, nil
}
