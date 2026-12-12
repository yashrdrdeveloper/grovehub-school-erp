package helpers

import (
	"slices"

	"github.com/google/uuid"
	"grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	accountroleconstants "grovehub/services/identity/internal/app/validators/accountrole/constants"
)

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", apperrors.ErrInvalidAssignment
	}
	return id.String(), nil
}

func NormalizeReplace(request dto.Replace) (dto.Replace, error) {
	primary, err := NormalizeID(request.PrimaryRoleID)
	if err != nil {
		return dto.Replace{}, err
	}
	secondary := make([]string, 0, len(request.SecondaryRoleIDs))
	for _, value := range request.SecondaryRoleIDs {
		id, err := NormalizeID(value)
		if err != nil {
			return dto.Replace{}, err
		}
		secondary = append(secondary, id)
	}
	slices.Sort(secondary)
	request.PrimaryRoleID = primary
	request.SecondaryRoleIDs = secondary
	return request, nil
}

func ValidateReplace(request dto.Replace) error {
	if request.Version < 1 || len(request.SecondaryRoleIDs) > accountroleconstants.MaxSecondaryRoles {
		return apperrors.ErrInvalidAssignment
	}
	seen := map[string]struct{}{request.PrimaryRoleID: {}}
	for _, id := range request.SecondaryRoleIDs {
		if _, exists := seen[id]; exists {
			return apperrors.ErrInvalidAssignment
		}
		seen[id] = struct{}{}
	}
	return nil
}
