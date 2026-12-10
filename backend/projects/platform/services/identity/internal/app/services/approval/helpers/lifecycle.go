package helpers

import (
	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	approvalvalidation "grovehub/services/identity/internal/app/validators/approval/helpers"
)

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", repo.ErrInvalid
	}
	return id.String(), nil
}

// BuildLifecycle constructs the persisted lifecycle request from an input that
// has already passed the canonical typed validator.
func BuildLifecycle(request dto.CreateLifecycle) (authconstants.PermissionCode, []byte, string, error) {
	code, known := approvalvalidation.LifecyclePermission(request.Type, request.Intent.Action)
	if !known {
		return "", nil, "", repo.ErrInvalid
	}
	payload, digest, err := EncodeIntent(request.Intent)
	if err != nil {
		return "", nil, "", err
	}
	return code, payload, digest, nil
}

// ValidatePolicy delegates persisted policy structure checks to the resource validator helper.
func ValidatePolicy(policy repo.Policy) error { return approvalvalidation.ValidatePolicy(policy) }
