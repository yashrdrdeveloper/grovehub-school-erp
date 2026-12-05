package approval

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/approval"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	repo "grovehub/services/identity/internal/app/repository/approval"
)

// ValidatePolicy checks the persisted policy structure without service or database access.
func ValidatePolicy(policy repo.Policy) error {
	if _, err := normalizePolicyID(policy.PolicyID); err != nil || len(policy.Steps) < 1 || len(policy.Steps) > approval.MaxSteps {
		return repo.ErrPolicy
	}
	for index, step := range policy.Steps {
		if utils.IsNotEqual(step.Number, index+1) {
			return repo.ErrPolicy
		}
		if _, known := authhelpers.FindPermission(step.Permission); !known || !authhelpers.CanDelegateToTenant(step.Permission) {
			return repo.ErrPolicy
		}
		if utils.IsNotNull(step.RoleID) {
			if _, err := normalizePolicyID(*step.RoleID); err != nil {
				return repo.ErrPolicy
			}
		}
	}
	return nil
}

func normalizePolicyID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", repo.ErrInvalid
	}
	return id.String(), nil
}
