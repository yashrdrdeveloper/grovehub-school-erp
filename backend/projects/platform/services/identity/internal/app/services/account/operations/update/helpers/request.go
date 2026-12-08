package helpers

import (
	"math"

	"github.com/google/uuid"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	validator "grovehub/services/identity/internal/app/validators/account"
)

// NormalizeRequest accepts only versioned username updates, not role assignments.
func NormalizeRequest(accountID string, request dto.Update, validation validator.Validator) (uuid.UUID, string, error) {
	id, err := uuid.Parse(accountID)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return uuid.Nil, "", repo.ErrNotFound
	}
	if utils.IsNotNull(request.RoleAssignment) || utils.IsNull(request.Username) || utils.IsNull(request.Version) || *request.Version < 1 || utils.IsEqual(*request.Version, int64(math.MaxInt64)) {
		return uuid.Nil, "", repo.ErrConflict
	}
	request, err = coreannotation.Process(request, validation.UpdateRules())
	if err != nil {
		return uuid.Nil, "", err
	}
	return id, *request.Username, nil
}
