package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	repohelpers "grovehub/services/identity/internal/app/repository/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
)

// RoleIDs returns the union of old and proposed role IDs for one batch lookup.
func RoleIDs(current repo.Assignment, request dto.Replace) []string {
	return repohelpers.RoleIDs(current, replacement(request))
}

func replacement(request dto.Replace) repo.Replacement {
	return repo.Replacement{
		Version:          request.Version,
		PrimaryRoleID:    request.PrimaryRoleID,
		SecondaryRoleIDs: request.SecondaryRoleIDs,
	}
}

func Evaluate(current repo.Assignment, request dto.Replace, candidates []repo.Candidate, effective []authconstants.PermissionCode) (dto.Preview, error) {
	if !slices.Contains(effective, authconstants.AccountRoleAssign) {
		return dto.Preview{}, authorization.ErrForbidden
	}
	proposed := replacement(request)
	if err := repohelpers.ValidateTarget(current, proposed); err != nil {
		return dto.Preview{}, err
	}
	ordered, err := repohelpers.OrderedCandidates(current, proposed, candidates)
	if err != nil {
		return dto.Preview{}, err
	}
	versions := make([]dto.RoleVersion, 0, len(ordered))
	for _, candidate := range ordered {
		if err := repohelpers.ValidateEligibility(proposed, candidate); err != nil {
			return dto.Preview{}, err
		}
		if _, valid := authhelpers.DelegationSet(candidate.Codes); !valid {
			return dto.Preview{}, authorization.ErrForbidden
		}
		for _, code := range candidate.Codes {
			if !slices.Contains(effective, code) {
				return dto.Preview{}, authorization.ErrForbidden
			}
		}
		versions = append(versions, dto.RoleVersion{RoleID: candidate.RoleID, Version: candidate.Version})
	}
	return dto.Preview{
		AccountID: current.AccountID, Version: current.Version,
		PrimaryRoleID: request.PrimaryRoleID, SecondaryRoleIDs: request.SecondaryRoleIDs,
		RoleVersions:     versions,
		ApprovalRequired: utils.IsNotEqual(current.PrimaryRoleID, request.PrimaryRoleID) || !slices.Equal(current.SecondaryRoleIDs, request.SecondaryRoleIDs),
	}, nil
}
