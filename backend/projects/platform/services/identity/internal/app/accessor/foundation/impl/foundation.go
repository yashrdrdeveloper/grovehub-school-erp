package impl

import (
	"grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/accessor/foundation"
)

type foundationAccessor struct{ person person.Client }

var _ foundation.Accessor = (*foundationAccessor)(nil)

func New(client person.Client) foundation.Accessor { return &foundationAccessor{person: client} }
