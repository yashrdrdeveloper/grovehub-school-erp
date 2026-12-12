package helpers

import (
	"math"
	"strings"

	"github.com/google/uuid"

	coreutils "grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/validators/account/constants"
)

func NormalizeCreate(request accountdto.Create) (accountdto.Create, error) {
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
	if request.Person.MiddleName != nil {
		middleName := strings.TrimSpace(*request.Person.MiddleName)
		request.Person.MiddleName = &middleName
	}
	if request.RoleAssignment != nil {
		assignment, normalizeErr := NormalizeRoleAssignment(*request.RoleAssignment)
		if normalizeErr != nil {
			return request, normalizeErr
		}
		request.RoleAssignment = &assignment
	}
	return request, nil
}

func ValidateCreate(request accountdto.Create) error {
	if coreutils.IsEmpty(request.Person.FirstName) || coreutils.IsEmpty(request.Person.LastName) ||
		len(request.Person.FirstName) > constants.MaxNameBytes || len(request.Person.LastName) > constants.MaxNameBytes {
		return constants.ErrInvalidRegistration
	}
	return nil
}

func NormalizeUpdate(request accountdto.Update) (accountdto.Update, error) {
	if request.Username != nil {
		username := strings.ToLower(strings.TrimSpace(*request.Username))
		request.Username = &username
	}
	return request, nil
}

func ValidateUpdate(request accountdto.Update) error {
	if request.RoleAssignment != nil || request.Username == nil || request.Version == nil || *request.Version < 1 || *request.Version == math.MaxInt64 {
		return apperrors.ErrAccountConflict
	}
	if !validUsername(*request.Username) {
		return constants.ErrInvalidUsername
	}
	return nil
}

func validUsername(username string) bool {
	if len(username) < constants.MinUsernameLength || len(username) > constants.MaxUsernameLength {
		return false
	}
	for _, char := range username {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '.' && char != '_' && char != '-' {
			return false
		}
	}
	return true
}

func NormalizeGet(request accountdto.ByID) (accountdto.ByID, error) {
	id, err := uuid.Parse(request.AccountID)
	if err != nil || id == uuid.Nil {
		return accountdto.ByID{}, constants.ErrInvalidSearch
	}
	request.AccountID = id.String()
	return request, nil
}

func NormalizeGetRequest(request accountdto.GetRequest) (accountdto.GetRequest, error) {
	params, err := NormalizeGet(request.Params)
	if err != nil {
		return accountdto.GetRequest{}, err
	}
	request.Params = params
	return request, nil
}
