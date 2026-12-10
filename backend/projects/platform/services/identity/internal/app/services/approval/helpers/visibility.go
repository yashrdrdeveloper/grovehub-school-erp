package helpers

import (
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

func EligibleGrants(accountID string, tenantID string, snapshot authrepo.Snapshot) ([]repo.EligibleGrant, error) {
	if utils.IsEmpty(accountID) || utils.IsEmpty(tenantID) || utils.IsNotEqual(snapshot.AccountID, accountID) || utils.IsNotEqual(snapshot.TenantID, tenantID) || utils.IsNotEqual(snapshot.Status, domainconstants.Active) {
		return nil, authorization.ErrForbidden
	}
	grants := make([]repo.EligibleGrant, 0)
	for _, role := range snapshot.Roles {
		if !role.Active || utils.IsEmpty(role.RoleID) || utils.IsNotEqual(role.TenantID, tenantID) {
			continue
		}
		scoped := snapshot
		scoped.Roles = []authrepo.RoleGrant{role}
		for _, code := range role.Permissions {
			if evaluate.AllowedFor(accountID, tenantID, code, scoped) {
				grants = append(grants, repo.EligibleGrant{RoleID: role.RoleID, Permission: code})
			}
		}
	}
	return grants, nil
}
