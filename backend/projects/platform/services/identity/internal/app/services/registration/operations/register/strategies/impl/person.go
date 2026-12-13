package impl

import (
	"context"

	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func resolvePerson(ctx context.Context, client foundation.Accessor, flow *flows.Register) error {
	middleName := ""
	if flow.Request.Person.MiddleName != nil {
		middleName = *flow.Request.Person.MiddleName
	}
	person, err := client.ResolvePerson(ctx, foundation.ResolvePersonRequest{RequestBody: foundation.ResolvePerson{
		Email: flow.Request.Email,
		Names: foundation.PersonNames{
			FirstName: flow.Request.Person.FirstName, MiddleName: middleName, LastName: flow.Request.Person.LastName,
		},
		PhoneNumber: flow.Request.PhoneNumber,
	}})
	if err != nil {
		return err
	}
	flow.Person = person
	return nil
}
