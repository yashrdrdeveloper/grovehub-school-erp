package impl

import (
	"strings"

	coreannotation "grovehub/libs/core/annotation"
	coreutils "grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/validators/account/constants"
	searchhelpers "grovehub/services/identity/internal/app/validators/account/helpers"
)

func (Validator) CreateRules() coreannotation.ValidationRules[accountdto.Create] {
	return coreannotation.ValidationRules[accountdto.Create]{Normalize: normalizeCreate}
}

func normalizeCreate(request accountdto.Create) (accountdto.Create, error) {
	email, err := coreutils.NormalizeEmail(request.Email)
	if err != nil {
		return request, constants.ErrInvalidEmail
	}
	request.Email = email

	if coreutils.IsNotEmpty(strings.TrimSpace(request.PhoneNumber)) {
		phone, phoneErr := coreutils.NormalizePhone(request.PhoneNumber)
		if phoneErr != nil {
			return request, constants.ErrInvalidPhone
		}
		request.PhoneNumber = phone
	}

	request.Person.FirstName = strings.TrimSpace(request.Person.FirstName)
	request.Person.LastName = strings.TrimSpace(request.Person.LastName)
	if coreutils.IsNotNull(request.Person.MiddleName) {
		middleName := strings.TrimSpace(*request.Person.MiddleName)
		request.Person.MiddleName = &middleName
	}
	if coreutils.IsEmpty(request.Person.FirstName) || coreutils.IsEmpty(request.Person.LastName) ||
		len(request.Person.FirstName) > constants.MaxNameBytes || len(request.Person.LastName) > constants.MaxNameBytes {
		return request, constants.ErrInvalidRegistration
	}
	if coreutils.IsNotNull(request.RoleAssignment) {
		assignment, err := searchhelpers.NormalizeRoleAssignment(*request.RoleAssignment)
		if err != nil {
			return request, err
		}
		request.RoleAssignment = &assignment
	}
	return request, nil
}
