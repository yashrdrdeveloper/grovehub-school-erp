package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (validator *PersonValidator) CreateRules() coreannotation.ValidationRules[persondto.CreatePersonRequest] {
	return coreannotation.ValidationRules[persondto.CreatePersonRequest]{
		Normalize:   validatorhelpers.NormalizeCreatePersonRequest,
		Validate:    validatorhelpers.ValidateCreatePersonRequest,
		MapDTOError: validatorhelpers.MapPersonDTOError,
	}
}

func (validator *PersonValidator) ResolveRules() coreannotation.ValidationRules[persondto.ResolvePersonRequest] {
	return coreannotation.ValidationRules[persondto.ResolvePersonRequest]{
		Normalize: func(request persondto.ResolvePersonRequest) (persondto.ResolvePersonRequest, error) {
			create := persondto.CreatePersonRequest{RequestBody: persondto.CreatePerson{
				PersonNames: request.RequestBody.Names,
				Contacts: persondto.Contacts{
					Emails: []persondto.ContactValue{{Value: request.RequestBody.Email, IsPrimary: true}},
				},
			}}
			if request.RequestBody.PhoneNumber != "" {
				create.RequestBody.Contacts.Phones = []persondto.ContactValue{{Value: request.RequestBody.PhoneNumber, IsPrimary: true}}
			}
			create, err := validatorhelpers.NormalizeCreatePersonRequest(create)
			if err != nil {
				return persondto.ResolvePersonRequest{}, err
			}
			request.RequestBody.Email = create.RequestBody.Contacts.Emails[0].Value
			if len(create.RequestBody.Contacts.Phones) > 0 {
				request.RequestBody.PhoneNumber = create.RequestBody.Contacts.Phones[0].Value
			}
			request.RequestBody.Names = create.RequestBody.PersonNames
			return request, nil
		},
		Validate: func(request persondto.ResolvePersonRequest) error {
			create := persondto.CreatePersonRequest{RequestBody: persondto.CreatePerson{
				PersonNames: request.RequestBody.Names,
				Contacts: persondto.Contacts{
					Emails: []persondto.ContactValue{{Value: request.RequestBody.Email, IsPrimary: true}},
				},
			}}
			if request.RequestBody.PhoneNumber != "" {
				create.RequestBody.Contacts.Phones = []persondto.ContactValue{{Value: request.RequestBody.PhoneNumber, IsPrimary: true}}
			}
			return validatorhelpers.ValidateCreatePersonRequest(create)
		},
		MapDTOError: validatorhelpers.MapPersonDTOError,
	}
}
