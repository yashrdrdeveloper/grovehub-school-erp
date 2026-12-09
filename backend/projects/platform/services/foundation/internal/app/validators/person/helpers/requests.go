package helpers

import (
	"grovehub/libs/core/utils"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

// NormalizeCreatePersonRequest canonicalizes contact values without changing the incoming request.
func NormalizeCreatePersonRequest(request persondto.CreatePersonRequest) (persondto.CreatePersonRequest, error) {
	contacts, err := NormalizeContacts(request.RequestBody.Contacts)
	if err != nil {
		return persondto.CreatePersonRequest{}, err
	}
	request.RequestBody.Contacts = contacts
	return request, nil
}

func ValidateCreatePersonRequest(request persondto.CreatePersonRequest) error {
	return ValidateContacts(request.RequestBody.Contacts)
}

// NormalizeUpdatePersonRequest touches only explicitly supplied, non-null contacts.
func NormalizeUpdatePersonRequest(request persondto.UpdatePersonRequest) (persondto.UpdatePersonRequest, error) {
	contacts := request.RequestBody.Contacts
	if !contacts.Set || utils.IsNull(contacts.Value) {
		return request, nil
	}
	normalized, err := NormalizeContacts(*contacts.Value)
	if err != nil {
		return persondto.UpdatePersonRequest{}, err
	}
	request.RequestBody.Contacts.Value = &normalized
	return request, nil
}

func ValidateUpdatePersonRequest(request persondto.UpdatePersonRequest) error {
	contacts := request.RequestBody.Contacts
	if !contacts.Set || utils.IsNull(contacts.Value) {
		return nil
	}
	return ValidateContacts(*contacts.Value)
}

func NormalizeGetPersonRequest(request persondto.GetPersonByGIDRequest) (persondto.GetPersonByGIDRequest, error) {
	gid, err := NormalizeGID(request.Params.GID)
	if err != nil {
		return persondto.GetPersonByGIDRequest{}, err
	}
	request.Params.GID = gid
	return request, nil
}

func NormalizeDeactivatePersonRequest(request persondto.DeactivatePersonRequest) (persondto.DeactivatePersonRequest, error) {
	gid, err := NormalizeGID(request.Params.GID)
	if err != nil {
		return persondto.DeactivatePersonRequest{}, err
	}
	request.Params.GID = gid
	return request, nil
}
