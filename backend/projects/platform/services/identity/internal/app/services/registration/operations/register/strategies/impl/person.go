package impl

import (
	"context"
	"strings"

	headercontext "grovehub/libs/core/headercontext"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	foundation "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func resolvePerson(ctx context.Context, client foundation.Client, flow *flows.Register) error {
	request := flow.Request
	searchRequest := coresearch.Request{
		Filters: []coresearch.Filter{
			{
				Field:    "contacts.email",
				Operator: coresearch.OperatorEquals,
				Values:   []string{request.Email},
			},
		},
		PageInfo: coresearch.PageRequest{Rows: 2},
	}

	result, err := client.SearchPersons(ctx, foundation.SearchPersonsRequest{
		RequestBody: searchRequest,
	})
	if err != nil {
		return err
	}
	if len(result.Items) > 1 {
		return register.ErrAmbiguousPerson
	}
	if utils.IsEqual(len(result.Items), 1) {
		found := false
		for _, email := range result.Items[0].Contacts.Emails {
			if strings.EqualFold(email.Value, request.Email) {
				found = true
				break
			}
		}
		if !found {
			return register.ErrContactMismatch
		}
		flow.Person = result.Items[0]
		return nil
	}

	middleName := ""
	if utils.IsNotNull(request.Person.MiddleName) {
		middleName = *request.Person.MiddleName
	}
	newPerson := foundation.CreatePerson{
		PersonNames: foundation.PersonNames{
			FirstName:  request.Person.FirstName,
			MiddleName: middleName,
			LastName:   request.Person.LastName,
		},
		Contacts: foundation.Contacts{
			Emails: []foundation.ContactValue{
				{Value: request.Email, IsPrimary: true},
			},
		},
	}
	if utils.IsNotEmpty(request.PhoneNumber) {
		newPerson.Contacts.Phones = []foundation.ContactValue{
			{Value: request.PhoneNumber, IsPrimary: true},
		}
	}

	flow.Person, _, err = client.CreatePerson(
		headercontext.WithoutIdempotencyKey(ctx),
		foundation.CreatePersonRequest{RequestBody: newPerson},
	)
	return err
}
