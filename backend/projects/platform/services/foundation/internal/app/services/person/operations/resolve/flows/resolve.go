package flows

import (
	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

// Resolve carries state for one existing-person lookup and conditional create.
type Resolve struct {
	Request persondto.ResolvePersonRequest
	Result  persondto.Person
	Created bool
}

func (flow *Resolve) SearchRequest() persondto.SearchPersonsRequest {
	return persondto.SearchPersonsRequest{RequestBody: coresearch.Request{
		Filters:  []coresearch.Filter{{Field: "contacts.email", Operator: coresearch.OperatorEquals, Values: []string{flow.Request.RequestBody.Email}}},
		PageInfo: coresearch.PageRequest{Rows: 2},
	}}
}
