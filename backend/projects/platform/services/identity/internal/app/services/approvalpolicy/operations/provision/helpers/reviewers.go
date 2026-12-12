package helpers

import (
	"context"

	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/rolepermission"
)

// ReviewerEligibility reports whether the permission is registered and has
// enough eligible reviewers. It does not guarantee per-request liveness.
func ReviewerEligibility(reader rolepermission.ReviewerEligibilityReader, ctx context.Context, tenantID string, code authconstants.PermissionCode, roleID *string) (known bool, sufficient bool, err error) {
	definition, known := authhelpers.FindPermission(code)
	if !known {
		return false, false, nil
	}

	count, err := reader.CountEligibleReviewers(ctx, tenantID, string(code), string(definition.Feature), roleID)
	if err != nil {
		return true, false, err
	}

	return true, count >= kind.MinEligibleReviewers, nil
}
