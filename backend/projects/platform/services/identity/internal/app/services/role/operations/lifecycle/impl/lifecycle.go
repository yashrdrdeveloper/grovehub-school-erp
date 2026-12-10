package impl

import (
	"context"

	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/repository/role"
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/role/helpers"
	"grovehub/services/identity/internal/app/services/role/operations/lifecycle"
)

type Operation struct {
	guard       authority.Guard
	states      role.StateLocker
	reads       role.LifecycleReader
	assignments accountrolerepo.RoleAssignmentCounter
	permissions permissionrepo.TenantCatalogReader
	features    tenantfeaturerepo.Reader
	writer      role.LifecycleWriter
}

var _ lifecycle.Operation = (*Operation)(nil)

func New(guard authority.Guard, states role.StateLocker, reads role.LifecycleReader, assignments accountrolerepo.RoleAssignmentCounter, permissions permissionrepo.TenantCatalogReader, features tenantfeaturerepo.Reader, writer role.LifecycleWriter) lifecycle.Operation {
	return &Operation{guard: guard, states: states, reads: reads, assignments: assignments, permissions: permissions, features: features, writer: writer}
}

func (operation *Operation) Execute(ctx context.Context, request role.Transition) (role.Detail, error) {
	request, err := helpers.NormalizeTransition(request)
	if err != nil {
		return role.Detail{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.states) || utils.IsNull(operation.reads) || utils.IsNull(operation.assignments) || utils.IsNull(operation.permissions) || utils.IsNull(operation.features) || utils.IsNull(operation.writer) {
		return role.Detail{}, authorization.ErrUnavailable
	}
	var detail role.Detail
	err = operation.guard.Run(ctx, request.TenantID, func(tx context.Context) error {
		state, err := operation.states.LockState(tx, request.TenantID, request.RoleID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(state.Version, request.Version) {
			return role.ErrVersionConflict
		}
		if utils.IsEqual(state.Status, request.Status) || (utils.IsNotEqual(state.Status, domainconstants.RoleActive) && utils.IsNotEqual(state.Status, domainconstants.RoleInactive)) {
			return role.ErrInvalidTransition
		}
		assigned, err := operation.assignments.CountForRole(tx, request.TenantID, request.RoleID)
		if err != nil {
			return err
		}
		if assigned != 0 {
			return role.ErrAssigned
		}
		if utils.IsEqual(request.Status, domainconstants.RoleActive) {
			current, err := operation.reads.FindByID(tx, request.TenantID, request.RoleID)
			if err != nil {
				return err
			}
			grants, err := operation.reads.Permissions(tx, request.TenantID, request.RoleID)
			if err != nil {
				return err
			}
			if err := helpers.CheckTenantActivation(tx, current, grants.Codes, operation.permissions, operation.features); err != nil {
				return err
			}
		}
		request.Before = state.Status
		if err := operation.writer.Transition(tx, request); err != nil {
			return err
		}
		detail, err = operation.reads.FindByID(tx, request.TenantID, request.RoleID)
		return err
	})
	if err != nil {
		return role.Detail{}, err
	}
	return detail, nil
}
