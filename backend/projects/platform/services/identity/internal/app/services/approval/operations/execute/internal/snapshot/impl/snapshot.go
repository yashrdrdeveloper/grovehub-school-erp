package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/constants/persona"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/repository/accountrole"
	repo "grovehub/services/identity/internal/app/repository/approval"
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

func (reader *Reader) Read(ctx context.Context, request entity.ApprovalRequest) (changed.Snapshot, error) {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.roles) {
		return changed.Snapshot{}, authorization.ErrUnavailable
	}

	id, role, err := helpers.ResourceID(request)
	if err != nil {
		return changed.Snapshot{}, err
	}
	if role {
		detail, err := reader.roles.FindByID(ctx, request.TenantID, id)
		if err != nil {
			return changed.Snapshot{}, err
		}
		grants, err := reader.roles.Permissions(ctx, request.TenantID, id)
		if err != nil {
			return changed.Snapshot{}, err
		}
		if utils.IsNotEqual(detail.Role.RoleID, id) || utils.IsNotEqual(detail.Role.TenantID, request.TenantID) || utils.IsNotEqual(grants.RoleID, id) || utils.IsNotEqual(grants.Version, detail.Role.Version) {
			return changed.Snapshot{}, repo.ErrConflict
		}
		return changed.Snapshot{ID: id, Version: detail.Role.Version, Role: &changed.Role{Name: detail.Role.Name, Description: detail.Role.Description, Status: detail.Role.Status, Personas: append([]persona.Code{}, detail.Personas...), Permissions: append([]permission.Code{}, grants.Codes...)}}, nil
	}
	if utils.IsNull(reader.assignments) {
		return changed.Snapshot{}, authorization.ErrUnavailable
	}
	account, err := reader.assignments.Find(ctx, request.TenantID, id)
	if err != nil {
		return changed.Snapshot{}, err
	}
	if utils.IsNotEqual(account.AccountID, id) {
		return changed.Snapshot{}, repo.ErrConflict
	}
	return changed.Snapshot{ID: id, Version: account.Version, Account: &changed.Account{Status: account.Status, PrimaryRoleID: account.PrimaryRoleID, SecondaryRoleIDs: append([]string{}, account.SecondaryRoleIDs...)}}, nil
}
