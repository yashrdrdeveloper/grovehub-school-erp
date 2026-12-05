package impl

import (
	"grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/accessor/foundation"
)

type accessor struct{ person.Client }

var _ foundation.Accessor = (*accessor)(nil)

func New(client person.Client) foundation.Accessor { return &accessor{Client: client} }
