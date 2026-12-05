package person

import (
	corerequest "grovehub/libs/core/request"
	coresearch "grovehub/libs/core/search"
)

// The fields of each endpoint request describe only the sources that exist
// for that operation. No placeholder types or transport envelope are needed.
type CreatePersonRequest struct {
	corerequest.Request
	// @Valid
	RequestBody CreatePerson `validate:"valid"`
}

type ResolvePersonRequest struct {
	corerequest.Request
	// @Valid
	RequestBody ResolvePerson `validate:"valid"`
}

type GetPersonByGIDRequest struct {
	corerequest.Request
	// @Valid
	Params PersonByGID `validate:"valid"`
}

type UpdatePersonRequest struct {
	corerequest.Request
	// @Valid
	Params PersonByGID `validate:"valid"`
	// @Valid
	RequestBody UpdatePerson `validate:"valid"`
}

type SearchPersonsRequest struct {
	corerequest.Request
	// @Valid
	RequestBody coresearch.Request `validate:"valid"`
}

type DeactivatePersonRequest struct {
	corerequest.Request
	// @Valid
	Params PersonByGID `validate:"valid"`
}
