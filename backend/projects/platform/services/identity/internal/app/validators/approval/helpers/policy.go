package helpers

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/approval"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
)

// ValidatePolicy checks the persisted policy structure without service or database access.
func ValidatePolicy(policy repo.Policy) error {
	if _, err := normalizePolicyID(policy.PolicyID); err != nil || len(policy.Steps) < 1 || len(policy.Steps) > approval.MaxSteps {
		return apperrors.ErrInvalidApprovalPolicy
	}
	for index, step := range policy.Steps {
		if utils.IsNotEqual(step.Number, index+1) {
			return apperrors.ErrInvalidApprovalPolicy
		}
		if _, known := authhelpers.FindPermission(step.Permission); !known || !authhelpers.CanDelegateToTenant(step.Permission) {
			return apperrors.ErrInvalidApprovalPolicy
		}
		if utils.IsNotNull(step.RoleID) {
			if _, err := normalizePolicyID(*step.RoleID); err != nil {
				return apperrors.ErrInvalidApprovalPolicy
			}
		}
	}
	return nil
}

func normalizePolicyID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", apperrors.ErrInvalidApprovalRequest
	}
	return id.String(), nil
}
