package register

import (
	"context"
	"grovehub/services/identity/client/projectcatalog"
)

type Registrar interface {
	Register(context.Context, projectcatalog.Request) (projectcatalog.Result, error)
}
