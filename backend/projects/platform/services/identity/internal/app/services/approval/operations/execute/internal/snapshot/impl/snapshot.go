package impl

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/execute/internal/snapshot"
	"grovehub/services/identity/internal/app/services/authorization"
)

type Reader struct {
	roles       rolerepo.Repository
	assignments accountrole.Repository
}

var _ snapshot.Reader = (*Reader)(nil)

func New(roles rolerepo.Repository, assignments accountrole.Repository) snapshot.Reader {
	return &Reader{roles: roles, assignments: assignments}
}

func (reader *Reader) Read(ctx context.Context, request entity.ApprovalRequest) (approvaldto.ResourceSnapshot, error) {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.roles) {
		return approvaldto.ResourceSnapshot{}, authorization.ErrUnavailable
	}

	id, role, err := helpers.ResourceID(request)
	if err != nil {
		return approvaldto.ResourceSnapshot{}, err
	}
	if role {
		detail, err := reader.roles.FindByID(ctx, request.TenantID, id)
		if err != nil {
			return approvaldto.ResourceSnapshot{}, err
		}
		grants, err := reader.roles.Permissions(ctx, request.TenantID, id)
		if err != nil {
			return approvaldto.ResourceSnapshot{}, err
		}
		if utils.IsNotEqual(detail.Role.RoleID, id) || utils.IsNotEqual(detail.Role.TenantID, request.TenantID) || utils.IsNotEqual(grants.RoleID, id) || utils.IsNotEqual(grants.Version, detail.Role.Version) {
			return approvaldto.ResourceSnapshot{}, repo.ErrConflict
		}
		return approvaldto.ResourceSnapshot{ID: id, Version: detail.Role.Version, Role: &approvaldto.RoleSnapshot{Name: detail.Role.Name, Description: detail.Role.Description, Status: detail.Role.Status, Personas: append([]authconstants.PersonaCode{}, detail.Personas...), Permissions: append([]authconstants.PermissionCode{}, grants.Codes...)}}, nil
	}
	if utils.IsNull(reader.assignments) {
		return approvaldto.ResourceSnapshot{}, authorization.ErrUnavailable
	}
	account, err := reader.assignments.Find(ctx, request.TenantID, id)
	if err != nil {
		return approvaldto.ResourceSnapshot{}, err
	}
	if utils.IsNotEqual(account.AccountID, id) {
		return approvaldto.ResourceSnapshot{}, repo.ErrConflict
	}
	return approvaldto.ResourceSnapshot{ID: id, Version: account.Version, Account: &approvaldto.AccountSnapshot{Status: account.Status, PrimaryRoleID: account.PrimaryRoleID, SecondaryRoleIDs: append([]string{}, account.SecondaryRoleIDs...)}}, nil
}
